package unstable

// floatRunBodies lists the decimal-array kernel's bodies this host can run: the NEON one,
// which refines Eisel-Lemire's product and needs the dot-product instructions.
func floatRunBodies() []kernelBody {
	if !floatRunHost {
		return nil
	}
	return []kernelBody{{"neon", true, func() { useFloatRun, useFloatRunLong = true, true }}}
}

// validRunBodies lists the validation walks' bodies this host can run: the NEON walks, which
// share the conversion kernel's gate.
func validRunBodies() []kernelBody {
	if !validRunHost {
		return nil
	}
	return []kernelBody{{"neon", false, func() { useValidRun, useValidPoints = true, true }}}
}

func restoreKernels() {
	useFloatRun, useFloatRunLong = floatRunHost, floatRunLongHost
	useValidRun, useValidPoints = validRunHost, validPointsHost
}
