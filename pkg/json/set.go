package json

import "github.com/JohanLindvall/lightning/pkg/unstable"

// Set returns the JSON document in with the value at the object-key path keys replaced by
// the raw JSON value rawVal. A path that does not exist is created: a missing member is
// appended to its parent object, and a missing or non-object intermediate is built as
// nested objects. With no keys the whole document value is replaced. The first occurrence
// of a duplicate key is edited. Whitespace outside the edited span is preserved.
//
// The result is written into out[:0], which is reallocated if too small, and returned.
// out must not alias in, which is not modified.
//
// rawVal is inserted verbatim and must be a single well-formed JSON value. Created keys
// are written without escaping, so a key containing '"', '\\' or a control byte does not
// round-trip, and a crafted one (x":1,"role) injects members into a result that is still
// well-formed. Use [SetChecked] for keys, values or documents that are not trusted.
func Set(in, out, rawVal []byte, keys []string) []byte {
	start, end, insert, member, comma, nested := setSpan(in, rawVal, keys)
	out = append(out[:0], in[:start]...)
	switch {
	case member == nil:
		out = append(out, insert...)
	case nested:
		out = append(out, '{')
		out = appendMember(out, member, rawVal)
		out = append(out, '}')
	default:
		if comma {
			out = append(out, ',')
		}
		out = appendMember(out, member, rawVal)
	}
	return append(out, in[end:]...)
}

// setSpan locates the edit Set must make: replace in[start:end] with insert, or, when
// member is non-nil, with the remaining key path member built around rawVal. That is an
// object member to append, after a comma if comma is set, or with nested set an object
// replacing a non-object value.
func setSpan(in, rawVal []byte, keys []string) (start, end int, insert []byte, member []string, comma, nested bool) {
	i := unstable.SkipWS(in, 0)
	for level := 0; level < len(keys); level++ {
		j := unstable.SkipWS(in, i)
		if uint(j) >= uint(len(in)) || in[j] != '{' {
			// There is no object here to descend into.
			return i, skipValueOrEnd(in, i), nil, keys[level:], false, true
		}
		afterBrace := j + 1
		p := unstable.SkipWS(in, afterBrace)
		empty := uint(p) >= uint(len(in)) || in[p] == '}'
		found, valStart, valEnd := false, 0, 0
		lastValEnd := afterBrace // end of the last member's value, for appending
		for !empty {
			k, vs := memberKey(in, p)
			if vs < 0 {
				break
			}
			if k == keys[level] {
				found, valStart = true, vs
				if level == len(keys)-1 {
					valEnd = skipValueOrEnd(in, vs)
				}
				// Only the leaf's end is needed; skipping an intermediate would scan it
				// twice.
				break
			}
			ve := skipValueOrEnd(in, vs)
			lastValEnd = ve
			p = unstable.SkipWS(in, ve)
			if uint(p) >= uint(len(in)) || in[p] != ',' {
				break
			}
			p = unstable.SkipWS(in, p+1)
		}
		if found {
			if level == len(keys)-1 {
				return valStart, valEnd, rawVal, nil, false, false
			}
			i = valStart // descend into the existing value
			continue
		}
		if empty {
			return afterBrace, afterBrace, nil, keys[level:], false, false
		}
		return lastValEnd, lastValEnd, nil, keys[level:], true, false
	}
	return i, skipValueOrEnd(in, i), rawVal, nil, false, false
}

// appendMember appends the object member `"keys[0]":{"keys[1]":...rawVal...}`, with the
// deeper keys as nested objects.
func appendMember(dst []byte, keys []string, rawVal []byte) []byte {
	dst = append(dst, '"')
	dst = append(dst, keys[0]...)
	dst = append(dst, '"', ':')
	for _, k := range keys[1:] {
		dst = append(dst, '{', '"')
		dst = append(dst, k...)
		dst = append(dst, '"', ':')
	}
	dst = append(dst, rawVal...)
	for range keys[1:] {
		dst = append(dst, '}')
	}
	return dst
}

// skipValueOrEnd is SkipValue returning the end of input for a malformed value.
func skipValueOrEnd(data []byte, i int) int {
	if e, err := unstable.SkipValue(data, i); err == nil {
		return e
	}
	return len(data)
}

