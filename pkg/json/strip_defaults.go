package json

import (
	"bytes"

	"github.com/JohanLindvall/lightning/pkg/unstable"
)

// WhitespaceMode selects how [StripDefaults] treats whitespace between tokens. The zero
// value is RemoveWhitespace.
type WhitespaceMode int

const (
	// RemoveWhitespace tolerates any whitespace and produces compact output.
	RemoveWhitespace WhitespaceMode = iota
	// AssumeCompact asserts that the input has no whitespace between tokens. It is
	// faster, but misreads input that has any.
	AssumeCompact
	// PreserveWhitespace keeps the whitespace around surviving content, except for any
	// between a value and the comma after it. Dropped members take theirs along.
	PreserveWhitespace
)

// StripDefaults copies the JSON document in input to output, dropping every object member
// and array element whose value is a default, then every object or array that is empty or
// left empty. That cascades, so the result may be empty.
//
// A value is a default when it is byte-equal to one of defaults, compared with a string's
// contents (without quotes, escapes intact) or a scalar's literal token. To drop empty
// strings, list an empty entry. A member that would be dropped is kept, with its original
// value, if its unquoted key is byte-equal to one of keep.
//
// The returned slice aliases output, which is reallocated only if cap(output) <
// len(input). Pass input[:0] as output to strip in place, with the same result; otherwise
// output must not overlap input, which is then not modified.
//
// Malformed input is not an error: from the first byte StripDefaults cannot interpret,
// the remainder is copied through verbatim. Use [StripDefaultsChecked] for untrusted
// input.
func StripDefaults(input, output []byte, defaults, keep [][]byte, ws WhitespaceMode) []byte {
	if cap(output) < len(input) {
		output = make([]byte, len(input))
	} else {
		output = output[:len(input)]
	}
	s := stripper{
		in:          input,
		out:         output,
		defaults:    defaults,
		keep:        keep,
		defaultLens: lenSet(defaults),
		keepLens:    lenSet(keep),
		ws:          ws,
		// SameBuffer compares only where the buffers start, which covers input[:0], the
		// one overlap StripDefaults allows.
		inPlace: unstable.SameBuffer(output, input),
	}
	start := unstable.SkipWS(input, 0)
	write := 0
	if ws == PreserveWhitespace {
		write = copy(output, input[:start])
	}
	read, write := s.handle(start, write, 0)
	if ws == PreserveWhitespace {
		write += copy(output[write:], input[read:]) // trailing whitespace
	}
	return output[:write]
}

// lenSet returns a mask with bit n set for every item of length n, and bit 63 for all
// longer ones. It lets most tokens skip the list scan.
func lenSet(items [][]byte) uint64 {
	var m uint64
	for _, it := range items {
		n := len(it)
		if n >= 64 {
			n = 63
		}
		m |= uint64(1) << n
	}
	return m
}

// hasLen reports whether an item summarized by m may have length n.
func hasLen(m uint64, n int) bool {
	if n >= 64 {
		n = 63
	}
	return m&(uint64(1)<<n) != 0
}

// stripper is the state of one StripDefaults walk. scratch holds the original bytes of a
// kept member that in-place output overwrites; see snapshotMember.
type stripper struct {
	in          []byte
	out         []byte
	defaults    [][]byte
	keep        [][]byte
	defaultLens uint64
	keepLens    uint64
	ws          WhitespaceMode
	inPlace     bool   // out aliases in, so a kept member's bytes can be overwritten
	scratch     []byte // last: the fields above keep the offsets the walk loads from
}

// isDefault reports whether value, a bare token, is one of the defaults.
func (s *stripper) isDefault(value []byte) bool {
	n := len(value)

	if !hasLen(s.defaultLens, n) {
		return false
	}

	if n == 0 {
		return true
	}

	for _, d := range s.defaults {
		if len(d) == n && bytes.Equal(value, d) {
			return true
		}
	}
	return false
}

// keepKey reports whether key, a token including its quotes, is one of the keep keys.
func (s *stripper) keepKey(key []byte) bool {
	if len(key) >= 2 {
		key = key[1 : len(key)-1]
	}
	n := len(key)
	if !hasLen(s.keepLens, n) {
		return false
	}
	for _, k := range s.keep {
		if len(k) == n && bytes.Equal(key, k) {
			return true
		}
	}
	return false
}

