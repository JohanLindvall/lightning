//go:build arm64

package unstable

// fastSkipAvail is always true: NEON is in the arm64 baseline.
const fastSkipAvail = true

// maskBlock returns the bitmaps of '"', '\\' and the container's own open and close
// brackets ('[' and ']' when isArray, else '{' and '}') in b[:64].
//
//go:noescape
func maskBlock(b []byte, isArray bool) (quote, bslash, open, close uint64)

// useSkipBlocks gates skipBlocks, the block scan as one assembly loop. A var so that
// tests can force the Go maskBlock loop.
//
// The loop stays NEON on SVE2 cores: it needs a 64-bit mask per class in general
// registers, and SVE has no cheap predicate-to-register move before SVE2.1's PMOV.
var useSkipBlocks = true

// skipBlocks runs the balance scan over data[pos:]; see the amd64 declaration for the
// contract. ndepth, prevEscaped and prevInString are written only when end < 0.
//
//go:noescape
func skipBlocks(data []byte, pos, depth int, isArray bool) (end, ndepth int, prevEscaped, prevInString uint64)

// skipBlocksTakesTail reports that skipBlocks also consumes the final < 64 bytes,
// rereading the buffer's last 64, so end < 0 means the input ran out. The buffer must
// hold at least 64 bytes.
const skipBlocksTakesTail = true
