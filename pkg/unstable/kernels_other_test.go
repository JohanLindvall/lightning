//go:build !amd64 && !arm64

package unstable

// There are no number kernels here.
func floatRunBodies() []kernelBody { return nil }

func validRunBodies() []kernelBody { return nil }

// restoreKernels restores the flags the tests switch off.
func restoreKernels() {
	useFloatRun, useFloatRunLong = floatRunHost, floatRunLongHost
	useValidRun, useValidPoints = validRunHost, validPointsHost
}
