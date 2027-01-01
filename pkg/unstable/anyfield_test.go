package unstable

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
)

type anySliceReader = func(*[]any, []byte, int) (int, error)
type anyMapReader = func(*map[string]any, []byte, int) (int, error)

// The field readers must leave what encoding/json leaves, in a fresh
// destination and in a used one.
func TestDecodeAnyFields(t *testing.T) {
	floats := strings.Repeat("1.5,-2,", 60) + "3"
	arrays := []string{
		`[]`, `[1]`, `[null]`, `["a","\u0062\n",true,false,null,-1.5e3]`,
		`[[],{},[1,2],[[3],{"a":[4]}]]`, `[` + floats + `]`, `[[` + floats + `],` + floats + `]`, `null`,
	}
	objects := []string{
		`{}`, `{"a":1}`, `{"a":1,"a":2}`, `{"\u0061":"x","b":null,"c":[],"d":{}}`,
		`{"a":[1,2,[3]],"b":{"c":{"d":[` + floats + `]}},"old":5}`, `null`,
	}
	type reader struct {
		name    string
		slice   anySliceReader
		m       anyMapReader
		compact bool
	}
	for _, r := range []reader{
		{"spaced", DecodeAnySlice, DecodeAnyMap, false},
		{"compact", DecodeAnySliceCompact, DecodeAnyMapCompact, true},
	} {
		docs := func(list []string) (out []string) {
			for _, d := range list {
				out = append(out, d)
				if !r.compact {
					out = append(out, strings.NewReplacer(",", " , ", "[", "[ ", "]", " ]", "{", "{\n", "}", "\t}").Replace(d))
				}
			}
			return out
		}
		for _, doc := range docs(arrays) {
			for _, used := range []bool{false, true} {
				var got, want []any
				if used {
					got, want = []any{"x", "y", "z"}, []any{"x", "y", "z"}
				}
				end, err := r.slice(&got, []byte(doc+"  "), 0)
				if err != nil || end != len(doc) {
					t.Fatalf("%s %.60s: end %d of %d, err %v", r.name, doc, end, len(doc), err)
				}
				if err := json.Unmarshal([]byte(doc), &want); err != nil {
					t.Fatal(err)
				}
				if !used && len(want) == 0 {
					want = nil // a generated slice decoder leaves a fresh slice nil
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("%s %.60s used=%v:\n got %#v\nwant %#v", r.name, doc, used, got, want)
				}
			}
		}
		for _, doc := range docs(objects) {
			for _, used := range []bool{false, true} {
				var got, want map[string]any
				if used {
					got, want = map[string]any{"a": 9.0, "old": true}, map[string]any{"a": 9.0, "old": true}
				}
				end, err := r.m(&got, []byte(doc+"  "), 0)
				if err != nil || end != len(doc) {
					t.Fatalf("%s %.60s: end %d of %d, err %v", r.name, doc, end, len(doc), err)
				}
				if err := json.Unmarshal([]byte(doc), &want); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("%s %.60s used=%v:\n got %#v\nwant %#v", r.name, doc, used, got, want)
				}
			}
		}
	}
}

// A used destination keeps its storage, and nothing of a failed decode shows.
func TestDecodeAnyFieldsReuse(t *testing.T) {
	s := make([]any, 3, 8)
	first := &s[0]
	if _, err := DecodeAnySlice(&s, []byte(`["a","b"]`), 0); err != nil || &s[0] != first || cap(s) != 8 {
		t.Fatalf("backing not reused: cap %d, err %v", cap(s), err)
	}
	m := map[string]any{"a": 1.0}
	same := m
	if _, err := DecodeAnyMap(&m, []byte(`{"b":2}`), 0); err != nil || len(same) != 2 {
		t.Fatalf("map not reused: %v, err %v", same, err)
	}
	for _, doc := range []string{``, `7`, `nul`, `[`, `[1`, `[1,`, `[1,]`, `[,]`, `[1 2]`, `[[1,2],[3,`, `[{"a":1},{"b":`} {
		if _, err := DecodeAnySlice(&s, []byte(doc), 0); err == nil {
			t.Errorf("DecodeAnySlice(%q) accepted", doc)
		}
	}
	for _, doc := range []string{``, `7`, `nul`, `{`, `{"b"`, `{"b":`, `{"b":9`, `{"b":9,}`, `{,}`, `{"b":9,"c":[1,}`, `{"b" 9}`} {
		if _, err := DecodeAnyMap(&m, []byte(doc), 0); err == nil {
			t.Errorf("DecodeAnyMap(%q) accepted", doc)
		}
	}
	if want := (map[string]any{"a": 1.0, "b": 2.0}); !reflect.DeepEqual(m, want) {
		t.Errorf("failed decodes changed the map: %v", m)
	}
	// A failed decode's leftovers must not reach the next one's result.
	var fresh []any
	if _, err := DecodeAnySlice(&fresh, []byte(`[4]`), 0); err != nil || !reflect.DeepEqual(fresh, []any{4.0}) {
		t.Errorf("after failures: %v, err %v", fresh, err)
	}
}

// The field's own container is not counted, as in the generated loops, whose
// elements each started a DecodeValue.
func TestDecodeAnyFieldsDepth(t *testing.T) {
	for _, extra := range []int{0, 1} {
		n := MaxDepth + extra
		var s []any
		_, err := DecodeAnySlice(&s, []byte("["+strings.Repeat("[", n)+strings.Repeat("]", n)+"]"), 0)
		var m map[string]any
		_, merr := DecodeAnyMap(&m, []byte(`{"a":`+strings.Repeat("[", n)+strings.Repeat("]", n)+"}"), 0)
		if want := extra > 0; errors.Is(err, ErrMaxDepth) != want || errors.Is(merr, ErrMaxDepth) != want {
			t.Errorf("depth %d: slice %v, map %v", n, err, merr)
		}
	}
}
