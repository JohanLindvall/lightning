package json

import (
	"errors"

	"github.com/JohanLindvall/lightning/pkg/unstable"
)

// GetMany looks up several top-level members of the object in data in a single pass and
// returns their raw values in the order of keys.
//
// The results are written into out[:0], which is reallocated if too small, and returned
// with length len(keys). out[n] is the value for keys[n], following [Get]'s conventions
// and aliasing data, or nil if the key is absent. A member whose value is null yields the
// bytes "null". The first occurrence of a duplicate key wins.
//
// A missing key is not an error. A root that is not an object, or malformed or truncated
// JSON, returns an error together with out as filled so far. GetMany returns as soon as
// every key has been found, without checking the rest of the object.
func GetMany(data []byte, keys []string, out [][]byte) ([][]byte, error) {
	return getMany(data, keys, out, false)
}

// GetManyCompact is GetMany for input with no whitespace between tokens. It is faster,
// but may report an error if there is any. Whitespace around the document is tolerated.
func GetManyCompact(data []byte, keys []string, out [][]byte) ([][]byte, error) {
	return getMany(data, keys, out, true)
}

func getMany(data []byte, keys []string, out [][]byte, compact bool) ([][]byte, error) {
	out = resetValues(out, len(keys))
	i := unstable.SkipWS(data, 0)
	if uint(i) >= uint(len(data)) {
		return out, unstable.ErrTruncated
	}
	if data[i] != '{' {
		return out, unstable.ErrExpectObject
	}
	i++
	found := 0
	for {
		i = unstable.SkipWSCompact(data, i, compact)
		if uint(i) >= uint(len(data)) {
			return out, unstable.ErrTruncated
		}
		if data[i] == '}' {
			return out, nil
		}
		// ReadKey's no-escape path, written out here and in the other walkers: ReadKey
		// does not inline, and neither would a helper holding this block.
		var key string
		var ni int
		if data[i] != '"' {
			return out, unstable.ErrInvalidJSON
		}
		ks := i + 1
		if e := unstable.IndexCloseOrEscapeAt(data, ks); uint(e) < uint(len(data)) && data[e] == '"' {
			key, ni = unstable.UnsafeStr(data[ks:e]), e+1
		} else {
			var err error
			if key, ni, err = unstable.ReadKey(data, i); err != nil {
				return out, err
			}
		}
		i = unstable.SkipWSCompact(data, ni, compact)
		if uint(i) >= uint(len(data)) || data[i] != ':' {
			return out, unstable.ErrExpectColon
		}
		i = unstable.SkipWSCompact(data, i+1, compact)
		start := i
		// SkipValue's arms, written out to spare short values its call; see arrayEach.
		// Members are more often strings than numbers, so strings are tested first.
		if uint(i) >= uint(len(data)) {
			return out, unstable.ErrTruncated
		}
		var end int
		var err error
		switch c := data[i]; {
		case c == '"':
			end, err = unstable.SkipString(data, i)
		case c == '{':
			end, err = unstable.SkipObject(data, i)
		case uint(c)-'-' <= 12:
			end, err = unstable.SkipNumber(data, i)
		default:
			end, err = unstable.SkipValue(data, i)
		}
		if err != nil {
			return out, err
		}
		// The key compare leads because it fails on length for almost every member. Every
		// matching entry is filled, so duplicate keys in the request all get the value.
		for n, k := range keys {
			if k == key && out[n] == nil {
				out[n] = data[start:end]
				found++
			}
		}
		if found == len(keys) {
			return out, nil // every requested key found; skip the rest
		}
		i = unstable.SkipWSCompact(data, end, compact)
		if uint(i) >= uint(len(data)) {
			return out, unstable.ErrTruncated
		}
		switch data[i] {
		case '}':
			return out, nil
		case ',':
			i++
		default:
			return out, unstable.ErrInvalidJSON
		}
	}
}

// resetValues returns out with n nil slots, reusing its backing when it can.
func resetValues(out [][]byte, n int) [][]byte {
	if cap(out) < n {
		return make([][]byte, n)
	}
	out = out[:n]
	clear(out)
	return out
}

