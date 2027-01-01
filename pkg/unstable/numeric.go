package unstable

import (
	"math"
	"math/bits"
	"strconv"
)

// pow10exact holds the powers of ten that are exactly representable as a
// float64 (10^0 .. 10^22). Used by the fast-path float parser.
//
// Clinger's two lookups here keep a bounds check each, which the prove pass
// will not remove: it tracks neither the negation nor the unsigned range test
// that guards them. Padding the table to a power of two and masking the index
// does remove them and is NOT worth it — see the rejected list in AGENTS.md,
// where the 72 bytes of rodata it adds cost `numbers` more than the checks were
// worth.
var pow10exact = [...]float64{
	1e0, 1e1, 1e2, 1e3, 1e4, 1e5, 1e6, 1e7, 1e8, 1e9, 1e10, 1e11,
	1e12, 1e13, 1e14, 1e15, 1e16, 1e17, 1e18, 1e19, 1e20, 1e21, 1e22,
}

// ReadFloat64OrNull reads a JSON number (or null, as 0) at data[i] as a
// float64, returning the index just past it. One pass both measures the token
// and converts it: an exact mantissa below 2^53 with a decimal exponent in
// [-22, 22] with one multiply or divide (Clinger), any other exact mantissa with
// a 128-bit multiply (Eisel-Lemire, see eiselLemire64). Whatever neither
// resolves, every rarer token shape, null and the errors are readFloatSlow's.
func ReadFloat64OrNull(data []byte, i int) (float64, int, error) {
	// Straight-line fast path for the shape nearly every real-world float has:
	// an optional '-', 1-7 integer digits, an optional '.' with 1-24 fraction
	// digits, an optional exponent of 1-5 digits, at most 19 significant digits.
	//
	// The integer word is loaded at the token, and the three fraction words at
	// the offset its digit count gives — ONE data-dependent offset, with the
	// three loads and then their masks and folds all in parallel. Two other
	// shapes were measured and lost: loading each word at the offset the
	// previous word's count produced (a load, mask, count, add, load chain of
	// ~13 cycles a link: a 17-digit fraction ran 18% slower than the loops
	// despite fewer instructions), and loading the whole window at fixed
	// offsets and aligning the fraction with funnel shifts by the integer
	// count (the 2026-09-02 form) — which keeps the loads independent but
	// costs six variable shifts, their CL moves and the spills the register
	// pressure forces, ~20 instructions a token that an ALU-bound core (Zen
	// 4, IPC 4-5 on these tokens) pays in full for a two-cycle shorter chain:
	// this form measured canada-shaped tokens -13% instructions and -12%
	// cycles against it, mesh_pretty's -9%/-7%, float-array's -14%/-11%. The
	// loop form (readFloatSlow) costs 289 instructions and 23 taken branches
	// for an 8-byte float on Meteor Lake; this path is the arithmetic alone.
	//
	// Each digit run is measured with one SWAR mask (the lowest flagged lane
	// is exact: borrows and carries only travel upward, and every lane below
	// the first non-digit is a digit) and folded with one fixed 8-digit fold
	// after shifting the run into the top lanes, the vacated low lanes reading
	// as leading zeros. Significance follows readFloatSlow to the digit —
	// leading fraction zeros do not count against the 19-digit budget when the
	// integer part is zero — so golang_source's 0.000698…-shaped weights stay
	// here. Anything unrecognised (a '+', 8+ integer digits, 25+ fraction
	// digits, more than 19 significant digits, a 6+ digit exponent, a
	// malformed continuation, or a token within 48 bytes of the end of the
	// buffer, the window the unchecked loads need) is handed whole to
	// readFloatSlow, whose results this path reproduces bit for bit —
	// TestScanFloatFastMatchesSlow pins that over generated tokens.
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
		k := bits.TrailingZeros64(m0i) >> 3 // integer digits, 0..7; the test above proves m0i != 0, so no zero guard
		if k != 0 {
			mant := parse8Digits(d0 << (uint(8-k) * 8 & 63))
			p := k // offset just past the digits consumed so far
			exp := 0
			if byte(w0>>(uint(k)*8&63)) == '.' {
				// The fraction starts at lane k+1: load its three words there
				// (k <= 7 keeps the last one inside the 48-byte window). This
				// puts the loads three cycles behind the integer count instead
				// of the funnel shifts' two, and on an ALU-bound core the ~20
				// instructions the funnel cost (six shifts, their CL moves and
				// the spills they forced) are worth more than the cycle.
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
						return readFloatSlow(data, start) // "1." and "1.x": the slow path decides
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
							// (x<<8)<<((7-r)*8) lands r digits in the top lanes; the
							// r == 0 case above skips a fold of nothing and a
							// multiply by one on the value chain.
							fv = fv*pow10u64[r] + parse8Digits((fd1<<8)<<(uint(7-r)*8&63))
						}
					} else {
						fd2 := f2 ^ zero
						m2 := ((fd2 + six) | fd2) & nib
						if m2 == 0 {
							return readFloatSlow(data, start) // 25+ fraction digits
						}
						r := bits.TrailingZeros64(m2) >> 3 // 16-23
						kf = 16 + r
						// Reassociated so the three folds and their scalings run in
						// parallel: two loads and adds instead of a fold-multiply-add-
						// multiply-add chain, which is the value chain's long pole on a
						// 17-digit token (see the r == 0 note above).
						if r != 0 {
							fv = parse8Digits(fd0)*pow10u64[8+r] + parse8Digits(fd1)*pow10u64[r] + parse8Digits((fd2<<8)<<(uint(7-r)*8&63))
						} else {
							fv = parse8Digits(fd0)*1e8 + parse8Digits(fd1)
						}
					}
				}
				// Significant digits: the integer digits plus the fraction digits,
				// less the fraction's leading zeros when the integer part is zero
				// (the slow path skips those without counting them). Only the first
				// word's zeros are discounted, which can only send a number with 9+
				// leading zeros to the slow path early, never admit one wrongly; lz
				// is clamped to the run because a non-digit lane above it can read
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
					return readFloatSlow(data, start) // past the budget: strconv decides
				}
				mant = mant*pow10u64[kf] + fv // mant != 0 implies kf <= 18 here
				p = k + 1 + kf
				exp = -kf
			}
			// The byte after the digits, and the seven behind it, in one word
			// (p <= 32, so the load stays inside the 48-byte window). A digit
			// cannot follow a measured run, so only a '.', 'e' or 'E' can still
			// make the token malformed ("1.2.3", "1e2e3"), and those go to the
			// slow path, which measures and rejects the whole run. An exponent
			// is folded from this same word: its sign, its digits and the byte
			// that ends it are all within the eight lanes, reached by register
			// shifts rather than the three dependent loads (marker, sign, digit
			// word) that used to sit on the value chain — the exponent feeds
			// the Eisel-Lemire table lookup, and on a 17-digit token with an
			// exponent that lookup was what the whole chain waited for.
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
				// The lanes shifted in above read as zero bytes, which the mask
				// flags as non-digits, so ke never exceeds the visible lanes;
				// 1-5 digits is the fast shape (a longer exponent is far outside
				// the powers-of-ten table anyway), and "1e", "1e+" have none.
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
				// Clinger: an exact mantissa and a power of ten that is exact in
				// a float64, one multiply or divide.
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

