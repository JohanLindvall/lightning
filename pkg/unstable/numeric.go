package unstable

import (
	"math"
	"math/bits"
	"strconv"
)

// pow10exact holds the powers of ten that a float64 represents exactly.
var pow10exact = [...]float64{
	1e0, 1e1, 1e2, 1e3, 1e4, 1e5, 1e6, 1e7, 1e8, 1e9, 1e10, 1e11,
	1e12, 1e13, 1e14, 1e15, 1e16, 1e17, 1e18, 1e19, 1e20, 1e21, 1e22,
}

// ReadFloat64OrNull reads a JSON number (or null, as 0) at data[i] as a float64,
// returning the index just past it. The result is the correctly rounded one; a magnitude
// no float64 can hold is ErrBadNumber. ParseFloat describes the accepted grammar.
func ReadFloat64OrNull(data []byte, i int) (float64, int, error) {
	// Straight-line fast path: an optional '-', 1-7 integer digits, an optional '.' with
	// 1-23 fraction digits, an optional exponent of 1-5 digits, at most 19 significant
	// digits, and 48 readable bytes for the unchecked loads. Anything else goes whole to
	// readFloatSlow, whose results this path reproduces exactly.
	//
	// Each digit run is measured with one SWAR mask, shifted into the top lanes so that
	// the vacated ones read as leading zeros, and folded with parse8Digits. The fraction
	// words all load at one data-dependent offset, so that their folds run in parallel.
	if uint(i)+48 <= uint(len(data)) {
		const (
			hi   = swarHi
			zero = swarZero
			six  = swarSix
			nib  = swarNib
			one  = swarOne
		)
		start := i
		neg := data[i] == '-'
		if neg {
			i++
		}
		w0 := load64(data, i)
		d0 := w0 ^ zero
		m0i := ((d0 + six) | d0) & nib
		if m0i == 0 {
			return readFloatSlow(data, start) // 8+ integer digits
		}
		k := bits.TrailingZeros64(m0i) >> 3 // integer digits, 0..7
		if k != 0 {
			mant := parse8Digits(d0 << (uint(8-k) * 8 & 63))
			p := k
			exp := 0
			if byte(w0>>(uint(k)*8&63)) == '.' {
				// k <= 7 keeps the last of these loads inside the 48-byte window.
				q := i + k + 1
				f0 := load64(data, q)
				f1 := load64(data, q+8)
				f2 := load64(data, q+16)
				fd0 := f0 ^ zero
				m0 := ((fd0 + six) | fd0) & nib
				var kf int
				var fv uint64
				if m0 != 0 { // 1-7 fraction digits, or none
					kf = bits.TrailingZeros64(m0) >> 3
					if kf == 0 {
						return readFloatSlow(data, start) // "1." and "1.x"
					}
					fv = parse8Digits(fd0 << (uint(8-kf) * 8 & 63))
				} else {
					fd1 := f1 ^ zero
					m1 := ((fd1 + six) | fd1) & nib
					if m1 != 0 { // 8-15
						r := bits.TrailingZeros64(m1) >> 3
						kf = 8 + r
						fv = parse8Digits(fd0)
						if r != 0 {
							// (x<<8)<<((7-r)*8) lands r digits in the top lanes.
							fv = fv*pow10u64[r] + parse8Digits((fd1<<8)<<(uint(7-r)*8&63))
						}
					} else {
						fd2 := f2 ^ zero
						m2 := ((fd2 + six) | fd2) & nib
						if m2 == 0 {
							return readFloatSlow(data, start) // 24+ fraction digits
						}
						r := bits.TrailingZeros64(m2) >> 3 // 16-23
						kf = 16 + r
						// Written as a sum of products so that the folds run in parallel.
						if r != 0 {
							fv = parse8Digits(fd0)*pow10u64[8+r] + parse8Digits(fd1)*pow10u64[r] + parse8Digits((fd2<<8)<<(uint(7-r)*8&63))
						} else {
							fv = parse8Digits(fd0)*1e8 + parse8Digits(fd1)
						}
					}
				}
				// As in readFloatSlow, the fraction's leading zeros are not significant
				// when the integer part is zero. Only the first word's are discounted,
				// which can send a number to the slow path early but never admit one
				// wrongly. lz is clamped because a non-digit lane above the run can read
				// as zero.
				sig := k + kf
				if mant == 0 {
					lz := bits.TrailingZeros64((fd0+one)&hi) >> 3
					if lz > kf {
						lz = kf
					}
					sig -= lz
				}
				if sig > 19 {
					return readFloatSlow(data, start) // strconv decides
				}
				mant = mant*pow10u64[kf] + fv // mant != 0 implies kf <= 18 here
				p = k + 1 + kf
				exp = -kf
			}
			// The byte after the digits and the seven behind it (p <= 31, so inside the
			// window). The exponent is folded from this word by shifts rather than by
			// further dependent loads. A '.', 'e' or 'E' after the token makes it
			// malformed, which the slow path reports.
			ew := load64(data, i+p)
			end := i + p
			switch c := byte(ew); c {
			case 'e', 'E':
				q := i + p + 1
				ew >>= 8
				eneg := false
				if c := byte(ew); c == '+' || c == '-' {
					eneg = c == '-'
					ew >>= 8
					q++
				}
				// The lanes shifted in are zero bytes, which the mask flags as
				// non-digits, so ke counts only visible digits. "1e" and "1e+" have none.
				de := ew ^ zero
				ke := bits.TrailingZeros64(((de+six)|de)&nib) >> 3
				if uint(ke-1) >= 5 {
					return readFloatSlow(data, start)
				}
				eval := int(parse8Digits(de << (uint(8-ke) * 8 & 63)))
				if eneg {
					exp -= eval
				} else {
					exp += eval
				}
				if c := byte(ew >> (uint(ke) * 8 & 63)); c == '.' || c == 'e' || c == 'E' {
					return readFloatSlow(data, start)
				}
				end = q + ke
			case '.':
				return readFloatSlow(data, start)
			}
			if mant>>53 == 0 && uint(exp+22) <= 44 {
				// Clinger: both operands are exact, so one operation rounds correctly.
				f := float64(mant)
				if exp < 0 {
					f /= pow10exact[-exp]
				} else if exp > 0 {
					f *= pow10exact[exp]
				}
				if neg {
					f = -f
				}
				return f, end, nil
			}
			if f, ok := eiselLemire64(mant, exp, neg); ok {
				return f, end, nil
			}
			return readFloatSlow(data, start)
		}
		i = start
	}
	return readFloatSlow(data, i)
}

