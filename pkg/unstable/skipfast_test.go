package unstable

import (
	"encoding/json"
	"math/rand"
	"strings"
	"testing"
)

// refSkip is the scalar differential oracle.
func refSkip(data []byte, i int) (int, error) {
	switch data[i] {
	case '{':
		return skipContainer(data, i)
	case '[':
		return skipContainer(data, i)
	}
	panic("refSkip: not a container")
}

func randString(r *rand.Rand) string {
	n := r.Intn(40)
	// Structural bytes and characters that marshal to \", \\ and \uXXXX escapes.
	alpha := []rune("ab\"\\{}[]:, \n\t\x01\x1f日x")
	b := make([]rune, n)
	for i := range b {
		b[i] = alpha[r.Intn(len(alpha))]
	}
	return string(b)
}

func randValue(r *rand.Rand, depth int) any {
	if depth <= 0 || r.Intn(3) == 0 {
		switch r.Intn(4) {
		case 0:
			return r.Intn(1000000)
		case 1:
			return r.Float64() * 1000
		case 2:
			return randString(r)
		default:
			return r.Intn(2) == 0
		}
	}
	if r.Intn(2) == 0 {
		m := map[string]any{}
		for k := r.Intn(6); k > 0; k-- {
			m[randString(r)] = randValue(r, depth-1)
		}
		return m
	}
	s := make([]any, r.Intn(6))
	for k := range s {
		s[k] = randValue(r, depth-1)
	}
	return s
}

// TestSkipContainerFastMatches tests skipContainerFast against the scalar oracle. Direct
// calls are gated on fastSkipAvail, as without it they reach skipContainer. The SkipValue and
// truncation checks are not, and exercise whichever path this machine uses.
func TestSkipContainerFastMatches(t *testing.T) {
	cases := []string{
		`{}`, `[]`, `{"a":"b"}`, `[1,2,3]`,
		`{"a":"}"}`, `{"a":"]"}`, `{"a":"{[}]"}`,
		`{"a":"\""}`, `{"a":"\\"}`, `{"a":"\\\""}`, `{"a":"\\\\"}`,
		`{"a":{"b":[1,2,"]"]},"c":"}"}`,
		`["\"","}","{","[\\]"]`,
		`{"k":"a\\\\\\\"b}c"}`,
	}
	// Gated although these are all under 64 bytes and never reach maskBlock: a longer
	// case added later would.
	if fastSkipAvail {
		for _, c := range cases {
			data := []byte(c)
			want, werr := refSkip(data, 0)
			got, gerr := skipContainerFast(data, 0, data[0])
			if got != want || (werr == nil) != (gerr == nil) {
				t.Errorf("%q: fast=(%d,%v) ref=(%d,%v)", c, got, gerr, want, werr)
			}
		}
	}

	r := rand.New(rand.NewSource(1))
	for iter := 0; iter < 50000; iter++ {
		var v any
		if r.Intn(2) == 0 {
			m := map[string]any{}
			for k := r.Intn(6) + 1; k > 0; k-- {
				m[randString(r)] = randValue(r, 3)
			}
			v = m
		} else {
			s := make([]any, r.Intn(6)+1)
			for k := range s {
				s[k] = randValue(r, 3)
			}
			v = s
		}
		doc, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		// Close at EOF, and close with trailing bytes after it.
		for _, pad := range []int{0, 40} {
			data := append(append([]byte{}, doc...), []byte(strings.Repeat(" ", pad))...)
			want, werr := refSkip(data, 0)
			if fastSkipAvail {
				got, gerr := skipContainerFast(data, 0, data[0])
				if got != want || (werr == nil) != (gerr == nil) {
					t.Fatalf("iter %d pad %d: fast=(%d,%v) ref=(%d,%v)\ndoc=%s",
						iter, pad, got, gerr, want, werr, doc)
				}
			}
			dgot, derr := SkipValue(data, 0)
			if dgot != want || (werr == nil) != (derr == nil) {
				t.Fatalf("iter %d pad %d: SkipValue=(%d,%v) ref=(%d,%v)\ndoc=%s",
					iter, pad, dgot, derr, want, werr, doc)
			}
		}
		// Any proper prefix drops the container's close, so both must report an error.
		if len(doc) > 2 {
			t1 := doc[:1+r.Intn(len(doc)-1)]
			_, e1 := refSkip(t1, 0)
			_, e2 := SkipValue(t1, 0)
			if (e1 == nil) != (e2 == nil) {
				t.Fatalf("iter %d trunc %d: ref err=%v SkipValue err=%v\ndoc=%s",
					iter, len(t1), e1, e2, doc)
			}
		}
	}
}

