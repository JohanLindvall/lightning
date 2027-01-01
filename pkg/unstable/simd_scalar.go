//go:build !amd64 && !arm64

package unstable

// These architectures have no SIMD scanners; the scalar forms are in simd_other.go.

func indexCloseOrEscape(b []byte) int { return indexCloseOrEscapeScalar(b) }

// indexCloseOrEscapeAt is indexCloseOrEscape starting at i, returning an index into b.
func indexCloseOrEscapeAt(b []byte, i int) int {
	if i >= len(b) {
		return len(b) // as the SIMD bodies do
	}
	return i + indexCloseOrEscapeScalar(b[i:])
}

func indexStructural(b []byte) int { return indexStructuralScalar(b) }

// indexStructuralAt is indexStructural starting at i, returning an index into b.
func indexStructuralAt(b []byte, i int) int {
	if i >= len(b) {
		return len(b)
	}
	return i + indexStructuralScalar(b[i:])
}

const escapeScanMin = 48 // as on arm64

func indexEscape(b []byte) int { return indexEscapeScalar(b) }

func indexEscapeNonASCII(b []byte) int { return indexEscapeNonASCIIScalar(b) }