// SetMany sets several of the root object's own keys in a single pass: the value of
// keys[i] becomes the raw JSON rawVal[i], and a key that does not exist is appended. It
// is to [Set] what [GetMany] is to [Get], with Set's contract for out, rawVal, key
// escaping, duplicate keys in the document and whitespace. Use [SetManyChecked] for
// untrusted input.
//
// A root value that is not an object is replaced by an object of the given members,
// keeping the bytes around it. Keys beyond len(rawVal) are ignored. A key listed twice in
// keys is set once, from its first entry.
func SetMany(in, out []byte, rawVal [][]byte, keys []string) []byte {
	out = out[:0]
	n := min(len(keys), len(rawVal))
	j := unstable.SkipWS(in, 0)
	if uint(j) >= uint(len(in)) || in[j] != '{' {
		return setManyNonObject(in, out, rawVal, keys, n, j)
	}
	var foundBuf [64]bool
	var found []bool
	if n <= len(foundBuf) {
		found = foundBuf[:n]
	} else {
		found = make([]bool, n)
	}
	prev := 0   // bytes of in already copied into out
	nfound := 0 // requested keys found so far, for the all-found early exit
	// Mark repeated requests found, so only a key's first entry is applied. Entry 0 never
	// repeats, so nfound < n still holds for n > 0.
	for m := 1; m < n; m++ {
		if dupKey(keys, m) {
			found[m] = true
			nfound++
		}
	}
	afterBrace := j + 1
	p := unstable.SkipWS(in, afterBrace)
	empty := uint(p) >= uint(len(in)) || in[p] == '}'
	lastValEnd := afterBrace // insertion point for new members: after the last value
	for !empty {
		k, vs := memberKey(in, p)
		if vs < 0 {
			break
		}
		ve := skipValueOrEnd(in, vs)
		lastValEnd = ve
		// The first occurrence wins. The key compare leads because it fails on length for
		// almost every member.
		for m := 0; m < n; m++ {
			if keys[m] == k && !found[m] {
				out = append(out, in[prev:vs]...) // copy through up to the old value
				out = append(out, rawVal[m]...)   // ... and substitute it
				prev = ve
				found[m] = true
				nfound++
				break
			}
		}
		if nfound == n {
			// Nothing is left to edit or append.
			return append(out, in[prev:]...)
		}
		p = unstable.SkipWS(in, ve)
		if uint(p) >= uint(len(in)) || in[p] != ',' {
			break
		}
		p = unstable.SkipWS(in, p+1)
	}
	out = append(out, in[prev:lastValEnd]...)
	needComma := !empty
	for m := 0; m < n; m++ {
		if found[m] {
			continue
		}
		if needComma {
			out = append(out, ',')
		}
		out = appendMember(out, keys[m:m+1], rawVal[m])
		needComma = true
	}
	return append(out, in[lastValEnd:]...)
}

// setManyNonObject is SetMany for a root value at in[j] that is not an object. It is out
// of line because it is rare and SetMany's walk is hot.
func setManyNonObject(in, out []byte, rawVal [][]byte, keys []string, n, j int) []byte {
	out = append(out, in[:j]...)
	out = append(out, '{')
	lead := false
	for m := 0; m < n; m++ {
		if dupKey(keys, m) {
			continue // a repeat of an earlier key: the first entry wins
		}
		if lead {
			out = append(out, ',')
		}
		lead = true
		out = appendMember(out, keys[m:m+1], rawVal[m])
	}
	out = append(out, '}')
	return append(out, in[skipValueOrEnd(in, j):]...)
}

// dupKey reports whether keys[m] repeats an earlier entry.
func dupKey(keys []string, m int) bool {
	for _, k := range keys[:m] {
		if k == keys[m] {
			return true
		}
	}
	return false
}

// SetPaths sets several object-key paths in a single pass: the value at paths[i] becomes
// the raw JSON rawVal[i], and a path that does not exist is created, paths with a common
// prefix together. It is the multi-path form of [Set], with Set's contract for out,
// rawVal, key escaping at every level, duplicate keys in the document and whitespace. Use
// [SetPathsChecked] for untrusted input.
//
// An empty path replaces the whole document value. When one path is a prefix of another
// the shorter wins, and when a path is listed twice its first entry does. Paths beyond
// len(rawVal) are ignored.
func SetPaths(in, out []byte, rawVal [][]byte, paths [][]string) []byte {
	out = out[:0]
	n := min(len(paths), len(rawVal))
	i := unstable.SkipWS(in, 0)
	// The first empty path replaces the whole document.
	for m := 0; m < n; m++ {
		if len(paths[m]) == 0 {
			out = append(out, in[:i]...)
			out = append(out, rawVal[m]...)
			return append(out, in[skipValueOrEnd(in, i):]...)
		}
	}
	if n == 0 {
		return append(out, in...)
	}
	idx := make([]int, n)
	for m := range idx {
		idx[m] = m
	}
	if uint(i) >= uint(len(in)) || in[i] != '{' {
		out = append(out, in[:i]...)
		out = appendMergedObject(out, paths, rawVal, idx, 0)
		return append(out, in[skipValueOrEnd(in, i):]...)
	}
	out = append(out, in[:i]...)
	out, end := setObject(in, out, i, 0, idx, paths, rawVal)
	return append(out, in[end:]...)
}