// emitField appends an object member to out at write and returns the new write. It copies
// in[wsStart:valEnd] verbatim under PreserveWhitespace, and otherwise emits key, colon
// and value without the whitespace between them.
func (s *stripper) emitField(write, wsStart, keyStart, keyEnd, colonPos, valStart, valEnd int) int {
	in, out := s.in, s.out
	if s.ws == PreserveWhitespace {
		return write + copy(out[write:], in[wsStart:valEnd])
	}
	if colonPos == keyEnd && valStart == keyEnd+1 {
		return write + copy(out[write:], in[keyStart:valEnd])
	}
	write += copy(out[write:], in[keyStart:keyEnd])
	out[write] = ':'
	write++
	return write + copy(out[write:], in[valStart:valEnd])
}

// compactValue copies src to dst without the whitespace between tokens and returns the
// number of bytes written. From an unterminated string on, src is copied verbatim.
func compactValue(dst, src []byte) int {
	n := 0
	for i := 0; uint(i) < uint(len(src)); {
		switch c := src[i]; {
		case c <= ' ':
			i++
		case c == '"':
			end, err := unstable.SkipString(src, i)
			if err != nil {
				return n + copy(dst[n:], src[i:])
			}
			n += copy(dst[n:], src[i:end])
			i = end
		default:
			dst[n] = c
			n++
			i++
		}
	}
	return n
}

// emitKept is emitField for a member kept although its value was dropped. valStart is
// just past the colon. The value is original bytes the walk did not copy token by token,
// so RemoveWhitespace has to be applied here.
func (s *stripper) emitKept(write, wsStart, keyStart, keyEnd, colonPos, valStart, valEnd int) int {
	if s.ws != RemoveWhitespace {
		return s.emitField(write, wsStart, keyStart, keyEnd, colonPos, valStart, valEnd)
	}
	in, out := s.in, s.out
	for valStart < valEnd && in[valStart] <= ' ' {
		valStart++
	}
	write += copy(out[write:], in[keyStart:keyEnd])
	out[write] = ':'
	write++
	if valStart < valEnd && (in[valStart] == '{' || in[valStart] == '[') {
		return write + compactValue(out[write:], in[valStart:valEnd])
	}
	return write + copy(out[write:], in[valStart:valEnd])
}

// Values of handle's snapBase that are not offsets: no early keep decision was made, and
// one was made to drop the member.
const (
	snapNone    = -1
	snapDropped = -2
)

// snapshotMember decides early whether to keep the member whose container value is at
// in[read], and saves its original bytes in s.scratch if handle will overwrite them. It
// returns handle's snapBase: snapDropped, or wsStart, where the saved bytes begin. It is
// out of line to keep handle's hot loop small.
func (s *stripper) snapshotMember(read, wsStart, keyStart, keyEnd int) int {
	in := s.in
	if !s.keepKey(in[keyStart:keyEnd]) {
		return snapDropped
	}
	if !s.inPlace {
		// SkipValue and the walk can disagree on where a malformed value ends.
		return wsStart
	}
	snapEnd, err := unstable.SkipValue(in, read)
	if err != nil {
		snapEnd = len(in)
	}
	s.scratch = append(s.scratch[:0], in[wsStart:snapEnd]...)
	return wsStart
}

// finishEarly finishes a member whose container value stripped to nothing, after
// snapshotMember's decision: it drops or re-emits the member and reports whether it
// emitted it. It is out of line to keep handle's hot loop small.
func (s *stripper) finishEarly(snapBase, write, localStartWrite, wsStart, keyStart, keyEnd, colonPos, valStart, valEnd int) (int, bool) {
	if snapBase == snapDropped {
		return localStartWrite, false // rewind: drop the member (and its whitespace/comma)
	}
	// The snapshot is too short when none was needed, or when malformed input made the
	// walk run past the end SkipValue found. The input is then the source.
	if valEnd-snapBase > len(s.scratch) {
		snapBase = 0
	} else {
		in := s.in
		s.in = s.scratch
		defer func() { s.in = in }()
	}
	return s.emitKept(write, wsStart-snapBase, keyStart-snapBase, keyEnd-snapBase, colonPos-snapBase, valStart-snapBase, valEnd-snapBase), true
}