// The SWAR digit constants. d = w ^ swarZero turns a digit lane into its value, and ((d +
// swarSix) | d) & swarNib flags the non-digit lanes. The add can carry only out of a lane
// that is itself flagged, so the lowest flagged lane and the all-digits verdict are
// exact. XOR is used rather than subtraction because the constants then encode as AArch64
// immediates. swarOne flags the digit lanes that are not zero.
const (
	swarLo   = ^uint64(0) / 255 // 0x0101...01
	swarHi   = swarLo << 7      // 0x8080...80
	swarZero = swarLo * '0'
	swarSix  = swarLo * 0x06
	swarNib  = swarLo * 0xf0
	swarOne  = swarLo * 0x7f
)

// pow10u64 holds 10^0 .. 10^19 as integers. ReadFloat64OrNull indexes it by a fraction
// length that can exceed 19, but only with a zero multiplicand, so the entries past 10^19
// are zero.
var pow10u64 = [25]uint64{
	1, 1e1, 1e2, 1e3, 1e4, 1e5, 1e6, 1e7, 1e8, 1e9, 1e10, 1e11, 1e12, 1e13, 1e14, 1e15, 1e16, 1e17, 1e18, 1e19,
}

// parse8Digits folds eight digit values into a number, lane 0 the most significant digit
// (simdjson's parse_eight_digits_unrolled).
func parse8Digits(d uint64) uint64 {
	d = d*10 + d>>8
	d = (d&0x000000FF000000FF)*(100+(1000000<<32)) + ((d>>16)&0x000000FF000000FF)*(1+(10000<<32))
	return d >> 32
}

// readFloatSlow is the loop form of ReadFloat64OrNull: it handles every token shape and
// is the oracle the fast path is tested against.
func readFloatSlow(data []byte, i int) (float64, int, error) {
	n := len(data)
	if uint(i) >= uint(n) {
		return 0, i, ErrTruncated
	}
	start := i
	neg := false
	switch data[i] {
	case 'n':
		end, err := ExpectNull(data, i)
		return 0, end, err
	case '-':
		neg = true
		i++
	case '+':
		i++
	}

	// Accumulate up to 19 significant digits, the most that always fit a uint64, but
	// count every digit so that a longer mantissa goes to strconv. d > 9 also catches
	// bytes below '0', which wrap.
	var mant uint64
	digits, mdigits := 0, 0
	for uint(i) < uint(n) {
		d := data[i] - '0'
		if d > 9 {
			break
		}
		if mdigits < 19 {
			mant = mant*10 + uint64(d)
			mdigits++
		}
		i++
		digits++
	}
	exp := 0
	if uint(i) < uint(n) && data[i] == '.' {
		i++
		// Leading fraction zeros only shift the exponent, so they must not use up the
		// 19-digit budget. A zero after a nonzero digit is significant.
		if mant == 0 {
			for uint(i) < uint(n) && data[i] == '0' {
				exp--
				i++
			}
		}
		for mdigits+8 <= 19 && i+8 <= n {
			v, ok := foldDigitWord(load64(data, i) ^ swarZero)
			if !ok {
				break
			}
			mant = mant*1e8 + v
			mdigits += 8
			digits += 8
			exp -= 8
			i += 8
		}
		for uint(i) < uint(n) {
			d := data[i] - '0'
			if d > 9 {
				break
			}
			if mdigits < 19 {
				mant = mant*10 + uint64(d)
				mdigits++
				exp--
			}
			i++
			digits++
		}
	}
	overflow := digits > mdigits
	if uint(i) < uint(n) && (data[i] == 'e' || data[i] == 'E') {
		i++
		esign := 1
		if uint(i) < uint(n) && (data[i] == '+' || data[i] == '-') {
			if data[i] == '-' {
				esign = -1
			}
			i++
		}
		ed, eval := 0, 0
		for uint(i) < uint(n) {
			d := data[i] - '0'
			if d > 9 {
				break
			}
			if eval < 1<<30 { // clamp; an exponent this large can never be exact
				eval = eval*10 + int(d)
			}
			i++
			ed++
		}
		if ed == 0 {
			return 0, i, ErrBadNumber
		}
		exp += esign * eval
	}
	if digits == 0 {
		return 0, i, ErrBadNumber
	}
	// A trailing number byte means a malformed token such as "1.2.3"; reject the whole
	// run.
	if uint(i) < uint(n) {
		if c := data[i]; c == '.' || c == 'e' || c == 'E' || c-'0' <= 9 {
			end, _ := SkipNumber(data, i)
			return 0, end, ErrBadNumber
		}
	}
	if !overflow {
		if mant>>53 == 0 && uint(exp+22) <= 44 {
			f := float64(mant)
			if exp < 0 {
				f /= pow10exact[-exp]
			} else {
				f *= pow10exact[exp]
			}
			if neg {
				f = -f
			}
			return f, i, nil
		}
		if f, ok := eiselLemire64(mant, exp, neg); ok {
			return f, i, nil
		}
	}
	// strconv decides the rest on the exact token. ParseFloat does not retain it.
	f, err := strconv.ParseFloat(unsafeStr(data[start:i]), 64)
	if err != nil {
		return 0, i, ErrBadNumber
	}
	return f, i, nil
}

