package unstable

import (
	"encoding/base64"
	"unsafe"
)

// Batched scalar-array readers: each decodes a whole JSON array of numbers in one call,
// so that runs of them can go to the SIMD kernels. The generator routes a slice or
// fixed-size array here when its element is a bare float64, int or uint kind.
//
// Semantics match the generated per-element loop: a null root yields a nil slice (fixed
// arrays are left untouched), a null element a zero value, errors and their positions are
// the Read* readers', and a trailing comma is rejected.
//
// A slice reader replaces the slice's contents, keeping its backing array, as
// encoding/json does. On an error inside the array *out holds the elements decoded so
// far. The bodies take and return the slice by value: the compiler cannot prove that *out
// does not alias data, so appending through it would reload and store the header for
// every element.
//
// Each slice reader has an ...Arena twin that carves a fresh backing from a shared chunk
// (see Arena); a nil arena allocates.

type intKind interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64
}

type uintKind interface {
	~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}

// notOpen settles a value at data[i] that does not open the container the
// caller wants: null is accepted, and anything else is want (or ErrTruncated).
func notOpen(data []byte, i int, want error) (int, error) {
	if uint(i) >= uint(len(data)) {
		return i, ErrTruncated
	}
	if data[i] == 'n' {
		return ExpectNull(data, i)
	}
	return i, want
}

// firstElement steps to an array's first element from just past its '[', or
// past the ']' of an empty array (closed).
func firstElement(data []byte, i int) (next int, closed bool, err error) {
	i = SkipWS(data, i)
	if uint(i) >= uint(len(data)) {
		return i, false, ErrTruncated
	}
	if data[i] == ']' {
		return i + 1, true, nil
	}
	return i, false, nil
}

// nextElement steps from the end of an array element past the ',' to the next
// one, or past the closing ']' (closed).
func nextElement(data []byte, i int) (next int, closed bool, err error) {
	i = SkipWS(data, i)
	if uint(i) >= uint(len(data)) {
		return i, false, ErrTruncated
	}
	if data[i] == ']' {
		return i + 1, true, nil
	}
	if data[i] != ',' {
		return i, false, ErrInvalidJSON
	}
	i, err = afterComma(data, i+1)
	return i, false, err
}

// afterComma steps to the element that must follow a comma.
func afterComma(data []byte, i int) (int, error) {
	i, closed, err := firstElement(data, i)
	if closed {
		return i - 1, ErrInvalidJSON // trailing comma
	}
	return i, err
}

// commaNumber returns the index of a number that follows a ',' at data[i], directly or
// after one space, and 0 otherwise. It saves nearly every element the nextElement call.
func commaNumber(data []byte, i int) int {
	if uint(i+2) < uint(len(data)) && data[i] == ',' {
		i++
		if data[i] == ' ' {
			i++
		}
		if data[i]-'0' <= 9 || data[i] == '-' {
			return i
		}
	}
	return 0
}

// DecodeFloat64Slice decodes a JSON array of numbers at data[i] into *out,
// returning the index just past the closing ']'. A JSON null sets *out to nil;
// a null element decodes as 0.
func DecodeFloat64Slice(out *[]float64, data []byte, i int) (int, error) {
	return DecodeFloat64SliceArena(out, data, i, nil)
}

// DecodeFloat64SliceArena is DecodeFloat64Slice with a fresh backing carved
// from a.
func DecodeFloat64SliceArena(out *[]float64, data []byte, i int, a *Arena[float64]) (end int, err error) {
	*out, end, err = decodeFloat64Slice(*out, data, i, a)
	return end, err
}

