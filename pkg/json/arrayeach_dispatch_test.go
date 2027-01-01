package json

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/JohanLindvall/lightning/pkg/unstable"
)

// skipValueWalk is the reference the walkers are held to. It collects the values of the
// container data, scanning each with SkipValue. An object's keys must have no escapes.
func skipValueWalk(data []byte) (vals []string, ok bool) {
	object, closer := data[0] == '{', data[0]+2
	for i := unstable.SkipWS(data, 1); ; i = unstable.SkipWS(data, i+1) {
		if object {
			end, err := unstable.SkipString(data, i)
			if err != nil || data[end] != ':' {
				return vals, false
			}
			i = unstable.SkipWS(data, end+1)
		}
		end, err := unstable.SkipValue(data, i)
		if err != nil {
			return vals, false
		}
		vals = append(vals, string(data[i:end]))
		i = unstable.SkipWS(data, end)
		if i >= len(data) || data[i] != ',' {
			return vals, i < len(data) && data[i] == closer
		}
	}
}

// checkWalkersMatchSkipValue compares the walkers that inline SkipValue's dispatch with
// skipValueWalk, on an array and an object holding n copies of tok. Only the spans and
// whether the walk succeeds must match, not the sentinels.
func checkWalkersMatchSkipValue(t *testing.T, tok string, n int) []string {
	t.Helper()
	arr := []byte("[" + strings.Repeat(tok+",", n-1) + tok + "]")
	obj := []byte("{" + strings.Repeat(`"k":`+tok+",", n-1) + `"k":` + tok + "}")

	var got []string
	check := func(name string, doc []byte, walk func() error) {
		t.Helper()
		got = nil
		err := walk()
		want, ok := skipValueWalk(doc)
		if (err == nil) != ok || !slices.Equal(got, want) {
			t.Errorf("%s(%q) = %q, %v; SkipValue gives %q, ok %v", name, doc, got, err, want, ok)
		}
	}
	collect := func(v []byte) error { got = append(got, string(v)); return nil }
	check("ArrayEach", arr, func() error { return ArrayEach(arr, collect) })
	check("ArrayEachIndex", arr, func() error {
		return ArrayEachIndex(arr, func(i int, v []byte) error {
			if i != len(got) {
				t.Errorf("ArrayEachIndex(%q): index %d at position %d", arr, i, len(got))
			}
			return collect(v)
		})
	})
	check("ObjectEach", obj, func() error {
		return ObjectEach(obj, func(_ string, v []byte) error { return collect(v) })
	})
	return got
}

// TestWalkerDispatchMatchesSkipValue pins that the number test the walkers inline,
// uint(c)-'-' <= 12, never sends another value kind to the number scanner.
func TestWalkerDispatchMatchesSkipValue(t *testing.T) {
	for _, tok := range []string{
		`"abc"`, `""`, `"a,b]c}"`, `"with \"escape\" and \\"`, `"[{"`,
		`{}`, `{"a":1}`, `{"a":[1,{"b":"]"}]}`, `[]`, `[1,2]`, `[[1],[2]]`,
		`true`, `false`, `null`, `0`, `-1.5e-7`, `1788087600123`,
	} {
		if got := checkWalkersMatchSkipValue(t, tok, 2); !slices.Equal(got, []string{tok, tok}) {
			t.Errorf("%s: walked as %q", tok, got)
		}
	}

	for b := 0x21; b < 256; b++ {
		// These bytes would change the document's structure instead of the value.
		if strings.IndexByte(`[]{}",`, byte(b)) >= 0 {
			continue
		}
		for _, tail := range []string{"", "1", "x", `"`, "23e4", "0.5", "true", "\x00"} {
			checkWalkersMatchSkipValue(t, string([]byte{byte(b)})+tail, 1)
		}
	}
}

// TestWalkerNumberSpansMatchSkipValue covers every number shape, including malformed ones
// the scanner accepts, such as 1.2.3.
func TestWalkerNumberSpansMatchSkipValue(t *testing.T) {
	for _, tok := range []string{"0", "-0", "7", "-7", "200", "1788087600", "1788087600123",
		"9223372036854775807", "18446744073709551615", "1.5", "-65.613617000000029",
		"1e3", "1E3", "1.5e-7", "1e+308", "0.000698875266", "1.2.3", "+-e.", "-", ".", "e", "+",
		"00", "0123", "1-2", "1e", "1.", ".5"} {
		for _, n := range []int{1, 2, 5} {
			t.Run(fmt.Sprintf("%s x%d", tok, n), func(t *testing.T) {
				checkWalkersMatchSkipValue(t, tok, n)
			})
		}
	}
}
