package json

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
)

func setManyVals(s ...string) [][]byte {
	r := make([][]byte, len(s))
	for i, x := range s {
		r[i] = []byte(x)
	}
	return r
}

func setManyEqual(t *testing.T, got []byte, want string) {
	t.Helper()
	var a, b any
	if err := json.Unmarshal(got, &a); err != nil {
		t.Fatalf("got invalid JSON %q: %v", got, err)
	}
	if err := json.Unmarshal([]byte(want), &b); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a, b) {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestSetMany(t *testing.T) {
	setManyEqual(t, SetMany([]byte(`{"a":1,"b":2,"c":3}`), nil, setManyVals("9", "8"), []string{"b", "d"}),
		`{"a":1,"b":9,"c":3,"d":8}`)
	setManyEqual(t, SetMany([]byte(`{"a":1,"b":2}`), nil, setManyVals("7", "8"), []string{"a", "b"}),
		`{"a":7,"b":8}`)
	setManyEqual(t, SetMany([]byte(`{"x":0}`), nil, setManyVals("1", "2"), []string{"a", "b"}),
		`{"x":0,"a":1,"b":2}`)
	setManyEqual(t, SetMany([]byte(`{}`), nil, setManyVals("1"), []string{"a"}), `{"a":1}`)
	setManyEqual(t, SetMany([]byte(`5`), nil, setManyVals("1", "2"), []string{"a", "b"}), `{"a":1,"b":2}`)
	setManyEqual(t, SetMany([]byte(`{"a":1}`), nil, setManyVals(`{"x":[1,2]}`), []string{"obj"}),
		`{"a":1,"obj":{"x":[1,2]}}`)
	// Surplus keys are ignored.
	setManyEqual(t, SetMany([]byte(`{"a":1}`), nil, setManyVals("2"), []string{"a", "b"}), `{"a":2}`)
}

func TestSetManyPreservesWhitespace(t *testing.T) {
	got := string(SetMany([]byte(`{ "a" : 1, "b" : 2 }`), nil, setManyVals("9"), []string{"a"}))
	if got != `{ "a" : 9, "b" : 2 }` {
		t.Errorf("got %q", got)
	}
}

func TestSetManyDoesNotMutateInputAndReusesBuffer(t *testing.T) {
	in := []byte(`{"a":1,"b":2}`)
	inCopy := append([]byte(nil), in...)
	buf := make([]byte, 0, 64)
	out := SetMany(in, buf, setManyVals("8", "9"), []string{"b", "c"})
	setManyEqual(t, out, `{"a":1,"b":8,"c":9}`)
	if !reflect.DeepEqual(in, inCopy) {
		t.Errorf("in mutated: %s", in)
	}
}

func TestSetManyMatchesSet(t *testing.T) {
	doc := []byte(`{"a":1,"b":2,"c":3}`)
	many := SetMany(doc, nil, setManyVals("5"), []string{"b"})
	one := Set(doc, nil, []byte("5"), []string{"b"})
	if !reflect.DeepEqual(many, one) {
		t.Errorf("SetMany %s != Set %s", many, one)
	}
}

func TestSetPaths(t *testing.T) {
	p := func(keys ...string) []string { return keys }

	setManyEqual(t, SetPaths([]byte(`{"a":{"b":1,"c":2},"d":3}`), nil,
		setManyVals("9", "8"), [][]string{p("a", "b"), p("a", "c")}),
		`{"a":{"b":9,"c":8},"d":3}`)

	// Created paths merge under a single "a".
	setManyEqual(t, SetPaths([]byte(`{"x":0}`), nil,
		setManyVals("1", "2"), [][]string{p("a", "b"), p("a", "c")}),
		`{"x":0,"a":{"b":1,"c":2}}`)

	setManyEqual(t, SetPaths([]byte(`{"a":{"b":1}}`), nil,
		setManyVals("9", "8", "7"), [][]string{p("a", "b"), p("a", "c"), p("d")}),
		`{"a":{"b":9,"c":8},"d":7}`)

	setManyEqual(t, SetPaths([]byte(`{"a":5}`), nil,
		setManyVals("7"), [][]string{p("a", "b")}),
		`{"a":{"b":7}}`)

	setManyEqual(t, SetPaths([]byte(`{"a":{"b":{"x":1,"y":2}}}`), nil,
		setManyVals("8", "9"), [][]string{p("a", "b", "x"), p("a", "b", "y")}),
		`{"a":{"b":{"x":8,"y":9}}}`)

	setManyEqual(t, SetPaths([]byte(`{"a":1}`), nil, setManyVals(`[1,2,3]`), [][]string{nil}), `[1,2,3]`)

	setManyEqual(t, SetPaths([]byte(`5`), nil,
		setManyVals("1", "2"), [][]string{p("a", "b"), p("c")}),
		`{"a":{"b":1},"c":2}`)
}

func TestSetPathsPreservesWhitespace(t *testing.T) {
	got := string(SetPaths([]byte(`{ "a" : { "b" : 1, "c" : 2 } }`), nil,
		setManyVals("9"), [][]string{{"a", "b"}}))
	if got != `{ "a" : { "b" : 9, "c" : 2 } }` {
		t.Errorf("got %q", got)
	}
}

func TestSetPathsDoesNotMutateInputAndReusesBuffer(t *testing.T) {
	in := []byte(`{"a":{"b":1}}`)
	inCopy := append([]byte(nil), in...)
	out := SetPaths(in, make([]byte, 0, 64), setManyVals("9", "2"),
		[][]string{{"a", "b"}, {"a", "c"}})
	setManyEqual(t, out, `{"a":{"b":9,"c":2}}`)
	if !reflect.DeepEqual(in, inCopy) {
		t.Errorf("in mutated: %s", in)
	}
}

func BenchmarkSetMany(b *testing.B) {
	in := []byte(`{"ClientIP":"1.2.3.4","EdgeResponseStatus":200,"Host":"example.com","Method":"GET"}`)
	vals := setManyVals(`500`, `"eu"`, `true`)
	keys := []string{"EdgeResponseStatus", "Region", "Cached"}
	out := make([]byte, 0, 256)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		out = SetMany(in, out[:0], vals, keys)
	}
}