// GetPaths looks up several object-key paths in data in a single pass. It is the
// multi-path form of [Get]: out[n] receives the raw value at paths[n], aliasing data, or
// nil if the path is absent. An empty path selects the document root. out is filled from
// out[:0], reallocated if too small, and returned.
//
// The first occurrence of a duplicate key wins, for descent as well as for the value, and
// duplicate paths are all filled.
//
// Each path resolves as Get would resolve it alone, even on malformed input. Descending
// into a value is stricter than skipping it, so a subtree that only one path enters may
// fail to be walked. The first such failure is returned as the error, without retracting
// other paths' values, and out is returned filled as far as the walk got.
func GetPaths(data []byte, paths [][]string, out [][]byte) ([][]byte, error) {
	return getPaths(data, paths, out, false)
}

// GetPathsCompact is GetPaths for input with no whitespace between tokens. It is faster,
// but may report an error if there is any. Whitespace around the document is tolerated.
func GetPathsCompact(data []byte, paths [][]string, out [][]byte) ([][]byte, error) {
	return getPaths(data, paths, out, true)
}

func getPaths(data []byte, paths [][]string, out [][]byte, compact bool) ([][]byte, error) {
	out = resetValues(out, len(paths))
	i := unstable.SkipWS(data, 0)
	if uint(i) >= uint(len(data)) {
		return out, unstable.ErrTruncated
	}
	// One scratch holds the active-index set of every recursion level. The walk is
	// depth-first, so there is at most one set of <= len(paths) per level. At this size
	// append never reallocates, which the parents' sub-slices rely on.
	maxDepth := 0
	for _, p := range paths {
		maxDepth = max(maxDepth, len(p))
	}
	var stackbuf [32]int
	need := len(paths) * (maxDepth + 1)
	var scratch []int
	if need <= len(stackbuf) {
		scratch = stackbuf[:0]
	} else {
		scratch = make([]int, 0, need)
	}
	// Duplicate empty paths are all filled from one scan.
	var root []byte
	rootCaptured := false
	for n, p := range paths {
		if len(p) == 0 {
			if !rootCaptured {
				end, err := unstable.SkipValue(data, i)
				if err != nil {
					return out, err
				}
				rootCaptured = true
				root = data[i:end]
			}
			out[n] = root
		} else {
			scratch = append(scratch, n)
		}
	}
	active := scratch
	if len(active) == 0 {
		return out, nil
	}
	if data[i] != '{' {
		return out, unstable.ErrExpectObject
	}
	free := scratch[len(active):cap(scratch)]
	_, err, _ := walkPaths(data, i, 0, active, free, paths, out, compact)
	return out, err
}

