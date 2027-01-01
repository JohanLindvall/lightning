package unstable

import (
	"bytes"
	stdjson "encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

var anyReaders = []struct {
	name   string
	number bool
	read   func([]byte, int) (any, int, error)
}{
	{"plain", false, DecodeValue},
	{"compact", false, DecodeValueCompact},
	{"number", true, DecodeValueNumber},
	{"number_compact", true, DecodeValueNumberCompact},
}

// stdAny is the oracle: encoding/json shares nothing with the decoder.
func stdAny(t testing.TB, doc []byte, number bool) any {
	t.Helper()
	dec := stdjson.NewDecoder(bytes.NewReader(doc))
	if number {
		dec.UseNumber()
	}
	var v any
	if err := dec.Decode(&v); err != nil {
		t.Fatalf("oracle: %v on %.80q", err, doc)
	}
	return v
}

// randomAny writes a random document whose shapes straddle every size the
// state treats specially: the co-allocated short arrays, the eight-member map
// group, the box and header chunks, the carve limit and the key length limit.
func randomAny(r *rand.Rand, b *bytes.Buffer, depth int) {
	sizes := []int{0, 1, 2, 3, 4, 5, 8, 9, 17, 70}
	switch k := r.Intn(8); {
	case k < 2 && depth > 0:
		n := sizes[r.Intn(len(sizes))]
		b.WriteByte('{')
		for j := 0; j < n; j++ {
			if j > 0 {
				b.WriteByte(',')
			}
			// Few distinct names, so keys repeat across objects, and collide
			// with one another inside one (the last value must win).
			key := strings.Repeat("k", r.Intn(40)) + fmt.Sprint(r.Intn(100))
			fmt.Fprintf(b, "%q:", key)
			randomAny(r, b, depth-1)
		}
		b.WriteByte('}')
	case k < 4 && depth > 0:
		n := sizes[r.Intn(len(sizes))]
		b.WriteByte('[')
		for j := 0; j < n; j++ {
			if j > 0 {
				b.WriteByte(',')
			}
			randomAny(r, b, depth-1)
		}
		b.WriteByte(']')
	case k == 4:
		b.WriteString([]string{"null", "true", "false", `""`}[r.Intn(4)])
	case k == 5:
		fmt.Fprintf(b, "%q", strings.Repeat("s", []int{1, 7, 127, 128, 129, 300}[r.Intn(6)])+fmt.Sprint(r.Int()))
	case k == 6:
		b.WriteString(`"esc\n` + fmt.Sprint(r.Int()) + `"`)
	default:
		fmt.Fprint(b, r.NormFloat64()*1000)
	}
}

// Every value carved from a chunk, and every stack a decode shares with its
// predecessors, must still hold what was decoded after later decodes and
// collections have run over the same pooled state.
func TestAnyStateValuesSurviveReuse(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	type kept struct {
		got, want any
		name      string
	}
	var all []kept
	for n := 0; n < 400; n++ {
		var b bytes.Buffer
		b.WriteByte('[')
		randomAny(r, &b, 4)
		b.WriteByte(']')
		for _, m := range anyReaders {
			doc := bytes.Clone(b.Bytes())
			got, end, err := m.read(doc, 0)
			if err != nil || end != len(doc) {
				t.Fatalf("%s: end=%d err=%v", m.name, end, err)
			}
			clear(doc) // nothing may alias the input
			all = append(all, kept{got, stdAny(t, b.Bytes(), m.number), m.name})
			// A failed decode leaves its open containers on the stacks.
			if _, _, err := m.read(b.Bytes()[:b.Len()-1], 0); err == nil {
				t.Fatalf("%s: truncated document decoded", m.name)
			}
		}
		if n%50 == 0 {
			runtime.GC()
		}
	}
	runtime.GC()
	for _, k := range all {
		if !reflect.DeepEqual(k.got, k.want) {
			t.Fatalf("%s: value changed or differs from encoding/json", k.name)
		}
	}
}

// Appending to a decoded slice must move it, never write into a neighbor —
// for the short arrays whose header and elements are one object too.
func TestAnyArraysAreExact(t *testing.T) {
	for n := 1; n <= 9; n++ {
		doc := []byte("[" + strings.Repeat("7,", n-1) + "7]")
		v, _, err := DecodeValue(doc, 0)
		if err != nil {
			t.Fatal(err)
		}
		a := v.([]any)
		if len(a) != n || cap(a) != n {
			t.Fatalf("n=%d: len %d cap %d", n, len(a), cap(a))
		}
		_ = append(a, "x")
		if !reflect.DeepEqual(v, stdAny(t, doc, false)) {
			t.Fatalf("n=%d: append changed the decoded value", n)
		}
	}
}

// Keys the remembered head, tail and slot cannot tell apart are still distinct.
func TestAnyKeysDifferingInTheMiddle(t *testing.T) {
	doc := []byte(`[{"abcdefgh-1-stuvwxyz":1,"abcdefgh-2-stuvwxyz":2},{"abcdefgh-1-stuvwxyz":3},{"":4,"a":5,"a\u0000":6}]`)
	got, _, err := DecodeValue(doc, 0)
	if err != nil {
		t.Fatal(err)
	}
	if want := stdAny(t, doc, false); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

// The state must not keep a decoded value alive once the caller has let go.
func TestAnyStateReleasesValues(t *testing.T) {
	d := new(anyState)
	for _, doc := range []string{`[{"a":[1,2,3],"b":"x"},[4,5],"tail"]`, `[{"a":[1,2,3],"b":[4,`} {
		_, _, _ = decodeValue(d, []byte(doc), 0, false, false, 0)
		d.release()
		if len(d.vals) != 0 || len(d.members) != 0 {
			t.Fatal("stacks not emptied")
		}
		for _, v := range d.vals[:cap(d.vals)] {
			if v != nil {
				t.Fatalf("value left on the stack: %v", v)
			}
		}
		for _, m := range d.members[:cap(d.members)] {
			if m != (anyMember{}) {
				t.Fatalf("member left on the stack: %v", m)
			}
		}
		d = new(anyState)
	}
}

// The run kernel converts number arrays into the box chunk. With it on and
// off the decode must agree on the value, the error and the offset, at every
// length around the chunk, with each element kind the kernel hands back at
// each position, and at every truncation.
func TestDecodeValueFloatRuns(t *testing.T) {
	if !useFloatRun {
		t.Skip("no run kernel")
	}
	defer restoreKernels()
	odd := []string{`null`, `"s"`, `1e3`, `12345678901234567890.5`, `[1,2]`, `{"a":1}`, `x`, ` 5`, `-`, `1e999`, ``}
	pad := strings.Repeat(" ", 100) // keeps the kernel's window in bounds
	check := func(doc string) {
		t.Helper()
		for _, m := range anyReaders {
			if m.name == "compact" && strings.Contains(strings.TrimRight(doc, " "), " ") {
				continue // whitespace in compact input is unspecified
			}
			useFloatRun = false
			want, wantEnd, wantErr := m.read([]byte(doc), 0)
			for _, body := range floatRunBodies() {
				body.use()
				got, end, err := m.read([]byte(doc), 0)
				if end != wantEnd || !errors.Is(err, wantErr) || !reflect.DeepEqual(got, want) {
					t.Fatalf("%s/%s on %.200q:\nkernel %v %d %v\nscalar %v %d %v", m.name, body.name, doc, got, end, err, want, wantEnd, wantErr)
				}
			}
		}
	}
	// Without the padding the kernel runs out of window before the array ends,
	// inside the whitespace of the wider separators.
	for _, sep := range []string{",", ", ", "  ,  ", "," + strings.Repeat(" ", 150)} {
		for _, n := range []int{1, 2, 3, 15, 16, 17, 47, 48, 49, 63, 64, 65, 66, 130, 200} {
			elems := make([]string, n)
			for j := range elems {
				elems[j] = fmt.Sprint(float64(j*j)/8 - 3)
			}
			check("[" + strings.Join(elems, sep) + "]" + pad)
			check("[" + strings.Join(elems, sep) + "]")
			check("[" + strings.Join(elems, sep) + sep + "]" + pad)
			for _, o := range odd {
				for _, at := range []int{0, 1, n / 2, n - 1} {
					if at >= n {
						continue
					}
					old := elems[at]
					elems[at] = o
					check("[" + strings.Join(elems, sep) + "]" + pad)
					elems[at] = old
				}
			}
		}
	}
	full := "[" + strings.Repeat("-12.5,", 90) + "0.25]" + pad
	for cut := range full {
		check(full[:cut])
	}
}
