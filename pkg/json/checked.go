package json

import (
	"errors"

	"github.com/JohanLindvall/lightning/pkg/unstable"
)

// ErrValueCount reports that a checked edit was given fewer raw values than keys or
// paths. The unchecked forms ignore the surplus keys.
var ErrValueCount = errors.New("json: fewer raw values than keys")

// ErrUnsafeKey reports that a checked edit was given a key or path element containing
// '"', '\\' or a control byte. Created keys are written raw between two quotes, so a key
// such as x":1,"role would inject a member. The result would still be well-formed, so
// keys are checked before the edit.
var ErrUnsafeKey = errors.New("json: key needs escaping")

func allValid(in []byte, rawVal [][]byte) bool {
	if !Valid(in) {
		return false
	}
	for _, v := range rawVal {
		if !Valid(v) {
			return false
		}
	}
	return true
}

// keysSafe reports whether every key can be written raw between two quotes. UTF-8
// well-formedness is not checked, as in Valid.
func keysSafe(keys []string) bool {
	for _, k := range keys {
		if unstable.IndexEscape([]byte(k)) != len(k) {
			return false
		}
	}
	return true
}

// pathsSafe is keysSafe over every path element: created intermediate keys are written
// raw too.
func pathsSafe(paths [][]string) bool {
	for _, p := range paths {
		if !keysSafe(p) {
			return false
		}
	}
	return true
}

// SetChecked is [Set] for untrusted input: it validates its arguments and the result. It
// returns ErrInvalidJSON if in or rawVal is not one well-formed JSON value or if the
// result is malformed, and [ErrUnsafeKey] if a key would need escaping. On error the
// returned slice is nil.
func SetChecked(in, out, rawVal []byte, keys []string) ([]byte, error) {
	if !keysSafe(keys) {
		return nil, ErrUnsafeKey
	}
	if !Valid(in) || !Valid(rawVal) {
		return nil, ErrInvalidJSON
	}
	return validated(Set(in, out, rawVal, keys))
}

// SetManyChecked is [SetMany] for untrusted input: it validates its arguments and the
// result. It returns ErrInvalidJSON if in, any rawVal[i] or the result is not well-formed
// JSON, [ErrValueCount] if rawVal has fewer entries than keys, and [ErrUnsafeKey] if a
// key would need escaping. On error the returned slice is nil.
func SetManyChecked(in, out []byte, rawVal [][]byte, keys []string) ([]byte, error) {
	if len(rawVal) < len(keys) {
		return nil, ErrValueCount
	}
	if !keysSafe(keys) {
		return nil, ErrUnsafeKey
	}
	if !allValid(in, rawVal) {
		return nil, ErrInvalidJSON
	}
	return validated(SetMany(in, out, rawVal, keys))
}

// SetPathsChecked is [SetPaths] for untrusted input: it validates its arguments and the
// result. It returns ErrInvalidJSON if in, any rawVal[i] or the result is not well-formed
// JSON, [ErrValueCount] if rawVal has fewer entries than paths, and [ErrUnsafeKey] if any
// path element, interior or leaf, would need escaping. On error the returned slice is
// nil.
//
// A path that is a prefix of another is not an error: the shorter wins, as in SetPaths.
func SetPathsChecked(in, out []byte, rawVal [][]byte, paths [][]string) ([]byte, error) {
	if len(rawVal) < len(paths) {
		return nil, ErrValueCount
	}
	if !pathsSafe(paths) {
		return nil, ErrUnsafeKey
	}
	if !allValid(in, rawVal) {
		return nil, ErrInvalidJSON
	}
	return validated(SetPaths(in, out, rawVal, paths))
}

// StripDefaultsChecked is [StripDefaults] for untrusted input: it returns ErrInvalidJSON,
// and a nil slice, if the input or the result is not well-formed JSON. [AssumeCompact]
// remains the caller's promise and is not verified.
//
// Stripping away the whole document is not an error. It gives an empty slice in every
// mode: whitespace [PreserveWhitespace] would have left is dropped.
func StripDefaultsChecked(input, output []byte, defaults, keep [][]byte, ws WhitespaceMode) ([]byte, error) {
	if !Valid(input) {
		return nil, ErrInvalidJSON
	}
	res := StripDefaults(input, output, defaults, keep, ws)
	// No token left: the document was stripped away, which Valid would reject.
	if unstable.SkipWS(res, 0) == len(res) {
		return res[:0], nil
	}
	return validated(res)
}

func validated(res []byte) ([]byte, error) {
	if !Valid(res) {
		return nil, ErrInvalidJSON
	}
	return res, nil
}