// walkPaths walks the object at data[i] (data[i] == '{') for the paths in active, which
// are indices into paths, at the given depth. free is the unused tail of the shared
// scratch, where a child's active set is built; see getPaths.
//
// It returns (end, err, fatal). If fatal, the object could not be walked and end is where
// it gave up. Otherwise end is just past the object's '}' and err is the first failure
// recovered from inside it.
func walkPaths(data []byte, i, depth int, active, free []int, paths [][]string, out [][]byte, compact bool) (int, error, bool) {
	var firstErr error // first recovered failure; reported once the frame completes
	i++                // step over '{'
	for {
		i = unstable.SkipWSCompact(data, i, compact)
		if uint(i) >= uint(len(data)) {
			return i, unstable.ErrTruncated, true
		}
		if data[i] == '}' {
			return i + 1, firstErr, false
		}
		// See getMany.
		var key string
		var ni int
		if data[i] != '"' {
			return i, unstable.ErrInvalidJSON, true
		}
		ks := i + 1
		if e := unstable.IndexCloseOrEscapeAt(data, ks); uint(e) < uint(len(data)) && data[e] == '"' {
			key, ni = unstable.UnsafeStr(data[ks:e]), e+1
		} else {
			var err error
			if key, ni, err = unstable.ReadKey(data, i); err != nil {
				return ni, err, true
			}
		}
		i = unstable.SkipWSCompact(data, ni, compact)
		if uint(i) >= uint(len(data)) || data[i] != ':' {
			return i, unstable.ErrExpectColon, true
		}
		i = unstable.SkipWSCompact(data, i+1, compact)
		start := i

		// Split the paths on this key into those that continue past it and those that end
		// here.
		recurse := free[:0]
		ending := false
		for _, p := range active {
			if paths[p][depth] != key {
				continue
			}
			if depth+1 == len(paths[p]) {
				ending = true
			} else {
				recurse = append(recurse, p)
			}
		}

		var end int
		if len(recurse) > 0 && uint(start) < uint(len(data)) && data[start] == '{' {
			werr, fatal := error(nil), false
			end, werr, fatal = walkPaths(data, start, depth+1, recurse, free[len(recurse):], paths, out, compact)
			if werr != nil {
				// Re-skipping the member as a shorter path would gives the other paths,
				// and the members that follow, what they would have got alone. firstErr
				// holds the failure until the frame completes.
				var ok bool
				if end, ok = recoverDescent(data, start, end, fatal); !ok {
					return end, werr, true // not even skippable: give up here
				}
				if firstErr == nil {
					firstErr = werr
				}
			}
		} else {
			// SkipValue's arms, written out; see getMany.
			var err error
			if uint(start) >= uint(len(data)) {
				return start, unstable.ErrTruncated, true
			}
			switch c := data[start]; {
			case c == '"':
				end, err = unstable.SkipString(data, start)
			case c == '{':
				end, err = unstable.SkipObject(data, start)
			case uint(c)-'-' <= 12:
				end, err = unstable.SkipNumber(data, start)
			default:
				end, err = unstable.SkipValue(data, start)
			}
			if err != nil {
				return end, err, true
			}
		}
		if ending || len(recurse) > 0 {
			// Capture the paths that end here, and drop every matched path so that a
			// later duplicate of the key is ignored, as in Get. Compacting active in
			// place is safe: the parent rebuilds it for its next member, and shrinking it
			// does not move free.
			w := 0
			for _, p := range active {
				if paths[p][depth] != key {
					active[w] = p
					w++
					continue
				}
				if out[p] == nil && depth+1 == len(paths[p]) {
					out[p] = data[start:end]
				}
			}
			active = active[:w]
		}

		i = unstable.SkipWSCompact(data, end, compact)
		if uint(i) >= uint(len(data)) {
			return i, unstable.ErrTruncated, true
		}
		switch data[i] {
		case '}':
			return i + 1, firstErr, false
		case ',':
			i++
		default:
			return i, unstable.ErrInvalidJSON, true
		}
	}
}

// recoverDescent returns the end of a member whose descent reported an error. After a
// fatal one the member is skipped again with the lenient SkipValue; ok is false if that
// fails too. It is out of line to keep a malformed-input branch out of walkPaths' loop.
func recoverDescent(data []byte, start, end int, fatal bool) (int, bool) {
	if !fatal {
		return end, true
	}
	e, err := unstable.SkipValue(data, start)
	if err != nil {
		return end, false
	}
	return e, true
}

// Get returns the raw bytes of the value at the object-key path keys in data, and the
// offset at which it begins. The value aliases data. A string keeps its quotes and
// escapes, an object or array spans its brackets, and a scalar is the literal token. With
// no keys Get returns the whole root value.
//
// A missing key is ErrKeyNotFound. Descending through a value that is not an object is
// ErrExpectObject, with the offset left at that value. The first occurrence of a
// duplicate key wins.
func Get(data []byte, keys ...string) ([]byte, int, error) {
	return get(data, false, keys...)
}

// GetCompact is Get for input with no whitespace between tokens. It is faster, but may
// report an error if there is any. Whitespace around the document is tolerated.
func GetCompact(data []byte, keys ...string) ([]byte, int, error) {
	return get(data, true, keys...)
}

// Lookup is [Get] without the offset.
func Lookup(data []byte, keys ...string) ([]byte, error) {
	v, _, err := get(data, false, keys...)
	return v, err
}

// LookupCompact is Lookup for input with no whitespace between tokens. It is faster, but
// may report an error if there is any. Whitespace around the document is tolerated.
func LookupCompact(data []byte, keys ...string) ([]byte, error) {
	v, _, err := get(data, true, keys...)
	return v, err
}

