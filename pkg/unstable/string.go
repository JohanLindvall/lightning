package unstable

import (
	"bytes"
	"encoding/base64"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
	"unsafe"
)

// UnescapeString decodes the body of a JSON string: the bytes between the quotes, escapes
// still present. Without escapes the result aliases in, so the caller must keep in
// unchanged while the result is in use; with escapes it is a new string.
func UnescapeString(in []byte) (string, error) {
	// The word tests answer bodies of up to 32 bytes without the bytes.IndexByte call;
	// see NoBackslash8.
	if n := len(in); uint(n) < 33 {
		switch {
		case n < 4:
			if n == 0 || (in[0] != '\\' && (n == 1 || (in[1] != '\\' && (n == 2 || in[2] != '\\')))) {
				return unsafeStr(in), nil
			}
		case n <= 8:
			if NoBackslash4(in) {
				return unsafeStr(in), nil
			}
		case n <= 16:
			if NoBackslash8(in) {
				return unsafeStr(in), nil
			}
		default:
			if NoBackslash8(in) && NoBackslash16(in) {
				return unsafeStr(in), nil
			}
		}
	}
	// Written out here and in UnescapeStringInto: a shared call is measurably slower.
	k := bytes.IndexByte(in, '\\')
	if k < 0 {
		return unsafeStr(in), nil
	}
	s, _, err := decodeEscaped(make([]byte, 0, len(in)), in, 0, k, false)
	return s, err
}

// UnescapeStringScan is UnescapeString without the short-body word tests, for a caller
// that has already run them: a false from them on a body of up to 32 bytes means it does
// hold a backslash.
func UnescapeStringScan(in []byte) (string, error) {
	k := bytes.IndexByte(in, '\\')
	if k < 0 {
		return unsafeStr(in), nil
	}
	s, _, err := decodeEscaped(make([]byte, 0, len(in)), in, 0, k, false)
	return s, err
}

// UnescapeStringInto is UnescapeString decoding into out instead of a buffer of its own:
//
//   - if in contains no escapes, the result aliases in and out is untouched;
//   - otherwise the result is built in out and aliases it. Unescaping never lengthens a
//     string, so this allocates only if out must grow, never when cap(out) >= len(in).
//
// The caller must keep the aliased buffer unchanged while the result is in use. Passing
// in[:0] as out decodes in place, overwriting in's escaped bytes; that is safe because
// each escape consumes at least as many bytes as it produces.
func UnescapeStringInto(in, out []byte) (string, error) {
	// See UnescapeString.
	if n := len(in); uint(n) < 33 {
		switch {
		case n < 4:
			if n == 0 || (in[0] != '\\' && (n == 1 || (in[1] != '\\' && (n == 2 || in[2] != '\\')))) {
				return unsafeStr(in), nil
			}
		case n <= 8:
			if NoBackslash4(in) {
				return unsafeStr(in), nil
			}
		case n <= 16:
			if NoBackslash8(in) {
				return unsafeStr(in), nil
			}
		default:
			if NoBackslash8(in) && NoBackslash16(in) {
				return unsafeStr(in), nil
			}
		}
	}
	k := bytes.IndexByte(in, '\\')
	if k < 0 {
		return unsafeStr(in), nil
	}
	s, _, err := decodeEscaped(out[:0], in, 0, k, false)
	return s, err
}

// decodeStringEscaped decodes the quoted string whose body starts at data[start] and
// whose first escape is at data[i]. Unescaping never lengthens a string, so a buffer of
// the body's length suffices; the search for the closing quote only sizes it and never
// affects which inputs are accepted. It uses IndexByte because SkipString would stop at
// every backslash.
func decodeStringEscaped(data []byte, start, i int) (string, int, error) {
	capHint := i - start // fallback: the escape-free prefix; append grows the rest
	for j := i; ; {
		rel := bytes.IndexByte(data[j:], '"')
		if rel < 0 {
			// Unterminated, so SkipString errs too and the fallback stands.
			if end, err := SkipString(data, start-1); err == nil {
				capHint = end - 1 - start
			}
			break
		}
		q := j + rel
		// An odd run of backslashes escapes the quote. The run cannot extend below i:
		// data[start:i] holds no backslash.
		bs := 0
		for k := q - 1; k >= i && data[k] == '\\'; k-- {
			bs++
		}
		if bs&1 == 0 {
			capHint = q - start
			break
		}
		j = q + 1
	}
	buf, chunk, off := escapeScratch(data, capHint)
	s, end, err := decodeEscaped(buf, data, start, i, true)
	escapeRelease(chunk, off, capHint, len(s))
	return s, end, err
}

