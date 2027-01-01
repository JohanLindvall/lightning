package unstable

// emptyAnyArray is shared by every decoded []: it has no backing to mutate, and an append
// to it allocates.
var emptyAnyArray any = []any{}

// DecodeValue decodes an arbitrary JSON value at data[i] into the standard Go
// representation (nil, bool, float64, string, []any, map[string]any).
//
// It accepts what this package's readers accept rather than the JSON grammar: numbers
// take ReadFloat64OrNull's superset ("+5" and "[+5]" decode; see ParseFloat), and strings
// keep invalid UTF-8 verbatim where encoding/json coerces it to U+FFFD (see
// ReadStringOrNull). Valid accepts exactly the same documents.
func DecodeValue(data []byte, i int) (any, int, error) {
	return decodeValue(nil, data, i, false, false, 0)
}

// DecodeValueNumber is DecodeValue with every JSON number decoded as a json.Number
// holding a copy of its literal, like encoding/json's UseNumber. The accepted numbers are
// the same.
func DecodeValueNumber(data []byte, i int) (any, int, error) {
	return decodeValue(nil, data, i, false, true, 0)
}

// DecodeValueNumberCompact is DecodeValueNumber for compact input.
func DecodeValueNumberCompact(data []byte, i int) (any, int, error) {
	return decodeValue(nil, data, i, true, true, 0)
}

// DecodeValueCompact is DecodeValue for JSON without whitespace between tokens, which it
// does not scan for. Given inter-token whitespace it may report an error.
func DecodeValueCompact(data []byte, i int) (any, int, error) {
	return decodeValue(nil, data, i, true, false, 0)
}

// decodeAnyRoot decodes the outermost container, at data[i], with an anyState from the
// pool. An empty container needs none.
func decodeAnyRoot(data []byte, i int, compact, number bool) (any, int, error) {
	if j := i + 1; uint(j) < uint(len(data)) {
		switch {
		case data[i] == '[' && data[j] == ']':
			return emptyAnyArray, i + 2, nil
		case data[i] == '{' && data[j] == '}':
			return map[string]any{}, i + 2, nil
		}
	}
	d := anyStatePool.Get().(*anyState)
	v, end, err := decodeValue(d, data, i, compact, number, 0)
	d.release()
	return v, end, err
}

// decodeValue decodes the value at data[i]. depth is the number of enclosing containers,
// bounded by MaxDepth to protect the stack. d is nil for the outermost value: a scalar
// there is boxed the ordinary way, and a container fetches a state (decodeAnyRoot).
func decodeValue(d *anyState, data []byte, i int, compact, number bool, depth int) (any, int, error) {
	if uint(i) >= uint(len(data)) {
		return nil, i, ErrTruncated
	}
	switch data[i] {
	case '"':
		// ReadStringOrNull's clean-string path, written out to save a call. An escape
		// continues from the position already found.
		e := indexCloseOrEscapeAt(data, i+1)
		if uint(e) >= uint(len(data)) {
			return "", len(data), ErrTruncated
		}
		if data[e] == '"' {
			return d.boxString(data[i+1:e], stringType), e + 1, nil
		}
		s, end, err := decodeStringEscaped(data, i+1, e)
		return s, end, err
	case '{':
		if d == nil {
			return decodeAnyRoot(data, i, compact, number)
		}
		return decodeAnyObject(d, data, i, compact, number, depth+1)
	case '[':
		if d == nil {
			return decodeAnyRoot(data, i, compact, number)
		}
		return decodeAnyArray(d, data, i, compact, number, depth+1)
	case 't', 'f':
		b, end, err := ReadBoolOrNull(data, i)
		return b, end, err
	case 'n':
		end, err := ExpectNull(data, i)
		return nil, end, err
	default:
		f, end, err := ReadFloat64OrNull(data, i)
		if err != nil {
			return nil, end, err
		}
		if number {
			return d.boxString(data[i:end], numberType), end, nil
		}
		return d.boxFloat(f), end, nil
	}
}

