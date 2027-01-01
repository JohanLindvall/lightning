package unstable

import "sync"

// An escaped string aliases the buffer it was decoded into (decodeEscaped), so that
// buffer is a result, not scratch. escapeScratch carves it from a pooled chunk to save an
// allocation per string. Carves have exact capacity and are never reused, so they differ
// from a make'd buffer only in how much memory one surviving string keeps alive. That
// must stay bounded, since callers use the copying readers to avoid holding on to the
// document:
//
//   - a chunk is at most escapeChunkMax, and at most the length of the document that needed
//     it (but at least escapeChunkMin), so a small document never creates a large chunk;
//   - a body over escapeMaxCarve gets its own make, which also bounds a chunk's wasted tail.
//
// sync.Pool rather than a package variable: Get makes the chunk exclusive to one carve.
const (
	escapeChunkMin = 1 << 10
	escapeChunkMax = 16 << 10
	escapeMaxCarve = 4096
)

type escapeBump struct{ buf []byte }

var escapeBumpPool = sync.Pool{New: func() any { return new(escapeBump) }}

// escapeScratch returns an empty buffer with capacity exactly n for a body of the
// document data, with the chunk it came from (nil when the buffer is its own allocation)
// and its offset there. The caller must pass both to escapeRelease with the number of
// bytes written, so that the unused rest of the carve goes back to the chunk.
func escapeScratch(data []byte, n int) (buf []byte, chunk *escapeBump, off int) {
	if n > escapeMaxCarve {
		return make([]byte, 0, n), nil, 0
	}
	a := escapeBumpPool.Get().(*escapeBump)
	if cap(a.buf)-len(a.buf) < n {
		sz := len(data)
		if sz > escapeChunkMax {
			sz = escapeChunkMax
		} else if sz < escapeChunkMin {
			sz = escapeChunkMin
		}
		if sz < n {
			sz = n
		}
		a.buf = make([]byte, 0, sz)
	}
	off = len(a.buf)
	a.buf = a.buf[:off+n]
	return a.buf[off : off : off+n], a, off
}

// escapeRelease returns a's chunk to the pool, keeping only the used bytes of the carve.
// used exceeds n when truncated input outgrew the estimate and moved to the heap.
func escapeRelease(a *escapeBump, off, n, used int) {
	if a == nil {
		return
	}
	if used > n {
		used = n
	}
	a.buf = a.buf[:off+used]
	escapeBumpPool.Put(a)
}
