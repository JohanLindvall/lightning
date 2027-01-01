package unstable

// ValueScanner finds the end of one JSON value that arrives in chunks, without rescanning
// it from the start after every refill. SkipValue is its in-memory counterpart.
//
// After [ValueScanner.Reset] it behaves as the scalar skip path does: containers balance
// by bracket kind, a stray closer of the other kind is stepped over, a number is any run
// of [0-9.eE+-], and literals must match exactly. It returns ErrBadNumber for a byte that
// starts no value, ErrInvalidJSON for a misspelt literal, ErrMaxDepth past MaxDepth, and
// ErrTruncated for input that ends inside a string or container. [ValueScanner.ResetFast]
// changes how containers are balanced.
//
// It agrees with SkipValue on every well-formed value. On malformed input it may not,
// because SkipValue may take the block scan; skipfast.go lists the differences.
type ValueScanner struct {
	state    uint8
	depth    int
	inString bool
	escaped  bool
	// fast selects the block scan; see ResetFast. isArray is the kind of container it
	// balances.
	fast    bool
	isArray bool
	lit     string // the bytes of a literal still to match
	// Bit d%64 of kinds[d/64] is set when the container opened at depth d+1 is an object.
	// Never cleared: push writes every bit before isObject reads it.
	kinds [MaxDepth/64 + 1]uint64
}

// The scanner's states. scanString is a value that is itself a string; a string inside a
// container is scanContainer with inString set.
const (
	scanValueStart uint8 = iota
	scanContainer
	scanString
	scanNumber
	scanLiteral
	scanDone
)

// Reset prepares the scanner for a new value.
func (s *ValueScanner) Reset() {
	s.state, s.depth, s.inString, s.escaped, s.lit = scanValueStart, 0, false, false, ""
	s.fast = false
}

// ResetFast prepares the scanner for a value that is stepped over rather than read,
// balancing containers with the block scan of skipfast.go. It is faster than after Reset
// but takes on that scan's divergences on malformed input, which skipfast.go lists. Where
// the block scan has no assembly it is the same as Reset.
func (s *ValueScanner) ResetFast() {
	s.Reset()
	s.fast = useSkipBlocks
}

// Feed advances the scan over the next chunk of the document. Chunks must be contiguous,
// and the first must start at the value's first byte, with leading whitespace already
// skipped. final says that no more bytes follow, so that a number ending the input is
// complete.
//
// It returns how many bytes of chunk belong to the value, whether the value ended within
// them, and an error if the value is malformed. With neither done nor an error, the whole
// chunk was consumed and the caller should feed more.
func (s *ValueScanner) Feed(chunk []byte, final bool) (n int, done bool, err error) {
	i := 0
	if s.state == scanValueStart {
		if len(chunk) == 0 {
			if final {
				return 0, false, ErrTruncated
			}
			return 0, false, nil
		}
		switch c := chunk[0]; c {
		case '"':
			s.state = scanString
		case '{':
			s.state, s.isArray = scanContainer, false
			s.push(true)
		case '[':
			s.state, s.isArray = scanContainer, true
			s.push(false)
		case 't':
			s.state, s.lit = scanLiteral, "rue"
		case 'f':
			s.state, s.lit = scanLiteral, "alse"
		case 'n':
			s.state, s.lit = scanLiteral, "ull"
		default:
			if !isNumberByte(c) {
				return 0, false, ErrBadNumber
			}
			s.state = scanNumber
		}
		i = 1
	}
	switch s.state {
	case scanNumber:
		for ; i < len(chunk); i++ {
			if !isNumberByte(chunk[i]) {
				s.state = scanDone
				return i, true, nil
			}
		}
		if final {
			s.state = scanDone
			return i, true, nil
		}
		return i, false, nil

	case scanLiteral:
		for s.lit != "" && i < len(chunk) {
			if chunk[i] != s.lit[0] {
				return i, false, ErrInvalidJSON
			}
			s.lit = s.lit[1:]
			i++
		}
		if s.lit == "" {
			s.state = scanDone
			return i, true, nil
		}
		if final {
			// As in SkipValue, an incomplete literal is invalid, not truncated.
			return i, false, ErrInvalidJSON
		}
		return i, false, nil

	case scanString:
		end, closed := s.stringBody(chunk, i)
		if closed {
			s.state = scanDone
			return end, true, nil
		}
		if final {
			return end, false, ErrTruncated
		}
		return end, false, nil

	case scanContainer:
		if s.fast {
			return s.containerFast(chunk, i, final)
		}
		return s.container(chunk, i, final)
	}
	return i, true, nil // scanDone: the caller fed past the end
}

