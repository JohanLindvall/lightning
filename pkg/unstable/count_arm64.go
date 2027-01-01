//go:build arm64

package unstable

// countKernel returns the offset from i of the first ']' in data[i:] and the number of c
// bytes before it or, with hint, the element count CountArrayScalars wants. See
// count_arm64.s.
//
//go:noescape
func countKernel(data []byte, i int, c byte, hint bool) (rb, n int)
