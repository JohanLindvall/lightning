package json

import (
	"fmt"
	"strings"
	"testing"
)

// TestArrayEachDispatchMatchesSkipValue pins that the number test arrayEach and
// arrayEachIndex inline, uint(c)-'-' <= 12, never sends another value kind to the number
// scanner. ObjectEach inlines the same test, so well-formed tokens are also compared with
// the expected span.
func TestArrayEachDispatchMatchesSkipValue(t *testing.T) {
	// Every value kind, well-formed. Only a test that is too wide is a defect; a byte it
	// misses goes through SkipValue.
	for _, tok := range []string{
		`"abc"`, `""`, `"a,b]c}"`, `"with \"escape\" and \\"`, `"[{"`,
		`{}`, `{"a":1}`, `{"a":[1,{"b":"]"}]}`, `[]`, `[1,2]`, `[[1],[2]]`,
		`true`, `false`, `null`, `0`, `-1.5e-7`, `1788087600123`,
	} {
		arr := "[" + tok + "," + tok + "]"
		obj := `{"a":` + tok + `,"b":` + tok + "}"
		var gotArr, gotObj []string
		errArr := ArrayEach([]byte(arr), func(v []byte) error { gotArr = append(gotArr, string(v)); return nil })
		errObj := ObjectEach([]byte(obj), func(_ string, v []byte) error { gotObj = append(gotObj, string(v)); return nil })
		if errArr != nil || errObj != nil {
			t.Fatalf("%s: ArrayEach err=%v, ObjectEach err=%v", tok, errArr, errObj)
		}
		if fmt.Sprint(gotArr) != fmt.Sprint(gotObj) || len(gotArr) != 2 || gotArr[0] != tok {
			t.Fatalf("%s: ArrayEach %q, ObjectEach %q", tok, gotArr, gotObj)
		}
	}

	tails := []string{"", "1", "x", `"`, "23e4", "0.5", "true", "\x00"}
	for b := 0x21; b < 256; b++ {
		// These bytes would change the documents' structure instead of the value, and up to
		// 0x20 is whitespace, where an empty element and an empty member legitimately differ.
		if strings.IndexByte(`[]{}",`, byte(b)) >= 0 {
			continue
		}
		for _, tail := range tails {
			tok := string(rune(b)) + tail
			arr := "[" + tok + "]"
			obj := `{"k":` + tok + "}"

			var gotArr, gotObj [][]byte
			errArr := ArrayEach([]byte(arr), func(v []byte) error {
				gotArr = append(gotArr, append([]byte(nil), v...))
				return nil
			})
			errObj := ObjectEach([]byte(obj), func(_ string, v []byte) error {
				gotObj = append(gotObj, append([]byte(nil), v...))
				return nil
			})
			// The sentinels may differ; the span and acceptance must not.
			if (errArr == nil) != (errObj == nil) {
				t.Fatalf("byte %#02x tail %q: ArrayEach err=%v, ObjectEach err=%v", b, tail, errArr, errObj)
			}
			if len(gotArr) != len(gotObj) {
				t.Fatalf("byte %#02x tail %q: ArrayEach gave %d values, ObjectEach %d", b, tail, len(gotArr), len(gotObj))
			}
			for i := range gotArr {
				if string(gotArr[i]) != string(gotObj[i]) {
					t.Fatalf("byte %#02x tail %q: value %d is %q from ArrayEach and %q from ObjectEach",
						b, tail, i, gotArr[i], gotObj[i])
				}
			}
			var gotIdx [][]byte
			errIdx := ArrayEachIndex([]byte(arr), func(n int, v []byte) error {
				if n != len(gotIdx) {
					t.Fatalf("byte %#02x: index %d at position %d", b, n, len(gotIdx))
				}
				gotIdx = append(gotIdx, append([]byte(nil), v...))
				return nil
			})
			if (errIdx == nil) != (errArr == nil) || len(gotIdx) != len(gotArr) {
				t.Fatalf("byte %#02x tail %q: ArrayEachIndex err=%v n=%d, ArrayEach err=%v n=%d",
					b, tail, errIdx, len(gotIdx), errArr, len(gotArr))
			}
			for i := range gotIdx {
				if string(gotIdx[i]) != string(gotArr[i]) {
					t.Fatalf("byte %#02x tail %q: value %d is %q indexed and %q plain", b, tail, i, gotIdx[i], gotArr[i])
				}
			}
		}
	}
}

// TestArrayEachNumberSpansMatchObjectEach covers every number shape, including malformed ones
// the scanner accepts, such as 1.2.3.
func TestArrayEachNumberSpansMatchObjectEach(t *testing.T) {
	toks := []string{"0", "-0", "7", "-7", "200", "1788087600", "1788087600123",
		"9223372036854775807", "18446744073709551615", "1.5", "-65.613617000000029",
		"1e3", "1E3", "1.5e-7", "1e+308", "0.000698875266", "1.2.3", "+-e.", "-", ".", "e", "+",
		"00", "0123", "1-2", "1e", "1.", ".5"}
	for _, tok := range toks {
		for _, n := range []int{1, 2, 5} {
			arr, obj := "[", "{"
			for i := 0; i < n; i++ {
				if i > 0 {
					arr, obj = arr+",", obj+","
				}
				arr += tok
				obj += fmt.Sprintf("%q:%s", fmt.Sprintf("k%d", i), tok)
			}
			arr, obj = arr+"]", obj+"}"
			var gotArr, gotObj []string
			errArr := ArrayEach([]byte(arr), func(v []byte) error { gotArr = append(gotArr, string(v)); return nil })
			errObj := ObjectEach([]byte(obj), func(_ string, v []byte) error { gotObj = append(gotObj, string(v)); return nil })
			if (errArr == nil) != (errObj == nil) || fmt.Sprint(gotArr) != fmt.Sprint(gotObj) {
				t.Fatalf("%q x%d: array %v %v, object %v %v", tok, n, gotArr, errArr, gotObj, errObj)
			}
		}
	}
}
