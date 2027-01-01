package json

import (
	"encoding/binary"
	"math/bits"
	"strings"
	"unicode/utf8"

	"github.com/JohanLindvall/lightning/pkg/unstable"
)

const hexAlphabet = "0123456789abcdef"

// rfffd is U+FFFD as raw UTF-8, which is shorter than the \ufffd escape.
const rfffd = "\xef\xbf\xbd"

// EscapeString writes the JSON-escaped form of s to out, without surrounding quotes. It
// escapes '"', '\\' and control bytes below 0x20, as \t, \r, \n, \" and \\ where those
// apply and \u00XX otherwise. Each byte that is not part of a well-formed UTF-8 sequence
// is replaced by U+FFFD, as encoding/json does when marshaling. For valid UTF-8 it is the
// inverse of UnescapeString.
func EscapeString(s []byte, out *strings.Builder) {
	pos := unstable.IndexEscapeNonASCII(s)
	if uint(pos) >= uint(len(s)) {
		out.Write(s)
		return
	}
	if s[pos] >= utf8.RuneSelf {
		// The prefix is ASCII, so s is valid UTF-8 exactly when the rest is.
		if !utf8.Valid(s[pos:]) {
			var buf [128]byte
			writeEscaped(out, s[:pos], escapeInvalidInto(s[pos:], buf[:0]))
			return
		}
		// Multibyte sequences need no escaping, so the clean prefix may extend past them.
		pos += unstable.IndexEscape(s[pos:])
		if uint(pos) >= uint(len(s)) {
			out.Write(s)
			return
		}
		var buf [128]byte
		writeEscaped(out, s[:pos], escapeValidInto(s[pos:], buf[:0]))
		return
	}
	// The rest has not been checked for UTF-8 validity, so it must not go to
	// escapeValidInto.
	var buf [128]byte
	writeEscaped(out, s[:pos], EscapeStringInto(s[pos:], buf[:0]))
}

// writeEscaped writes prefix and tail, growing out at most once.
func writeEscaped(out *strings.Builder, prefix, tail []byte) {
	out.Grow(len(prefix) + len(tail))
	out.Write(prefix)
	out.Write(tail)
}

// EscapeStringInto appends the JSON-escaped form of s to out and returns the extended
// slice, escaping and replacing the same bytes as [EscapeString]. out may be nil, and is
// reallocated when its capacity is exceeded.
//
// out must not overlap s. Escaping lengthens its input, so unlike [UnescapeStringInto] it
// has no in-place form.
func EscapeStringInto(s []byte, out []byte) []byte {
	n := len(s)
	p := 0 // start of the current run of bytes that need no escaping
	i := 0

	for {
		// Find the next byte to escape, or the first non-ASCII byte.
		if n-i >= minVectorRun {
			v := binary.LittleEndian.Uint64(s[i : i+8])
			if m := unstable.SwarNeedsEscapeOrNonASCII(v); m != 0 {
				i += bits.TrailingZeros64(m) >> 3
			} else {
				i += 8 + unstable.IndexEscapeNonASCII(s[i+8:])
			}
		} else {
			// Reslicing s to drop this load's bounds check is slower on escape-dense
			// input.
			for i+8 <= n {
				v := binary.LittleEndian.Uint64(s[i : i+8])
				if m := unstable.SwarNeedsEscapeOrNonASCII(v); m != 0 {
					i += bits.TrailingZeros64(m) >> 3
					break
				}
				i += 8
			}
			// As int8, non-ASCII bytes are negative, so one compare excludes them and
			// control bytes.
			for uint(i) < uint(n) && int8(s[i]) >= 0x20 && s[i] != '"' && s[i] != '\\' {
				i++
			}
		}
		if i >= n {
			break
		}

		out = append(out, s[p:i]...)
		switch c := s[i]; c {
		case '\t':
			out = append(out, '\\', 't')
		case '\r':
			out = append(out, '\\', 'r')
		case '\n':
			out = append(out, '\\', 'n')
		case '\\':
			out = append(out, '\\', '\\')
		case '"':
			out = append(out, '\\', '"')
		default:
			// Tested here rather than before the switch to keep it off the common
			// escapes.
			if c >= utf8.RuneSelf {
				// s[:i] is ASCII, so s is valid UTF-8 exactly when s[i:] is.
				if utf8.Valid(s[i:]) {
					return escapeValidInto(s[i:], out)
				}
				return escapeInvalidInto(s[i:], out)
			}
			out = append(out, '\\', 'u', '0', '0', hexAlphabet[c>>4], hexAlphabet[c&0xf])
		}

		i++
		p = i
	}

	out = append(out, s[p:]...)

	return out
}

// minVectorRun is the remaining length below which the vector scanner does not amortize
// its call, so words are walked with SWAR instead.
const minVectorRun = unstable.EscapeScanMin

// escapeValidInto is EscapeStringInto for s known to be valid UTF-8, so multibyte
// sequences do not break its clean runs.
func escapeValidInto(s []byte, out []byte) []byte {
	n := len(s)
	p := 0 // start of the current run of bytes that need no escaping
	i := 0

	for {
		// Find the next byte to escape.
		if n-i >= minVectorRun {
			v := binary.LittleEndian.Uint64(s[i : i+8])
			if m := unstable.SwarNeedsEscape(v); m != 0 {
				i += bits.TrailingZeros64(m) >> 3
			} else {
				i += 8 + unstable.IndexEscape(s[i+8:])
			}
		} else {
			for i+8 <= n {
				v := binary.LittleEndian.Uint64(s[i : i+8])
				if m := unstable.SwarNeedsEscape(v); m != 0 {
					i += bits.TrailingZeros64(m) >> 3
					break
				}
				i += 8
			}
			for uint(i) < uint(n) && s[i] >= 0x20 && s[i] != '"' && s[i] != '\\' {
				i++
			}
		}
		if i >= n {
			break
		}

		out = append(out, s[p:i]...)
		switch c := s[i]; c {
		case '\t':
			out = append(out, '\\', 't')
		case '\r':
			out = append(out, '\\', 'r')
		case '\n':
			out = append(out, '\\', 'n')
		case '\\':
			out = append(out, '\\', '\\')
		case '"':
			out = append(out, '\\', '"')
		default:
			out = append(out, '\\', 'u', '0', '0', hexAlphabet[c>>4], hexAlphabet[c&0xf])
		}

		i++
		p = i
	}

	out = append(out, s[p:]...)

	return out
}

// escapeInvalidInto is EscapeStringInto for s known to be ill-formed UTF-8. The runs
// between the bytes it replaces are valid, so escapeValidInto escapes them.
func escapeInvalidInto(s []byte, out []byte) []byte {
	run := 0
	for i := 0; uint(i) < uint(len(s)); {
		if s[i] < utf8.RuneSelf {
			i++
			continue
		}
		r, size := utf8.DecodeRune(s[i:])
		if r == utf8.RuneError && size == 1 {
			out = escapeValidInto(s[run:i], out)
			out = append(out, rfffd...)
			i++
			run = i
			continue
		}
		i += size
	}
	return escapeValidInto(s[run:], out)
}
