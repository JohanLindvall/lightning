package unstable

import (
	"encoding/binary"
	"math/bits"
)

// SkipValue advances past the JSON value starting at data[i]. It finds where the value
// ends but does not validate it; see SkipValueStrict for that.
//
// Objects, and arrays likely to hold strings or containers, go to the block scan
// (skipContainerFast) where it is available; the rest go to skipContainer. The two agree
// on every well-formed value, so the choice only affects speed. On malformed input the
// result depends on the host CPU: skipfast.go lists the differences.
func SkipValue(data []byte, i int) (int, error) {
	if uint(i) >= uint(len(data)) {
		return i, ErrTruncated
	}
	switch data[i] {
	case '"':
		return SkipString(data, i)
	case '{':
		return skipContainerFast(data, i, '{')
	case '[':
		if fastSkipAvail {
			j := SkipWS(data, i+1)
			if uint(j) < uint(len(data)) {
				switch data[j] {
				case '{', '[', '"':
					return skipContainerFast(data, i, '[')
				case ']':
					return j + 1, nil
				}
				// Scalar first element: the next sixteen bytes decide. A ']' is the
				// array's close, since nothing before it was a string or container; a '"'
				// is better absorbed by the block scan; an array of numbers alone is one
				// structural scan away from its ']'.
				//
				// A '{' or '[' must keep the scalar path: it bounds nesting at MaxDepth,
				// which the block scan does not.
				//
				// Written out: the constants are shared between the two words, where a
				// call rebuilds them.
				if uint(j)+16 <= uint(len(data)) {
					k, m := j, structuralMask(load64(data, j))
					if m == 0 {
						k, m = j+8, structuralMask(load64(data, j+8))
					}
					if m != 0 {
						switch k += bits.TrailingZeros64(m) >> 3; data[k] {
						case ']':
							return k + 1, nil
						case '"':
							return skipContainerFast(data, i, '[')
						}
					}
				}
			}
		}
		return skipContainer(data, i)
	case 't':
		if i+4 <= len(data) && string(data[i:i+4]) == "true" {
			return i + 4, nil
		}
		return i, ErrInvalidJSON
	case 'f':
		if i+5 <= len(data) && string(data[i:i+5]) == "false" {
			return i + 5, nil
		}
		return i, ErrInvalidJSON
	case 'n':
		return ExpectNull(data, i)
	default:
		return SkipNumber(data, i)
	}
}

// SkipString advances past the JSON string whose opening quote is data[i] and returns the
// index just past its closing quote, or ErrTruncated if there is none. Escapes are
// stepped over, not validated.
func SkipString(data []byte, i int) (int, error) {
	// The first scan is peeled out of the loop, which spares the escape-free string a
	// spill of the slice header.
	e := indexCloseOrEscapeAt(data, i+1)
	if uint(e) >= uint(len(data)) {
		return len(data), ErrTruncated
	}
	if data[e] == '"' {
		return e + 1, nil
	}
	return skipStringEscaped(data, e+2)
}

// skipStringEscaped is SkipString's continuation from i, the byte after an escaped
// character. Skipping two bytes per escape is enough: the hex digits of \uXXXX are
// ordinary bytes.
func skipStringEscaped(data []byte, i int) (int, error) {
	for {
		if i > len(data) {
			return len(data), ErrTruncated
		}
		e := indexCloseOrEscapeAt(data, i)
		if uint(e) >= uint(len(data)) {
			return len(data), ErrTruncated
		}
		if data[e] == '"' {
			return e + 1, nil
		}
		i = e + 2
	}
}

// SkipNumber measures a number token without validating it: any non-empty run of
// [0-9.eE+-] is a token, so "+", "-" and "1.2.3" are accepted. An empty run is
// ErrBadNumber. The readers that produce a value decide whether the token is a number.
//
// It is exported so that a caller that has seen a digit or '-' at data[i] can skip the
// number without SkipValue's call; any other leading byte must go to SkipValue. It must
// stay under the inlining budget: check -gcflags=-m after any edit.
func SkipNumber(data []byte, i int) (int, error) {
	start := i
	for uint(i) < uint(len(data)) && isNumberByte(data[i]) {
		i++
	}
	if i == start {
		return i, ErrBadNumber
	}
	return i, nil
}