func get(data []byte, compact bool, keys ...string) ([]byte, int, error) {
	i, err := descend(data, compact, keys)
	if err != nil {
		return nil, i, err
	}
	end, err := unstable.SkipValue(data, i)
	if err != nil {
		return nil, i, err
	}
	return data[i:end], i, nil
}

// descend returns the index of the value at the path keys, or of what stopped the
// descent.
func descend(data []byte, compact bool, keys []string) (int, error) {
	i := unstable.SkipWS(data, 0)
	for _, key := range keys {
		var err error
		if i, err = objectField(data, i, key, compact); err != nil {
			return i, err
		}
	}
	return i, nil
}

// stopped maps a callback's error to the walk's. Comparing directly first spares the
// common unwrapped ErrStop the errors.Is call.
func stopped(err error) error {
	if err == ErrStop || errors.Is(err, ErrStop) {
		return nil
	}
	return err
}

// ObjectEach calls fn for every member of the object at the object-key path keys in data,
// or of the root object with no keys. Duplicate keys are all visited. fn receives the
// decoded key and the raw value, which follows [Get]'s conventions. The value aliases
// data, and so does a key without escapes, so keep data unchanged while they are in use.
//
// A value that is not an object is ErrExpectObject and a missing key is ErrKeyNotFound,
// but null is an object with no members: fn is not called and ObjectEach returns nil. If
// fn returns an error, iteration stops and that error is returned, except that [ErrStop]
// makes the result nil.
func ObjectEach(data []byte, fn func(key string, value []byte) error, keys ...string) error {
	return objectEach(data, fn, false, keys...)
}

// ObjectEachCompact is ObjectEach for input with no whitespace between tokens. It is
// faster, but may report an error if there is any. Whitespace around the document is
// tolerated.
func ObjectEachCompact(data []byte, fn func(key string, value []byte) error, keys ...string) error {
	return objectEach(data, fn, true, keys...)
}

func objectEach(data []byte, fn func(key string, value []byte) error, compact bool, keys ...string) error {
	i, err := descend(data, compact, keys)
	if err != nil {
		return err
	}
	i = unstable.SkipWSCompact(data, i, compact)
	if uint(i) >= uint(len(data)) {
		return unstable.ErrTruncated
	}
	if data[i] != '{' {
		if isNullToken(data, i) {
			return nil
		}
		return unstable.ErrExpectObject
	}
	i++
	for {
		i = unstable.SkipWSCompact(data, i, compact)
		if uint(i) >= uint(len(data)) {
			return unstable.ErrTruncated
		}
		if data[i] == '}' {
			return nil
		}
		// See getMany.
		var key string
		var ni int
		if data[i] != '"' {
			return unstable.ErrInvalidJSON
		}
		ks := i + 1
		if e := unstable.IndexCloseOrEscapeAt(data, ks); uint(e) < uint(len(data)) && data[e] == '"' {
			key, ni = unstable.UnsafeStr(data[ks:e]), e+1
		} else {
			var err error
			if key, ni, err = unstable.ReadKey(data, i); err != nil {
				return err
			}
		}
		i = unstable.SkipWSCompact(data, ni, compact)
		if uint(i) >= uint(len(data)) || data[i] != ':' {
			return unstable.ErrExpectColon
		}
		i = unstable.SkipWSCompact(data, i+1, compact)
		start := i
		// SkipValue's arms, written out; see getMany.
		if uint(i) >= uint(len(data)) {
			return unstable.ErrTruncated
		}
		var end int
		var err error
		switch c := data[i]; {
		case c == '"':
			end, err = unstable.SkipString(data, i)
		case c == '{':
			end, err = unstable.SkipObject(data, i)
		case uint(c)-'-' <= 12:
			end, err = unstable.SkipNumber(data, i)
		default:
			end, err = unstable.SkipValue(data, i)
		}
		if err != nil {
			return err
		}
		if err := fn(key, data[start:end]); err != nil {
			return stopped(err)
		}
		i = unstable.SkipWSCompact(data, end, compact)
		if uint(i) >= uint(len(data)) {
			return unstable.ErrTruncated
		}
		switch data[i] {
		case '}':
			return nil
		case ',':
			i++
		default:
			return unstable.ErrInvalidJSON
		}
	}
}

