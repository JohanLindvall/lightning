package json

import (
	ejson "encoding/json"
	"errors"
	"math/rand"
	"strings"
	"testing"
)

// validSeeds covers both sides of each rule Valid enforces, and seeds the mutation tests.
var validSeeds = []string{
	// well-formed
	`{}`, `[]`, `null`, `true`, `false`, `0`, `-0`, `1`, `1.5`, `1e5`, `1E5`,
	`1e+5`, `1e-5`, `1e05`, `0e0`, `0.0e-0`, `-1.5e-5`, `123456789012345678901234567890`,
	`""`, `"x"`, `"a b"`, `"\""`, `"\\"`, `"\/"`, `"\b\f\n\r\t"`,
	`" "`, `"\uD800"`, `"￿"`, `"😀"`, `{"a":1}`, `{"":0}`,
	`{"a":1,"b":2}`, `[1,2,3]`, `[[[]]]`, `{"a":{"b":[1,{"c":null}]}}`,
	`  {  "a"  :  1  }  `, "\n\t[1,\r2]\n", `[{"a":[]},{"b":{}}]`, `{"a":1,"a":2}`,
	// Accepted here but not by encoding/json; see TestValidDivergesFromStdlib.
	`01`, `00`, `-01`, `.5`, `5.`, `1.`, `+1`, `[0123]`, "\"\t\"", "\"\x00\"",

	// malformed
	``, ` `, `,`, `:`, `{`, `}`, `[`, `]`, `x`, `nul`, `nulll`, `tru`, `TRUE`, `True`,
	`-`, `--1`, `1e`, `1e+`, `1.2.3`, `1..2`, `0x1`, `1 2`, `1e309`,
	`{"a":1}{"b":2}`, `[1][2]`,
	`{"a":1,}`, `[1,]`, `{,}`, `[,]`, `[1,,2]`, `{"a":}`, `{:1}`, `{"a" 1}`,
	`{a:1}`, `{1:2}`, `{"a":1,"b"}`, `[1 2]`, `"unterminated`, `"\q"`, `"\u12"`,
	`"\uZZZZ"`, `"\u"`, `"\`, `{"a":[}`, `[{]`, `{]`, `[}`, `[[]`, `{"a":{}`,
	`"a"x`, `NaN`, `Infinity`,
}

// mutateSeeds calls check on every seed and per byte-level mutations of each.
func mutateSeeds(per int, check func(string)) {
	alphabet := []byte("{}[]\":,\\0123456789.eE+-truefalsn \t\n\r\x00\x1f/uxZ\xff")
	rng := rand.New(rand.NewSource(1))
	for _, seed := range validSeeds {
		check(seed)
		for n := 0; n < per; n++ {
			b := []byte(seed)
			for m := rng.Intn(3) + 1; m > 0; m-- {
				c := alphabet[rng.Intn(len(alphabet))]
				switch rng.Intn(4) {
				case 0:
					if len(b) > 0 {
						b[rng.Intn(len(b))] = c
					}
				case 1:
					p := rng.Intn(len(b) + 1)
					b = append(b[:p:p], append([]byte{c}, b[p:]...)...)
				case 2:
					if len(b) > 0 {
						p := rng.Intn(len(b))
						b = append(b[:p:p], b[p+1:]...)
					}
				case 3:
					if len(b) > 0 {
						b = b[:rng.Intn(len(b))]
					}
				}
			}
			check(string(b))
		}
	}
}

// TestValidMatchesDecodeAny is Valid's contract: it accepts exactly what DecodeAny accepts.
// It says nothing of a generated UnmarshalJSON, which can be stricter (the schema) or looser
// (skipped fields, integer tails).
func TestValidMatchesDecodeAny(t *testing.T) {
	mutateSeeds(400, func(s string) {
		_, err := DecodeAny([]byte(s))
		if got, want := Valid([]byte(s)), err == nil; got != want {
			t.Errorf("Valid(%q) = %v, but DecodeAny err = %v", s, got, err)
		}
	})
}

// TestValidDivergesFromStdlib pins where Valid deliberately disagrees with encoding/json.
func TestValidDivergesFromStdlib(t *testing.T) {
	for _, tc := range []struct {
		doc  string
		why  string
		want bool // what Valid says; encoding/json.Valid says the opposite
	}{
		{`01`, "leading zero: ReadFloat64OrNull does not check the integer grammar", true},
		{`00`, "leading zero", true},
		{`-01`, "leading zero after sign", true},
		{`.5`, "empty integer part", true},
		{`5.`, "empty fraction", true},
		{`1.`, "empty fraction", true},
		{`+1`, "leading plus", true},
		{`[0123]`, "leading zero inside a container", true},
		{"\"\t\"", `raw control byte: the string scanners stop at '"' and '\' only`, true},
		{"\"\x00\"", "raw control byte", true},
		{"{\"a\":\x001}", "every byte <= 0x20 counts as inter-token whitespace", true},
		{`1e309`, "overflows float64, so the decoder cannot represent it", false},
		{`-1e309`, "overflows float64", false},
	} {
		if got := Valid([]byte(tc.doc)); got != tc.want {
			t.Errorf("Valid(%q) = %v, want %v (%s)", tc.doc, got, tc.want, tc.why)
		}
		if got := ejson.Valid([]byte(tc.doc)); got == tc.want {
			t.Errorf("encoding/json.Valid(%q) = %v, expected it to disagree with Valid (%s)",
				tc.doc, got, tc.why)
		}
	}
}

// TestValidRejectsDeepNesting pins the depth bound; a Go stack overflow cannot be recovered.
func TestValidRejectsDeepNesting(t *testing.T) {
	for _, tc := range []struct {
		name  string
		depth int
		want  bool
	}{
		{"at limit", 10000, true},
		{"past limit", 10001, false},
		{"far past limit", 2_000_000, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := strings.Repeat("[", tc.depth) + strings.Repeat("]", tc.depth)
			if got := Valid([]byte(doc)); got != tc.want {
				t.Errorf("Valid(%d-deep array) = %v, want %v", tc.depth, got, tc.want)
			}
			obj := strings.Repeat(`{"a":`, tc.depth) + "1" + strings.Repeat("}", tc.depth)
			if got := Valid([]byte(obj)); got != tc.want {
				t.Errorf("Valid(%d-deep object) = %v, want %v", tc.depth, got, tc.want)
			}
		})
	}
}

func TestValidZeroAlloc(t *testing.T) {
	doc := []byte(`{"a":[1,2,3,{"b":"x\ny","c":[true,false,null]}],"d":1.5e10}`)
	if !Valid(doc) {
		t.Fatal("seed document must be valid")
	}
	if n := testing.AllocsPerRun(100, func() {
		if !Valid(doc) {
			t.Fatal("invalid")
		}
	}); n != 0 {
		t.Errorf("Valid allocated %v times per run, want 0", n)
	}
}

func FuzzValidMatchesDecodeAny(f *testing.F) {
	for _, s := range validSeeds {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		_, err := DecodeAny(data)
		if got, want := Valid(data), err == nil; got != want {
			t.Fatalf("Valid(%q) = %v, but DecodeAny err = %v", data, got, err)
		}
	})
}

func BenchmarkValid(b *testing.B) {
	doc := []byte(`{"RayID":"5b3f2c1d9e7a4b0c","ClientIP":"203.0.113.23",` +
		`"EdgeResponseStatus":599,"Tags":["a","b","c"],"Nested":{"x":[1.5,2.5,3.5],` +
		`"y":{"z":null}},"Escaped":"line\nbreak é and \"quotes\""}`)
	if !Valid(doc) {
		b.Fatal("seed document must be valid")
	}
	b.SetBytes(int64(len(doc)))
	b.ReportAllocs()
	for b.Loop() {
		if !Valid(doc) {
			b.Fatal("invalid")
		}
	}
}

// TestErrMaxDepthReExported checks that the sentinel and the bound are usable without
// importing pkg/unstable.
func TestErrMaxDepthReExported(t *testing.T) {
	doc := []byte(strings.Repeat("[", MaxDepth+1) + strings.Repeat("]", MaxDepth+1))
	if _, err := DecodeAny(doc); !errors.Is(err, ErrMaxDepth) {
		t.Errorf("DecodeAny err = %v, want ErrMaxDepth", err)
	}
	if Valid(doc) {
		t.Error("Valid = true for input past MaxDepth")
	}
}