// BenchmarkSetPaths mixes nested replaces, a created sibling and a created two-level path.
func BenchmarkSetPaths(b *testing.B) {
	in := []byte(`{"a":{"b":1,"keep":[1,2,3]},"d":{"e":"x"},"tail":true}`)
	paths := [][]string{{"a", "b"}, {"a", "c"}, {"d", "e"}, {"f", "g"}}
	vals := setManyVals(`9`, `8`, `"y"`, `7`)
	out := make([]byte, 0, 256)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		out = SetPaths(in, out[:0], vals, paths)
	}
}

// setEarlyExitDoc builds a wide record whose first three members are the ones edited, so the
// walk exits early and splices the rest verbatim.
func setEarlyExitDoc() []byte {
	b := []byte(`{"ClientIP":"203.0.113.7","EdgeResponseStatus":200,"CacheCacheStatus":"hit"`)
	for i := 0; i < 42; i++ {
		b = append(b, fmt.Sprintf(`,"EdgeField%02d":"value-%02d"`, i, i)...)
	}
	return append(b, '}')
}

func BenchmarkSetManyEarlyExit(b *testing.B) {
	in := setEarlyExitDoc()
	vals := setManyVals(`"198.51.100.9"`, `503`, `"miss"`)
	keys := []string{"ClientIP", "EdgeResponseStatus", "CacheCacheStatus"}
	out := make([]byte, 0, len(in)+64)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		out = SetMany(in, out[:0], vals, keys)
	}
}

func BenchmarkSetPathsEarlyExit(b *testing.B) {
	in := setEarlyExitDoc()
	vals := setManyVals(`"198.51.100.9"`, `503`, `"miss"`)
	paths := [][]string{{"ClientIP"}, {"EdgeResponseStatus"}, {"CacheCacheStatus"}}
	out := make([]byte, 0, len(in)+64)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		out = SetPaths(in, out[:0], vals, paths)
	}
}

// TestSetPathsMatchesSequentialSet checks SetPaths against folding Set over the paths.
func TestSetPathsMatchesSequentialSet(t *testing.T) {
	doc := []byte(`{"a":{"b":1},"keep":true}`)
	paths := [][]string{{"a", "b"}, {"a", "c"}, {"e", "f"}}
	vals := setManyVals("9", "8", "7")

	multi := SetPaths(doc, nil, vals, paths)

	seq := append([]byte(nil), doc...)
	for n, pth := range paths {
		seq = Set(seq, nil, vals[n], pth)
	}
	setManyEqual(t, multi, string(seq))

	for n, pth := range paths {
		got, _, err := Get(multi, pth...)
		if err != nil {
			t.Fatalf("Get%v on result: %v", pth, err)
		}
		if string(got) != string(vals[n]) {
			t.Errorf("path %v: result has %q, want %q", pth, got, vals[n])
		}
	}
}
