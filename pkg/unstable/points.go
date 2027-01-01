package unstable

import "unsafe"

// DecodeFloat64Points decodes the JSON array at data[i] of fixed-size numeric arrays into
// *out. T must be an array of float64.
//
// Its results, errors, partial results and slice growth are those of the generated
// decoder for such a slice, with one addition: the SIMD walk (parseFloatPoints) writes as
// many points as it can into the slice's spare capacity. A point it declines is decoded
// here, and the walk resumes after it.
func DecodeFloat64Points[T any](out *[]T, data []byte, i int) (int, error) {
	var zero T
	n := int(unsafe.Sizeof(zero) / 8)
	if uint(i) >= uint(len(data)) || data[i] != '[' {
		end, err := notOpen(data, i, ErrExpectArray)
		if err == nil {
			*out = nil
		}
		return end, err
	}
	if len(*out) != 0 {
		*out = (*out)[:0]
	}
	i, closed, err := firstElement(data, i+1)
	if closed || err != nil {
		return i, err
	}
	// run is a strike counter: an array the walk cannot take costs one call, and after a
	// productive call one refusal is forgiven.
	run := 0
	if useFloatRunLong {
		run = 1
	}
	for {
		s := spareSlot(*out)
		if run != 0 && data[i] == '[' {
			flat := unsafe.Slice((*float64)(unsafe.Pointer(unsafe.SliceData(s))), cap(s)*n)[len(s)*n:]
			np, p, closed := parseFloatPoints(data, i, flat, n)
			s = s[:len(s)+np]
			*out = s
			if closed != 0 {
				return p + 1, nil
			}
			run--
			if np > 0 {
				run = 2
				if i, err = afterComma(data, p); err != nil {
					return i, err
				}
			}
		}
		s = append(spareSlot(s), zero)
		*out = s
		elem := unsafe.Slice((*float64)(unsafe.Pointer(&s[len(s)-1])), n)
		end, err := DecodeFloat64Array(elem, data, i)
		if err != nil {
			return end, err
		}
		if i, closed, err = nextElement(data, end); closed || err != nil {
			return i, err
		}
	}
}

// spareSlot returns s with room for an element, growing as the generated slice decoders
// do.
func spareSlot[T any](s []T) []T {
	if s == nil {
		var zero T
		return make([]T, 0, max(4, 256/max(1, int(unsafe.Sizeof(zero)))))
	}
	if len(s) == cap(s) {
		return GrowSlice(s)
	}
	return s
}
