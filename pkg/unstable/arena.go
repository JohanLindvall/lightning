package unstable

import (
	"unsafe"

	"github.com/JohanLindvall/arena"
)

// Arena is the chunk-backed store the Decode*SliceArena readers carve slice backings
// from. A //lightning:arena decoder declares one per element type per UnmarshalJSON call.
// It is aliased here so generated code names only this package.
//
// A chunk lives as long as any result slice references it, so one surviving small slice
// keeps a whole chunk reachable. Callers that retain a few small slices out of a large
// decode should not opt in.
//
// Never call Reset: the readers rely on a carved region being zeroed, up to its capacity,
// and never handed out twice.
type Arena[T any] = arena.Arena[T]

const (
	// arenaChunkBytes is the size of each chunk: many small carves, but modest pinning
	// and waste. The arena package's own default is larger, hence NewArena.
	arenaChunkBytes = 4096
	// arenaMaxCarve is the largest backing, in bytes, carved from a chunk; a bigger one
	// gets its own make. It also bounds the tail a chunk abandons when a carve does not
	// fit.
	arenaMaxCarve = 512
)

// NewArena returns an Arena with arenaChunkBytes chunks, by value so that the generated
// arena struct holds it inline.
func NewArena[T any]() Arena[T] { return arena.Make[T](arenaChunkBytes) }

// newSlice returns a length-0, capacity-n []T (nil for n == 0), carved from a, or freshly
// allocated when a is nil or the backing is over arenaMaxCarve. A carved region is
// exclusive and its capacity exact, so an append past it reallocates instead of
// clobbering a neighbour.
func newSlice[T any](a *Arena[T], n int) []T {
	var zero T
	if n == 0 {
		return nil
	}
	if a == nil || n*int(unsafe.Sizeof(zero)) > arenaMaxCarve {
		return make([]T, 0, n)
	}
	return a.Reserve(n)
}
