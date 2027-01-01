package unstable

// The host's body selectors.
var floatRunVBMIHost, valid512Host = useFloatRunVBMI, useValid512

// floatRunBodies lists the decimal-array kernel's bodies this host can run: AVX2, which
// refines Eisel-Lemire's product, and with AVX-512 VBMI the VBMI one, which does not.
func floatRunBodies() []kernelBody {
	if !floatRunHost {
		return nil
	}
	b := []kernelBody{{"avx2", true, func() {
		useFloatRun, useFloatRunLong, useFloatRunVBMI = true, true, false
	}}}
	if floatRunVBMIHost {
		b = append(b, kernelBody{"vbmi", false, func() {
			useFloatRun, useFloatRunLong, useFloatRunVBMI = true, true, true
		}})
	}
	return b
}

// validRunBodies lists the validation walks' bodies this host can run: AVX2, and with
// AVX-512BW the mask-register one.
func validRunBodies() []kernelBody {
	if !validRunHost {
		return nil
	}
	b := []kernelBody{{"avx2", false, func() {
		useValidRun, useValidPoints, useValid512 = true, true, false
	}}}
	if valid512Host {
		b = append(b, kernelBody{"avx512", false, func() {
			useValidRun, useValidPoints, useValid512 = true, true, true
		}})
	}
	return b
}

func restoreKernels() {
	useFloatRun, useFloatRunLong, useFloatRunVBMI = floatRunHost, floatRunLongHost, floatRunVBMIHost
	useValidRun, useValidPoints, useValid512 = validRunHost, validPointsHost, valid512Host
}