// eiselLemire64 converts man*10^exp10, with the given sign, to the correctly rounded
// float64, identical to strconv.ParseFloat's. It returns ok=false for what the algorithm
// cannot resolve: an ambiguous rounding, a subnormal or overflowing result, or an
// exponent outside the table. man must be exact, not truncated. See Lemire, "Number
// Parsing at a Gigabyte per Second".
func eiselLemire64(man uint64, exp10 int, neg bool) (float64, bool) {
	if man == 0 {
		if neg {
			return math.Float64frombits(0x8000000000000000), true // -0
		}
		return 0, true
	}
	if exp10 < detailedPowersOfTenMinExp10 || detailedPowersOfTenMaxExp10 < exp10 {
		return 0, false
	}

	clz := bits.LeadingZeros64(man)
	man <<= uint(clz)
	const float64ExponentBias = 1023
	// 217706/2^16 approximates log2(10).
	retExp2 := uint64(217706*exp10>>16+64+float64ExponentBias) - uint64(clz)

	// By pointer: a copied [2]uint64 is stored whole and read back in halves, which
	// cannot store-forward.
	pow := &detailedPowersOfTen[exp10-detailedPowersOfTenMinExp10]
	xHi, xLo := bits.Mul64(man, pow[1])
	// The low nine bits all set may hide a carry from the power's low half; refine with
	// it.
	if xHi&0x1FF == 0x1FF && xLo+man < man {
		yHi, yLo := bits.Mul64(man, pow[0])
		mergedHi, mergedLo := xHi, xLo+yHi
		if mergedLo < xLo {
			mergedHi++
		}
		if mergedHi&0x1FF == 0x1FF && mergedLo+1 == 0 && yLo+man < man {
			return 0, false // still ambiguous
		}
		xHi, xLo = mergedHi, mergedLo
	}

	msb := xHi >> 63
	retMantissa := xHi >> (msb + 9)
	retExp2 -= 1 ^ msb

	// An exact halfway value (...10000000000) cannot be rounded here.
	if xLo == 0 && xHi&0x1FF == 0 && retMantissa&3 == 1 {
		return 0, false
	}

	// Round to 53 bits.
	retMantissa += retMantissa & 1
	retMantissa >>= 1
	if retMantissa>>53 > 0 {
		retMantissa >>= 1
		retExp2++
	}

	// Reject subnormal (biased exponent <= 0) and overflowing (>= 0x7FF) results.
	if retExp2-1 >= 0x7FF-1 {
		return 0, false
	}

	retBits := retExp2<<52 | retMantissa&0x000FFFFFFFFFFFFF
	if neg {
		retBits |= 0x8000000000000000
	}
	return math.Float64frombits(retBits), true
}

// ParseFloat parses b, which must be exactly one number with no surrounding whitespace,
// as a float64. Anything else, including null, trailing bytes and empty input, is
// ErrBadNumber.
//
// The grammar is that of every number reader in this package and of Valid, a superset of
// RFC 8259's: a leading '+' ("+5"), leading zeros ("01"), an empty integer part (".5")
// and an empty fraction ("1.") are accepted. A magnitude that no float64 can represent
// (1e309) is ErrBadNumber.
func ParseFloat(b []byte) (float64, error) {
	f, end, err := ReadFloat64OrNull(b, 0)
	if err != nil || end != len(b) || b[0] == 'n' {
		return 0, ErrBadNumber
	}
	return f, nil
}
