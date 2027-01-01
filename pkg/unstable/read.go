package unstable

import (
	"strings"
	"time"
	"unsafe"
)

// ReadKey reads a JSON object key (a quoted string) at data[i] without
// allocating. Keys are assumed not to contain backslash escapes; if they do,
// the slow path is taken.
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

// ReadStringOrNull reads a JSON string (or null) at data[i], copying the bytes
// into a fresh string.
//
// String bytes are returned verbatim: this decodes escapes but never inspects
// the UTF-8 of the literal runs between them, so raw invalid UTF-8 in the input
// reaches the Go string unchanged ("a\xffb" stays "a\xffb"), where
// encoding/json coerces the same input to "a\uFFFDb". Passing the bytes
// through is the cheaper and the more faithful of the two — no re-encode, and a
// caller that cares can run utf8.ValidString — but it does mean a decoded
// string is not guaranteed to be well-formed UTF-8. Every string path here
// shares the property because they share these scanners —
// ReadStringNoCopyOrNull, ReadStringDestructiveOrNull, ReadKey, the dynamic
// DecodeValue, and decodeEscaped's literal runs — and
// TestStringsPassInvalidUTF8Through pins it across all of them. Only the
// \uXXXX decoder normalizes: an unpaired surrogate escape becomes U+FFFD,
// matching encoding/json, since there is no other way to encode it.
func ReadStringOrNull(data []byte, i int) (string, int, error) {
	return readString[copied](data, i)
}

// ReadStringNoCopyOrNull is like ReadStringOrNull but, for strings without
// escapes, returns a string that aliases data rather than copying it, so the
// caller must keep data unchanged while the string is in use. Strings
// containing escapes still allocate, since they cannot be represented as a
// slice of the input.
func ReadStringNoCopyOrNull(data []byte, i int) (string, int, error) {
	return readString[aliased](data, i)
}

// ReadStringDestructiveOrNull is ReadStringNoCopyOrNull but, for a string that
// contains escapes, unescapes it *in place* — overwriting the escaped bytes of
// data with the decoded ones — instead of allocating a scratch buffer, and aliases
// the result. The unescaped form is never longer than the escaped body, so it fits
// within the body's bytes; the rest of the body is left as overwritten garbage and
// the closing quote (which the write cursor never reaches) still bounds the value.
// This DESTROYS the input document: the bytes of every escaped string are clobbered
// and any other alias into the same region (an overlapping nocopy value) is
// invalidated. It is the //lightning:destructive counterpart of the nocopy reader,
// for callers that own the buffer and discard it after decoding. Escape-free strings
// alias the input unchanged, exactly like the nocopy reader.
func ReadStringDestructiveOrNull(data []byte, i int) (string, int, error) {
	return readString[inPlace](data, i)
}

// copied, aliased and inPlace select what readString does with the string's bytes.
// They are told apart by size, which the compiler folds, so each gets a body of its
// own without a test.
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
			// Decode into data starting at the body offset i: buf aliases data[i:] with
			// length 0 and cap to the document end, so decodeEscaped's appends write
			// through into data. The write cursor trails the read cursor (unescaping only
			// shrinks), so it never clobbers a byte not yet consumed, and cap is large
			// enough that append never reallocates away from data.
			return decodeEscaped(data[i:i:len(data)], data, i, e, true)
		}
		return decodeStringEscaped(data, i, e)
	}
	if unsafe.Sizeof(mode) == unsafe.Sizeof(copied{}) {
		return string(data[i:e]), e + 1, nil
	}
	return unsafeStr(data[i:e]), e + 1, nil
}

// ReadInt64OrNull reads a JSON integer (or null, as 0) at data[i]. Fractional
// and exponent parts are tolerated and truncated toward zero; a magnitude past
// 64 bits wraps.
func ReadInt64OrNull(data []byte, i int) (int64, int, error) {
	return readInteger[int64](data, i)
}

// ReadUint64OrNull is ReadInt64OrNull for an unsigned integer: a '-' is
// ErrBadNumber.
func ReadUint64OrNull(data []byte, i int) (uint64, int, error) {
	return readInteger[uint64](data, i)
}