// decodeAnyObject decodes the object at data[i], which is '{'. At depth 0, which only
// decodeAnyMap passes, it leaves the members on d.members for the caller to move into a
// map of its own.
func decodeAnyObject(d *anyState, data []byte, i int, compact, number bool, depth int) (any, int, error) {
	if depth > MaxDepth {
		return nil, i, ErrMaxDepth
	}
	i++
	base := len(d.members)
	// A '}' here on any iteration but the first follows a comma, and is rejected as
	// encoding/json does.
	for first := true; ; first = false {
		i = SkipWSCompact(data, i, compact)
		if uint(i) >= uint(len(data)) {
			return nil, i, ErrTruncated
		}
		if data[i] == '}' {
			if first {
				if depth == 0 {
					return nil, i + 1, nil
				}
				return map[string]any{}, i + 1, nil
			}
			return nil, i, ErrInvalidJSON
		}
		// ReadKey's clean-key path, written out to save a call. Everything else falls
		// back to ReadKey, which reports the errors.
		var key string
		ni := -1
		if data[i] == '"' {
			if e := indexCloseOrEscapeAt(data, i+1); uint(e) < uint(len(data)) && data[e] == '"' {
				key = d.internKey(data, i+1, e)
				ni = e + 1
			}
		}
		if ni < 0 {
			akey, aend, err := ReadKey(data, i)
			if err != nil {
				return nil, aend, err
			}
			// Only an escaped key gets here, and ReadKey unescapes into a fresh buffer,
			// so it needs no copy.
			key, ni = akey, aend
		}
		i = SkipWSCompact(data, ni, compact)
		if uint(i) >= uint(len(data)) || data[i] != ':' {
			return nil, i, ErrExpectColon
		}
		i = SkipWSCompact(data, i+1, compact)
		val, end, err := decodeValue(d, data, i, compact, number, depth)
		if err != nil {
			return nil, end, err
		}
		d.members = append(d.members, anyMember{key, val})
		i = SkipWSCompact(data, end, compact)
		if uint(i) >= uint(len(data)) {
			return nil, i, ErrTruncated
		}
		if data[i] == '}' {
			if depth == 0 {
				return nil, i + 1, nil
			}
			ms := d.members[base:]
			d.maxMembers = max(d.maxMembers, len(d.members))
			m := make(map[string]any, len(ms))
			for k := range ms {
				m[ms[k].key] = ms[k].val
			}
			d.members = d.members[:base]
			return m, i + 1, nil
		}
		if data[i] != ',' {
			return nil, i, ErrInvalidJSON
		}
		i++
	}
}

// decodeAnyArray decodes the array at data[i], which is '['. At depth 0, which only
// decodeAnySlice passes, it leaves the elements on d.vals for the caller to move into a
// slice of its own.
func decodeAnyArray(d *anyState, data []byte, i int, compact, number bool, depth int) (any, int, error) {
	if depth > MaxDepth {
		return nil, i, ErrMaxDepth
	}
	i = SkipWSCompact(data, i+1, compact)
	if uint(i) >= uint(len(data)) {
		return nil, i, ErrTruncated
	}
	if data[i] == ']' {
		return emptyAnyArray, i + 1, nil
	}
	base := len(d.vals)
	// As in decodeFloat64Slice, run counts down to off on unproductive kernel calls. The
	// element a productive call stopped at goes to the scalar code.
	run := 1
	if number || !useFloatRun {
		run = 0
	}
	for {
		if run != 0 && (data[i]-'0' <= 9 || data[i] == '-') && uint(i)+80 <= uint(len(data)) {
			p, closed := d.floatRun(data, i)
			if closed {
				return d.closeArray(base, depth), p + 1, nil
			}
			if p != i {
				i, run = SkipWS(data, p), 2
				if uint(i) >= uint(len(data)) {
					return nil, i, ErrTruncated
				}
				if data[i] == ']' {
					return nil, i, ErrInvalidJSON // trailing comma
				}
			} else {
				run--
			}
		}
		val, end, err := decodeValue(d, data, i, compact, number, depth)
		if err != nil {
			return nil, end, err
		}
		d.vals = append(d.vals, val)
		i = SkipWSCompact(data, end, compact)
		if uint(i) >= uint(len(data)) {
			return nil, i, ErrTruncated
		}
		if data[i] == ']' {
			return d.closeArray(base, depth), i + 1, nil
		}
		if data[i] != ',' {
			return nil, i, ErrInvalidJSON
		}
		i = SkipWSCompact(data, i+1, compact)
		if uint(i) >= uint(len(data)) {
			return nil, i, ErrTruncated
		}
		if data[i] == ']' {
			return nil, i, ErrInvalidJSON // trailing comma
		}
	}
}