// ArrayEach calls fn for every element of the array at the object-key path keys in data,
// or of the root array with no keys. fn receives the raw element, which follows [Get]'s
// conventions and aliases data, so keep data unchanged while it is in use.
//
// A value that is not an array is ErrExpectArray and a missing key is ErrKeyNotFound, but
// null is an array with no elements: fn is not called and ArrayEach returns nil. If fn
// returns an error, iteration stops and that error is returned, except that [ErrStop]
// makes the result nil.
func ArrayEach(data []byte, fn func(value []byte) error, keys ...string) error {
	return arrayEach(data, fn, false, keys...)
}

// ArrayEachCompact is ArrayEach for input with no whitespace between tokens. It is
// faster, but may report an error if there is any. Whitespace around the document is
// tolerated.
func ArrayEachCompact(data []byte, fn func(value []byte) error, keys ...string) error {
	return arrayEach(data, fn, true, keys...)
}

func arrayEach(data []byte, fn func(value []byte) error, compact bool, keys ...string) error {
	i, err := descend(data, compact, keys)
	if err != nil {
		return err
	}
	i = unstable.SkipWSCompact(data, i, compact)
	if uint(i) >= uint(len(data)) {
		return unstable.ErrTruncated
	}
	if data[i] != '[' {
		if isNullToken(data, i) {
			return nil
		}
		return unstable.ErrExpectArray
	}
	i++
	i = unstable.SkipWSCompact(data, i, compact)
	if uint(i) >= uint(len(data)) {
		return unstable.ErrTruncated
	}
	if data[i] == ']' {
		return nil
	}
	for {
		start := i
		// SkipValue's arms, written out: its call and frame cost as much as scanning a
		// short element. The first test covers '-' to '9', all of which SkipValue treats
		// as number bytes. Widening c before subtracting avoids a truncation.
		var end int
		var err error
		switch c := data[i]; {
		case uint(c)-'-' <= 12:
			end, err = unstable.SkipNumber(data, i)
		case c == '"':
			end, err = unstable.SkipString(data, i)
		case c == '{':
			end, err = unstable.SkipObject(data, i)
		default:
			end, err = unstable.SkipValue(data, i)
		}
		if err != nil {
			return err
		}
		if err := fn(data[start:end]); err != nil {
			return stopped(err)
		}
		i = unstable.SkipWSCompact(data, end, compact)
		if uint(i) >= uint(len(data)) {
			return unstable.ErrTruncated
		}
		switch data[i] {
		case ']':
			return nil
		case ',':
			i = unstable.SkipWSCompact(data, i+1, compact)
			if uint(i) >= uint(len(data)) {
				return unstable.ErrTruncated
			}
		default:
			return unstable.ErrInvalidJSON
		}
	}
}

// ArrayEachIndex is [ArrayEach] with the element's index, from 0, handed to fn.
func ArrayEachIndex(data []byte, fn func(index int, value []byte) error, keys ...string) error {
	return arrayEachIndex(data, fn, false, keys...)
}

// ArrayEachIndexCompact is ArrayEachIndex with [ArrayEachCompact]'s contract.
func ArrayEachIndexCompact(data []byte, fn func(index int, value []byte) error, keys ...string) error {
	return arrayEachIndex(data, fn, true, keys...)
}

