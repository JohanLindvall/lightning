//go:build !amd64

package unstable

import "runtime"

// countBodies lists the one body other hosts have: NEON on arm64, runtime scans elsewhere.
func countBodies() []countBody {
	return []countBody{{runtime.GOARCH, func() func() { return func() {} }}}
}