// skipContainer is the scalar container skip, for when the block scan is unavailable or
// SkipValue declines it.
func skipContainer(data []byte, i int) (int, error) { return skipDepth(data, i, 1) }

// skipDepth skips the container at data[i], recursing into nested ones; depth counts the
// open containers, this one included. The MaxDepth bound keeps hostile input from
// overflowing the goroutine stack, which recover cannot catch.
func skipDepth(data []byte, i, depth int) (int, error) {
	if depth > MaxDepth {
		return i, ErrMaxDepth
	}
	closer := data[i] + 2 // '{' and '}', '[' and ']' are two apart
	i++
	for uint(i) < uint(len(data)) {
		// indexStructuralAt's first word, written out: inside the loop the compiler
		// hoists structuralMask's constants, which a call rebuilds.
		if uint(i)+8 <= uint(len(data)) {
			if m := structuralMask(load64(data, i)); m != 0 {
				i += bits.TrailingZeros64(m) >> 3
			} else if i = indexStructuralAt(data, i+8); uint(i) >= uint(len(data)) {
				break
			}
		} else if i = indexStructuralAt(data, i); uint(i) >= uint(len(data)) {
			break
		}
		var err error
		switch c := data[i]; c {
		case closer:
			return i + 1, nil
		case '{', '[':
			i, err = skipDepth(data, i, depth+1)
		case '"':
			i, err = SkipString(data, i)
		default: // the other closer, only on malformed input
			i++
		}
		if err != nil {
			return i, err
		}
	}
	return i, ErrTruncated
}

// SkipWS advances past JSON whitespace at data[i]. Every byte <= ' ' counts as
// whitespace, not only the four JSON names; the others are never valid between tokens, so
// this differs only on malformed input.
func SkipWS(data []byte, i int) int {
	for uint(i) < uint(len(data)) && data[i] <= ' ' {
		i++
	}
	return i
}

// SkipWSRun advances past a whitespace run from data[i]. It is the continuation generated
// decoders use for indentation, after handling skips of zero or one byte inline. It must
// stay under the inlining budget: check -gcflags=-m for amd64 and arm64 after any edit.
func SkipWSRun(data []byte, i int) int {
	const (
		lo  = ^uint64(0) / 255 // 0x0101...01
		hi  = lo << 7          // 0x8080...80
		sp  = lo * ' '         // eight spaces
		low = lo * 0x5f        // 0x80 - (' ' + 1)
	)
	// The entry test proves i's sign and the i <= len(data)-8 form carries it through the
	// loop; together with the data[i:i+8] reslice they make the load free of bounds
	// checks.
	if uint(i) > uint(len(data)) {
		return i
	}
	for i <= len(data)-8 {
		w := binary.LittleEndian.Uint64(data[i : i+8])
		// An all-spaces word skips the classify where that pays; see skipWSSpaceShortcut.
		if !skipWSSpaceShortcut || w != sp {
			// One bit per lane that is not whitespace. w&^hi is at most 0x7f, so adding
			// 0x5f cannot carry into the next lane, and reaches 0x80 exactly when the low
			// seven bits are above 0x20; | w adds the lanes with their top bit set. hi
			// and its complement encode as AArch64 immediates.
			nws := ((w&^hi + low) | w) & hi
			if nws != 0 {
				return i + bits.TrailingZeros64(nws)/8
			}
		}
		i += 8
	}
	for uint(i) < uint(len(data)) && data[i] <= ' ' {
		i++
	}
	return i
}

// SkipWSCompact is SkipWS, or a no-op in compact mode, where the input is asserted to
// carry no whitespace between tokens.
func SkipWSCompact(data []byte, i int, compact bool) int {
	for !compact && uint(i) < uint(len(data)) && data[i] <= ' ' {
		i++
	}
	return i
}
