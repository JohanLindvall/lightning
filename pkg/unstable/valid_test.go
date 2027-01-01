package unstable

import (
	"errors"
	"strings"
	"testing"
)

// TestSkipValueStrictEndMatchesSkipValue pins the end offset, which ",lax" fields depend on
// and json.Valid's tests cannot check. SkipValue must agree on every well-formed value.
func TestSkipValueStrictEndMatchesSkipValue(t *testing.T) {
	values := []string{
		`null`, `true`, `false`, `0`, `-1.5e-3`, `123456789012345678901234567890`,
		`""`, `"x"`, `"a\"b"`, `"é😀"`, `"\\"`, `"a b c"`,
		`{}`, `[]`, `{"a":1}`, `[1,2,3]`, `[[[]]]`, `{"a":{"b":[1,{"c":null}]}}`,
		`{ "a" : 1 , "b" : [ 2 , 3 ] }`, "{\n\t\"a\": [1,\r2]\n}",
		`["a","b",{"c":[true,false,null]}]`, `{"a":"}","b":"]"}`,
		`{"esc":"\\\"{[,"}`, `[{"x":[{"y":[]}]}]`,
	}
	for _, v := range values {
		// The walk must stop at the value's end, not the buffer's.
		for _, tail := range []string{"", ",7]", " , \"next\" : 1 }", "xyz"} {
			in := []byte(v + tail)
			wantEnd, wantErr := SkipValue(in, 0)
			gotEnd, gotErr := SkipValueStrict(in, 0)
			if wantErr != nil {
				t.Fatalf("oracle rejected well-formed %q: %v", v, wantErr)
			}
			if gotErr != nil {
				t.Errorf("SkipValueStrict(%q) = error %v, want nil", v+tail, gotErr)
				continue
			}
			if gotEnd != wantEnd {
				t.Errorf("SkipValueStrict(%q) end = %d, SkipValue = %d (value %q)",
					v+tail, gotEnd, wantEnd, v)
			}
			if gotEnd != len(v) {
				t.Errorf("SkipValueStrict(%q) end = %d, want %d (just past the value)",
					v+tail, gotEnd, len(v))
			}
		}
	}
}

// TestSkipValueStrictRejects covers inputs SkipValue accepts and this must not. The sentinels
// matter: a ",lax" field surfaces them, and they match the generated container loops'.
func TestSkipValueStrictRejects(t *testing.T) {
	cases := []struct {
		in   string
		want error
	}{
		{`[1,]`, ErrInvalidJSON},
		{`{"a":1,}`, ErrInvalidJSON},
		{`[1 2 3]`, ErrInvalidJSON},
		{`[1,,2]`, ErrBadNumber},
		{`{"a" 1}`, ErrExpectColon},
		{`{a:1}`, ErrInvalidJSON},
		{`{1:2}`, ErrInvalidJSON},
		{`[1,2}`, ErrInvalidJSON},
		{`{"a":[}`, ErrInvalidJSON},
		{`[tru]`, ErrInvalidJSON},
		{`"a\q"`, ErrBadEscape},
		{`"\uZZZZ"`, ErrBadUnicode},
		{`"unterminated`, ErrTruncated},
		{`[1,2`, ErrTruncated},
		{`{"a":`, ErrTruncated},
		{``, ErrTruncated},
		{`1e309`, ErrBadNumber}, // no float64; Valid rejects it too
		{`x`, ErrBadNumber},
	}
	for _, c := range cases {
		_, err := SkipValueStrict([]byte(c.in), 0)
		if !errors.Is(err, c.want) {
			t.Errorf("SkipValueStrict(%q) = %v, want %v", c.in, err, c.want)
		}
	}
	// Deliberate leniencies shared with the decoder's readers (see json.Valid): tightening them
	// here would make a lax field stricter than a plain one.
	for _, in := range []string{`01`, `+1`, `.5`, `5.`, "\"\t\"", "{\"a\":\x001}"} {
		if _, err := SkipValueStrict([]byte(in), 0); err != nil {
			t.Errorf("SkipValueStrict(%q) = %v, want nil (this library accepts it)", in, err)
		}
	}
}

// TestSkipValueStrictDepthBound pins the MaxDepth limit; the walk itself is iterative.
func TestSkipValueStrictDepthBound(t *testing.T) {
	atLimit := []byte(strings.Repeat("[", MaxDepth) + strings.Repeat("]", MaxDepth))
	if end, err := SkipValueStrict(atLimit, 0); err != nil || end != len(atLimit) {
		t.Errorf("at MaxDepth: end=%d err=%v, want %d and nil", end, err, len(atLimit))
	}
	past := []byte(strings.Repeat("[", MaxDepth+1) + strings.Repeat("]", MaxDepth+1))
	if _, err := SkipValueStrict(past, 0); !errors.Is(err, ErrMaxDepth) {
		t.Errorf("past MaxDepth: err=%v, want ErrMaxDepth", err)
	}
}

// TestSkipValueStrictTruncationSafe checks that every prefix of a valid document returns an
// error or a bounded end.
func TestSkipValueStrictTruncationSafe(t *testing.T) {
	doc := []byte(`{"a":[1,{"b":"éx","c":[true,null]}],"d":-1.5e3,"e":"\\"}`)
	for n := 0; n <= len(doc); n++ {
		end, err := SkipValueStrict(doc[:n], 0)
		if end < 0 || end > n {
			t.Fatalf("prefix %d: end=%d out of [0,%d]", n, end, n)
		}
		if n < len(doc) && err == nil {
			t.Errorf("prefix %d (%q) accepted as a complete value", n, doc[:n])
		}
	}
}
