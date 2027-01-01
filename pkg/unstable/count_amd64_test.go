//go:build amd64

package unstable

func countBodies() []countBody {
	b := []countBody{{"bytes", func() func() {
		saved := useCountAVX2
		useCountAVX2 = false
		return func() { useCountAVX2 = saved }
	}}}
	if useCountAVX2 {
		b = append(b, countBody{"avx2", func() func() { return func() {} }})
	}
	return b
}