func decodeFloat64Slice(s []float64, data []byte, i int, a *Arena[float64]) ([]float64, int, error) {
	if uint(i) >= uint(len(data)) || data[i] != '[' {
		end, err := notOpen(data, i, ErrExpectArray)
		if err == nil {
			s = nil
		}
		return s, end, err
	}
	s = s[:0]
	open := i
	i, closed, err := firstElement(data, i+1)
	if closed || err != nil {
		return s, i, err
	}
	// The SIMD kernel (useFloatRun) takes over wherever an element starts with a digit or
	// a '-', and stops at the first element it does not convert, which the scalar reader
	// then takes (hold). run counts down to off on unproductive calls: 1 at first, 2 once
	// the kernel has taken something, so an array it cannot help costs one call, and one
	// it has helped survives two such elements in a row.
	run, hold := 0, false
	if useFloatRun {
		run = 1
	}
	if s == nil {
		// A fresh target. The kernel takes the first elements into a stack buffer, and an
		// array that closes there is allocated exactly, without a presize count. The
		// kernel converts nothing with fewer than 80 bytes left.
		if run != 0 && uint(i)+80 <= uint(len(data)) && (data[i]-'0' <= 9 || data[i] == '-') {
			var buf [32]float64
			n, p, closed := parseFloatRun(data, i, buf[:])
			if closed != 0 {
				return append(newSlice(a, n), buf[:n]...), p + 1, nil
			}
			run = 0
			if n > 0 {
				s = append(newSlice(a, max(n, CountArrayScalars(data, open))), buf[:n]...)
				run, hold = 2, n < len(buf)
				if i, err = afterComma(data, p); err != nil {
					return s, i, err
				}
			}
		}
		if s == nil {
			s = newSlice(a, CountArrayScalars(data, open))
		}
	}
	for {
		if run != 0 && !hold && (data[i]-'0' <= 9 || data[i] == '-') && cap(s) > len(s) {
			n, p, closed := parseFloatRun(data, i, s[len(s):cap(s)])
			s = s[:len(s)+n]
			if closed != 0 {
				return s, p + 1, nil
			}
			run--
			if n > 0 {
				run = 2
				if i, err = afterComma(data, p); err != nil {
					return s, i, err
				}
			}
		}
		hold = false
		f, end, err := ReadFloat64OrNull(data, i)
		if err != nil {
			return s, end, err
		}
		s = append(s, f)
		if next := commaNumber(data, end); next != 0 {
			i = next
		} else if i, closed, err = nextElement(data, end); closed || err != nil {
			return s, i, err
		}
	}
}

// DecodeIntSlice decodes a JSON array of integers at data[i] into *out. An element reads
// as ReadInt64OrNull reads it and is converted to T, wrapping on overflow. A JSON null
// sets *out to nil; a null element decodes as 0.
func DecodeIntSlice[T intKind](out *[]T, data []byte, i int) (int, error) {
	return DecodeIntSliceArena(out, data, i, nil)
}

// DecodeIntSliceArena is DecodeIntSlice with a fresh backing carved from a.
func DecodeIntSliceArena[T intKind](out *[]T, data []byte, i int, a *Arena[T]) (end int, err error) {
	*out, end, err = decodeIntegerSlice(*out, data, i, a)
	return end, err
}

// DecodeUintSlice is DecodeIntSlice for the unsigned kinds, whose elements read
// as ReadUint64OrNull reads them.
func DecodeUintSlice[T uintKind](out *[]T, data []byte, i int) (int, error) {
	return DecodeUintSliceArena(out, data, i, nil)
}

// DecodeUintSliceArena is DecodeUintSlice with a fresh backing carved from a.
func DecodeUintSliceArena[T uintKind](out *[]T, data []byte, i int, a *Arena[T]) (end int, err error) {
	*out, end, err = decodeIntegerSlice(*out, data, i, a)
	return end, err
}

func decodeIntegerSlice[T intKind | uintKind](s []T, data []byte, i int, a *Arena[T]) ([]T, int, error) {
	if uint(i) >= uint(len(data)) || data[i] != '[' {
		end, err := notOpen(data, i, ErrExpectArray)
		if err == nil {
			s = nil
		}
		return s, end, err
	}
	s = s[:0]
	if s == nil {
		s = newSlice(a, CountArrayScalars(data, i))
	}
	i, closed, err := firstElement(data, i+1)
	if closed || err != nil {
		return s, i, err
	}
	// The SIMD kernel (useIntRun), driven as in decodeFloat64Slice, takes runs of
	// unsigned integers of at most 8 digits. tmp receives its values for elements
	// narrower than the 8 bytes it writes. The spare capacity is the remaining length of
	// a presized array, so intRunMinSlots keeps arrays too short to repay the call away
	// from the kernel.
	run := 0
	if useIntRun {
		run = 1
	}
	var tmp [32]int64
	for {
		if run != 0 && data[i]-'0' <= 9 && cap(s)-len(s) >= intRunMinSlots {
			var n, p, closed int
			if unsafe.Sizeof(T(0)) == 8 {
				dst := unsafe.Slice((*int64)(unsafe.Pointer(unsafe.SliceData(s))), cap(s))[len(s):]
				n, p, closed = parseIntRun(data, i, dst)
				s = s[:len(s)+n]
			} else {
				n, p, closed = parseIntRun(data, i, tmp[:])
				for _, v := range tmp[:n] {
					s = append(s, T(v))
				}
			}
			if closed != 0 {
				return s, p + 1, nil
			}
			run--
			if n > 0 {
				run = 2
				if i, err = afterComma(data, p); err != nil {
					return s, i, err
				}
			}
		}
		if signed := ^T(0) < 0; !signed && data[i] == '-' {
			return s, i, ErrBadNumber
		}
		n, end, err := ReadInt64OrNull(data, i)
		if err != nil {
			return s, end, err
		}
		s = append(s, T(n))
		if next := commaNumber(data, end); next != 0 {
			i = next
		} else if i, closed, err = nextElement(data, end); closed || err != nil {
			return s, i, err
		}
	}
}

