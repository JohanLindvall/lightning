package unstable

import "math/bits"

// ParseUint parses b, which must be exactly one integer token with no surrounding
// whitespace, as a uint64: an optional '+', then decimal digits, leading zeros allowed. A
// '-', a fraction, an exponent, any other byte, an empty input and a magnitude past
// uint64 are ErrBadNumber. b is not retained.
//
// Knowing the length up front, it folds the digits from the right in words of eight, with
// no overflow test up to 19 digits. The words overlap and together cover the token, so
// one digit test per word validates every byte.
func ParseUint(b []byte) (uint64, error) {
	i := 0
	if len(b) > 0 && b[0] == '+' {
		i = 1
	}
	end := len(b)
	nd := end - i
retry:
	if uint(nd-1) < 3 {
		// Too short for a four-byte load. Indexing b rather than reslicing it, with the
		// unsigned condition, leaves no bounds check; one would cost this leaf function a
		// stack frame.
		var n uint64
		for uint(i) < uint(len(b)) {
			d := uint64(b[i]) - '0'
			if d > 9 {
				return 0, ErrBadNumber
			}
			n *= 5 // two LEAs, not three; see readInteger
			n = d + n<<1
			i++
		}
		return n, nil
	}
	if uint(nd-4) < 5 {
		// The loads overlap when nd < 8, but the overlapping lanes hold the same bytes,
		// so the OR is exact.
		n, ok := foldDigitWord(((uint64(load32(b, i)) ^ uint64(swarZero32)) << (uint(8-nd) * 8)) |
			((uint64(load32(b, end-4)) ^ uint64(swarZero32)) << 32))
		if !ok {
			return 0, ErrBadNumber
		}
		return n, nil
	}
	if uint(nd-9) < 12 {
		lo, ok := foldDigitWord(load64(b, end-8) ^ swarZero)
		if !ok {
			return 0, ErrBadNumber
		}
		if nd <= 16 {
			hi, ok := foldDigitWord((load64(b, i) ^ swarZero) << (uint(16-nd) * 8))
			if !ok {
				return 0, ErrBadNumber
			}
			return hi*100000000 + lo, nil
		}
		mid, ok := foldDigitWord(load64(b, end-16) ^ swarZero)
		if !ok {
			return 0, ErrBadNumber
		}
		top, ok := foldDigitWord((load64(b, i) ^ swarZero) << (uint(24-nd) * 8))
		if !ok {
			return 0, ErrBadNumber
		}
		n := mid*100000000 + lo
		if nd < 20 {
			return top*10000000000000000 + n, nil
		}
		// Only 20 digits can overflow: the low 16 are exact and 17 to 19 digits fit.
		h, l := bits.Mul64(top, 10000000000000000)
		if h != 0 || l+n < l {
			return 0, ErrBadNumber
		}
		return l + n, nil
	}
	// Empty, or longer than 20 digits and so out of range unless it has leading zeros.
	// Skipping them shortens the token, so this retries at most once.
	if nd > 0 {
		for uint(i) < uint(len(b)) && b[i] == '0' {
			i++
		}
		if n := end - i; n != nd {
			nd = n
			if nd == 0 {
				return 0, nil // all zeros
			}
			goto retry
		}
	}
	return 0, ErrBadNumber
}

// ParseInt is ParseUint for an int64: an optional '-' or '+', then the digits. A
// magnitude outside int64 is ErrBadNumber.
//
// ParseUint's body is written out, and each case returns where it folds: a shared call or
// a common tail is measurably slower. Tokens of up to 16 digits need no range check.
func ParseInt(b []byte) (int64, error) {
	i, neg := 0, false
	if len(b) > 0 {
		if c := b[0]; c == '-' {
			neg, i = true, 1
		} else if c == '+' {
			i = 1
		}
	}
	end := len(b)
	nd := end - i
retry:
	if uint(nd-1) < 3 {
		var n uint64
		for uint(i) < uint(len(b)) {
			d := uint64(b[i]) - '0'
			if d > 9 {
				return 0, ErrBadNumber
			}
			n *= 5 // two LEAs, not three; see readInteger
			n = d + n<<1
			i++
		}
		return withSign(n, neg), nil
	}
	if uint(nd-4) < 5 {
		n, ok := foldDigitWord(((uint64(load32(b, i)) ^ uint64(swarZero32)) << (uint(8-nd) * 8)) |
			((uint64(load32(b, end-4)) ^ uint64(swarZero32)) << 32))
		if !ok {
			return 0, ErrBadNumber
		}
		return withSign(n, neg), nil
	}
	if uint(nd-9) < 12 {
		lo, ok := foldDigitWord(load64(b, end-8) ^ swarZero)
		if !ok {
			return 0, ErrBadNumber
		}
		if nd <= 16 {
			hi, ok := foldDigitWord((load64(b, i) ^ swarZero) << (uint(16-nd) * 8))
			if !ok {
				return 0, ErrBadNumber
			}
			return withSign(hi*100000000+lo, neg), nil
		}
		mid, ok := foldDigitWord(load64(b, end-16) ^ swarZero)
		if !ok {
			return 0, ErrBadNumber
		}
		top, ok := foldDigitWord((load64(b, i) ^ swarZero) << (uint(24-nd) * 8))
		if !ok {
			return 0, ErrBadNumber
		}
		n := mid*100000000 + lo
		if nd < 20 {
			n += top * 10000000000000000
		} else {
			h, l := bits.Mul64(top, 10000000000000000)
			if h != 0 || l+n < l {
				return 0, ErrBadNumber
			}
			n = l + n
		}
		// int64(1<<63) is MinInt64, whose negation is itself, so withSign is exact at
		// both ends.
		if n > 1<<63 || (n == 1<<63 && !neg) {
			return 0, ErrBadNumber
		}
		return withSign(n, neg), nil
	}
	if nd > 0 {
		for uint(i) < uint(len(b)) && b[i] == '0' {
			i++
		}
		if n := end - i; n != nd {
			nd = n
			if nd == 0 {
				return 0, nil
			}
			goto retry
		}
	}
	return 0, ErrBadNumber
}

// withSign applies a parsed sign. The branch compiles to a conditional move.
func withSign(n uint64, neg bool) int64 {
	v := int64(n)
	if neg {
		v = -v
	}
	return v
}

// foldDigitWord folds the eight digit values of d, lane 0 the most significant, or
// reports false if any lane is not a digit. It must stay inlinable.
func foldDigitWord(d uint64) (uint64, bool) {
	if ((d+swarSix)|d)&swarNib != 0 {
		return 0, false
	}
	return parse8Digits(d), true
}

// swarZero32 is swarZero's four-lane form.
const swarZero32 = uint32(0x01010101) * '0'
