package unstable

import "unsafe"

// DecodeFloat64Points decodes the JSON array at data[i] of fixed-size numeric
// arrays — a ring of coordinate points, [][2]float64 or [][3]float64, the
// shape of every GeoJSON document (canada, large-json) — into *out. T must be
// an array of float64; the generator routes only [][N]float64 fields here.
//
// It is the generated decoder for such a slice, element for element (the
// same reset, the same first-append capacity hint and growth, each point
// through DecodeFloat64Array, the same errors and the same partial result on
// one), with one addition: where a point begins, the SIMD kernel's points
// walk (parseFloatPoints, the VBMI body) takes as many points as it can in
// one call, straight into the slice's spare slots. The generated form made a
// Go call, an append and a kernel call per point, and on canada those were a
// third of what was left once the numbers themselves were cheap. A point the
// walk does not take — a null, a point of the wrong length, a number it does
// not convert — is decoded here exactly as before, and the walk resumes after.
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
	// run counts down to off on unproductive calls of the walk, the batch slice
	// readers' rule (see decodeFloat64Slice): a ring it cannot take costs one
	// call, and a ring it has been taking survives a refusal at the first point
	// of a later call, which on canada, before the kernel refined its
	// Eisel-Lemire products, sent 8,573 of 55,563 points through the per-point
	// path. The point a productive call stopped at is decoded here.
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

// spareSlot returns s with room for an element, growing as the generated slice
// decoders do.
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
