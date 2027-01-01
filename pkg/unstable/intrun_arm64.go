//go:build arm64

package unstable

import "golang.org/x/sys/cpu"

// useIntRun gates parseIntRunNEON on DotProd, for its UDOT. A var so that tests can turn
// the kernel off.
var useIntRun = cpu.ARM64.HasASIMDDP

// parseIntRunNEON parses comma-separated integers of one to eight digits from data[i:]
// into out. It returns how many it wrote, where the scalar loop resumes, and whether the
// run ended at the array's ']', in which case p is that byte's index. See intrun_arm64.s.
//
//go:noescape
func parseIntRunNEON(data []byte, i int, out []int64) (n, p, closed int)

func parseIntRun(data []byte, i int, out []int64) (n, p, closed int) {
	return parseIntRunNEON(data, i, out)
}

// intRunShuffleNEON holds parseIntRunNEON's TBL controls: entry s*8+L, L in 1..8, is for
// an L-digit number at offset s of the 64-byte block. It lays the zero-padded number's
// eight digits out three, three and two to a word (bytes 0-2, 4-6, 8-9) for the UDOT's
// byte weights. Every other byte is 0x80, which a four-register TBL reads as zero.
var intRunShuffleNEON [64 * 8][16]byte

func init() {
	pos := [8]int{0, 1, 2, 4, 5, 6, 8, 9}
	for s := 0; s < 64; s++ {
		for l := 1; l <= 8 && s+l <= 64; l++ {
			m := &intRunShuffleNEON[s*8+l]
			for t := range m {
				m[t] = 0x80
			}
			for t := 0; t < l; t++ {
				m[pos[8-l+t]] = byte(s + t)
			}
		}
	}
}

// intRunMinSlots is the spare capacity below which the batch loops do not call
// parseIntRun: the kernel classifies a whole 64-byte block before it stores anything,
// which does not pay for fewer elements.
const intRunMinSlots = 4
