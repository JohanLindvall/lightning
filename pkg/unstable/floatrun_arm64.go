//go:build arm64

package unstable

import (
	"math"

	"golang.org/x/sys/cpu"
)

// useFloatRun gates parseFloatRunNEON on DotProd, for its UDOT. A var so that tests can
// turn the kernel off.
var useFloatRun = cpu.ARM64.HasASIMDDP

// useFloatRunLong reports that the kernel converts numbers of up to 19 digits, which the
// points walk and the fixed-array reader need.
var useFloatRunLong = useFloatRun

// parseFloatRunNEON parses comma-separated decimal numbers of at most 19 digits and no
// exponent from data[i:] into out. It returns how many it wrote, where the scalar loop
// resumes, and whether the run ended at the array's ']', in which case p is that byte's
// index. See floatrun_arm64.s.
//
//go:noescape
func parseFloatRunNEON(data []byte, i int, out []float64) (n, p, closed int)

func parseFloatRun(data []byte, i int, out []float64) (n, p, closed int) {
	return parseFloatRunNEON(data, i, out)
}

// parseFloatRunV is parseFloatRun for a caller that has already checked useFloatRunLong.
func parseFloatRunV(data []byte, i int, out []float64) (n, p, closed int) {
	return parseFloatRunNEON(data, i, out)
}

// parseFloatPointsNEON converts a run of points of n numbers each for
// DecodeFloat64Points. See floatrun_arm64.s.
//
//go:noescape
func parseFloatPointsNEON(data []byte, i int, out []float64, n int) (np, p, closed int)

func parseFloatPoints(data []byte, i int, out []float64, n int) (np, p, closed int) {
	return parseFloatPointsNEON(data, i, out, n)
}

// useValidRun and useValidPoints gate the validation walks. Those need only NEON, but
// share the conversion kernel's gate so that one flag switches every walk.
var useValidRun, useValidPoints = useFloatRun, useFloatRun

// validNumberRunNEON passes over the plain decimal numbers of an array from data[i:]. It
// returns where the scalar walk resumes, or closed = 1 with p at the array's ']'. See
// floatrun_arm64.s.
//
//go:noescape
func validNumberRunNEON(data []byte, i int) (p, closed int)

// validPointsRunNEON passes over the points of a coordinate ring, flat arrays of plain
// decimals, from the point at data[i]. It returns where the scalar walk resumes, or
// closed = 1 with p at the ring's ']'. See floatrun_arm64.s.
//
//go:noescape
func validPointsRunNEON(data []byte, i int) (p, closed int)

func validNumberRun(data []byte, i int) (p, closed int) {
	return validNumberRunNEON(data, i)
}

func validPointsRun(data []byte, i int) (p, closed int) {
	return validPointsRunNEON(data, i)
}

// floatRunTab holds the kernel's tables, laid out so that each lookup a short number
// makes is one scaled register-offset load. L1 and L2 are a number's integer and fraction
// digit counts.
//
//   - qword 16*neg+L2, L2 <= 15: the short divisor ±10^L2. These 32 qwords are free
//     because L1 is at least 1 in the controls below.
//   - byte 16*(16*L1+L2), L1+L2 <= 15: the TBL control that right-aligns the digits
//     of the 16 bytes at the first digit, dropping the '.', with zeros in front
//     (0xff selects nothing, which TBL reads as zero).
//   - qword 512+k and 544+k: the long divisors 10^k and -10^k, exact for every k
//     used (k <= 19).
//   - qword 576+L2, L2 <= 19: the high word of the 128-bit significand of 10^-L2.
//   - qword 596+L2: eiselLemire64's biased binary exponent estimate for 10^-L2, less
//     2, which folds in its "-= 1 ^ msb" and the assembly's "- 1".
//   - qword 616+L2: the low word of the significand, for the refinement.
//   - byte 32*(160+32*L1+L2), 16 <= L1+L2 <= 19: two controls. The first
//     right-aligns the last 16 digits out of the loads at the first digit and ending
//     at the last byte (an index of 16 or more selects the second). The second puts
//     the first L1+L2-16 digits right-aligned in lanes 1-3, for the top-digit UDOT.
var floatRunTab [25600]byte

func init() {
	put64 := func(off int, v uint64) {
		for j := 0; j < 8; j++ {
			floatRunTab[off+j] = byte(v >> (8 * j))
		}
	}
	p := 1.0
	for k := 0; k < 32; k++ {
		if k > 22 {
			p = 1 // never read: L2 is at most 19
		}
		if k < 16 {
			put64(8*k, math.Float64bits(p))
			put64(8*(16+k), math.Float64bits(-p))
		}
		put64(8*(512+k), math.Float64bits(p))
		put64(8*(544+k), math.Float64bits(-p))
		p *= 10
	}
	for l2 := 0; l2 <= 19; l2++ {
		exp10 := -l2
		pow := detailedPowersOfTen[exp10-detailedPowersOfTenMinExp10]
		put64(8*(576+l2), pow[1])
		put64(8*(596+l2), uint64(217706*exp10>>16+64+1023)-2)
		put64(8*(616+l2), pow[0])
	}
	for l1 := 1; l1 <= 15; l1++ {
		for l2 := 0; l1+l2 <= 15; l2++ {
			c := floatRunTab[16*(16*l1+l2):][:16]
			l := l1 + l2
			for t := range c {
				c[t] = 0xff
				if j := t - (16 - l); j >= 0 {
					src := j
					if j >= l1 {
						src++ // past the '.'
					}
					c[t] = byte(src)
				}
			}
		}
	}
	for l1 := 1; l1 <= 19; l1++ {
		for l2 := 0; l1+l2 <= 19; l2++ {
			l := l1 + l2
			if l < 16 {
				continue
			}
			span := l1
			if l2 > 0 {
				span += 1 + l2
			}
			off := func(j int) int { // the byte offset of digit j from the first digit
				if j >= l1 {
					return j + 1
				}
				return j
			}
			lo := floatRunTab[32*(160+32*l1+l2):][:16]
			for k := range lo {
				o := off(l - 16 + k)
				if o < 16 {
					lo[k] = byte(o)
				} else {
					lo[k] = byte(16 + o - (span - 16))
				}
			}
			top := floatRunTab[32*(160+32*l1+l2)+16:][:16]
			for t := range top {
				top[t] = 0xff
			}
			for j := 0; j < l-16; j++ {
				top[4-(l-16)+j] = byte(off(j))
			}
		}
	}
}
