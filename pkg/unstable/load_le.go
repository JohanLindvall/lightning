//go:build amd64 || arm64

package unstable

import "unsafe"

// load64 returns data[i:i+8] as a little-endian word with no bounds check: the caller
// must have proven i+8 <= len(data). Only for little-endian architectures that permit
// unaligned loads; see load_other.go for the rest.
func load64(data []byte, i int) uint64 {
	return *(*uint64)(unsafe.Add(unsafe.Pointer(unsafe.SliceData(data)), i))
}

// load32 is load64 for data[i:i+4]: unchecked, the caller must have proven i+4 <=
// len(data).
func load32(data []byte, i int) uint32 {
	return *(*uint32)(unsafe.Add(unsafe.Pointer(unsafe.SliceData(data)), i))
}
