package unstable

import (
	"bytes"
	"encoding/binary"
)

// SWAR helpers over eight packed bytes. escSwarHasLess flags, with the lane's high bit,
// the lanes of v below n (1 <= n <= 128); escSwarHasByte those equal to b. Only the
// lowest set bit is exact: a borrow out of a matching lane can flag the one above it.
const (
	escSwarLo = 0x0101010101010101
	escSwarHi = 0x8080808080808080
)

func escSwarHasLess(v, n uint64) uint64 { return (v - escSwarLo*n) & ^v & escSwarHi }
func escSwarHasByte(v uint64, b byte) uint64 {
	x := v ^ (escSwarLo * uint64(b))
	return (x - escSwarLo) & ^x & escSwarHi
}

// SwarNeedsEscape is nonzero if JSON string encoding must escape any of the eight packed
// bytes in v: a control byte < 0x20, '"' or '\\'. The lowest set bit marks the first such
// lane. It must stay inlinable.
func SwarNeedsEscape(v uint64) uint64 {
	return escSwarHasLess(v, 0x20) | escSwarHasByte(v, '"') | escSwarHasByte(v, '\\')
}

// indexEscapeScalar is the portable form of indexEscape.
func indexEscapeScalar(b []byte) int {
	i := 0
	for ; i+8 <= len(b); i += 8 {
		v := binary.LittleEndian.Uint64(b[i : i+8])
		if SwarNeedsEscape(v) != 0 {
			break
		}
	}
	for ; i < len(b); i++ {
		if c := b[i]; c < 0x20 || c == '"' || c == '\\' {
			return i
		}
	}
	return i
}

// SwarNeedsEscapeOrNonASCII is SwarNeedsEscape widened to bytes >= 0x80. Only the lowest
// set bit is meaningful. ORing v in, in place of escSwarHasLess's &^ v, flags the
// non-ASCII lanes, and otherwise only lanes that a lower match borrowed from. It must
// stay inlinable.
func SwarNeedsEscapeOrNonASCII(v uint64) uint64 {
	return ((v-escSwarLo*0x20)|v)&escSwarHi | escSwarHasByte(v, '"') | escSwarHasByte(v, '\\')
}

// indexEscapeNonASCIIScalar is the portable form of indexEscapeNonASCII.
func indexEscapeNonASCIIScalar(b []byte) int {
	i := 0
	for ; i+8 <= len(b); i += 8 {
		v := binary.LittleEndian.Uint64(b[i : i+8])
		if SwarNeedsEscapeOrNonASCII(v) != 0 {
			break
		}
	}
	for ; i < len(b); i++ {
		if c := b[i]; c < 0x20 || c >= 0x80 || c == '"' || c == '\\' {
			return i
		}
	}
	return i
}

// The scalar forms of the scanners: the whole implementation on architectures without
// SIMD, and the oracle the SIMD bodies are tested against.

// indexCloseOrEscapeScalar is the portable form of indexCloseOrEscape.
func indexCloseOrEscapeScalar(b []byte) int {
	q := bytes.IndexByte(b, '"')
	if q < 0 {
		if bs := bytes.IndexByte(b, '\\'); bs >= 0 {
			return bs
		}
		return len(b)
	}
	if bs := bytes.IndexByte(b[:q], '\\'); bs >= 0 {
		return bs
	}
	return q
}

// indexStructuralScalar returns the index of the first '{', '}', '[', ']' or '"' in b, or
// len(b) if there is none.
func indexStructuralScalar(b []byte) int {
	for i := 0; i < len(b); i++ {
		switch b[i] {
		case '{', '}', '[', ']', '"':
			return i
		}
	}
	return len(b)
}