// decodeEscaped decodes a string body, appending to buf. data[start:i] is a prefix known
// to hold no escape. With quoted it stops at the first unescaped '"' and returns the
// index past it; otherwise the body runs to len(data). The result aliases buf. buf may
// alias data if it is empty and starts no later than data[start]: writes then trail
// reads.
func decodeEscaped(buf, data []byte, start, i int, quoted bool) (string, int, error) {
	buf = append(buf, data[start:i]...)
	for uint(i) < uint(len(data)) {
		if quoted {
			// Dense escapes sit on a '\\' every step, so test the byte before paying for
			// the scanner call.
			c := data[i]
			if c != '\\' && c != '"' {
				e := indexCloseOrEscapeAt(data, i)
				if uint(e) >= uint(len(data)) {
					break // unterminated string
				}
				buf = append(buf, data[i:e]...)
				i = e
				c = data[i]
			}
			if c == '"' {
				return unsafeStr(buf), i + 1, nil
			}
			i++ // step over the backslash
		} else {
			j := i
			for uint(j) < uint(len(data)) && data[j] != '\\' {
				j++
			}
			buf = append(buf, data[i:j]...)
			if uint(j) >= uint(len(data)) {
				break
			}
			i = j + 1 // step over the backslash
		}
		if uint(i) >= uint(len(data)) {
			return "", i, ErrTruncated
		}
		// A switch would reach 'u', the hottest case in dense text, last. It shares the
		// table's 0 with invalid escapes; no single-byte escape produces NUL.
		if r := unescByte[data[i]]; r != 0 {
			buf = append(buf, r)
			i++
		} else if data[i] == 'u' {
			r, ni, err := readUnicodeEscape(data, i+1)
			if err != nil {
				return "", ni, err
			}
			i = ni
			if utf16.IsSurrogate(r) {
				if uint(i) < uint(len(data)) && uint(i+1) < uint(len(data)) && data[i] == '\\' && data[i+1] == 'u' {
					r2, ni2, err := readUnicodeEscape(data, i+2)
					if err != nil {
						return "", ni2, err
					}
					if dec := utf16.DecodeRune(r, r2); dec != utf8.RuneError {
						r = dec
						i = ni2
					}
				}
				if utf16.IsSurrogate(r) {
					// A lone half becomes U+FFFD, as in encoding/json.
					r = utf8.RuneError
				}
			}
			// Inlined for the BMP: utf8.AppendRune's non-ASCII side is a call per rune.
			switch {
			case r < 0x80:
				buf = append(buf, byte(r))
			case r < 0x800:
				buf = append(buf, byte(0xC0|r>>6), byte(0x80|r&0x3F))
			case r < 0x10000:
				buf = append(buf, byte(0xE0|r>>12), byte(0x80|(r>>6)&0x3F), byte(0x80|r&0x3F))
			default:
				buf = utf8.AppendRune(buf, r)
			}
		} else {
			return "", i, ErrBadEscape
		}
	}
	if quoted {
		return "", i, ErrTruncated
	}
	return unsafeStr(buf), i, nil
}

// unescByte maps the byte after a backslash to the byte its single-character escape
// denotes, or 0 for 'u' and invalid escapes.
var unescByte = func() [256]byte {
	var t [256]byte
	t['"'] = '"'
	t['\\'] = '\\'
	t['/'] = '/'
	t['b'] = '\b'
	t['f'] = '\f'
	t['n'] = '\n'
	t['r'] = '\r'
	t['t'] = '\t'
	return t
}()

// hexNibble maps a byte to its hex value, or to 1<<16 if it is not a hex digit. The
// marker must sit at bit 16: no shift in readUnicodeEscape moves it lower, and four valid
// nibbles total at most 0xFFFF, so one compare validates all four digits.
var hexNibble = func() [256]uint32 {
	var t [256]uint32
	for i := range t {
		t[i] = 1 << 16
	}
	for c := byte('0'); c <= '9'; c++ {
		t[c] = uint32(c - '0')
	}
	for c := byte('a'); c <= 'f'; c++ {
		t[c] = uint32(c-'a') + 10
	}
	for c := byte('A'); c <= 'F'; c++ {
		t[c] = uint32(c-'A') + 10
	}
	return t
}()

// readUnicodeEscape parses the four hex digits at data[i]. It must stay under the
// inlining budget.
func readUnicodeEscape(data []byte, i int) (rune, int, error) {
	// Reslicing to drop the bounds checks is slower: it lengthens the serial chain from
	// one escape to the next.
	if i+4 > len(data) {
		return 0, i, ErrTruncated
	}
	v := hexNibble[data[i]]<<12 | hexNibble[data[i+1]]<<8 | hexNibble[data[i+2]]<<4 | hexNibble[data[i+3]]
	if v >= 1<<16 {
		return 0, i, ErrBadUnicode
	}
	return rune(v), i + 4, nil
}