// setObject edits the object at in[i] (in[i] == '{') for the paths in active, which are
// indices into paths, at the given depth. It appends the rewritten object to out, which
// must already hold in[:i], and returns out and the index just past the object's '}'.
func setObject(in, out []byte, i, depth int, active []int, paths [][]string, rawVal [][]byte) ([]byte, int) {
	prev := i // next byte of in not yet copied into out
	p := unstable.SkipWS(in, i+1)
	empty := uint(p) >= uint(len(in)) || in[p] == '}'
	lastValEnd := i + 1 // insertion point for created members: after the last value
	matched := make([]bool, len(active))
	nmatched := 0 // active paths matched so far, for the root all-matched early exit
	// Backs recurse and create, whose lifetimes do not overlap. Growing them from nil
	// would reach the heap in some builds, such as -race.
	var idxbuf [8]int
	recurse := idxbuf[:0]
	for !empty {
		k, vs := memberKey(in, p)
		if vs < 0 {
			break
		}

		ending := -1 // an active path ending at this key (replace its value)
		recurse = recurse[:0]
		// A path already matched is skipped, so only a key's first occurrence is edited.
		// The key compare leads because it fails for almost every member.
		for m, a := range active {
			if paths[a][depth] != k || matched[m] {
				continue
			}
			matched[m] = true
			nmatched++
			if depth+1 == len(paths[a]) {
				if ending < 0 {
					ending = a
				}
			} else {
				recurse = append(recurse, a)
			}
		}
		var ve int
		if ending >= 0 {
			ve = skipValueOrEnd(in, vs)
			out = append(out, in[prev:vs]...) // copy through up to the old value...
			out = append(out, rawVal[ending]...)
			prev = ve
		} else if len(recurse) > 0 && uint(vs) < uint(len(in)) && in[vs] == '{' {
			// The recursion reports where the value ends, so it is not skipped first.
			out = append(out, in[prev:vs]...)
			out, ve = setObject(in, out, vs, depth+1, recurse, paths, rawVal)
			prev = ve
		} else if len(recurse) > 0 {
			ve = skipValueOrEnd(in, vs)
			out = append(out, in[prev:vs]...)
			out = appendMergedObject(out, paths, rawVal, recurse, depth+1)
			prev = ve
		} else {
			ve = skipValueOrEnd(in, vs)
		}
		lastValEnd = ve

		if depth == 0 && nmatched == len(active) {
			// Nothing is left to edit or append, so copy the rest verbatim. Only the root
			// frame can do this: a nested one owes its parent the offset of its '}'.
			return append(out, in[prev:]...), len(in)
		}

		p = unstable.SkipWS(in, ve)
		if uint(p) >= uint(len(in)) || in[p] != ',' {
			break
		}
		p = unstable.SkipWS(in, p+1)
	}
	objEnd := p
	if uint(objEnd) < uint(len(in)) && in[objEnd] == '}' {
		objEnd++
	} else {
		objEnd = len(in) // malformed; best-effort
	}
	out = append(out, in[prev:lastValEnd]...)
	create := idxbuf[:0]
	for m, a := range active {
		if !matched[m] {
			create = append(create, a)
		}
	}
	out = appendMembers(out, paths, rawVal, create, depth, !empty)
	return append(out, in[lastValEnd:objEnd]...), objEnd
}

// appendMembers appends the comma-separated members for the paths idx at the given depth,
// without braces, grouping them by key so that a shared prefix yields one member. If lead
// is true a comma precedes the first member.
func appendMembers(out []byte, paths [][]string, rawVal [][]byte, idx []int, depth int, lead bool) []byte {
	var subbuf [8]int
	for pos, a := range idx {
		key := paths[a][depth]
		dup := false
		for _, b := range idx[:pos] {
			if paths[b][depth] == key {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		if lead {
			out = append(out, ',')
		}
		lead = true
		out = append(out, '"')
		out = append(out, key...)
		out = append(out, '"', ':')
		ending := -1
		sub := subbuf[:0]
		for _, b := range idx {
			if paths[b][depth] != key {
				continue
			}
			if depth+1 == len(paths[b]) {
				if ending < 0 {
					ending = b
				}
			} else {
				sub = append(sub, b)
			}
		}
		if ending >= 0 {
			out = append(out, rawVal[ending]...)
		} else {
			out = appendMergedObject(out, paths, rawVal, sub, depth+1)
		}
	}
	return out
}

// appendMergedObject appends an object holding appendMembers' members.
func appendMergedObject(out []byte, paths [][]string, rawVal [][]byte, idx []int, depth int) []byte {
	out = append(out, '{')
	out = appendMembers(out, paths, rawVal, idx, depth, false)
	return append(out, '}')
}

// memberKey reads the member key at in[p] and its colon, and returns the key and the
// index of the value, or a negative index if either is malformed.
func memberKey(in []byte, p int) (key string, value int) {
	if uint(p) >= uint(len(in)) || in[p] != '"' {
		return "", -1
	}
	// ReadKey's no-escape path, written out to spare the common key its call.
	e := unstable.IndexCloseOrEscapeAt(in, p+1)
	if uint(e) < uint(len(in)) && in[e] == '"' {
		key, e = unstable.UnsafeStr(in[:e])[p+1:], e+1
	} else {
		var err error
		if key, e, err = unstable.ReadKey(in, p); err != nil {
			return "", -1
		}
	}
	e = unstable.SkipWS(in, e)
	if uint(e) >= uint(len(in)) || in[e] != ':' {
		return "", -1
	}
	return key, unstable.SkipWS(in, e+1)
}
