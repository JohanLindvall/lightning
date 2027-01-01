//go:build linux && (amd64 || arm64)

package unstable

import (
	"testing"

	"golang.org/x/sys/unix"
)

// guardedPage returns a page with inaccessible pages on both sides, so that any read past
// either end faults. A normal Go allocation would hide it.
func guardedPage(t *testing.T) []byte {
	t.Helper()
	ps := unix.Getpagesize()
	mem, err := unix.Mmap(-1, 0, 3*ps, unix.PROT_NONE, unix.MAP_PRIVATE|unix.MAP_ANON)
	if err != nil {
		t.Skipf("mmap: %v", err)
	}
	t.Cleanup(func() { _ = unix.Munmap(mem) })
	mid := mem[ps : 2*ps : 2*ps]
	if err := unix.Mprotect(mid, unix.PROT_READ|unix.PROT_WRITE); err != nil {
		t.Skipf("mprotect: %v", err)
	}
	return mid
}