// The SWAR digit constants. d = w ^ swarZero turns a digit lane into its value
// (0x30..0x39 differ from '0' only in the low nibble) and leaves every other
// byte with a nonzero high nibble or a low nibble above 9, so
// ((d + swarSix) | d) & swarNib flags exactly the non-digit lanes: adding 6
// pushes 0x0a..0x0f into the high nibble and a digit reaches at most 0x0f. The
// XOR is lane-independent, so the mask is exact in every lane; the add can
// carry only out of a lane at 0xfa or above, which is itself flagged, so the
// lowest flagged lane and the all-digits verdict are exact regardless. Every
// constant here is an AArch64 bitmask immediate, which the earlier
// subtract-and-bias form (0x30 in a SUB, 0x76 in an ADD) was not: those cost a
// MOVD and three MOVKs each per call, and the compiler also distributed the
// fold's multiply over the subtraction, materialising a further two-instruction
// constant on the fraction path. swarOne flags the digit lanes that are not
// zero.
const (
	swarLo   = ^uint64(0) / 255 // 0x0101...01
	swarHi   = swarLo << 7      // 0x8080...80
	swarZero = swarLo * '0'
	swarSix  = swarLo * 0x06
	swarNib  = swarLo * 0xf0
	swarOne  = swarLo * 0x7f
)

