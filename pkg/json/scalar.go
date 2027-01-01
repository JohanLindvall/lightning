package json

import (
	"errors"

	"github.com/JohanLindvall/lightning/pkg/unstable"
)

var (
	// ErrExpectString reports a value that had to be a string token and was not.
	ErrExpectString = errors.New("json: expected a string")
	// ErrExpectBool reports a value that had to be true or false and was not.
	ErrExpectBool = errors.New("json: expected true or false")
)

// String decodes a JSON string token, quotes included, as the read functions return it.
// As with [UnescapeString], a token with no escapes yields a string that aliases raw, so
// keep raw unchanged while the result is in use; one with escapes yields a fresh string.
// Invalid UTF-8 passes through and an unpaired surrogate escape becomes U+FFFD.
//
// raw must be exactly the token, with no surrounding whitespace. Anything that does not
// start and end with a quote, null included, is ErrExpectString. A bad escape is
// ErrBadEscape or ErrBadUnicode.
func String(raw []byte) (string, error) {
	n := len(raw)
	if n < 2 || raw[0] != '"' || raw[n-1] != '"' {
		return "", ErrExpectString
	}
	// Short tokens are tested for a backslash with a few word loads instead of a call.
	// The whole token is tested, since the quotes cannot match and the loads need the
	// length. Each arm returns directly: setting a flag to test later is measurably
	// slower.
	if uint(n) < 33 {
		switch {
		case n < 4:
			// Shorter than the smallest window.
			if n == 2 {
				return "", nil
			}
			if raw[1] != '\\' {
				return unstable.UnsafeStr(raw[1:2]), nil
			}
		case n <= 8:
			if unstable.NoBackslash4(raw) {
				return unstable.UnsafeStr(raw[1 : n-1]), nil
			}
		case n <= 16:
			if unstable.NoBackslash8(raw) {
				return unstable.UnsafeStr(raw[1 : n-1]), nil
			}
		default:
			if unstable.NoBackslash8(raw) && unstable.NoBackslash16(raw) {
				return unstable.UnsafeStr(raw[1 : n-1]), nil
			}
		}
		// The tests covered every byte, so the token does hold a backslash.
		return unstable.UnescapeStringScan(raw[1 : n-1])
	}
	return UnescapeString(raw[1 : n-1])
}

// Bool reads the literal true or false. Anything else, including null, a quoted "true"
// and surrounding whitespace, is ErrExpectBool.
func Bool(raw []byte) (bool, error) {
	switch string(raw) {
	case "true":
		return true, nil
	case "false":
		return false, nil
	}
	return false, ErrExpectBool
}