// boundaryDocs builds containers around the 64-byte block grid: backslash runs of each parity
// crossing it at every offset (the prevEscaped carry), quotes and closes on block edges, deep
// bracket runs, and close-heavy blocks that take the per-bit walk.
func boundaryDocs() []string {
	var docs []string
	// The pad sweeps the run and its terminating quote across bytes 56..72 of the first block.
	for pad := 40; pad <= 80; pad++ {
		for nbs := 0; nbs <= 5; nbs++ {
			body := strings.Repeat("x", pad) + strings.Repeat(`\`, nbs) + `"`
			if nbs%2 == 1 {
				body += `tail"` // the quote was escaped; close the string for real
			}
			docs = append(docs, `{"a":"`+body+`,"b":{"c":[1,"]"]}}`)
		}
	}
	// Deep nesting: bulk popcount adds, then bulk subtracts until depth <= popcount, where
	// the bit walk finds the crossing.
	for n := 1; n <= 200; n += 7 {
		docs = append(docs, strings.Repeat("[", n)+"1"+strings.Repeat("]", n))
	}
	// Close-dense blocks: depth stays low, so the per-bit path fires in every block.
	docs = append(docs, "["+strings.TrimSuffix(strings.Repeat("{},", 100), ",")+"]")
	for _, n := range []int{62, 63, 64, 65, 126, 127, 128, 129, 191, 192, 193} {
		docs = append(docs, "["+strings.Repeat(" ", n)+"]")
		docs = append(docs, `{"k":"`+strings.Repeat("y", n)+`"}`)
	}
	return docs
}

// TestSkipContainerBoundaries runs the block-boundary corpus through skipContainerFast
// against the scalar oracle.
func TestSkipContainerBoundaries(t *testing.T) {
	if !fastSkipAvail {
		t.Skip("skipContainerFast's maskBlock has no SIMD implementation here")
	}
	// Every pad: the final < 64 bytes are read as an overlapping block, whose alignment shift
	// depends on the distance from the close to the document's end.
	for _, c := range boundaryDocs() {
		for pad := 0; pad <= 80; pad++ {
			data := []byte(c + strings.Repeat(" ", pad))
			want, werr := refSkip(data, 0)
			got, gerr := skipContainerFast(data, 0, data[0])
			if got != want || (werr == nil) != (gerr == nil) {
				t.Fatalf("%q pad %d: fast=(%d,%v) ref=(%d,%v)", c, pad, got, gerr, want, werr)
			}
		}
	}
}

// testSkipVariantCorpus runs the boundary corpus and a document fuzz through the live skip
// implementation against the scalar oracle. The per-arch variant tests call it once per
// implementation.
func testSkipVariantCorpus(t *testing.T, name string) {
	t.Helper()
	docs := boundaryDocs()
	r := rand.New(rand.NewSource(7))
	for iter := 0; iter < 4000; iter++ {
		v := randValue(r, 4)
		doc, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		if len(doc) > 0 && (doc[0] == '{' || doc[0] == '[') {
			docs = append(docs, string(doc))
		}
	}
	// A sample of the pads that TestSkipContainerBoundaries sweeps.
	for _, c := range docs {
		for _, pad := range []int{0, 1, 31, 63, 64, 65, 70} {
			data := []byte(c + strings.Repeat(" ", pad))
			want, werr := refSkip(data, 0)
			got, gerr := skipContainerFast(data, 0, data[0])
			if got != want || (werr == nil) != (gerr == nil) {
				t.Fatalf("%s: %q pad %d: fast=(%d,%v) ref=(%d,%v)",
					name, c, pad, got, gerr, want, werr)
			}
			if len(data) > 2 {
				tr := data[:1+len(data)/2]
				_, e1 := refSkip(tr, 0)
				_, e2 := skipContainerFast(tr, 0, tr[0])
				if (e1 == nil) != (e2 == nil) {
					t.Fatalf("%s: %q truncated: ref err=%v fast err=%v", name, c, e1, e2)
				}
			}
		}
	}
}

// bigStringObject builds an object of many string pairs, where SkipString calls dominate.
func bigStringObject(pairs int) []byte {
	var b strings.Builder
	b.WriteByte('{')
	for i := 0; i < pairs; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(`"key_field_number_`)
		b.WriteString(strings.Repeat("x", i%7))
		b.WriteString(`":"some string value with \"escapes\" and unicode é here"`)
	}
	b.WriteByte('}')
	return []byte(b.String())
}

