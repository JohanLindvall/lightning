package unstable

import (
	"bytes"
	"fmt"
	"testing"
)

// smallShapes are containers so small that the block loop's prologue is the whole cost. Each
// is padded past the value so that the 64-byte block path is reachable.
func smallShapes() []struct {
	name string
	data []byte
} {
	pad := bytes.Repeat([]byte(" "), 128)
	mk := func(s string) []byte { return append([]byte(s), pad...) }
	return []struct {
		name string
		data []byte
	}{
		{"pair", mk(`[1788087600,"0.0"]`)},                                         // 18B, a Prometheus point
		{"record", mk(`{"name":"record number 007","value":259,"active":true}`)},   // 52B
		{"tiny", mk(`{"a":1}`)},                                                    // 7B
		{"twoBlock", mk(fmt.Sprintf(`{"k":"%s"}`, bytes.Repeat([]byte("x"), 80)))}, // 90B
	}
}

func BenchmarkSkipSmall(b *testing.B) {
	for _, s := range smallShapes() {
		s := s
		b.Run(s.name, func(b *testing.B) {
			b.SetBytes(int64(len(s.data) - 128))
			for i := 0; i < b.N; i++ {
				e, err := SkipValue(s.data, 0)
				if err != nil {
					b.Fatal(err)
				}
				skipSmallSink += e
			}
		})
	}
}

// BenchmarkSkipSmallAtEnd puts the same shapes at the end of their buffer, so that the close
// is in the final < 64 bytes (skipBlocksTakesTail).
func BenchmarkSkipSmallAtEnd(b *testing.B) {
	lead := bytes.Repeat([]byte(" "), 96)
	for _, s := range smallShapes() {
		s := s
		v := s.data[:len(s.data)-128]
		data := append(append([]byte(nil), lead...), v...)
		b.Run(s.name, func(b *testing.B) {
			b.SetBytes(int64(len(v)))
			for i := 0; i < b.N; i++ {
				e, err := SkipValue(data, len(lead))
				if err != nil {
					b.Fatal(err)
				}
				skipSmallSink += e
			}
		})
	}
}

// BenchmarkSkipSmallScalar runs the same shapes through skipContainer, for comparison.
func BenchmarkSkipSmallScalar(b *testing.B) {
	for _, s := range smallShapes() {
		s := s
		b.Run(s.name, func(b *testing.B) {
			b.SetBytes(int64(len(s.data) - 128))
			for i := 0; i < b.N; i++ {
				var e int
				var err error
				if s.data[0] == '{' {
					e, err = skipContainer(s.data, 0)
				} else {
					e, err = skipContainer(s.data, 0)
				}
				if err != nil {
					b.Fatal(err)
				}
				skipSmallSink += e
			}
		})
	}
}

var skipSmallSink int
