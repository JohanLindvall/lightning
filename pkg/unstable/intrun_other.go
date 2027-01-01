//go:build !amd64 && !arm64

package unstable

// There is no SIMD integer kernel here, so the stub below is never called.
var useIntRun = false

func parseIntRun(data []byte, i int, out []int64) (n, p, closed int) {
	return 0, i, 0
}

const intRunMinSlots = 1
