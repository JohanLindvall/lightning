//go:build amd64

package unstable

import (
	"math"

	"golang.org/x/sys/cpu"
)

// useFloatRun gates parseFloatRunAVX2, which needs AVX2 and BMI2 (SHRX, SHLX).
var useFloatRun = cpu.X86.HasAVX2 && cpu.X86.HasBMI2

// useFloatRunLong reports that the kernel converts numbers of up to 19 digits, which the
// points walk and the fixed-array reader need. Both amd64 bodies do.
var useFloatRunLong = useFloatRun

// useFloatRunVBMI selects the AVX-512 VBMI bodies. parseFloatRunAVX2 reads it and
// tail-jumps, so that parseFloatRun stays a single call.
var useFloatRunVBMI = useFloatRun && cpu.X86.HasAVX512F && cpu.X86.HasAVX512BW &&
	cpu.X86.HasAVX512VL && cpu.X86.HasAVX512VBMI

// parseFloatRunAVX2 parses comma-separated decimal numbers of at most 19 digits and no
// exponent from data[i:] into out. It returns how many it wrote, where the scalar loop
// resumes, and whether the run ended at the array's ']', in which case p is that byte's
// index. See floatrun_amd64.s.
//
//go:noescape
func parseFloatRunAVX2(data []byte, i int, out []float64) (n, p, closed int)

// parseFloatRunVBMI is reached only by parseFloatRunAVX2's tail jump; asmdecl checks the
// frame against this declaration.
//
//nolint:unused // called from assembly
//go:noescape
func parseFloatRunVBMI(data []byte, i int, out []float64) (n, p, closed int)

func parseFloatRun(data []byte, i int, out []float64) (n, p, closed int) {
	return parseFloatRunAVX2(data, i, out)
}

// parseFloatRunV is parseFloatRun for a caller that has already checked useFloatRunLong.
func parseFloatRunV(data []byte, i int, out []float64) (n, p, closed int) {
	return parseFloatRunAVX2(data, i, out)
}

// floatRunTab holds the kernels' tables, by byte offset. L1 and L2 are a number's integer
// and fraction digit counts.
//
//   - 16*(16*L1+L2), L1+L2 <= 15: the PSHUFB control that right-aligns the digits
//     of the 16 bytes at the first digit, dropping the '.', with zeros in front
//     (0x80 zeroes a lane).
//   - 4096: the divisors, 10^k at qword k and -10^k at qword 32+k, exact for every
//     k used.
//   - 4608+32*(32*L1+L2), L1+L2 <= 19: the VPERMI2B template. Each of the 24 output
//     lanes holds its digit's offset from the first digit, or 32 for a leading
//     zero, which selects the '0' register.
//   - 24928+32*(4*L1+L1+L2), 16 <= L1+L2 <= 19: LONGGATHER2's VPSHUFB control. The
//     low half indexes the 16 bytes at the first digit, the high half the 16 ending
//     at the number's end. 4*L1+L1+L2 is at least 20, so this starts at 25568.
//   - 25088+8*L2: the high word of the 128-bit significand of 10^-L2.
//   - 25248+8*L2: eiselLemire64's biased binary exponent estimate for 10^-L2, less
//     2, which folds in its "-= 1 ^ msb" and the assembly's "- 1".
//   - 25408+8*L2: the low word of the significand, for LONGTAIL2's refinement.
var floatRunTab [28000]byte

func init() {
	for l1 := 1; l1 <= 15; l1++ {
		for l2 := 0; l1+l2 <= 15; l2++ {
			c := floatRunTab[16*(16*l1+l2):][:16]
			for t := range c {
				c[t] = 0x80
			}
			l := l1 + l2
			for k := 0; k < l; k++ {
				src := k
				if k >= l1 {
					src++ // past the '.'
				}
				c[16-l+k] = byte(src)
			}
		}
	}
	p := 1.0
	for k := 0; k < 32; k++ {
		if k > 22 {
			p = 1 // never read: the kernel's L2 is at most 14
		}
		b := math.Float64bits(p)
		n := math.Float64bits(-p)
		for j := 0; j < 8; j++ {
			floatRunTab[4096+8*k+j] = byte(b >> (8 * j))
			floatRunTab[4096+8*(32+k)+j] = byte(n >> (8 * j))
		}
		p *= 10
	}
}

