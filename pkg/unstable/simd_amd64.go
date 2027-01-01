//go:build amd64

package unstable

import (
	"math/bits"

	"golang.org/x/sys/cpu"
)

//go:noescape
func indexQuoteOrBackslashSSE2(b []byte, i int) int

// indexStructuralSSE2 requires 16 bytes before i that hold no match, since its last block
// may overlap them.
//
//go:noescape
func indexStructuralSSE2(b []byte, i int) int

//go:noescape
func indexStructuralAVX2(b []byte, i int) int

//go:noescape
func indexEscapeSSE2(b []byte) int

//go:noescape
func indexEscapeNonASCIISSE2(b []byte) int

var useAVX2 = cpu.X86.HasAVX2

// useStructural512 selects indexStructuralAVX2's AVX-512 VBMI body. The assembly reads
// it, so that the Go dispatch stays a single call.
var useStructural512 = useAVX2 && cpu.X86.HasAVX512F && cpu.X86.HasAVX512BW && cpu.X86.HasAVX512VBMI && cpu.X86.HasBMI2

// escapeScanMin is the input length from which indexEscape pays for its call against
// walking words with SWAR, escape-dense input included.
const escapeScanMin = 32

// indexEscape returns the index of the first byte that JSON string encoding must escape
// (a control byte < 0x20, '"' or '\\'), or len(b) if none.
func indexEscape(b []byte) int {
	return indexEscapeSSE2(b)
}

// indexEscapeNonASCII is indexEscape that also stops at non-ASCII bytes (>= 0x80).
func indexEscapeNonASCII(b []byte) int {
	return indexEscapeNonASCIISSE2(b)
}

// indexCloseOrEscape returns the index of the first '"' or '\\' byte in b, or len(b) if
// neither is present. It must stay inlinable, so the assembly handles every length and
// the AVX2 dispatch itself.
func indexCloseOrEscape(b []byte) int {
	return indexQuoteOrBackslashSSE2(b, 0)
}

// indexCloseOrEscapeAt is indexCloseOrEscape starting at i and returning an absolute
// index. The offset is an argument because a b[i:] at each call site costs several
// instructions.
func indexCloseOrEscapeAt(b []byte, i int) int {
	return indexQuoteOrBackslashSSE2(b, i)
}

// structuralPrescan is how many bytes indexStructuralAt tests with SWAR words before
// calling the assembly. Skipped JSON is token-dense, so the next structural byte is
// usually within them and the call and VZEROUPPER are avoided.
const structuralPrescan = 16

// indexStructural returns the index of the first '{', '}', '[', ']' or '"' byte
// in b, or len(b) if none is present.
func indexStructural(b []byte) int { return indexStructuralAt(b, 0) }

// indexStructuralAt is indexStructural starting at i and returning an absolute index; see
// indexCloseOrEscapeAt.
func indexStructuralAt(b []byte, i int) int {
	// The guard makes both unchecked loads safe. Under structuralPrescan bytes only the
	// VBMI body, with its masked load, beats the byte loop.
	if uint(i)+structuralPrescan <= uint(len(b)) {
		if m := structuralMask(load64(b, i)); m != 0 {
			return i + bits.TrailingZeros64(m)>>3
		}
		if m := structuralMask(load64(b, i+8)); m != 0 {
			return i + 8 + bits.TrailingZeros64(m)>>3
		}
		if !useAVX2 {
			return indexStructuralSSE2(b, i+structuralPrescan)
		}
		return indexStructuralAVX2(b, i+structuralPrescan)
	}
	if useStructural512 {
		return indexStructuralAVX2(b, i)
	}
	return i + indexStructuralScalar(b[i:])
}