// arrayEachIndex is arrayEach with a counter, written out because sharing the walk
// through a closure would add an indirect call per element.
func arrayEachIndex(data []byte, fn func(index int, value []byte) error, compact bool, keys ...string) error {
	i, err := descend(data, compact, keys)
	if err != nil {
		return err
	}
	i = unstable.SkipWSCompact(data, i, compact)
	if uint(i) >= uint(len(data)) {
		return unstable.ErrTruncated
	}
	if data[i] != '[' {
		if isNullToken(data, i) {
			return nil
		}
		return unstable.ErrExpectArray
	}
	i++
	i = unstable.SkipWSCompact(data, i, compact)
	if uint(i) >= uint(len(data)) {
		return unstable.ErrTruncated
	}
	if data[i] == ']' {
		return nil
	}
	for n := 0; ; n++ {
		start := i
		// See arrayEach. This loop's speed depends on code alignment, so judge edits by
		// instruction counts.
		var end int
		var err error
		switch c := data[i]; {
		case uint(c)-'-' <= 12:
			end, err = unstable.SkipNumber(data, i)
		case c == '"':
			end, err = unstable.SkipString(data, i)
		case c == '{':
			end, err = unstable.SkipObject(data, i)
		default:
			end, err = unstable.SkipValue(data, i)
		}
		if err != nil {
			return err
		}
		if err := fn(n, data[start:end]); err != nil {
			return stopped(err)
		}
		i = unstable.SkipWSCompact(data, end, compact)
		if uint(i) >= uint(len(data)) {
			return unstable.ErrTruncated
		}
		switch data[i] {
		case ']':
			return nil
		case ',':
			i = unstable.SkipWSCompact(data, i+1, compact)
			if uint(i) >= uint(len(data)) {
				return unstable.ErrTruncated
			}
		default:
			return unstable.ErrInvalidJSON
		}
	}
}

// objectField returns the index of the value of the member named key in the object at
// data[i], leading whitespace skipped on both. On error the index is where the scan
// stopped.
func objectField(data []byte, i int, key string, compact bool) (int, error) {
	i = unstable.SkipWSCompact(data, i, compact)
	if uint(i) >= uint(len(data)) {
		return i, unstable.ErrTruncated
	}
	if data[i] != '{' {
		return i, unstable.ErrExpectObject
	}
	i++
	for {
		i = unstable.SkipWSCompact(data, i, compact)
		if uint(i) >= uint(len(data)) {
			return i, unstable.ErrTruncated
		}
		if data[i] == '}' {
			return i, unstable.ErrKeyNotFound
		}
		// See getMany.
		var k string
		var ni int
		if data[i] != '"' {
			return i, unstable.ErrInvalidJSON
		}
		ks := i + 1
		if e := unstable.IndexCloseOrEscapeAt(data, ks); uint(e) < uint(len(data)) && data[e] == '"' {
			k, ni = unstable.UnsafeStr(data[ks:e]), e+1
		} else {
			var err error
			if k, ni, err = unstable.ReadKey(data, i); err != nil {
				return ni, err
			}
		}
		i = unstable.SkipWSCompact(data, ni, compact)
		if uint(i) >= uint(len(data)) || data[i] != ':' {
			return i, unstable.ErrExpectColon
		}
		i = unstable.SkipWSCompact(data, i+1, compact)
		if k == key {
			return i, nil
		}
		// SkipValue's arms, written out; see getMany.
		if uint(i) >= uint(len(data)) {
			return i, unstable.ErrTruncated
		}
		var end int
		var err error
		switch c := data[i]; {
		case c == '"':
			end, err = unstable.SkipString(data, i)
		case c == '{':
			end, err = unstable.SkipObject(data, i)
		case uint(c)-'-' <= 12:
			end, err = unstable.SkipNumber(data, i)
		default:
			end, err = unstable.SkipValue(data, i)
		}
		if err != nil {
			return end, err
		}
		i = unstable.SkipWSCompact(data, end, compact)
		if uint(i) >= uint(len(data)) {
			return i, unstable.ErrTruncated
		}
		switch data[i] {
		case '}':
			return i, unstable.ErrKeyNotFound
		case ',':
			i++
		default:
			return i, unstable.ErrInvalidJSON
		}
	}
}

// isNullToken reports whether the literal null is at data[i] and ends at a token
// boundary. Whitespace is every byte <= 0x20, as in SkipWS.
func isNullToken(data []byte, i int) bool {
	if data[i] != 'n' {
		return false
	}
	end, err := unstable.ExpectNull(data, i)
	if err != nil {
		return false
	}
	if end == len(data) {
		return true
	}
	switch c := data[end]; {
	case c <= ' ', c == ',', c == '}', c == ']':
		return true
	}
	return false
}
