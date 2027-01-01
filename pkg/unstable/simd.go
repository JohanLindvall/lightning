package unstable

// The arm64 SVE2 scanners spell instructions as WORD constants, which internal/sveasm
// regenerates from the mnemonics in their comments. The directive is here because go
// generate would skip it in an arm64-only file on other hosts. `make sveasm-check` is the
// gate.
//
//go:generate go run ../../internal/sveasm -w simd_arm64.s

// Exported, inlinable wrappers over the per-architecture scanners, for generated decoders
// to call directly.

// IndexCloseOrEscape returns the index of the first '"' or '\\' in b, or len(b) if there
// is none.
func IndexCloseOrEscape(b []byte) int { return indexCloseOrEscape(b) }

// IndexCloseOrEscapeAt is IndexCloseOrEscape starting the scan at i. The result is an
// index into b, or len(b) if there is no match at or after i, including when i is past
// the end. Passing the offset is cheaper than reslicing b[i:] at the call site.
func IndexCloseOrEscapeAt(b []byte, i int) int { return indexCloseOrEscapeAt(b, i) }

// EscapeScanMin is the input length below which a caller that expects escapes should walk
// words with SwarNeedsEscape instead of calling IndexEscape or IndexEscapeNonASCII.
const EscapeScanMin = escapeScanMin

// IndexEscape returns the index of the first byte that JSON string encoding must escape,
// a control byte < 0x20, '"' or '\\', or len(b) if there is none.
func IndexEscape(b []byte) int { return indexEscape(b) }

// IndexEscapeNonASCII returns the index of the first byte that JSON string encoding must
// escape (see IndexEscape) or that is not ASCII, or len(b) if there is none.
func IndexEscapeNonASCII(b []byte) int { return indexEscapeNonASCII(b) }
