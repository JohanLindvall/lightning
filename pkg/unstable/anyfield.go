package unstable

// DecodeAnySlice decodes a JSON array, or null, into a []any field or root of a
// generated decoder: one decode of the whole array rather than a DecodeValue
// per element, so the elements share one anyState and a fresh slice is made
// once. A non-nil *out is replaced in place, keeping its backing array. A fresh
// slice stays nil for an empty array, as in every generated slice decoder; on
// an error *out is left empty.
func DecodeAnySlice(out *[]any, data []byte, i int) (int, error) {
	return decodeAnySlice(out, data, i, false)
}

// DecodeAnySliceCompact is DecodeAnySlice for compact input.
func DecodeAnySliceCompact(out *[]any, data []byte, i int) (int, error) {
	return decodeAnySlice(out, data, i, true)
}

func decodeAnySlice(out *[]any, data []byte, i int, compact bool) (int, error) {
	if uint(i) >= uint(len(data)) || data[i] != '[' {
		end, err := notOpen(data, i, ErrExpectArray)
		if err == nil {
			*out = nil
		}
		return end, err
	}
	*out = (*out)[:0]
	if j := i + 1; uint(j) < uint(len(data)) && data[j] == ']' {
		return i + 2, nil
	}
	d := anyStatePool.Get().(*anyState)
	// Depth 0 leaves the elements on d.vals; see decodeAnyArray.
	_, end, err := decodeAnyArray(d, data, i, compact, false, 0)
	if err == nil {
		*out = append(*out, d.vals...)
	}
	d.release()
	return end, err
}

// DecodeAnyMap decodes a JSON object, or null, into a map[string]any field or
// root of a generated decoder, as DecodeAnySlice does an array. Members are
// added to a non-nil *out, replacing those of the same key, as encoding/json
// does; on an error *out is unchanged.
func DecodeAnyMap(out *map[string]any, data []byte, i int) (int, error) {
	return decodeAnyMap(out, data, i, false)
}

// DecodeAnyMapCompact is DecodeAnyMap for compact input.
func DecodeAnyMapCompact(out *map[string]any, data []byte, i int) (int, error) {
	return decodeAnyMap(out, data, i, true)
}

func decodeAnyMap(out *map[string]any, data []byte, i int, compact bool) (int, error) {
	if uint(i) >= uint(len(data)) || data[i] != '{' {
		end, err := notOpen(data, i, ErrExpectObject)
		if err == nil {
			*out = nil
		}
		return end, err
	}
	if j := i + 1; uint(j) < uint(len(data)) && data[j] == '}' {
		if *out == nil {
			*out = map[string]any{}
		}
		return i + 2, nil
	}
	d := anyStatePool.Get().(*anyState)
	// Depth 0 leaves the members on d.members; see decodeAnyObject.
	_, end, err := decodeAnyObject(d, data, i, compact, false, 0)
	if err == nil {
		if *out == nil {
			*out = make(map[string]any, len(d.members))
		}
		for k := range d.members {
			(*out)[d.members[k].key] = d.members[k].val
		}
	}
	d.release()
	return end, err
}
