//go:build !amd64 && !arm64

package unstable

// fastSkipAvail is false because the scalar maskBlock is slower than skipContainer.
const fastSkipAvail = false

// useSkipBlocks is false because there is no assembly here, so skipBlocks is unreachable.
const useSkipBlocks = false

func skipBlocks(data []byte, pos, depth int, isArray bool) (end, ndepth int, prevEscaped, prevInString uint64) {
	panic("unstable: skipBlocks unavailable")
}

// maskBlock returns the bitmaps of b[:64]: quotes, backslashes, and the open and close
// brackets of the container's own kind, '[' and ']' when isArray, else '{' and '}'.
func maskBlock(b []byte, isArray bool) (quote, bslash, open, close uint64) {
	openByte, closeByte := byte('{'), byte('}')
	if isArray {
		openByte, closeByte = '[', ']'
	}
	_ = b[63]
	for j := 0; j < 64; j++ {
		switch b[j] {
		case '"':
			quote |= uint64(1) << uint(j)
		case '\\':
			bslash |= uint64(1) << uint(j)
		case openByte:
			open |= uint64(1) << uint(j)
		case closeByte:
			close |= uint64(1) << uint(j)
		}
	}
	return
}

// skipBlocksTakesTail has no effect here; see the amd64 declaration for its meaning.
const skipBlocksTakesTail = false
