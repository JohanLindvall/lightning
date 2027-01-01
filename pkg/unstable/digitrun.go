package unstable

import "math/bits"

// digitRun folds the run of decimal digits starting at data[i], which is a digit, and
// returns its value modulo 2^64 and the index just past the run. The value equals the
// scalar n*10+d chain bit for bit, wrap included, also after truncation to a narrower
// integer. The SWAR mask is exact only in its lowest flagged lane. A partial word is
// shifted so its digits fill the top lanes and the vacated ones read as leading zeros.
func digitRun(data []byte, i int) (uint64, int) {
	var n uint64
	for uint(i)+8 <= uint(len(data)) {
		d := load64(data, i) ^ swarZero
		m := ((d + swarSix) | d) & swarNib
		if m == 0 {
			n = n*100000000 + parse8Digits(d)
			i += 8
			continue
		}
		k := bits.TrailingZeros64(m) >> 3
		// k is 0 when a full word ended the run. The shift is then 64, which Go defines
		// as 0: do not mask the count, or the fold takes in the bytes that follow.
		return n*pow10u64[k] + parse8Digits(d<<(uint(8-k)*8)), i + k
	}
	for uint(i) < uint(len(data)) {
		d := data[i] - '0'
		if d > 9 {
			break
		}
		n = n*10 + uint64(d)
		i++
	}
	return n, i
}