// container is the flat form of skipDepth's recursion. A closer of the kind the innermost
// container did not open is stepped over.
func (s *ValueScanner) container(chunk []byte, i int, final bool) (int, bool, error) {
	for {
		if s.inString {
			end, closed := s.stringBody(chunk, i)
			if !closed {
				if final {
					return end, false, ErrTruncated
				}
				return end, false, nil
			}
			s.inString = false
			i = end
		}
		if i >= len(chunk) {
			break
		}
		i = indexStructuralAt(chunk, i)
		if i >= len(chunk) {
			break
		}
		switch chunk[i] {
		case '{', '[':
			if s.depth == MaxDepth {
				return i, false, ErrMaxDepth
			}
			s.push(chunk[i] == '{')
			i++
		case '}', ']':
			if s.isObject() == (chunk[i] == '}') {
				s.depth--
				if s.depth == 0 {
					s.state = scanDone
					return i + 1, true, nil
				}
			}
			i++
		default: // '"'
			s.inString = true
			i++
		}
	}
	if final {
		return i, false, ErrTruncated
	}
	return i, false, nil
}

// containerFast is skipContainerFast's balance, resumed at each chunk boundary. The block
// scan starts outside a string with no escape pending, so a chunk that begins inside a
// string is first walked out of it.
//
// The tail loop repeats skipContainerBlocks' deliberately: sharing it would cost every
// small container skip a call.
func (s *ValueScanner) containerFast(chunk []byte, i int, final bool) (int, bool, error) {
	pos := i
	if s.escaped {
		// A backslash ended the previous chunk, so this byte is inert, outside a string
		// as in the block scan.
		if pos >= len(chunk) {
			if final {
				return pos, false, ErrTruncated
			}
			return pos, false, nil
		}
		s.escaped = false
		pos++
	}
	if s.inString {
		end, closed := s.stringBody(chunk, pos)
		if !closed {
			if final {
				return end, false, ErrTruncated
			}
			return end, false, nil
		}
		s.inString = false
		pos = end
	}
	if useSkipBlocks && pos+64 <= len(chunk) {
		// Cut at the last full block so that the carried state is exact for the next
		// byte. A skipBlocks that takes the tail would read it as an overlapping block,
		// whose carry is not that of the chunk's last byte.
		full := pos + (len(chunk)-pos)&^63
		end, d, pe, pis := skipBlocks(chunk[:full], pos, s.depth, s.isArray)
		if end >= 0 {
			s.state = scanDone
			return end, true, nil
		}
		pos = full
		s.depth, s.inString, s.escaped = d, pis != 0, pe != 0
	}
	open, close := byte('{'), byte('}')
	if s.isArray {
		open, close = '[', ']'
	}
	inStr, esc := s.inString, s.escaped
	for ; uint(pos) < uint(len(chunk)); pos++ {
		c := chunk[pos]
		if esc {
			esc = false
			continue
		}
		if inStr {
			switch c {
			case '\\':
				esc = true
			case '"':
				inStr = false
			}
			continue
		}
		switch c {
		case '"':
			inStr = true
		case open:
			s.depth++
		case close:
			s.depth--
			if s.depth == 0 {
				s.state = scanDone
				return pos + 1, true, nil
			}
		}
	}
	s.inString, s.escaped = inStr, esc
	if final {
		return pos, false, ErrTruncated
	}
	return pos, false, nil
}

// stringBody advances past the body of a string whose opening quote is already consumed,
// returning the index just past its closing quote and whether that was within chunk. An
// escape split between chunks carries over in s.escaped.
func (s *ValueScanner) stringBody(chunk []byte, i int) (int, bool) {
	for {
		if s.escaped {
			if i >= len(chunk) {
				return i, false
			}
			s.escaped = false
			i++
		}
		e := indexCloseOrEscapeAt(chunk, i)
		if uint(e) >= uint(len(chunk)) {
			return len(chunk), false
		}
		if chunk[e] == '"' {
			return e + 1, true
		}
		s.escaped = true
		i = e + 1
	}
}

// push opens a container of the given kind one level deeper.
func (s *ValueScanner) push(object bool) {
	d := s.depth
	if object {
		s.kinds[d/64] |= 1 << (uint(d) % 64)
	} else {
		s.kinds[d/64] &^= 1 << (uint(d) % 64)
	}
	s.depth = d + 1
}

// isObject reports whether the innermost open container is an object.
func (s *ValueScanner) isObject() bool {
	d := s.depth - 1
	return s.kinds[d/64]&(1<<(uint(d)%64)) != 0
}