// pow10u64 holds 10^0 .. 10^19 as integers, the scale that shifts an integer
// part past a measured run of fraction digits in ReadFloat64OrNull's fast path. It is
// indexed by a fraction length of up to 24, but a nonzero integer part is only
// ever scaled within the 19-digit budget; the entries past 10^19 are reached
// only with a zero multiplicand and hold zero.
var pow10u64 = [25]uint64{
	1, 1e1, 1e2, 1e3, 1e4, 1e5, 1e6, 1e7, 1e8, 1e9, 1e10, 1e11, 1e12, 1e13, 1e14, 1e15, 1e16, 1e17, 1e18, 1e19,
}

// parse8Digits folds eight digit lanes (each already reduced by '0', lane 0 the
// most significant digit) into their value — simdjson's parse_eight_digits_
// unrolled. Lanes shifted in as zero read as leading '0' digits, which is how
// ReadFloat64OrNull folds a run shorter than eight with the same three multiplies.
func parse8Digits(d uint64) uint64 {
	d = d*10 + d>>8
	d = (d&0x000000FF000000FF)*(100+(1000000<<32)) + ((d>>16)&0x000000FF000000FF)*(1+(10000<<32))
	return d >> 32
}

// readFloatSlow is the general loop form of ReadFloat64OrNull: it handles every
// token shape and is the oracle the fast path is pinned against.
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

	// Accumulate up to 19 significant digits (the most that always fit a uint64)
	// into mant; count every digit so a longer mantissa is recognized and routed
	// to strconv rather than silently truncated.
	// The digit loops test each byte with the unsigned trick d := c-'0'; d > 9,
	// which is one comparison rather than the two a '0' <= c <= '9' range needs
	// (a byte below '0' underflows to a large value, so it also fails d > 9).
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
		// Leading fraction zeros (the "000" of 0.000698…) are not significant
		// digits: they only shift the decimal exponent. Skip them here so they do
		// not consume the 19-digit mantissa budget — otherwise a value like
		// 0.0006988752666567719 (16 significant digits, comfortably exact) would be
		// counted as 20 digits, falsely flagged as overflow, and dropped to strconv
		// instead of taking the Clinger/Eisel-Lemire fast path. Only when no
		// significant digit has been seen yet (mant == 0); a zero between nonzero
		// digits is significant and stays in the loops below.
		if mant == 0 {
			for uint(i) < uint(n) && data[i] == '0' {
				exp--
				i++
			}
		}
		// Eight digits at a time while they fit the 19-digit budget; the loop
		// below takes the rest.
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
	overflow := digits > mdigits // more digits than the uint64 mantissa holds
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
			return 0, i, ErrBadNumber // exponent marker with no digits
		}
		exp += esign * eval
	}
	if digits == 0 {
		return 0, i, ErrBadNumber
	}
	// A well-formed number ends here. A trailing number-continuation byte means a
	// malformed token such as "1.2.3" or "1e2e3"; consume the rest of the run (as
	// SkipNumber would) and reject the whole of it.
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
	// More than 19 significant digits, an ambiguous rounding, a subnormal or
	// overflowing result, or an exponent outside the table: strconv decides on
	// the exact token. unsafeStr avoids copying it; ParseFloat does not retain it.
	f, err := strconv.ParseFloat(unsafeStr(data[start:i]), 64)
	if err != nil {
		return 0, i, ErrBadNumber
	}
	return f, i, nil
}

