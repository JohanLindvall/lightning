package unstable

import "math/bits"

// The SIMD in-string-mask container skip (the sonic-rs skip_container technique). It
// streams 64-byte blocks, builds an in-string mask from the quote and backslash bitmaps,
// drops the brackets inside strings and balances the rest.
//
// On a well-formed value it returns the same end index as skipContainer. On malformed
// input the two diverge in three ways, and since SkipValue picks a path by CPU feature,
// its answer there depends on the host:
//
//   - Unbalanced brackets of the other type. This path ignores them; skipContainer descends
//     into them. `{"a":[}` closes at 7 here and is truncated there.
//   - Nesting past MaxDepth. This path is iterative and accepts any depth; skipContainer
//     recurses and returns ErrMaxDepth.
//   - A stray backslash outside a string. findEscaped64 does not know whether a backslash is
//     inside a string, so here it hides a following quote; skipContainer ignores it. Either
//     path may be the one that rejects. The byte walk for inputs under 64 bytes also ignores
//     it, so `{\"a}` is truncated at 63 bytes and accepted at 64.
//
// Callers treat such input as an error or a missed presize hint. Do not rely on the two
// paths agreeing outside well-formed values.

// prefixXor64 sets bit i of the result to the XOR of bits 0..i of x. Over a bitmap of
// unescaped quotes that marks the bytes inside strings.
func prefixXor64(x uint64) uint64 {
	x ^= x << 1
	x ^= x << 2
	x ^= x << 4
	x ^= x << 8
	x ^= x << 16
	x ^= x << 32
	return x
}

// findEscaped64 returns the bitmap of bytes escaped by a preceding backslash, given the
// block's backslash bitmap. *prevEscaped carries between blocks whether the next block's
// first byte is escaped (0 or 1). This is simdjson's branchless find_escaped: an
// add-carry isolates the odd-length backslash runs.
func findEscaped64(backslash uint64, prevEscaped *uint64) uint64 {
	const evenBits uint64 = 0x5555555555555555
	backslash &^= *prevEscaped
	followsEscape := backslash<<1 | *prevEscaped
	oddSequenceStarts := backslash &^ evenBits &^ followsEscape
	seq, carry := bits.Add64(oddSequenceStarts, backslash, 0)
	*prevEscaped = carry
	invertMask := seq << 1
	return (evenBits ^ invertMask) & followsEscape
}

// skipContainerFast skips the container whose opening bracket, open, is at data[i] and
// returns the index just past its close, or ErrTruncated. Without a SIMD maskBlock it is
// skipContainer. See the top of this file for how the two differ on malformed input.
func skipContainerFast(data []byte, i int, open byte) (int, error) {
	// useSkipBlocks implies fastSkipAvail on every architecture, so the common path tests
	// one flag.
	pos := i + 1
	if useSkipBlocks && (skipBlocksTakesTail && len(data) >= 64 || pos+64 <= len(data)) {
		// With skipBlocksTakesTail, end < 0 means the input ended inside the container;
		// otherwise only the full blocks were consumed. The continuation is out of line
		// so that nothing has to stay live across this call.
		end, d, pe, pis := skipBlocks(data, pos, 1, open == '[')
		if end >= 0 {
			return end, nil
		}
		if skipBlocksTakesTail {
			return len(data), ErrTruncated
		}
		return skipContainerBlocks(data, pos+((len(data)-pos)&^63), open, d, pe, pis)
	}
	if !fastSkipAvail {
		// The scalar maskBlock is slower than skipContainer. Gated here rather than in
		// SkipValue so that SkipObject stays a single inlinable call.
		return skipContainer(data, i)
	}
	return skipContainerBlocks(data, pos, open, 1, 0, 0)
}

// skipContainerBlocks is skipContainerFast's continuation in Go: the block loop, and the
// byte walk for inputs under 64 bytes. pos is the first byte not yet accounted for, depth
// the balance there, and prevEscaped and prevInString the state carried across the block
// boundary.
func skipContainerBlocks(data []byte, pos int, open byte, depth int, prevEscaped, prevInString uint64) (int, error) {
	close := byte('}')
	if open == '[' {
		close = ']'
	}
	isArray := open == '['
	// With at least 64 bytes of data the last block overlaps: data's last 64 bytes are
	// read and the bitmaps shifted so that bit 0 is pos. The zeros shifted in are inert.
	for len(data) >= 64 {
		var quote, bslash, op, cl uint64
		switch {
		case pos+64 <= len(data):
			quote, bslash, op, cl = maskBlock(data[pos:], isArray)
		case pos < len(data):
			// pos+64 passes the end after this block, so the next iteration takes the
			// default arm.
			k := uint(64 - (len(data) - pos))
			quote, bslash, op, cl = maskBlock(data[len(data)-64:], isArray)
			quote >>= k
			bslash >>= k
			op >>= k
			cl >>= k
		default:
			return len(data), ErrTruncated
		}

		// The loop is bound by the latency of the escaped -> in-string chain carried
		// between blocks. The two branches skip it where it cannot matter: no backslash
		// in the block or pending, and no unescaped quote.
		var escaped uint64
		if bslash|prevEscaped != 0 {
			escaped = findEscaped64(bslash, &prevEscaped)
		}
		inStr := prevInString
		if q := quote &^ escaped; q != 0 {
			inStr = prefixXor64(q) ^ prevInString
			prevInString = uint64(int64(inStr) >> 63) // all ones if byte 63 is inside a string
		}

		op &^= inStr
		cl &^= inStr
		// Only a block with at least depth closes can reach depth 0; the others update
		// depth by popcount.
		if cl == 0 {
			depth += bits.OnesCount64(op)
		} else if nc := bits.OnesCount64(cl); depth > nc {
			depth += bits.OnesCount64(op) - nc
		} else {
			brackets := op | cl
			for brackets != 0 {
				j := bits.TrailingZeros64(brackets)
				if op&(uint64(1)<<uint(j)) != 0 {
					depth++
				} else {
					depth--
					if depth == 0 {
						return pos + j + 1, nil
					}
				}
				brackets &= brackets - 1
			}
		}
		pos += 64
	}

	// Under 64 bytes of data there is no block to read.
	inStr := prevInString != 0
	esc := prevEscaped != 0
	for ; uint(pos) < uint(len(data)); pos++ {
		c := data[pos]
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
			depth++
		case close:
			depth--
			if depth == 0 {
				return pos + 1, nil
			}
		}
	}
	return len(data), ErrTruncated
}

// SkipObject is SkipValue's '{' arm, for a caller that has already seen the '{' at
// data[i]. It must stay a single call so that it inlines.
func SkipObject(data []byte, i int) (int, error) {
	return skipContainerFast(data, i, '{')
}
