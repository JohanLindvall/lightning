package unstable

import (
	"encoding/base64"
	"unsafe"
)

// Batched scalar-array readers: each decodes a whole JSON array of numbers in
// one call, which is what lets runs of them go to the SIMD kernels. Semantics
// match the generated per-element loop exactly: a null root yields a nil slice
// (fixed arrays are left untouched), a null element a zero value, error
// identities and positions are the Read* readers' (which the elements the
// kernels leave go through), a nil *out is presized with CountArrayScalars just
// as slicePresize emitted, and a trailing comma is rejected.
//
// The generator routes a slice or fixed-size-array field here whenever the
// element is a bare float64/int/uint kind; other element types (float32, bool,
// strings, structs, ...) keep the generated loop.
//
// A slice reader replaces the slice's contents, keeping its backing array, as
// encoding/json documents ("Unmarshal resets the slice length to zero and then
// appends each element"). On an error *out holds the elements decoded so far.
// The bodies take and return the slice by value: appending through *out would
// reload and store its header for every element, since the compiler cannot prove
// that it does not alias data.
//
// Each slice reader has an ...Arena twin for the //lightning:arena decoders,
// which carves the fresh presized backing from a shared chunk instead of
// allocating per slice (see Arena); a nil arena allocates.

// intKind and uintKind are the integer element kinds the generic readers
// stencil over. rune and byte are covered as aliases of int32 and uint8.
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

// commaNumber returns the index of a number that follows a ',' at data[i], directly
// or after one space, and 0 otherwise. It is nextElement for nearly every element,
// without its call.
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
	// The SIMD decimal-run kernel takes over wherever an element starts with a
	// digit or a '-' (useFloatRun): it writes every following element of at most
	// 15 digits and no exponent — each one Clinger's exact fast path — and stops
	// at the first it does not convert, which the scalar reader then takes
	// (hold). run counts down to off on unproductive calls: 1 at first, 2 once
	// the kernel has taken something. An array it cannot help therefore costs
	// one call, while one it HAS helped survives two such elements in a row,
	// without which mesh_pretty's 20-digit "0.00…" normals sent 9,523 of one
	// array's 10,800 values to the scalar reader.
	run, hold := 0, false
	if useFloatRun {
		run = 1
	}
	if s == nil {
		// A fresh target. The kernel takes the array's first elements into a
		// stack buffer, and an array that closes there is allocated exactly,
		// with no presize count: for the short arrays that dominate documents
		// like marine_ik that was a second pass and a second call per array.
		// 32 slots keep the kernel's first block free of its capacity walk,
		// which it runs with fewer than 25 left. It needs 80 bytes from its
		// first block; nearer the end the call and the buffer would be wasted.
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

// DecodeIntSlice decodes a JSON array of integers at data[i] into *out. An
// element reads as ReadInt64OrNull reads it and is converted to T as the
// generated per-element code converted (wrapping, not saturating). A JSON null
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
	// The SIMD run kernel (useIntRun), driven as in decodeFloat64Slice: it takes
	// runs of at most 8 digits, and a sign, null, a fraction or a longer number
	// is the scalar reader's. tmp receives its values for the element kinds it
	// cannot write directly (narrower than 8 bytes). The spare capacity is also
	// the array's remaining length when the target was presized, which is what
	// intRunMinSlots gates on: a kernel with a per-call cost of its own (arm64's
	// classifies a 64-byte block) is not worth calling for the two-element
	// arrays of a schema like twitter_status's indices.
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

// DecodeFloat64Array decodes a JSON array of numbers at data[i] into the
// fixed-size array whose backing the caller passes as out (out = arr[:]). It
// mirrors the generated fixed-array decoder: the array is zeroed, up to
// len(out) elements are decoded, extras are skipped, a short JSON array leaves
// the tail zero, and a JSON null leaves the array untouched.
func DecodeFloat64Array(out []float64, data []byte, i int) (int, error) {
	// A coordinate point ([2]float64, [3]float64) is the whole array in one
	// call of the SIMD decimal-run kernel, closed at its ']': when it fills
	// every slot and closes the array, that is the answer. Anything else (a
	// shorter or longer array, an element the kernel hands back) starts again
	// below, where the kernel's partial writes are cleared.
	//
	// Only the kernel's VBMI body is used here: coordinates are 16- and
	// 17-digit numbers (canada, large-json), which only that body converts,
	// and on a two-slot array the AVX2 body's refusal cost a call per point —
	// canada +19%.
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

// decodeArray is the fixed-array loop, over the reader of one element.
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

// DecodeByteSlice decodes the JSON value at data[i] into *out with
// encoding/json's []byte semantics, which accept two shapes: a string value is
// base64 (StdEncoding, decoded with the same base64.Decode call the stdlib
// uses, so accepted inputs and error identities match), and an array is the
// numeric element form (each element parsed like any uint kind, overflow wrap
// included) shared with every other uint slice. null yields a nil slice. Like
// the other slice readers it replaces *out's contents, reusing its backing when
// the decoded bytes fit.
//
// On a decode error *out holds the prefix that did decode, the partial-progress
// semantics the readers here share — and here it is not merely a convention:
// reusing the backing means a failed base64 decode has already overwritten the
// caller's previous bytes, so leaving *out alone would report a stale length
// over rewritten data. encoding/json, which always decodes into a fresh buffer,
// leaves its target untouched instead; a caller that must keep the old value
// across a failed decode has to keep its own copy.
func DecodeByteSlice(out *[]byte, data []byte, i int) (int, error) {
	return DecodeByteSliceArena(out, data, i, nil)
}

// DecodeByteSliceArena is DecodeByteSlice with the numeric-array form's backing
// carved from a. The base64 form keeps a plain make: its length comes from the
// string body, not a presize count, and Decode fills every byte, so there is no
// zeroing to save.
func DecodeByteSliceArena(out *[]byte, data []byte, i int, a *Arena[byte]) (int, error) {
	if uint(i) >= uint(len(data)) || data[i] != '"' {
		// null, '[', or an error — all exactly the shared uint-slice reader.
		return DecodeUintSliceArena(out, data, i, a)
	}
	s, end, err := ReadStringNoCopyOrNull(data, i)
	if err != nil {
		return end, err
	}
	// A nil *out always goes through make so an empty base64 string yields the
	// non-nil empty slice encoding/json produces (null, not "", is what maps to
	// a nil slice).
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
