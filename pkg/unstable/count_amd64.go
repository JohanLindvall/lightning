//go:build amd64

package unstable

import "golang.org/x/sys/cpu"

// useCountAVX2 gates countKernel's vector body, which also needs BMI2 (SHRX, BZHI) and
// POPCNT.
var useCountAVX2 = useAVX2 && cpu.X86.HasBMI2 && cpu.X86.HasPOPCNT

// countKernel returns the offset from i of the first ']' in data[i:] and the number of c
// bytes before it or, with hint, the element count CountArrayScalars wants. See
// count_amd64.s.
//
//go:noescape
func countKernel(data []byte, i int, c byte, hint bool) (rb, n int)