// handle strips the value at in[read], writing the kept bytes at out[write], and returns
// both offsets just past it. A value stripped to nothing leaves write unchanged. depth is
// the number of enclosing containers, bounded because handle recurses per level.
func (s *stripper) handle(read, write, depth int) (int, int) {
	in, out := s.in, s.out
	compact := s.ws == AssumeCompact
	preserve := s.ws == PreserveWhitespace
	dataLen := len(in)
	if !compact && uint(read) < uint(len(in)) && in[read] <= ' ' {
		read++
		if uint(read) < uint(len(in)) && in[read] <= ' ' {
			read = unstable.SkipWSRun(in, read+1)
		}
	}
	if uint(read) >= uint(dataLen) {
		return read, write
	}
	// eject copies the unread remainder of the input through verbatim.
	eject := func() (int, int) {
		return dataLen, write + copy(out[write:], in[read:])
	}
	if depth > unstable.MaxDepth {
		return eject()
	}

	switch in[read] {
	case '{', '[':
		open, closer := in[read], in[read]+2
		read++
		// Recognize an empty container, leaving read in place otherwise so the loop can
		// preserve the whitespace. The whitespace skips in handle are written out: a
		// helper would not inline.
		peek := read
		if !compact && uint(peek) < uint(len(in)) && in[peek] <= ' ' {
			peek++
			if uint(peek) < uint(len(in)) && in[peek] <= ' ' {
				peek = unstable.SkipWSRun(in, peek+1)
			}
		}
		if uint(peek) < uint(dataLen) && in[peek] == closer {
			return peek + 1, write
		}
		startWrite := write
		out[write] = open
		write++
		written := false
		for {
			localStartWrite := write
			if written {
				out[write] = ','
				write++
			}
			// An emptied container value rewinds to here, since a kept key still needs
			// the comma. Dropping the member rewinds to localStartWrite.
			postComma := write
			wsStart := read
			if !compact && uint(read) < uint(len(in)) && in[read] <= ' ' {
				read++
				if uint(read) < uint(len(in)) && in[read] <= ' ' {
					read = unstable.SkipWSRun(in, read+1)
				}
			}
			if open == '[' {
				if preserve {
					write += copy(out[write:], in[wsStart:read]) // element's leading whitespace
				}
				tmpWrite := write
				read, write = s.handle(read, write, depth+1)
				if tmpWrite == write {
					write = localStartWrite // element stripped away; rewind
				} else {
					written = true
				}
			} else {
				if uint(read) >= uint(dataLen) || in[read] != '"' {
					return eject()
				}
				keyStart := read
				// SkipString's no-escape path, written out to spare the common key its
				// call.
				ke := unstable.IndexCloseOrEscapeAt(in, read+1)
				keyEnd := ke + 1
				if uint(ke) >= uint(dataLen) || in[ke] != '"' {
					var err error
					if keyEnd, err = unstable.SkipString(in, read); err != nil {
						return eject()
					}
				}
				read = keyEnd
				if !compact && uint(read) < uint(len(in)) && in[read] <= ' ' {
					read++
					if uint(read) < uint(len(in)) && in[read] <= ' ' {
						read = unstable.SkipWSRun(in, read+1)
					}
				}
				colonPos := read
				if uint(read) >= uint(dataLen) || in[read] != ':' {
					write += copy(out[write:], in[keyStart:keyEnd])
					return eject()
				}
				read++
				tmpRead := read

				if !compact && uint(read) < uint(len(in)) && in[read] <= ' ' {
					read++
					if uint(read) < uint(len(in)) && in[read] <= ' ' {
						read = unstable.SkipWSRun(in, read+1)
					}
				}
				valueEmpty := true
				// snapBase is snapNone, snapDropped, or the offset in the input at which
				// the member saved by snapshotMember begins.
				snapBase := snapNone
				if uint(read) < uint(dataLen) {
					switch in[read] {
					case '"':
						ve := unstable.IndexCloseOrEscapeAt(in, read+1)
						valEnd := ve + 1
						if uint(ve) >= uint(dataLen) || in[ve] != '"' {
							var err error
							if valEnd, err = unstable.SkipString(in, read); err != nil {
								read, write = tmpRead, localStartWrite
								return eject()
							}
						}
						if !s.isDefault(in[read+1 : valEnd-1]) {
							valueEmpty = false
							write = s.emitField(write, wsStart, keyStart, keyEnd, colonPos, read, valEnd)
						}
						read = valEnd
					case '{', '[':
						closeBrace := in[read] + 2
						peek := read + 1
						if !compact && uint(peek) < uint(dataLen) && in[peek] <= ' ' {
							peek++
							if uint(peek) < uint(dataLen) && in[peek] <= ' ' {
								peek = unstable.SkipWSRun(in, peek+1)
							}
						}
						if uint(peek) < uint(dataLen) && in[peek] == closeBrace {
							read = peek + 1 // empty nested container — drop the member
							break
						}
						// From here on the member is written speculatively and rewound if
						// its value strips to nothing. In place, those writes destroy the
						// key and the original bytes that deciding and re-emitting would
						// need, so both are taken first.
						//
						// One scratch serves every level. A deeper frame overwrites it
						// only for a kept member, which is always emitted, so the
						// enclosing containers are not empty and never need their own
						// snapshot.
						//
						// hasLen leads to spare most members the call. The key token
						// includes its quotes, so the length is never negative.
						snapBase = snapDropped
						if hasLen(s.keepLens, keyEnd-keyStart-2) {
							snapBase = s.snapshotMember(read, wsStart, keyStart, keyEnd)
						}
						if preserve {
							write += copy(out[write:], in[wsStart:read])
						} else {
							write += copy(out[write:], in[keyStart:keyEnd])
							out[write] = ':'
							write++
						}
						tmpWrite := write
						read, write = s.handle(read, write, depth+1)
						if tmpWrite != write {
							valueEmpty = false
						} else {
							write = postComma // rewind the key+colon; keepKey may still emit
						}
					default:
						end := findDelimiter(in, read)
						if !s.isDefault(in[read:end]) {
							valueEmpty = false
							write = s.emitField(write, wsStart, keyStart, keyEnd, colonPos, read, end)
						}
						read = end
					}
				}
				if valueEmpty {
					switch {
					case snapBase != snapNone:
						// Decided early. written never goes back to false, so a dropped
						// member must not clear it.
						var emitted bool
						write, emitted = s.finishEarly(snapBase, write, localStartWrite, wsStart, keyStart, keyEnd, colonPos, tmpRead, read)
						written = written || emitted
					case s.keepKey(in[keyStart:keyEnd]):
						write = s.emitKept(write, wsStart, keyStart, keyEnd, colonPos, tmpRead, read)
						written = true
					default:
						write = localStartWrite // rewind: drop the member (and its whitespace/comma)
					}
				} else {
					written = true
				}
			}
			wsBeforeDelim := read
			if !compact && uint(read) < uint(len(in)) && in[read] <= ' ' {
				read++
				if uint(read) < uint(len(in)) && in[read] <= ' ' {
					read = unstable.SkipWSRun(in, read+1)
				}
			}
			if uint(read) >= uint(dataLen) {
				return eject()
			}
			switch in[read] {
			case ',':
				read++
			case closer:
				if write == startWrite+1 {
					return read + 1, startWrite // emptied
				}
				if preserve {
					write += copy(out[write:], in[wsBeforeDelim:read])
				}
				out[write] = closer
				write++
				return read + 1, write
			default:
				return eject()
			}
		}
	case '"':
		se := unstable.IndexCloseOrEscapeAt(in, read+1)
		send := se + 1
		if uint(se) >= uint(dataLen) || in[se] != '"' {
			var err error
			if send, err = unstable.SkipString(in, read); err != nil {
				return eject()
			}
		}
		if s.isDefault(in[read+1 : send-1]) {
			return send, write
		}
		return send, write + copy(out[write:], in[read:send])
	default:
		end := findDelimiter(in, read)
		if s.isDefault(in[read:end]) {
			return end, write
		}
		return end, write + copy(out[write:], in[read:end])
	}
}

// delimTable marks the bytes that end a scalar.
var delimTable = func() (t [256]bool) {
	for c := 0; c <= ' '; c++ {
		t[c] = true
	}
	for _, c := range []byte{'{', '}', '[', ']', ','} {
		t[c] = true
	}
	return
}()

// findDelimiter returns the index of the first byte at or after offset that ends a
// scalar, or len(input).
func findDelimiter(input []byte, offset int) int {
	for end := len(input); uint(offset) < uint(end); offset++ {
		if delimTable[input[offset]] {
			break
		}
	}
	return offset
}
