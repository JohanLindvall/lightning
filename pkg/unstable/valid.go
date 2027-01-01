package unstable

// strictStackWords sizes SkipValueStrict's bitset: one bit per open container.
const strictStackWords = MaxDepth/64 + 1

// SkipValueStrict parses the JSON value at data[i] and returns the offset just past it,
// or an error if it is not well-formed JSON as this library defines it. It is the
// validating counterpart of SkipValue: it rejects "[1,]" and "[1 2 3]". It decodes and
// allocates nothing. It backs pkg/json.Valid, and generated ",lax" fields use it to tell
// a type mismatch, which they swallow, from a syntax error, which they report.
//
// It accepts what DecodeAny accepts, not what encoding/json does; pkg/json.Valid
// documents the differences. Numbers go through ReadFloat64OrNull so that the two agree
// by construction; the SIMD walks pass over only numbers that reader accepts.
//
// It is a flat loop over a fixed bitset of container kinds, set for an object, so nesting
// uses no goroutine stack; past MaxDepth it returns ErrMaxDepth. scanValue wants a value,
// scanKey a member's key and colon, and scanAfter a comma or the enclosing close. The
// locals are declared up front because goto may not jump over a declaration.
func SkipValueStrict(data []byte, i int) (int, error) {
	var (
		stack  [strictStackWords]uint64
		depth  int
		isObj  bool
		err    error
		closed int
	)
	n := len(data)

scanValue:
	if uint(i) >= uint(n) {
		return i, ErrTruncated
	}
	switch data[i] {
	case '{':
		if depth == MaxDepth {
			return i, ErrMaxDepth
		}
		stack[depth/64] |= 1 << (depth % 64)
		depth++
		i = SkipWS(data, i+1)
		// Completing an empty object here lets scanKey reject '}' as a trailing comma.
		if uint(i) < uint(n) && data[i] == '}' {
			i++
			depth--
			goto scanAfter
		}
		goto scanKey
	case '[':
		if depth == MaxDepth {
			return i, ErrMaxDepth
		}
		stack[depth/64] &^= 1 << (depth % 64)
		depth++
		i = SkipWS(data, i+1)
		// Completing an empty array here lets scanValue reject ']' as a trailing comma.
		if uint(i) < uint(n) && data[i] == ']' {
			i++
			depth--
			goto scanAfter
		}
		// The SIMD walks skip the plain decimals of an array of numbers, or whole points
		// of an array of arrays of numbers, and hand back at anything else. The first
		// element's first byte picks the walk, so each kind of array pays for its own
		// test only. A walk may enter arrays one level deeper.
		if uint(i) < uint(n) && depth < MaxDepth {
			if c := data[i]; c-'0' <= 9 || c == '-' {
				if useValidRun {
					if i, closed = validNumberRun(data, i); closed != 0 {
						i++
						depth--
						goto scanAfter
					}
					i = SkipWS(data, i)
				}
			} else if c == '[' && useValidPoints && uint(i+1) < uint(n) {
				if c = data[i+1]; c-'0' <= 9 || c == '-' || c <= ' ' {
					if i, closed = validPointsRun(data, i); closed != 0 {
						i++
						depth--
						goto scanAfter
					}
					i = SkipWS(data, i)
				}
			}
		}
		goto scanValue
	case '"':
		// Only an escape needs the validating loop, which resumes at the backslash.
		i = indexCloseOrEscapeAt(data, i+1)
		if uint(i) >= uint(n) {
			return i, ErrTruncated
		}
		if data[i] == '"' {
			i++
		} else if i, err = strictStringEscaped(data, i); err != nil {
			return i, err
		}
	case 't':
		if !hasLiteral(data, i, "true") {
			return i, ErrInvalidJSON
		}
		i += len("true")
	case 'f':
		if !hasLiteral(data, i, "false") {
			return i, ErrInvalidJSON
		}
		i += len("false")
	case 'n':
		if !hasLiteral(data, i, "null") {
			return i, ErrInvalidJSON
		}
		i += len("null")
	case ']', '}':
		// A trailing comma. ReadFloat64OrNull would reject it too, but as ErrBadNumber;
		// generated container loops report ErrInvalidJSON.
		return i, ErrInvalidJSON
	default:
		if _, i, err = ReadFloat64OrNull(data, i); err != nil {
			return i, err
		}
	}

scanAfter:
	if depth == 0 {
		// The caller decides what may follow the value.
		return i, nil
	}
	i = SkipWS(data, i)
	if uint(i) >= uint(n) {
		return i, ErrTruncated
	}
	isObj = stack[(depth-1)/64]&(1<<((depth-1)%64)) != 0
	switch data[i] {
	case ',':
		i = SkipWS(data, i+1)
		if isObj {
			goto scanKey
		}
		goto scanValue
	case '}':
		if !isObj {
			return i, ErrInvalidJSON // brackets must match by kind
		}
		i++
		depth--
		goto scanAfter
	case ']':
		if isObj {
			return i, ErrInvalidJSON
		}
		i++
		depth--
		goto scanAfter
	}
	return i, ErrInvalidJSON

scanKey:
	// i is never at the '}' of an empty object, so a '}' here is a trailing comma.
	if uint(i) >= uint(n) {
		return i, ErrTruncated
	}
	if data[i] != '"' {
		return i, ErrInvalidJSON
	}
	i = indexCloseOrEscapeAt(data, i+1)
	if uint(i) >= uint(n) {
		return i, ErrTruncated
	}
	if data[i] == '"' {
		i++
	} else if i, err = strictStringEscaped(data, i); err != nil {
		return i, err
	}
	i = SkipWS(data, i)
	if uint(i) >= uint(n) || data[i] != ':' {
		return i, ErrExpectColon
	}
	i = SkipWS(data, i+1)
	goto scanValue
}

// hasLiteral reports whether the keyword lit sits at data[i].
func hasLiteral(data []byte, i int, lit string) bool {
	return i+len(lit) <= len(data) && string(data[i:i+len(lit)]) == lit
}

// strictStringEscaped checks a string from its first backslash, data[i], and returns the
// offset just past its closing quote. It accepts what the decoder's string readers
// accept: raw control bytes pass, and surrogate pairing is not checked.
func strictStringEscaped(data []byte, i int) (int, error) {
	for {
		// data[i] == '\\'
		i++
		if uint(i) >= uint(len(data)) {
			return i, ErrTruncated
		}
		if unescByte[data[i]] != 0 {
			i++
		} else if data[i] == 'u' {
			hex := data[i+1:]
			if len(hex) < 4 {
				return i, ErrTruncated
			}
			// Only validity matters: any non-hex byte sets bit 16.
			if hexNibble[hex[0]]|hexNibble[hex[1]]|hexNibble[hex[2]]|hexNibble[hex[3]] >= 1<<16 {
				return i, ErrBadUnicode
			}
			i += 5
		} else {
			return i, ErrBadEscape
		}
		// Consecutive escapes and the closing quote have no literal run to scan.
		if uint(i) < uint(len(data)) && data[i] != '\\' && data[i] != '"' {
			i = indexCloseOrEscapeAt(data, i)
		}
		if uint(i) >= uint(len(data)) {
			return i, ErrTruncated
		}
		if data[i] == '"' {
			return i + 1, nil
		}
	}
}
