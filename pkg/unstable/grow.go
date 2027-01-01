package unstable

// GrowSlice returns s with its capacity at least doubled, for a decode loop about to
// append past cap(s). Bare append grows by only about 1.25x above 256 elements, which
// allocates and copies far more in total.
func GrowSlice[T any](s []T) []T {
	n := max(2*cap(s), 4)
	t := make([]T, len(s), n)
	copy(t, s)
	return t
}

// GrowSliceEst is GrowSlice for a caller that knows its progress through the document: it
// has decoded len(s) elements between start, the array's '[', and i, in a document ending
// at end. Assuming the remaining bytes hold elements at the same density, the final count
// is about
//
//	len(s) * (end - start) / (i - start)
//
// This suits an array that spans the rest of the document. The estimate is padded by 1/8,
// since one element short costs another doubling, and clamped to [2*cap(s), 8*cap(s)]:
// the floor is GrowSlice's doubling, and the ceiling bounds the over-allocation when what
// follows is not elements. Without progress, or with end <= start, it is plain doubling.
func GrowSliceEst[T any](s []T, start, i, end int) []T {
	return growTo(s, estimateCap(len(s), cap(s), start, i, end, 4))
}

// estimateCap is the capacity estimate of GrowSliceEst and GrowSliceSpan. ceil is the
// clamp's ceiling as a multiple of its floor, which is max(2*cur, 4). The product is
// computed in uint64 because it can overflow an int64; should it wrap even so, the result
// is still clamped.
func estimateCap(length, cur, start, i, end, ceil int) int {
	lo := max(2*cur, 4)
	n := lo
	if length > 0 && i > start && end > start {
		est := uint64(length) * uint64(end-start) / uint64(i-start)
		est += est/8 + 1 // see GrowSliceEst
		est = min(est, uint64(lo)*uint64(ceil))
		if est > uint64(n) {
			n = int(est)
		}
	}
	return n
}

func growTo[T any](s []T, n int) []T {
	t := make([]T, len(s), n)
	copy(t, s)
	return t
}

// The thresholds under which GrowSliceSpan's scan pays for itself. It costs time in
// proportion to the array's remaining JSON and saves the allocation and copying of the
// doublings left.
//
//   - arrayScanMinElems: a short array has too few doublings left to save.
//   - arrayScanMin: a small backing cannot repay the scan's setup.
//   - arrayScanRatio: the JSON consumed may be at most this many times the backing filled.
//     Fat JSON costs more to scan than its small Go values save.
//
// Scanning every array is worse still: nested arrays each re-read the same bytes.
const (
	arrayScanMinElems = 32
	arrayScanMin      = 4 << 10
	arrayScanRatio    = 5
)

// ScanWorth reports whether GrowSliceSpan's scan is likely to pay for a slice of capacity
// elements of size bytes each, filled from consumed bytes of JSON. It is separate so that
// it inlines into the generated loop, where the answer is nearly always no.
func ScanWorth(capacity, size, consumed int) bool {
	got := uintptr(capacity) * uintptr(size)
	return capacity >= arrayScanMinElems && got >= arrayScanMin &&
		uintptr(consumed) <= arrayScanRatio*got
}

// GrowSliceSpan is GrowSliceEst for a nested slice, whose array ends well before the
// document does: it finds the array's own end by scanning. end is that index, or 0 while
// unknown; the caller passes the returned value back so that the scan runs once per
// array. ScanWorth decides whether to call this at all.
//
// With a measured end only the variance in element size is left as error, so the ceiling
// is looser: 64x the current capacity.
func GrowSliceSpan[T any](s []T, data []byte, start, i, end int) ([]T, int) {
	if end == 0 {
		end = arrayEndAt(data, i)
	}
	return growTo(s, estimateCap(len(s), cap(s), start, i, end, 32)), end
}

// arrayEndAt returns the index just past the ']' that closes the array i is inside, where
// i is at an element boundary: depth 1, outside every string. It scans forward from i, so
// it costs only what is left of the array. A malformed or truncated array yields
// len(data).
func arrayEndAt(data []byte, i int) int {
	if useSkipBlocks && (skipBlocksTakesTail && len(data) >= 64 || i+64 <= len(data)) {
		end, d, pe, pis := skipBlocks(data, i, 1, true)
		if end >= 0 {
			return end
		}
		if skipBlocksTakesTail {
			return len(data)
		}
		tail := i + ((len(data) - i) &^ 63)
		if end, err := skipContainerBlocks(data, tail, '[', d, pe, pis); err == nil {
			return end
		}
		return len(data)
	}
	if fastSkipAvail {
		if end, err := skipContainerBlocks(data, i, '[', 1, 0, 0); err == nil {
			return end
		}
		return len(data)
	}
	// No block scan on this architecture.
	for {
		i = SkipWS(data, i)
		if uint(i) >= uint(len(data)) {
			return len(data)
		}
		switch data[i] {
		case ']':
			return i + 1
		case ',':
			i++
			continue
		}
		end, err := SkipValue(data, i)
		if err != nil {
			return len(data)
		}
		i = end
	}
}
