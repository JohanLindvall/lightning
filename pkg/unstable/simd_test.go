package unstable

import (
	"strings"
	"testing"
)

func TestIndexCloseOrEscapeScalar(t *testing.T) {
	tests := []struct {
		in   string
		want int
	}{
		{``, 0},
		{`abc`, 3},
		{`ab"c`, 2},
		{`ab\c`, 2},
		{`a\"b`, 1}, // backslash before quote
		{`"`, 0},    // quote first
		{`\`, 0},    // backslash first
		{`abc"def`, 3},
		{strings.Repeat("x", 50) + `"`, 50}, // long, quote at end
		{strings.Repeat("x", 50) + `\`, 50}, // long, backslash at end
	}
	for _, tt := range tests {
		if got := indexCloseOrEscapeScalar([]byte(tt.in)); got != tt.want {
			t.Errorf("indexCloseOrEscapeScalar(%q) = %d, want %d", tt.in, got, tt.want)
		}
	}
}

func TestIndexStructuralScalar(t *testing.T) {
	tests := []struct {
		in   string
		want int
	}{
		{``, 0},
		{`abc`, 3},
		{`ab{c`, 2},
		{`ab}c`, 2},
		{`ab[c`, 2},
		{`ab]c`, 2},
		{`ab"c`, 2},
		{`123:456`, 7}, // none present
		{strings.Repeat("x", 40) + `{`, 40},
	}
	for _, tt := range tests {
		if got := indexStructuralScalar([]byte(tt.in)); got != tt.want {
			t.Errorf("indexStructuralScalar(%q) = %d, want %d", tt.in, got, tt.want)
		}
	}
}

// TestIndexFunctionsMatchScalar checks the dispatching scanners against the scalar ones.
func TestIndexFunctionsMatchScalar(t *testing.T) {
	// Lengths straddle every block boundary: 96 is the 32-byte head plus one 64-byte block,
	// and 97, 160 and 193 leave 1 to 32 bytes for the narrower loops.
	base := strings.Repeat("abcdefgh", 40)
	for _, n := range []int{0, 1, 15, 16, 31, 32, 33, 64, 96, 97, 100, 128, 160, 192, 193, 256, 320} {
		s := base[:n]
		if got, want := indexCloseOrEscape([]byte(s)), indexCloseOrEscapeScalar([]byte(s)); got != want {
			t.Errorf("indexCloseOrEscape(len=%d) = %d, want %d", n, got, want)
		}
		if got, want := indexStructural([]byte(s)), indexStructuralScalar([]byte(s)); got != want {
			t.Errorf("indexStructural(len=%d) = %d, want %d", n, got, want)
		}
		if got, want := indexEscape([]byte(s)), indexEscapeScalar([]byte(s)); got != want {
			t.Errorf("indexEscape(len=%d) = %d, want %d", n, got, want)
		}
		if got, want := indexEscapeNonASCII([]byte(s)), indexEscapeNonASCIIScalar([]byte(s)); got != want {
			t.Errorf("indexEscapeNonASCII(len=%d) = %d, want %d", n, got, want)
		}
		// Insert each byte at every position. 0x1f and ' ' pin indexEscape's < 0x20 test, 0x7f and
		// 0x80 indexEscapeNonASCII's ASCII edge.
		for _, c := range []byte{'"', '\\', '{', '}', '[', ']', 0x00, '\n', 0x1f, ' ', 0x7f, 0x80, 0xff} {
			for pos := 0; pos < n; pos++ {
				b := []byte(s)
				b[pos] = c
				if got, want := indexCloseOrEscape(b), indexCloseOrEscapeScalar(b); got != want {
					t.Fatalf("indexCloseOrEscape(len=%d, %q@%d) = %d, want %d", n, c, pos, got, want)
				}
				if got, want := indexStructural(b), indexStructuralScalar(b); got != want {
					t.Fatalf("indexStructural(len=%d, %q@%d) = %d, want %d", n, c, pos, got, want)
				}
				if got, want := indexEscape(b), indexEscapeScalar(b); got != want {
					t.Fatalf("indexEscape(len=%d, %q@%d) = %d, want %d", n, c, pos, got, want)
				}
				if got, want := indexEscapeNonASCII(b), indexEscapeNonASCIIScalar(b); got != want {
					t.Fatalf("indexEscapeNonASCII(len=%d, %q@%d) = %d, want %d", n, c, pos, got, want)
				}
			}
		}
	}
}

// TestIndexEscapeNonASCIIScalarOracle checks the SWAR reference against a naive byte loop,
// over every byte value and lane offset.
func TestIndexEscapeNonASCIIScalarOracle(t *testing.T) {
	naive := func(b []byte) int {
		for i, c := range b {
			if c < 0x20 || c >= 0x80 || c == '"' || c == '\\' {
				return i
			}
		}
		return len(b)
	}
	for v := 0; v < 256; v++ {
		b := []byte{byte(v)}
		if got, want := indexEscapeNonASCIIScalar(b), naive(b); got != want {
			t.Fatalf("indexEscapeNonASCIIScalar(%#x) = %d, want %d", v, got, want)
		}
		for pos := 0; pos < 16; pos++ {
			buf := []byte("abcdefghABCDEFGH")
			buf[pos] = byte(v)
			if got, want := indexEscapeNonASCIIScalar(buf), naive(buf); got != want {
				t.Fatalf("indexEscapeNonASCIIScalar(%#x@%d) = %d, want %d", v, pos, got, want)
			}
		}
	}
}

// TestIndexCloseOrEscapeAtOffsets sweeps the scan's start as well as its length and match
// position. The assembly peels its first block from b+i and must add i back to the result,
// which scans from 0 cannot check.
func TestIndexCloseOrEscapeAtOffsets(t *testing.T) {
	for n := 0; n <= 160; n++ {
		base := make([]byte, n)
		for i := range base {
			base[i] = byte('a' + i%26)
		}
		for _, c := range []byte{'"', '\\'} {
			for pos := -1; pos < n; pos++ { // -1 = no match anywhere
				b := append([]byte(nil), base...)
				if pos >= 0 {
					b[pos] = c
				}
				for start := 0; start <= n; start++ {
					want := start + indexCloseOrEscapeScalar(b[start:])
					if got := indexCloseOrEscapeAt(b, start); got != want {
						t.Fatalf("indexCloseOrEscapeAt(len %d, %q@%d, start %d) = %d, want %d",
							n, c, pos, start, got, want)
					}
				}
			}
		}
	}
}

// TestIndexCloseOrEscapeAtPastEnd pins that i > len(b) returns len(b). Unguarded, amd64 would
// compute a negative byte count and read past the buffer.
func TestIndexCloseOrEscapeAtPastEnd(t *testing.T) {
	for _, n := range []int{0, 1, 8, 16, 33, 100} {
		b := make([]byte, n)
		for i := range b {
			b[i] = '"'
		}
		for _, start := range []int{n, n + 1, n + 7, n + 64} {
			if got := indexCloseOrEscapeAt(b, start); got != n {
				t.Fatalf("indexCloseOrEscapeAt(len %d, start %d) = %d, want %d", n, start, got, n)
			}
		}
	}
}