// eiselLemire64 converts the decimal significand man (an exact integer of at most
// 19 digits, so it fits a uint64 without truncation) scaled by 10^exp10, with the
// given sign, to the correctly rounded float64. It returns ok=false for the
// inputs the algorithm cannot resolve cheaply — a halfway-ambiguous rounding, a
// subnormal or overflowing result, or an exponent outside the table — in which
// case the caller falls back to strconv.ParseFloat.
//
// This is the Eisel-Lemire algorithm (Daniel Lemire, "Number Parsing at a
// Gigabyte per Second"), the same fast path strconv.ParseFloat takes internally;
// running it on the (man, exp10) the scanner already extracted avoids strconv's
// full re-scan of the digit string, which dominates decoding of numbers that miss
// the Clinger fast path. When it returns ok the result is bit-for-bit identical
// to strconv.ParseFloat; the ok=false cases are exactly the ambiguous ones, so
// correctness never depends on this path. detailedPowersOfTen lives in the
// generated powers_table.go.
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

	// Normalize the significand so its leading bit is set.
	clz := bits.LeadingZeros64(man)
	man <<= uint(clz)
	const float64ExponentBias = 1023
	// 217706/2^16 approximates log2(10); this estimates the binary exponent.
	retExp2 := uint64(217706*exp10>>16+64+float64ExponentBias) - uint64(clz)

	// By pointer: a copied [2]uint64 is one 16-byte store read back by two 8-byte
	// loads, which cannot store-forward and stalled once per number.
	pow := &detailedPowersOfTen[exp10-detailedPowersOfTenMinExp10]
	xHi, xLo := bits.Mul64(man, pow[1])
	// If the high product is within 1/512 of a halfway point, refine with the low
	// half of the 128-bit power of ten.
	if xHi&0x1FF == 0x1FF && xLo+man < man {
		yHi, yLo := bits.Mul64(man, pow[0])
		mergedHi, mergedLo := xHi, xLo+yHi
		if mergedLo < xLo {
			mergedHi++
		}
		if mergedHi&0x1FF == 0x1FF && mergedLo+1 == 0 && yLo+man < man {
			return 0, false // still ambiguous; defer to strconv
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

	// Reject subnormal (biased exp <= 0) and overflow (biased exp >= 0x7FF)
	// results; strconv handles those exactly.
	if retExp2-1 >= 0x7FF-1 {
		return 0, false
	}

	retBits := retExp2<<52 | retMantissa&0x000FFFFFFFFFFFFF
	if neg {
		retBits |= 0x8000000000000000
	}
	return math.Float64frombits(retBits), true
}

// ParseFloat parses the number in b as a float64. It takes the same Clinger
// fast path as the scanner — an exact mantissa with a small decimal exponent is
// converted with a single multiply or divide — and falls back to
// strconv.ParseFloat for everything else. b must be exactly one number with no
// surrounding whitespace; trailing bytes or an empty input yield ErrBadNumber.
//
// What it accepts is ReadFloat64OrNull's grammar, which is deliberately a superset of
// RFC 8259's number: a leading '+' as well as '-' (ParseFloat("+5") is 5, nil),
// leading zeros ("01"), an empty integer part (".5") and an empty fraction
// ("1."). That is not laxness for its own sake — it is the accept set of every
// number reader in this package, so ParseFloat, Valid and a generated decoder
// agree on which documents are numbers; TestValidDivergesFromStdlib pins the
// same list from Valid's side. In the other direction it is narrower than the
// JSON grammar in one place: a magnitude no float64 can represent (1e309) is
// ErrBadNumber, since there is no value to return.
func ParseFloat(b []byte) (float64, error) {
	f, end, err := ReadFloat64OrNull(b, 0)
	if err != nil || end != len(b) || b[0] == 'n' {
		return 0, ErrBadNumber
	}
	return f, nil
}
