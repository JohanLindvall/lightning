//go:build !amd64 && !arm64

package unstable

// There are no SIMD number kernels here, so the stubs below are never called.
var useFloatRun = false

var useFloatRunLong = false

func parseFloatRun(data []byte, i int, out []float64) (n, p, closed int) {
	return 0, i, 0
}

func parseFloatRunV(data []byte, i int, out []float64) (n, p, closed int) {
	return 0, i, 0
}

func parseFloatPoints(data []byte, i int, out []float64, n int) (np, p, closed int) {
	return 0, i, 0
}

var useValidRun, useValidPoints = false, false

func validNumberRun(data []byte, i int) (p, closed int) {
	return i, 0
}

func validPointsRun(data []byte, i int) (p, closed int) {
	return i, 0
}