// numberObject has string keys but scalar values.
func numberObject(n int) []byte {
	var b strings.Builder
	b.WriteByte('{')
	for i := 0; i < n; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(`"key_field_number_`)
		b.WriteString(strings.Repeat("x", i%7))
		b.WriteString(`":123456.789`)
	}
	b.WriteByte('}')
	return []byte(b.String())
}

func numberArray(n int) []byte {
	var b strings.Builder
	b.WriteByte('[')
	for i := 0; i < n; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString("123456.789")
	}
	b.WriteByte(']')
	return []byte(b.String())
}

// nestedMixed builds an array of small objects mixing strings and numbers.
func nestedMixed(n int) []byte {
	var b strings.Builder
	b.WriteByte('[')
	for i := 0; i < n; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(`{"id":12345,"name":"a name","tags":[1,2,3],"ok":true}`)
	}
	b.WriteByte(']')
	return []byte(b.String())
}

func BenchmarkSkipContainer(b *testing.B) {
	shapes := []struct {
		name string
		data []byte
		open byte
	}{
		{"stringObj", bigStringObject(300), '{'},
		{"numberObj", numberObject(300), '{'},
		{"numberArr", numberArray(600), '['},
		{"nestedMixed", nestedMixed(200), '['},
	}
	for _, s := range shapes {
		s := s
		b.Run(s.name+"/current", func(b *testing.B) {
			b.SetBytes(int64(len(s.data)))
			for i := 0; i < b.N; i++ {
				var err error
				if s.open == '{' {
					_, err = skipContainer(s.data, 0)
				} else {
					_, err = skipContainer(s.data, 0)
				}
				if err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(s.name+"/dispatch", func(b *testing.B) {
			b.SetBytes(int64(len(s.data)))
			for i := 0; i < b.N; i++ {
				if _, err := SkipValue(s.data, 0); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// testSkipTailSweep runs the boundary corpus through the live skip variant at several start
// offsets and every padding up to 80 bytes. The assembly bodies read the final < 64 bytes
// themselves, by shift or masked load, so each cursor and close distance from the buffer's
// end is a separate case.
func testSkipTailSweep(t *testing.T, name string) {
	t.Helper()
	for _, c := range boundaryDocs() {
		for _, lead := range []int{0, 1, 7, 33, 63, 64, 65} {
			for pad := 0; pad <= 80; pad++ {
				data := []byte(strings.Repeat(" ", lead) + c + strings.Repeat(" ", pad))
				want, werr := refSkip(data, lead)
				got, gerr := skipContainerFast(data, lead, data[lead])
				if got != want || (werr == nil) != (gerr == nil) {
					t.Fatalf("%s: lead %d pad %d %q: fast=(%d,%v) ref=(%d,%v)",
						name, lead, pad, c, got, gerr, want, werr)
				}
			}
		}
	}
}