// DecodeFloat64Array decodes a JSON array of numbers at data[i] into the fixed-size array
// backing out (out = arr[:]). The array is zeroed and up to len(out) elements are
// decoded; extras are skipped, a short JSON array leaves the tail zero, and a JSON null
// leaves the array untouched.
func DecodeFloat64Array(out []float64, data []byte, i int) (int, error) {
	// One kernel call usually decodes a whole coordinate point. If it does not fill every
	// slot and close the array, decodeArray starts again, clearing its partial writes.
	if useFloatRunLong && len(out) > 0 && uint(i) < uint(len(data)) && data[i] == '[' {
		if n, p, closed := parseFloatRunV(data, i+1, out); closed != 0 && n == len(out) {
			return p + 1, nil
		}
	}
	return decodeArray(out, data, i, ReadFloat64OrNull)
}

// DecodeIntArray is DecodeFloat64Array for the integer kinds, whose elements
// read as DecodeIntSlice's do.
func DecodeIntArray[T intKind](out []T, data []byte, i int) (int, error) {
	return decodeArray(out, data, i, func(data []byte, i int) (T, int, error) {
		n, end, err := ReadInt64OrNull(data, i)
		return T(n), end, err
	})
}

// DecodeUintArray is DecodeIntArray for the unsigned kinds.
func DecodeUintArray[T uintKind](out []T, data []byte, i int) (int, error) {
	return decodeArray(out, data, i, func(data []byte, i int) (T, int, error) {
		n, end, err := ReadUint64OrNull(data, i)
		return T(n), end, err
	})
}

// decodeArray is the fixed-array loop over read, which reads one element.
func decodeArray[T any](out []T, data []byte, i int, read func([]byte, int) (T, int, error)) (int, error) {
	if uint(i) >= uint(len(data)) || data[i] != '[' {
		return notOpen(data, i, ErrExpectArray)
	}
	clear(out)
	i, closed, err := firstElement(data, i+1)
	for idx := 0; !closed && err == nil; idx++ {
		var end int
		if idx < len(out) {
			var v T
			if v, end, err = read(data, i); err == nil {
				out[idx] = v
			}
		} else {
			end, err = SkipValue(data, i)
		}
		if err != nil {
			return end, err
		}
		if next := commaNumber(data, end); next != 0 {
			i = next
		} else {
			i, closed, err = nextElement(data, end)
		}
	}
	return i, err
}

// DecodeByteSlice decodes the JSON value at data[i] into *out with encoding/json's []byte
// semantics: a string is base64 (StdEncoding, with the same errors), an array is numeric,
// read as DecodeUintSlice reads it, and null yields a nil slice. It replaces *out's
// contents, reusing its backing when the decoded bytes fit.
//
// On a base64 error *out holds the prefix that did decode, where encoding/json leaves its
// target untouched: the reused backing has already been overwritten, so a caller that
// needs the old value across a failed decode must keep its own copy.
func DecodeByteSlice(out *[]byte, data []byte, i int) (int, error) {
	return DecodeByteSliceArena(out, data, i, nil)
}

// DecodeByteSliceArena is DecodeByteSlice with the numeric form's fresh backing carved
// from a. The base64 form always uses make.
func DecodeByteSliceArena(out *[]byte, data []byte, i int, a *Arena[byte]) (int, error) {
	if uint(i) >= uint(len(data)) || data[i] != '"' {
		return DecodeUintSliceArena(out, data, i, a)
	}
	s, end, err := ReadStringNoCopyOrNull(data, i)
	if err != nil {
		return end, err
	}
	// A nil *out always goes through make: "" must yield a non-nil empty slice, as in
	// encoding/json.
	b := *out
	if need := base64.StdEncoding.DecodedLen(len(s)); b == nil || cap(b) < need {
		b = make([]byte, need)
	} else {
		b = b[:need]
	}
	n, derr := base64.StdEncoding.Decode(b, unsafeBytes(s))
	*out = b[:n]
	return end, derr
}
