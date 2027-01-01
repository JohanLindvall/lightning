//go:build arm64

package unstable

import (
	"math/bits"

	"golang.org/x/sys/cpu"
)

// The SVE2 entry points reach three of the NEON routines by tail branch, so `unused` sees
// no Go caller. asmdecl still needs the declarations.

//nolint:unused // called from assembly; see above
//go:noescape
func indexQuoteOrBackslashNEON(b []byte, i int) int

//go:noescape
func indexStructuralNEON(b []byte, i int) int

//nolint:unused // called from assembly; see above
//go:noescape
func indexEscapeNEON(b []byte) int

//nolint:unused // called from assembly; see above
//go:noescape
func indexEscapeNonASCIINEON(b []byte) int

// The three entry points below read useSVE2 in assembly and run an SVE2 body or
// tail-branch to the NEON routine; see simd_arm64.s.

//go:noescape
func indexQuoteOrBackslashArm64(b []byte, i int) int

//go:noescape
func indexEscapeArm64(b []byte) int

//go:noescape
func indexEscapeNonASCIIArm64(b []byte) int

//go:noescape
func indexStructuralSVE2(b []byte, i int) int

// useSVE2 selects the SVE2 scanner bodies, whose MATCH is an SVE2 instruction. A var so
// that tests can run both bodies on one machine.
var useSVE2 = cpu.ARM64.HasSVE2

// indexCloseOrEscape returns the index of the first '"' or '\\' byte in b, or len(b) if
// neither is present. It must stay inlinable, so the assembly handles every length and
// makes the SVE2 choice: an if here would exceed the inline budget.
func indexCloseOrEscape(b []byte) int {
	return indexQuoteOrBackslashArm64(b, 0)
}

// indexCloseOrEscapeAt is indexCloseOrEscape starting at i and returning an absolute
// index. The offset is an argument because a b[i:] at each call site costs several
// instructions.
func indexCloseOrEscapeAt(b []byte, i int) int {
	return indexQuoteOrBackslashArm64(b, i)
}

// escapeScanMin is the input length from which indexEscape pays for its call against
// walking words with SWAR, escape-dense input included.
const escapeScanMin = 48

// indexEscape returns the index of the first byte that JSON string encoding must escape
// (a control byte < 0x20, '"' or '\\'), or len(b) if none. It must stay inlinable; see
// indexCloseOrEscape.
func indexEscape(b []byte) int {
	return indexEscapeArm64(b)
}

// indexEscapeNonASCII is indexEscape that also stops at non-ASCII bytes (>= 0x80).
func indexEscapeNonASCII(b []byte) int {
	return indexEscapeNonASCIIArm64(b)
}

// structuralPrescan is how many bytes indexStructuralAt tests with SWAR words before
// calling the vector routine. Skipped JSON is token-dense, so the next structural byte is
// usually within them and the call is avoided.
const structuralPrescan = 16

// indexStructural returns the index of the first '{', '}', '[', ']' or '"' byte in b, or
// len(b) if none is present.
func indexStructural(b []byte) int { return indexStructuralAt(b, 0) }

// indexStructuralAt is indexStructural starting at i and returning an absolute index; see
// indexCloseOrEscapeAt. It is past the inline budget anyway, so the SVE2 choice is made
// in Go.
func indexStructuralAt(b []byte, i int) int {
	if uint(i)+structuralPrescan <= uint(len(b)) {
		// The guard makes both unchecked loads safe.
		if m := structuralMask(load64(b, i)); m != 0 {
			return i + bits.TrailingZeros64(m)>>3
		}
		if m := structuralMask(load64(b, i+8)); m != 0 {
			return i + 8 + bits.TrailingZeros64(m)>>3
		}
		i += structuralPrescan
	}
	if useSVE2 {
		return indexStructuralSVE2(b, i)
	}
	return indexStructuralNEON(b, i)
}
