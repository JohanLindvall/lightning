package unstable

import (
	"strings"
	"testing"
)

// TestCountArrayElements also pins that malformed and empty input returns 0, so the caller
// falls back to append.
func TestCountArrayElements(t *testing.T) {
	tests := []struct {
		in   string
		want int
	}{
		{`[]`, 0},
		{`[1]`, 1},
		{`[1,2,3]`, 3},
		{` [ 1 , 2 , 3 ] `, 3}, // callers must position i at '[' (after their own whitespace skip)
		{`["a","b"]`, 2},
		{`["a,b","c]d"]`, 2},         // commas/brackets inside strings are not counted
		{`[{"x":1},{"y":[2,3]}]`, 2}, // object elements
		{`[[1,2],[3,4],[5,6]]`, 3},   // nested arrays (the coordinate shape)
		{`[[[1,2],[3,4]]]`, 1},       // one outer element
		{`[null,true,false]`, 3},
		{`[`, 0},      // truncated
		{`[1,2`, 0},   // unterminated
		{`[1,2,]`, 0}, // trailing comma -> bail to append
		{`{}`, 0},     // not an array
		{``, 0},       // empty input
	}
	for _, tt := range tests {
		// The caller positions i at '['.
		i := 0
		for i < len(tt.in) && (tt.in[i] == ' ' || tt.in[i] == '\t') {
			i++
		}
		if got := CountArrayElements([]byte(tt.in), i); got != tt.want {
			t.Errorf("CountArrayElements(%q) = %d, want %d", tt.in, got, tt.want)
		}
	}
}

// TestCountArrayObjects covers the counter for arrays of objects without string or array
// fields, which the generator guarantees. A miscount only mis-sizes a presize hint.
func TestCountArrayObjects(t *testing.T) {
	tests := []struct {
		in   string
		want int
	}{
		{`[]`, 0},
		{`[{"a":1}]`, 1},
		{`[{"a":1,"b":2},{"a":3,"b":4}]`, 2},
		{`[ {"a":1} , {"b":2} , {"c":3} ]`, 3},
		{`[{"amount":10,"id":205705999,"x":-3.5e2,"ok":true}]`, 1},
		{`[`, 0},  // truncated (no ']')
		{`{}`, 0}, // not an array
		{``, 0},   // empty input
	}
	for _, tt := range tests {
		i := 0
		for i < len(tt.in) && (tt.in[i] == ' ' || tt.in[i] == '\t') {
			i++
		}
		if got := CountArrayObjects([]byte(tt.in), i); got != tt.want {
			t.Errorf("CountArrayObjects(%q) = %d, want %d", tt.in, got, tt.want)
		}
	}
}

// Past the sample the count is an estimate. It must not fall short for uniform elements, or
// the decoder regrows the slice it just presized. Elements that are arrays hold the ']' the
// estimate takes for the end of a flat array.
func TestCountArrayElementsEstimate(t *testing.T) {
	for _, elem := range []string{`"abc"`, `{"a":1}`, `[1,2]`, `[[1],[2]]`, `["]"]`, `[]`} {
		for _, n := range []int{65, 100, 1000, 5000} {
			for _, sep := range []string{",", " ,\n  "} {
				doc := "[" + strings.Repeat(elem+sep, n-1) + elem + "]"
				got := CountArrayElements([]byte(doc+`,"next":[[1],[2],[3]]}`), 0)
				if got < n || got > n+n/4+2 {
					t.Errorf("%d x %s (sep %q): estimate %d", n, elem, sep, got)
				}
			}
		}
	}
}
