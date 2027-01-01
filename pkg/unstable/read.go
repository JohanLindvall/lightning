package unstable

import (
	"strings"
	"time"
	"unsafe"
)

// ReadKey reads a JSON object key (a quoted string) at data[i]. A key without escapes
// aliases data, so the caller must keep data unchanged while it is in use; one with
// escapes is a new string.
func ReadKey(data []byte, i int) (string, int, error) {
	if uint(i) >= uint(len(data)) || data[i] != '"' {
		return "", i, ErrInvalidJSON
	}
	i++
	e := indexCloseOrEscapeAt(data, i)
	if uint(e) >= uint(len(data)) {
		return "", len(data), ErrTruncated
	}
	if data[e] == '\\' {
		return decodeStringEscaped(data, i, e)
	}
	return unsafeStr(data[i:e]), e + 1, nil
}

// ReadStringOrNull reads a JSON string (or null, as "") at data[i], copying it out of
// data.
//
// Like every string reader here it passes invalid UTF-8 through unchanged, where
// encoding/json substitutes U+FFFD, so the result is not guaranteed to be valid UTF-8. An
// unpaired surrogate escape does become U+FFFD, as in encoding/json.
func ReadStringOrNull(data []byte, i int) (string, int, error) {
	return readString[copied](data, i)
}

// ReadStringNoCopyOrNull is ReadStringOrNull except that a string without escapes aliases
// data, so the caller must keep data unchanged while it is in use. A string with escapes
// is still allocated.
func ReadStringNoCopyOrNull(data []byte, i int) (string, int, error) {
	return readString[aliased](data, i)
}

// ReadStringDestructiveOrNull is ReadStringNoCopyOrNull except that a string with escapes
// is decoded in place and aliases data too. This destroys the document: the escaped
// string's bytes are overwritten, and any other alias into them is invalidated. It is for
// callers that own the buffer and discard it after decoding (//lightning:destructive).
func ReadStringDestructiveOrNull(data []byte, i int) (string, int, error) {
	return readString[inPlace](data, i)
}

// copied, aliased and inPlace select what readString does with the string's bytes. They
// differ in size, which the compiler folds, so each gets a body of its own with no test.
type (
	copied  [0]byte
	aliased [1]byte
	inPlace [2]byte
)

func readString[M copied | aliased | inPlace](data []byte, i int) (string, int, error) {
	var mode M
	if uint(i) >= uint(len(data)) {
		return "", i, ErrTruncated
	}
	if data[i] == 'n' {
		end, err := ExpectNull(data, i)
		return "", end, err
	}
	if data[i] != '"' {
		return "", i, ErrInvalidJSON
	}
	i++
	e := indexCloseOrEscapeAt(data, i)
	if uint(e) >= uint(len(data)) {
		return "", len(data), ErrTruncated
	}
	if data[e] == '\\' {
		if unsafe.Sizeof(mode) == unsafe.Sizeof(inPlace{}) {
			// Unescaping only shrinks, so writes trail reads, and the capacity runs to
			// the end of data, so append never reallocates.
			return decodeEscaped(data[i:i:len(data)], data, i, e, true)
		}
		return decodeStringEscaped(data, i, e)
	}
	if unsafe.Sizeof(mode) == unsafe.Sizeof(copied{}) {
		return string(data[i:e]), e + 1, nil
	}
	return unsafeStr(data[i:e]), e + 1, nil
}

// ReadInt64OrNull reads a JSON integer (or null, as 0) at data[i]. Fraction and exponent
// parts are skipped, not applied; a magnitude past 64 bits wraps.
func ReadInt64OrNull(data []byte, i int) (int64, int, error) {
	return readInteger[int64](data, i)
}

// ReadUint64OrNull is ReadInt64OrNull for an unsigned integer: a '-' is ErrBadNumber.
func ReadUint64OrNull(data []byte, i int) (uint64, int, error) {
	return readInteger[uint64](data, i)
}

// readInteger is generic so that the sign test is settled at compile time: a parameter,
// or one reader wrapping the other, is measurably slower.
func readInteger[T int64 | uint64](data []byte, i int) (T, int, error) {
	if uint(i) >= uint(len(data)) {
		return 0, i, ErrTruncated
	}
	if data[i] == 'n' {
		end, err := ExpectNull(data, i)
		return 0, end, err
	}
	neg := false
	if signed := ^T(0) < 0; signed && data[i] == '-' {
		neg = true
		i++
		if uint(i) >= uint(len(data)) {
			return 0, i, ErrBadNumber
		}
	}
	if data[i]-'0' > 9 { // a byte below '0' wraps high
		return 0, i, ErrBadNumber
	}
	var n T
	// readerWordFold picks per architecture: a word at a time where instructions are the
	// limit, or a byte at a time where the next read waits on the cursor, which the
	// loop's predicted exit branch keeps free.
	if readerWordFold {
		v, end := digitRun(data, i)
		n, i = T(v), end
	} else {
		// Take eight digits in one step: the cursor advances by a constant, so the fold
		// stays off its dependency chain. Testing the byte at i+7 first keeps the word
		// test off short numbers, and its bounds test covers the load.
		if j := i + 7; uint(j) < uint(len(data)) && data[j]-'0' <= 9 {
			if d := load64(data, i) ^ swarZero; ((d+swarSix)|d)&swarNib == 0 {
				n = T(parse8Digits(d))
				i += 8
			}
		}
		for uint(i) < uint(len(data)) {
			d := data[i] - '0'
			if d > 9 {
				break
			}
			// n*10 + d, in the shape amd64 folds into two LEAs rather than three.
			n *= 5
			n = T(d) + n<<1
			i++
		}
	}
	if uint(i) < uint(len(data)) && (data[i] == '.' || data[i] == 'e' || data[i] == 'E') {
		i, _ = SkipNumber(data, i)
	}
	if neg {
		n = -n
	}
	return n, i, nil
}

