//go:build amd64

package unstable

import (
	"math/rand"
	"testing"
)

// TestIndexStructuralBodies holds the AVX2 and the VBMI body to the scalar oracle directly,
// at every start. The other tests reach only the host's preferred body, through
// indexStructuralAt's prescan, and so never below 32 bytes.
func TestIndexStructuralBodies(t *testing.T) {
	saved := useStructural512
	defer func() { useStructural512 = saved }()
	structural := func(c byte) bool {
		return c == '{' || c == '}' || c == '[' || c == ']' || c == '"'
	}
	for _, vbmi := range []bool{false, true} {
		if vbmi && !saved {
			continue // host lacks AVX-512 VBMI
		}
		if !useAVX2 {
			t.Skip("no AVX2")
		}
		useStructural512 = vbmi
		name := map[bool]string{false: "avx2", true: "vbmi"}[vbmi]

		// 131 bytes: two 64-byte steps and a 3-byte tail.
		for v := 0; v < 256; v++ {
			for pos := 0; pos < 131; pos++ {
				b := make([]byte, 131)
				for k := range b {
					b[k] = 'a' + byte(k%26)
				}
				b[pos] = byte(v)
				want := len(b)
				if structural(byte(v)) {
					want = pos
				}
				if got := indexStructuralAVX2(b, 0); got != want {
					t.Fatalf("%s: byte %#x at %d: got %d, want %d", name, v, pos, got, want)
				}
			}
		}

		// Every length and start, with a structural byte at every position from the start on, none
		// at all, and one before the start that must be ignored.
		for n := 0; n <= 330; n++ {
			base := make([]byte, n)
			for k := range base {
				base[k] = '0' + byte(k%10)
			}
			for i := 0; i <= n; i++ {
				if got := indexStructuralAVX2(base, i); got != n {
					t.Fatalf("%s: len %d start %d clean: got %d, want %d", name, n, i, got, n)
				}
				if i > 0 {
					b := append([]byte(nil), base...)
					b[i-1] = '"'
					if got := indexStructuralAVX2(b, i); got != n {
						t.Fatalf("%s: len %d start %d, match before start: got %d, want %d", name, n, i, got, n)
					}
				}
				for pos := i; pos < n; pos++ {
					b := append([]byte(nil), base...)
					b[pos] = "{}[]\""[pos%5]
					if got := indexStructuralAVX2(b, i); got != pos {
						t.Fatalf("%s: len %d start %d, %q at %d: got %d", name, n, i, b[pos], pos, got)
					}
				}
			}
		}

		rng := rand.New(rand.NewSource(64))
		for iter := 0; iter < 20000; iter++ {
			n := rng.Intn(600)
			b := make([]byte, n)
			for k := range b {
				if rng.Intn(40) == 0 {
					b[k] = "{}[]\""[rng.Intn(5)]
				} else {
					b[k] = byte(rng.Intn(256))
					if structural(b[k]) {
						b[k] = 'x'
					}
				}
			}
			i := 0
			if n > 0 {
				i = rng.Intn(n + 1)
			}
			if got, want := indexStructuralAVX2(b, i), i+indexStructuralScalar(b[i:]); got != want {
				t.Fatalf("%s: random len %d start %d: got %d, want %d", name, n, i, got, want)
			}
		}
	}
}

// TestIndexStructuralSSE2 holds the SSE2 body to the scalar oracle at every length and start
// it accepts, with every byte value and with a match at every position.
func TestIndexStructuralSSE2(t *testing.T) {
	check := func(b []byte, i int) {
		t.Helper()
		want := i + indexStructuralScalar(b[i:])
		if got := indexStructuralSSE2(b, i); got != want {
			t.Fatalf("len %d start %d: got %d, want %d (%q)", len(b), i, got, want, b)
		}
	}
	for n := 16; n <= 80; n++ {
		b := make([]byte, n)
		for k := range b {
			b[k] = '0' + byte(k%10)
		}
		for i := 16; i <= n; i++ {
			check(b, i)
			for pos := i; pos < n; pos++ {
				c := b[pos]
				b[pos] = "{}[]\""[pos%5]
				check(b, i)
				b[pos] = c
			}
		}
		for v := 0; v < 256; v++ {
			b[n-1] = byte(v)
			if n > 16 {
				check(b, 16)
			}
		}
	}
}