// readInteger is generic so that each signedness gets a body of its own, with the
// sign test settled at compile time: as a parameter it costs the signed reader
// 5-16%, and one reader wrapping the other costs a call.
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
	if data[i]-'0' > 9 { // unsigned: a byte below '0' wraps high, so one compare
		return 0, i, ErrBadNumber
	}
	var n T
	// The digit run, per architecture (readerWordFold): a word at a time
	// through digitRun where an issue-bound core wants the fewest
	// instructions, and a byte at a time where the cursor's data chain is
	// what the next member waits on — there the loop's exit branch is
	// predicted, so the cursor costs nothing, and a four-digit SWAR step in
	// front of it measured MORE instructions on every int-bearing case
	// (its failing attempt on the 1-3 digit ints that dominate).
	if readerWordFold {
		v, end := digitRun(data, i)
		n, i = T(v), end
	} else {
		// Eight digits are the exception to the byte loop: a run that long
		// (an id, a timestamp) is taken in one step — one word tested
		// all-digits and folded by parse8Digits — and the cursor advances by
		// a CONSTANT eight under a branch the predictor learns, so the fold
		// stays off the cursor's chain, which is what the counted word fold
		// could not do. The byte at i+7 is tested first, one compare that
		// keeps the word test off the short numbers (after a short number in
		// an object it is almost never a digit); the bound proves both it and
		// the load. golang_source's ten-digit ids −5.8% cycles, citm's nine
		// −3.0%, a 1-7-digit int ~0.2 ns more (instruments +1.6%).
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
			// n*5 then d + n<<1 is n*10 + d, both modulo 2^64 so the wrap a
			// long run relies on is unchanged -- but it is the shape amd64
			// folds into TWO LEAs, LEAQ (n)(n*4) and LEAQ (d)(n5*2), where
			// n*10 + d lowers as (n*2)*5 and then a third LEA for the add.
			// One instruction and one cycle of the loop-carried chain per
			// digit, on the accumulation an annotated citm profile puts 240
			// of this function's 340 ms on.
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

// ReadNumberOrNull reads a JSON number (or null) at data[i] and returns its raw
// literal as a string — the bytes a json.Number holds — copied out verbatim, with
// no value produced; a JSON null yields the empty string.
//
// The literal is validated before it is captured. Without that check the token
// bounds came from a scanner that only measures a run of number bytes, so a
// malformed literal ("1.2.3", "-", "--1", "1e") was stored intact and failed much
// later and far from the decode, at the first .Float64()/.Int64() — and, worse,
// this package's own Valid rejected documents the decoder had accepted.
//
// The acceptance rule is agreement with ReadFloat64OrNull, not with
// encoding/json, because Valid checks numbers by running them through that reader
// (see pkg/json/valid.go): matching it is what makes "Valid accepts exactly what
// these decoders accept" true for json.Number fields as well. Two consequences
// are deliberate and pinned by TestReadNumberAcceptSetMatchesFloat64: "01" and
// ".5" stay accepted though encoding/json rejects them (a pre-existing, separate
// divergence — narrowing it here would only move the disagreement), and a literal
// whose magnitude overflows float64 ("1e309") is rejected though its digits are
// well-formed.
func ReadNumberOrNull(data []byte, i int) (string, int, error) {
	s, end, err := ReadNumberNoCopyOrNull(data, i)
	return strings.Clone(s), end, err
}

// ReadNumberNoCopyOrNull is ReadNumberOrNull but returns a string that aliases
// data instead of copying it, so the caller must keep data unchanged while the
// result is in use.
func ReadNumberNoCopyOrNull(data []byte, i int) (string, int, error) {
	_, end, err := ReadFloat64OrNull(data, i)
	if err != nil || data[i] == 'n' {
		return "", end, err
	}
	return unsafeStr(data[i:end]), end, nil
}

// ReadBoolOrNull reads a JSON boolean (or null) at data[i]. The literals are
// matched with constant-string compares (a word load + compare each, see
// ExpectNull) rather than byte at a time; a partial literal returns i, as
// before.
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

// ReadTimeOrNull reads an RFC 3339 JSON string (or null) at data[i] as a
// time.Time. Its authority for the grammar is time.Parse(time.RFC3339, ...):
// the fast path in date.go is only ever allowed to be more conservative, and
// everything it declines is handed to time.Parse itself, which
// TestReadTimeMatchesStdlibAcceptance locks over a generated date corpus. That
// is also what encoding/json's time.Time reduces to today — its extra RFC 3339
// strictness is compiled out pending go.dev/issue/54580 — so on an escape-free
// timestamp the two accept the same set and produce the same instant.
//
// The parity stops at the JSON string layer, and only in the lenient direction:
// this reads the string *value* (escapes decoded) and parses that, where
// time.Time.UnmarshalJSON through Go 1.26 parsed the raw bytes between the
// quotes without unescaping them (go.dev/issue/47353). So a timestamp written
// with any \uXXXX escape — legal JSON denoting a legal instant, such as
// "2021-01-01T00:00:00\u005A" — decodes here and was rejected by that stdlib;
// Go 1.27's json/v2-backed encoding/json unescapes first and agrees.
// TestReadTimeAcceptsEscapedTimestamps pins both halves on either toolchain.
// ReadTimeLaxOrNull inherits the same leniency by construction.
//
// The intermediate string aliases data — safe because time.Parse retains it in
// neither its result nor its error (the stdlib copies into ParseError; locked by
// TestReadTimeErrorRetainsNoAlias) — so this allocates only the time.Time.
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

// ReadTimeLaxOrNull reads a time.Time at data[i], accepting more shapes than
// ReadTimeOrNull: an RFC 3339 string with either a 'T' or a space separator and
// optional fractional seconds, or a Unix timestamp (in seconds, milliseconds, or
// microseconds) given as a JSON number or a numeric string. The result is
// normalized to UTC. Anything it cannot interpret returns ErrBadTime, which the
// "lax" decode path turns into a skipped value and an unset field.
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
		if t, ok := parseNumTS(s); ok { // numeric timestamp encoded as a string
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
