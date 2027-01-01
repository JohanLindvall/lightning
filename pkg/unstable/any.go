package unstable

// An empty array has no mutable backing. Reusing its boxed slice header avoids
// a heap allocation per [] while preserving a non-nil []any with zero capacity;
// appending to a returned slice always allocates its own backing.
var emptyAnyArray any = []any{}

// DecodeValue decodes an arbitrary JSON value at data[i] into the standard Go
// representation (nil, bool, float64, string, []any, map[string]any).
//
// It reads through this package's readers, so it inherits their accept set
// rather than the JSON grammar's: numbers take ReadFloat64OrNull's superset (a leading
// '+', leading zeros, an empty integer part or fraction — DecodeValue("+5") is
// float64(5), and so is the element of "[+5]"; see ParseFloat for the full
// list), and strings come back with their bytes verbatim, invalid UTF-8
// included, where encoding/json coerces to U+FFFD (see ReadStringOrNull). Both
// leniencies are shared with Valid, which is what lets Valid promise it accepts
// exactly what this does.
func DecodeValue(data []byte, i int) (any, int, error) {
	return decodeValue(nil, data, i, false, false, 0)
}

// DecodeValueNumber is DecodeValue with every JSON number decoded as a
// json.Number holding its literal — encoding/json's UseNumber — rather than a
// float64, so "0.95" survives exactly and an integer past 2^53 is not rounded.
// The literal is checked by the same scan the float path uses; nothing else
// changes.
func DecodeValueNumber(data []byte, i int) (any, int, error) {
	return decodeValue(nil, data, i, false, true, 0)
}

// DecodeValueNumberCompact is DecodeValueNumber for compact input.
func DecodeValueNumberCompact(data []byte, i int) (any, int, error) {
	return decodeValue(nil, data, i, true, true, 0)
}

// DecodeValueCompact is DecodeValue for compact JSON — input with no whitespace
// between tokens — skipping the inter-token whitespace scans DecodeValue makes
// while walking objects and arrays. The generator routes the dynamic any/map
// value path here for a //lightning:compact decoder. On compact input it behaves
// identically to DecodeValue but faster; given inter-token whitespace it may
// report an error.
func DecodeValueCompact(data []byte, i int) (any, int, error) {
	return decodeValue(nil, data, i, true, false, 0)
}

// decodeAnyRoot decodes the outermost container, at data[i], with an anyState
// from the pool. An empty one needs none, and documents are full of them.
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

// decodeValue decodes the value at data[i]. depth is the number of enclosing
// objects/arrays; the two container cases pass depth+1 and refuse to descend past
// MaxDepth, which is what keeps a deeply nested document from exhausting the
// stack (see MaxDepth). Only container entry pays for the bound — one compare per
// '{' or '[', nothing on the scalar paths. d is nil for the outermost value: a
// scalar there — a generated map[string]any decoder asks for one at a time — is
// boxed the ordinary way, and a container fetches a state (decodeAnyRoot).
func decodeValue(d *anyState, data []byte, i int, compact, number bool, depth int) (any, int, error) {
	if uint(i) >= uint(len(data)) {
		return nil, i, ErrTruncated
	}
	switch data[i] {
	case '"':
		// Inline no-escape string fast path (the readKey inline trick, applied
		// by hand): decodeValue is recursive and never inlines, so the added
		// body is free, while the common clean string skips the non-inlined
		// ReadStringOrNull call — only the SIMD scan itself remains
		// (indexCloseOrEscape inlines here). The any path always copies, so
		// string(data[i+1:e]) builds the same value. An escape continues at
		// the position already found rather than rescanning the clean prefix
		// inside ReadStringOrNull.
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
			// The literal itself, copied: a json.Number is a string, and the
			// value outlives the buffer it was scanned from.
			return d.boxString(data[i:end], numberType), end, nil
		}
		return d.boxFloat(f), end, nil
	}
}

// decodeAnyObject decodes the object at data[i]. At depth 0, which only
// decodeAnyMap passes, it leaves the members on d.members for the caller to
// move into a map of its own.
func decodeAnyObject(d *anyState, data []byte, i int, compact, number bool, depth int) (any, int, error) {
	if depth > MaxDepth {
		return nil, i, ErrMaxDepth
	}
	// data[i] == '{'
	i++
	base := len(d.members)
	// The loop top is reached only after '{' or after a comma, and a '}' after
	// a member returns from the post-value check below — so '}' here on a
	// non-first iteration is a trailing comma ({"a":1,}), rejected as
	// encoding/json does (the first-iteration flag matches the generated
	// decoders).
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
		// Inline no-escape key fast path (the readKey inline trick, applied by
		// hand): decodeAnyObject is recursive and never inlines, so the added
		// body is free, while the common clean key skips the non-inlined
		// ReadKey call. The map insert needs a copied key either way (ReadKey's
		// clean result aliases data), so the fast path copies with
		// string(rest[:k]) up front and the insert below drops the defensive
		// string([]byte(key)) re-copy; an escaped key, truncated input, or a
		// non-string falls back to ReadKey, whose error identities and
		// positions are unchanged.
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
			// Reached only for an escaped key (the inline scan above catches
			// every clean one, and a truncated key errors), and ReadKey's
			// escaped path returns a fresh never-reused buffer — safe to own
			// without another copy.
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

// decodeAnyArray decodes the array at data[i]. At depth 0, which only
// decodeAnySlice passes, it leaves the elements on d.vals for the caller to
// move into a slice of its own.
func decodeAnyArray(d *anyState, data []byte, i int, compact, number bool, depth int) (any, int, error) {
	if depth > MaxDepth {
		return nil, i, ErrMaxDepth
	}
	// data[i] == '['
	i = SkipWSCompact(data, i+1, compact)
	if uint(i) >= uint(len(data)) {
		return nil, i, ErrTruncated
	}
	if data[i] == ']' {
		return emptyAnyArray, i + 1, nil
	}
	base := len(d.vals)
	// As in decodeFloat64Slice, run counts down to off on unproductive kernel
	// calls. The element a productive one stopped at is the scalar code's.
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
