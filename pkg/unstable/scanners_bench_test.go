package unstable

import (
	"bytes"
	"fmt"
	"math/rand"
	"testing"
)

var scanners = []struct {
	name string
	scan func([]byte) int
}{
	{"quote", indexCloseOrEscape},
	{"escape", indexEscape},
	{"nonascii", indexEscapeNonASCII},
}

// BenchmarkScanners measures the string scanners by length: "end" is a clean buffer, as
// when escaping a string, and "match" a quote inside a longer one, as when decoding.
func BenchmarkScanners(b *testing.B) {
	for _, s := range scanners {
		for _, n := range []int{3, 15, 24, 40, 100, 300, 2000} {
			clean := bytes.Repeat([]byte{'a'}, n)
			match := append(bytes.Clone(clean), bytes.Repeat([]byte{'"'}, 64)...)
			for _, in := range []struct {
				name string
				buf  []byte
			}{{"end", clean}, {"match", match}} {
				b.Run(fmt.Sprintf("%s/%s/%d", s.name, in.name, n), func(b *testing.B) {
					for b.Loop() {
						if s.scan(in.buf) != n {
							b.Fatal("wrong index")
						}
					}
				})
			}
		}
		// Unpredictable lengths, which charge for every length-dependent branch.
		b.Run(s.name+"/end/mixed", func(b *testing.B) {
			rng := rand.New(rand.NewSource(1))
			buf := bytes.Repeat([]byte{'a'}, 64)
			var lens [4096]int
			for i := range lens {
				lens[i] = 1 + rng.Intn(32)
			}
			i := 0
			for b.Loop() {
				n := lens[i&4095]
				i++
				if s.scan(buf[:n]) != n {
					b.Fatal("wrong index")
				}
			}
		})
	}
}
