//go:build linux && arm64

package unstable

import (
	"strings"
	"testing"
)

// TestAssemblyStaysInBounds runs every arm64 scanner body over buffers flush against a guard
// page at either end, without a match and with one in the last byte. The presize count and the
// container skip read the buffer's last 64 bytes as an overlapping block.
func TestAssemblyStaysInBounds(t *testing.T) {
	page := guardedPage(t)
	savedSVE, savedB := useSVE2, useSkipBlocks
	defer func() { useSVE2, useSkipBlocks = savedSVE, savedB }()
	for _, sve := range []bool{false, true} {
		if sve && !savedSVE {
			continue
		}
		useSVE2 = sve
		for n := 0; n <= 300; n++ {
			for _, atEnd := range []bool{true, false} {
				var b []byte
				if atEnd {
					b = page[len(page)-n:]
				} else {
					b = page[:n:n]
				}
				for _, last := range []byte{'a', '"', '}', '\\', 0x01} {
					for k := range b {
						b[k] = 'a'
					}
					if n > 0 {
						b[n-1] = last
					}
					for _, i := range []int{0, n / 2, n} {
						_ = indexCloseOrEscapeAt(b, i)
						_ = indexStructuralAt(b, i)
						_ = indexStructuralNEON(b, i)
						if sve {
							_ = indexStructuralSVE2(b, i)
						}
					}
					_ = indexEscape(b)
					_ = indexEscapeNonASCII(b)
				}
				for k := range b {
					b[k] = "1, "[k%3]
				}
				for _, i := range []int{0, n / 2, n} {
					_, _ = countBeforeClose(b, i, ',')
					_, _ = countKernel(b, i, ',', true)
				}
				// An unterminated container, so the block loop reaches the tail block.
				if n >= 2 {
					for k := range b {
						b[k] = 'a'
					}
					for _, on := range []bool{false, true} {
						useSkipBlocks = on
						for _, i := range []int{0, n / 2, n - 1} {
							b[i] = '['
							if _, err := skipContainerFast(b, i, '['); err == nil {
								t.Fatalf("n=%d i=%d: unterminated container accepted", n, i)
							}
						}
					}
					useSkipBlocks = savedB
				}
			}
		}
	}
}

// TestNumberKernelsStayInBounds runs the number kernels over unterminated arrays flush
// against a guard page at either end, from every start within reach of the end. The 80-byte
// block check must cover the farthest byte loaded, and the load ending at a number's last
// byte must not start before the buffer.
func TestNumberKernelsStayInBounds(t *testing.T) {
	page := guardedPage(t)
	patterns := []string{
		"1234,-5,67890123,0,",
		"1.25,-3.5, 17.123456789012345,-0.000123 ,",
		"-65.613616999999977,43.420273000000009,1234567890.123456789,",
		"[-65.613616999999977,43.420273000000009],[1.5, 2],",
		"[1.5,-2.25]" + strings.Repeat(" ", 70) + ",", // a separator windows away
		// What the 80-byte bound is for: a load at a first digit near lane 63. Also an element
		// closing the array.
		"1.5," + strings.Repeat(" ", 45) + "-2.25," + strings.Repeat("\n", 57) + "3]",
		strings.Repeat(" ", 58) + "12345678.9012345,",
	}
	ints := make([]int64, 1024)
	floats := make([]float64, 1024)
	for _, pat := range patterns {
		for n := 0; n <= 300; n++ {
			for _, atEnd := range []bool{true, false} {
				var b []byte
				if atEnd {
					b = page[len(page)-n:]
				} else {
					b = page[:n:n]
				}
				for k := range b {
					b[k] = pat[k%len(pat)]
				}
				if n > 0 {
					b[0] = '['
				}
				for i := max(0, n-140); i <= n; i++ {
					if useIntRun {
						_, _, _ = parseIntRunNEON(b, i, ints)
					}
					if useFloatRun {
						_, _, _ = parseFloatRunNEON(b, i, floats)
						_, _, _ = parseFloatPointsNEON(b, i, floats, 2)
						_, _, _ = parseFloatPointsNEON(b, i, floats, 3)
						_, _ = validNumberRunNEON(b, i)
						_, _ = validPointsRunNEON(b, i)
					}
				}
			}
		}
	}
}
