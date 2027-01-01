//go:build amd64

package unstable

import "golang.org/x/sys/cpu"

// fastSkipAvail reports whether maskBlock has a SIMD implementation here. The scalar one
// is slower than the indexStructural skip.
var fastSkipAvail = useAVX2

// maskBlock returns the bitmaps of '"', '\\' and the container's own open and close
// brackets ('[' and ']' when isArray, else '{' and '}') in b[:64]. It requires AVX2. Only
// the Go block loop uses it, when skipBlocks is unavailable.
//
//go:noescape
func maskBlock(b []byte, isArray bool) (quote, bslash, open, close uint64)

// useSkipBlocks gates skipBlocks, the block scan as one assembly loop.
var useSkipBlocks = useAVX2 && cpu.X86.HasPCLMULQDQ && cpu.X86.HasBMI1 && cpu.X86.HasBMI2 && cpu.X86.HasPOPCNT

// skipBlocksTakesTail reports that skipBlocks also consumes the final < 64 bytes, so end
// < 0 means the input ran out. The buffer must hold at least 64 bytes: the AVX2 body
// rereads the last 64. The AVX-512 body needs no minimum but is held to the same rule so
// that both agree on malformed input, which the byte walk for shorter buffers reads
// differently (see TestSkipBackslashLengthCliff).
const skipBlocksTakesTail = true

// useSkipBlocks512 selects skipBlocksAVX512.
var useSkipBlocks512 = useSkipBlocks && cpu.X86.HasAVX512BW

// skipBlocks runs the balance scan over data[pos:], starting at the given depth inside
// the container ('[' and ']' when isArray, else '{' and '}'). It returns the index after
// the container's close in end, or -1 if the input ran out first. data must hold at least
// 64 bytes; see skipBlocksTakesTail.
//
// ndepth, prevEscaped and prevInString are written only when end < 0. To resume in a
// later buffer, a caller cuts data at the last full block, so that no tail is taken and
// they are the state at that cut.
//
// The assembly reads useSkipBlocks512 itself, because a Go wrapper with two calls would
// not inline.
//
//go:noescape
func skipBlocks(data []byte, pos, depth int, isArray bool) (end, ndepth int, prevEscaped, prevInString uint64)

// skipBlocksAVX512 is reached only by skipBlocks' tail jump; asmdecl checks the frame
// against this declaration.
//
//nolint:unused // called from assembly; see above
//go:noescape
func skipBlocksAVX512(data []byte, pos, depth int, isArray bool) (end, ndepth int, prevEscaped, prevInString uint64)
