package unstable

import (
	"strings"
	"testing"
)

// TestSkipPathsDivergeOnMalformed pins the three ways skipContainerFast and skipContainer
// disagree, listed in skipfast.go's header. All are confined to malformed input. A failure
// means the relationship changed, which is not necessarily a bug.
func TestSkipPathsDivergeOnMalformed(t *testing.T) {
	if !fastSkipAvail {
		t.Skip("no SIMD skip path on this build/CPU; there is nothing to diverge from")
	}

	scalar := func(data []byte) (int, error) {
		if data[0] == '{' {
			return skipContainer(data, 0)
		}
		return skipContainer(data, 0)
	}

	type want struct {
		end int
		err error
	}
	cases := []struct {
		name       string
		in         string
		fast, slow want
		why        string
	}{{
		// Class 1: an unbalanced bracket of the other type. The block loop never counts the '[';
		// skipContainer descends into it and looks for its close.
		name: "other-type bracket, truncated",
		in:   `{"a":[}` + strings.Repeat(" ", 80),
		fast: want{7, nil},
		slow: want{87, ErrTruncated},
		why:  "fast accepts, scalar runs off the end",
	}, {
		name: "other-type bracket, balanced outer",
		in:   `{"a":[}]}`,
		fast: want{7, nil},
		slow: want{9, nil},
		why:  "both accept, different end index",
	}, {
		// Class 3: a stray backslash outside a string. findEscaped64 sees only the backslash
		// bitmap, so it masks the next byte out of the quote bitmap.
		name: "stray backslash, fast rejects",
		in:   `{"a":1,\"b":2,"pad":"` + strings.Repeat("x", 70) + `"}`,
		fast: want{93, ErrTruncated},
		slow: want{93, nil},
		why:  "fast rejects what scalar accepts",
	}, {
		name: "stray backslash, fast accepts",
		in:   `{\"}` + strings.Repeat(" ", 80),
		fast: want{4, nil},
		slow: want{84, ErrTruncated},
		why:  "fast accepts what scalar rejects",
	}}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			data := []byte(c.in)
			open := data[0]
			gotEnd, gotErr := skipContainerFast(data, 0, open)
			if gotEnd != c.fast.end || gotErr != c.fast.err {
				t.Errorf("skipContainerFast = (%d, %v), want (%d, %v) [%s]", gotEnd, gotErr, c.fast.end, c.fast.err, c.why)
			}
			gotEnd, gotErr = scalar(data)
			if gotEnd != c.slow.end || gotErr != c.slow.err {
				t.Errorf("scalar skip = (%d, %v), want (%d, %v) [%s]", gotEnd, gotErr, c.slow.end, c.slow.err, c.why)
			}
		})
	}
}

// TestSkipBackslashLengthCliff pins that the verdict on a stray backslash outside a string
// depends on the input's length: from 64 bytes the block math lets it escape the next byte,
// below that the byte walk does not. Alignment within the block grid must not matter.
func TestSkipBackslashLengthCliff(t *testing.T) {
	if !fastSkipAvail {
		t.Skip("no SIMD skip path on this build/CPU")
	}
	// Padding alone does not change the verdict.
	for pad := 0; pad <= 130; pad++ {
		data := []byte(`{` + strings.Repeat(" ", pad) + `\}`)
		if _, err := skipContainerFast(data, 0, '{'); err != nil {
			t.Fatalf("pad=%d: skipContainerFast err = %v, want nil (the grid must not show)", pad, err)
		}
	}
	for _, tc := range []struct {
		pad     int
		wantErr error
	}{
		{0, ErrTruncated},  // 5 bytes: byte walk, the backslash escapes nothing
		{58, ErrTruncated}, // 63 bytes: still the byte walk
		{59, nil},          // 64 bytes: the block math, which escapes the quote
		{60, nil},
	} {
		data := []byte(`{` + strings.Repeat(" ", tc.pad) + `\"a}`)
		if _, err := skipContainerFast(data, 0, '{'); err != tc.wantErr {
			t.Errorf("pad=%d (len %d): skipContainerFast err = %v, want %v", tc.pad, len(data), err, tc.wantErr)
		}
		// The scalar path reads the quote as opening a string at every length.
		if _, err := skipContainer(data, 0); err != ErrTruncated {
			t.Errorf("pad=%d: scalar skipContainer err = %v, want %v", tc.pad, err, ErrTruncated)
		}
	}
}

// TestSkipDepthDivergence pins that the iterative SIMD path accepts any nesting, while the
// recursive scalar path stops at MaxDepth.
func TestSkipDepthDivergence(t *testing.T) {
	if !fastSkipAvail {
		t.Skip("no SIMD skip path on this build/CPU")
	}
	n := MaxDepth + 1
	data := []byte(strings.Repeat("[", n) + strings.Repeat("]", n))

	if end, err := skipContainerFast(data, 0, '['); err != nil || end != len(data) {
		t.Errorf("skipContainerFast past MaxDepth = (%d, %v), want (%d, nil) — the SIMD path is deliberately unbounded", end, err, len(data))
	}
	if _, err := skipContainer(data, 0); err != ErrMaxDepth {
		t.Errorf("scalar skipContainer past MaxDepth = %v, want ErrMaxDepth", err)
	}
}