// Unwrap reads the JSON string at data[i] and returns the JSON document embedded in it,
// for the "unwrap" field option, and the offset just past the string. If the unescaped
// body does not start like a JSON value it is decoded as standard-alphabet base64, padded
// or not; if that fails too, the body is returned as is. A JSON null yields a nil
// document and no error. The returned slice is freshly allocated and not retained, so
// values decoded from it may alias it.
func Unwrap(data []byte, i int) ([]byte, int, error) {
	if uint(i) >= uint(len(data)) {
		return nil, i, ErrTruncated
	}
	if data[i] == 'n' {
		end, err := ExpectNull(data, i)
		return nil, end, err
	}
	// Probe through an alias; only the arms that return the body copy it.
	s, end, err := ReadStringNoCopyOrNull(data, i)
	if err != nil {
		return nil, end, err
	}
	body := unsafeBytes(s)
	if startsJSON(body) {
		return []byte(s), end, nil
	}
	if dec, ok := decodeBase64(body); ok {
		return dec, end, nil
	}
	// Hand the body back so the caller's decode reports the error.
	return []byte(s), end, nil
}

// unsafeBytes returns a []byte that aliases s. It must not be written through.
func unsafeBytes(s string) []byte {
	if len(s) == 0 {
		return nil
	}
	return unsafe.Slice(unsafe.StringData(s), len(s))
}

// startsJSON reports whether b's first non-whitespace byte can start a JSON value. It
// never mistakes a base64-encoded JSON document for plain JSON: such a document starts
// with an ASCII byte, so its base64 starts with A-Z or a-f, and the one overlap, 'f',
// needs a first byte of 0x7C-0x7F, which starts no JSON value.
func startsJSON(b []byte) bool {
	for _, c := range b {
		switch c {
		case ' ', '\t', '\n', '\r':
			continue
		case '{', '[', '"', '-', 't', 'f', 'n',
			'0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
			return true
		default:
			return false
		}
	}
	return false
}

// decodeBase64 decodes b as standard-alphabet base64, padded or not.
func decodeBase64(b []byte) ([]byte, bool) {
	for len(b) > 0 && b[len(b)-1] == '=' {
		b = b[:len(b)-1]
	}
	dst := make([]byte, base64.RawStdEncoding.DecodedLen(len(b)))
	n, err := base64.RawStdEncoding.Decode(dst, b)
	if err != nil {
		return nil, false
	}
	return dst[:n], true
}

// NoBackslash8, NoBackslash16 and NoBackslash4 report whether b holds no backslash, so
// that a JSON string body decodes to itself. They replace a bytes.IndexByte call on short
// strings.
//
// Each reads two words at b's ends, so each decides only the lengths those words cover:
// NoBackslash4 4 to 8 bytes, NoBackslash8 8 to 16, and NoBackslash8 with NoBackslash16 17
// to 32. They never read outside b, but on a longer b they miss the middle, and a missed
// escape is returned verbatim rather than reported. Within those lengths a false is
// conclusive.
//
// A quoted token may be passed instead of its body, with the token's length deciding.
// They are split by length so that each inlines; check -gcflags=-m after any edit.
func NoBackslash8(b []byte) bool {
	n := len(b) // 8 <= n <= 16 to decide alone
	x0 := load64(b, 0) ^ (swarLo * '\\')
	x1 := load64(b, n-8) ^ (swarLo * '\\')
	return ((x0-swarLo)&^x0|(x1-swarLo)&^x1)&swarHi == 0
}

// NoBackslash16 extends NoBackslash8 to 17 to 32 bytes: its words cover [8,16) and
// [n-16,n-8), the other's [0,8) and [n-8,n). Both must answer true.
func NoBackslash16(b []byte) bool {
	n := len(b) // 17 <= n <= 32
	x0 := load64(b, 8) ^ (swarLo * '\\')
	x1 := load64(b, n-16) ^ (swarLo * '\\')
	return ((x0-swarLo)&^x0|(x1-swarLo)&^x1)&swarHi == 0
}

// NoBackslash4 is NoBackslash8 for a b of 4 to 8 bytes.
func NoBackslash4(b []byte) bool {
	const lo, hi = uint32(0x01010101), uint32(0x80808080)
	n := len(b)
	x0 := load32(b, 0) ^ (lo * '\\')
	x1 := load32(b, n-4) ^ (lo * '\\')
	return ((x0-lo)&^x0|(x1-lo)&^x1)&hi == 0
}

// UnescapeStringCopy is UnescapeString for a result that outlives in: the returned string
// never aliases it.
func UnescapeStringCopy(in []byte) (string, error) {
	s, err := UnescapeString(in)
	if len(s) > 0 && unsafe.StringData(s) == unsafe.SliceData(in) {
		s = strings.Clone(s)
	}
	return s, err
}
