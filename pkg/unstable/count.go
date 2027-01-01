package unstable

import "bytes"

// countSampleCap bounds how many elements CountArrayElements walks before it
// extrapolates.
const countSampleCap = 64

// CountArrayElements returns the number of elements in the JSON array at data[i], as a
// hint for presizing a slice. It returns 0 for an empty, truncated or malformed array,
// and estimates the count of a long one; a wrong count mis-sizes the slice but never
// misdecodes.
func CountArrayElements(data []byte, i int) int {
	if uint(i) >= uint(len(data)) || data[i] != '[' {
		return 0
	}
	open := i
	i = SkipWS(data, i+1)
	if uint(i) >= uint(len(data)) || data[i] == ']' {
		return 0
	}
	n := 1
	for {
		end, err := SkipValue(data, i)
		if err != nil {
			return 0
		}
		i = SkipWS(data, end)
		if uint(i) >= uint(len(data)) {
			return 0
		}
		switch data[i] {
		case ']':
			return n
		case ',':
			n++
			i = SkipWS(data, i+1)
			if uint(i) >= uint(len(data)) {
				return 0
			}
			if n == countSampleCap {
				// Extrapolate from the bytes the sample spans. The first ']' is at or
				// before the array's close, which is good enough for a hint, except when
				// the elements are arrays themselves: it then ends only the next element,
				// so find the array's own close.
				end := i + bytes.IndexByte(data[i:], ']')
				if data[i] == '[' {
					end = arrayEndAt(data, i) - 1
				}
				if end < i {
					return n
				}
				span := end - open
				sampled := i - open // bytes covering n elements
				est := n * span / sampled
				est += est/8 + 1 // one short costs a regrowth; see GrowSliceEst
				// n elements take at least 2n-1 bytes, so a legal array of this span
				// holds at most span/2. The bound keeps the allocation a crafted document
				// can cause to what an honest one of the same size would; it does not
				// make the estimate accurate.
				if lim := span / 2; est > lim {
					est = lim
				}
				return est
			}
		default:
			return 0
		}
	}
}

// CountArrayScalars counts the elements of the JSON array at data[i], whose elements must
// be of a type that holds no comma or bracket, as the generator vouches. It returns 0 for
// an empty array. The count is a hint: on malformed input it may be wrong, but it never
// exceeds what the array's bytes could hold.
func CountArrayScalars(data []byte, i int) int {
	// The blank-span test and the clamp live in countKernel so that this inlines. The
	// clamp matters because a []time.Time's quoted values can hold any number of commas,
	// and the count becomes a make() capacity.
	_, n := countKernel(data, i+1, ',', true)
	return n
}

// countBeforeClose returns the offset from i of the first ']' in data[i:], or -1, and the
// number of c bytes before it.
func countBeforeClose(data []byte, i int, c byte) (rb, n int) {
	return countKernel(data, i, c, false)
}

// CountArrayObjects counts the elements of the JSON array at data[i], whose elements must
// be flat objects with no nested container, as the generator vouches: the count is the
// number of '{' before the first ']'. It returns 0 for an empty array. Strings may hold
// brackets, so the count is only a hint; a wrong one mis-sizes a slice but never
// misdecodes.
func CountArrayObjects(data []byte, i int) int {
	if uint(i) >= uint(len(data)) {
		return 0
	}
	rb, n := countBeforeClose(data, i+1, '{')
	if rb < 0 {
		return 0
	}
	// n objects take at least 3n-1 bytes. Without the clamp, braces inside a string value
	// would inflate the count, and so the allocation, far beyond the input's size.
	if lim := (rb + 1) / 3; n > lim {
		n = lim
	}
	return n
}
