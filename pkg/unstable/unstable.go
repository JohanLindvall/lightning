// Package unstable provides the JSON scanning primitives that generated decoders and the
// pkg/json toolkit call into.
//
// It is NOT a stable API. It is exported only because generated *_unmarshal.go files,
// which live in other modules, must import it; anything in it may change or be removed in
// any release. Do not import it directly.
package unstable

import (
	"errors"
	"strconv"
	"unsafe"
)

// Errors returned by the scanner and by generated decoders.
var (
	ErrInvalidJSON  = errors.New("json: invalid JSON")
	ErrTruncated    = errors.New("json: truncated JSON")
	ErrBadEscape    = errors.New("json: invalid string escape")
	ErrBadUnicode   = errors.New("json: invalid unicode escape")
	ErrBadNumber    = errors.New("json: invalid number")
	ErrExpectColon  = errors.New("json: expected ':'")
	ErrExpectObject = errors.New("json: expected '{'")
	ErrExpectArray  = errors.New("json: expected '['")
	ErrBadTime      = errors.New("json: invalid time")
	ErrKeyNotFound  = errors.New("json: key path not found")
	ErrMaxDepth     = errors.New("json: exceeded max depth")
	ErrUnknownKey   = errors.New("json: unknown object key")
)

// UnknownKeyError is what a decoder generated under //lightning:strict returns for a
// member that no field matches. It names the key and matches ErrUnknownKey under
// errors.Is.
type UnknownKeyError struct{ Key string }

func (e *UnknownKeyError) Error() string { return "json: unknown object key " + strconv.Quote(e.Key) }

// Is reports whether target is ErrUnknownKey.
func (e *UnknownKeyError) Is(target error) bool { return target == ErrUnknownKey }

// MaxDepth bounds how deeply nested a value may be before the walkers give up with
// ErrMaxDepth. Some of them recurse once per level, and a Go stack overflow is fatal:
// recover cannot catch it. The limit matches encoding/json's.
const MaxDepth = 10000

// UnsafeStr returns a string that aliases b, so the caller must keep b unchanged while
// the result is in use.
func UnsafeStr(b []byte) string { return unsafeStr(b) }

// ExpectNull consumes the literal null at data[i], or returns i and ErrInvalidJSON.
func ExpectNull(data []byte, i int) (int, error) {
	if i+4 > len(data) || string(data[i:i+4]) != "null" {
		return i, ErrInvalidJSON
	}
	return i + 4, nil
}

// unsafeStr aliases b as a string. Unlike unsafe.String, which checks the length at every
// call, it reinterprets the slice header, whose first two words are a string header.
func unsafeStr(b []byte) string {
	return *(*string)(unsafe.Pointer(&b))
}

// SameBuffer reports whether a and b start at the same address, which is how the pkg/json
// rewriters recognize an in-place call (out passed as in[:0]). False does not prove them
// separate: a slice into the middle of the other reports false.
func SameBuffer(a, b []byte) bool {
	return cap(a) > 0 && cap(b) > 0 && &a[:1][0] == &b[:1][0]
}