// ReadNumberOrNull reads a JSON number (or null, as "") at data[i] and returns a copy of
// its literal, as a json.Number holds it.
//
// It accepts exactly what ReadFloat64OrNull does, so that Valid agrees with it. Unlike
// encoding/json it therefore accepts "01" and ".5", and rejects "1e309", whose magnitude
// overflows a float64.
func ReadNumberOrNull(data []byte, i int) (string, int, error) {
	s, end, err := ReadNumberNoCopyOrNull(data, i)
	return strings.Clone(s), end, err
}

// ReadNumberNoCopyOrNull is ReadNumberOrNull except that the result aliases data, so the
// caller must keep data unchanged while it is in use.
func ReadNumberNoCopyOrNull(data []byte, i int) (string, int, error) {
	_, end, err := ReadFloat64OrNull(data, i)
	if err != nil || data[i] == 'n' {
		return "", end, err
	}
	return unsafeStr(data[i:end]), end, nil
}

// ReadBoolOrNull reads a JSON boolean (or null, as false) at data[i].
func ReadBoolOrNull(data []byte, i int) (bool, int, error) {
	if uint(i) >= uint(len(data)) {
		return false, i, ErrTruncated
	}
	switch data[i] {
	case 'n':
		end, err := ExpectNull(data, i)
		return false, end, err
	case 't':
		if i+4 <= len(data) && string(data[i:i+4]) == "true" {
			return true, i + 4, nil
		}
		return false, i, ErrInvalidJSON
	case 'f':
		if i+5 <= len(data) && string(data[i:i+5]) == "false" {
			return false, i + 5, nil
		}
		return false, i, ErrInvalidJSON
	default:
		return false, i, ErrInvalidJSON
	}
}

// ReadTimeOrNull reads an RFC 3339 JSON string (or null, as the zero time) at data[i]. It
// accepts what time.Parse(time.RFC3339, ...) accepts: the fast path hands everything it
// declines to time.Parse, whose error is returned as is.
//
// Escapes are decoded before parsing, so a timestamp written with a \uXXXX escape is
// accepted. encoding/json rejects it through Go 1.26 (go.dev/issue/47353) and accepts it
// from 1.27.
//
// The intermediate string aliases data, which is safe because time.Parse retains it in
// neither its result nor its error.
func ReadTimeOrNull(data []byte, i int) (time.Time, int, error) {
	if uint(i) >= uint(len(data)) {
		return time.Time{}, i, ErrTruncated
	}
	if data[i] == 'n' {
		end, err := ExpectNull(data, i)
		return time.Time{}, end, err
	}
	s, end, err := ReadStringNoCopyOrNull(data, i)
	if err != nil {
		return time.Time{}, end, err
	}
	if t, ok := parseRFC3339(s, false); ok {
		return t, end, nil
	}
	t, perr := time.Parse(time.RFC3339, s)
	if perr != nil {
		return time.Time{}, end, perr
	}
	return t, end, nil
}

// ReadTimeLaxOrNull is ReadTimeOrNull accepting more shapes: an RFC 3339 string with a
// 'T' or a space separator, or a Unix timestamp in seconds, milliseconds or microseconds
// as a JSON number or a numeric string. The result is normalized to UTC. Anything else is
// ErrBadTime, which the "lax" decode path turns into an unset field.
func ReadTimeLaxOrNull(data []byte, i int) (time.Time, int, error) {
	if uint(i) >= uint(len(data)) {
		return time.Time{}, i, ErrTruncated
	}
	switch data[i] {
	case 'n':
		end, err := ExpectNull(data, i)
		return time.Time{}, end, err
	case '"':
		s, end, err := ReadStringNoCopyOrNull(data, i)
		if err != nil {
			return time.Time{}, end, err
		}
		if t, ok := parseJSONTS(s); ok {
			return t, end, nil
		}
		if t, ok := parseNumTS(s); ok {
			return t, end, nil
		}
		return time.Time{}, end, ErrBadTime
	default:
		end, err := SkipNumber(data, i)
		if err != nil {
			return time.Time{}, end, err
		}
		if t, ok := parseNumTS(unsafeStr(data[i:end])); ok {
			return t, end, nil
		}
		return time.Time{}, end, ErrBadTime
	}
}