func init() {
	for l1 := 1; l1 <= 19; l1++ {
		for l2 := 0; l1+l2 <= 19; l2++ {
			tpl := floatRunTab[4608+32*(32*l1+l2):][:32]
			l := l1 + l2
			for t := range tpl {
				tpl[t] = 32 // a leading zero: the '0' register
				if k := t - (24 - l); t < 24 && k >= 0 {
					src := k
					if k >= l1 {
						src++ // past the '.'
					}
					tpl[t] = byte(src)
				}
			}
		}
	}
	for l2 := 0; l2 <= 19; l2++ {
		exp10 := -l2
		pow := detailedPowersOfTen[exp10-detailedPowersOfTenMinExp10]
		expBase := uint64(217706*exp10>>16+64+1023) - 2
		for j := 0; j < 8; j++ {
			floatRunTab[25088+8*l2+j] = byte(pow[1] >> (8 * j))
			floatRunTab[25088+160+8*l2+j] = byte(expBase >> (8 * j))
			floatRunTab[25088+320+8*l2+j] = byte(pow[0] >> (8 * j))
		}
	}
	for l1 := 1; l1 <= 19; l1++ {
		for l := max(16, l1); l <= 19; l++ {
			l2 := l - l1
			span := l // from the first digit to the last, the '.' included
			if l2 > 0 {
				span++
			}
			c := floatRunTab[24928+32*(4*l1+l):][:32]
			for t := range c {
				c[t] = 0x80 // a leading zero, and lanes 24-31
			}
			for t := 24 - l; t < 24; t++ {
				src := t - (24 - l) // the digit's index, then its offset
				if src >= l1 {
					src++ // past the '.'
				}
				if t < 16 {
					c[t] = byte(src) // from the sixteen bytes at the first digit
				} else {
					c[t] = byte(src - (span - 16)) // from the sixteen ending at the end
				}
			}
		}
	}
}

// useValidRun gates validNumberRun, which needs AVX2 and BMI2 (SHRX); BMI1's TZCNT and
// BLSR come with them.
var useValidRun = cpu.X86.HasAVX2 && cpu.X86.HasBMI2

// useValidPoints gates validPointsRun.
var useValidPoints = useValidRun

// useValid512 selects the AVX-512 bodies of validNumberRun, which reads it in the
// assembly, and validPointsRun.
var useValid512 = useValidRun && cpu.X86.HasAVX512F && cpu.X86.HasAVX512BW

// validNumberRun passes over the plain decimal numbers of an array from data[i:]. It
// returns where the scalar walk resumes, or closed = 1 with p at the array's ']'. See
// floatrun_amd64.s.
//
//go:noescape
func validNumberRun(data []byte, i int) (p, closed int)

// validPointsRun passes over the points of a coordinate ring, flat arrays of plain
// decimals, from the point at data[i]. It returns where the scalar walk resumes, or
// closed = 1 with p at the ring's ']'. It is called once a ring, so the body can be
// chosen in Go.
func validPointsRun(data []byte, i int) (p, closed int) {
	if useValid512 {
		return validPointsRun512(data, i)
	}
	return validPointsRunAVX2(data, i)
}

//go:noescape
func validPointsRun512(data []byte, i int) (p, closed int)

//go:noescape
func validPointsRunAVX2(data []byte, i int) (p, closed int)

// validNumberRun512 is reached only by validNumberRun's tail jump; asmdecl checks the
// frame against this declaration.
//
//nolint:unused // called from assembly
//go:noescape
func validNumberRun512(data []byte, i int) (p, closed int)

// parseFloatPointsVBMI and parseFloatPointsAVX2 convert a run of points of n numbers each
// for DecodeFloat64Points. See floatrun_amd64.s.
//
//go:noescape
func parseFloatPointsVBMI(data []byte, i int, out []float64, n int) (np, p, closed int)

//go:noescape
func parseFloatPointsAVX2(data []byte, i int, out []float64, n int) (np, p, closed int)

// parseFloatPoints is called about once a ring, so the body can be chosen in Go.
func parseFloatPoints(data []byte, i int, out []float64, n int) (np, p, closed int) {
	if useFloatRunVBMI {
		return parseFloatPointsVBMI(data, i, out, n)
	}
	return parseFloatPointsAVX2(data, i, out, n)
}
