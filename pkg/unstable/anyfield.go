package unstable

// DecodeAnySlice decodes a JSON array, or null, into a []any field or root of a generated
// decoder. A non-nil *out is replaced in place, keeping its backing array; a nil one
// stays nil for an empty array, as in every generated slice decoder. An error inside the
// array leaves *out empty.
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
	// Depth 0 leaves the elements on d.vals.
	_, end, err := decodeAnyArray(d, data, i, compact, false, 0)
	if err == nil {
		*out = append(*out, d.vals...)
	}
	d.release()
	return end, err
}

// DecodeAnyMap decodes a JSON object, or null, into a map[string]any field or root of a
// generated decoder. Members are added to a non-nil *out, replacing those of the same
// key, as encoding/json does. On an error *out is unchanged.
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
	// Depth 0 leaves the members on d.members.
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
