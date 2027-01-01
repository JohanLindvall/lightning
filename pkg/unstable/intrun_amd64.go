//go:build amd64

package unstable

import "golang.org/x/sys/cpu"

// useIntRun gates parseIntRunAVX2, which needs AVX2 and BMI2 (SHRX, SHLX).
var useIntRun = cpu.X86.HasAVX2 && cpu.X86.HasBMI2

// parseIntRunAVX2 parses comma-separated integers of one to eight digits from data[i:]
// into out. It returns how many it wrote, where the scalar loop resumes, and whether the
// run ended at the array's ']', in which case p is that byte's index. See intrun_amd64.s.
//
//go:noescape
func parseIntRunAVX2(data []byte, i int, out []int64) (n, p, closed int)

func parseIntRun(data []byte, i int, out []int64) (n, p, closed int) {
	return parseIntRunAVX2(data, i, out)
}

// intRunMinSlots is the spare capacity below which the batch loops do not call
// parseIntRun.
const intRunMinSlots = 1
