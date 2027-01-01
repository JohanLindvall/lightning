package unstable

import "testing"

// numberByteCompare is the accept set as comparisons. It checks numbyte_table.go's table on
// arm64; on amd64, where numbyte_cmp.go compiles the same expression, only TestSkipNumberSpan
// tests anything.
func numberByteCompare(c byte) bool {
	return (c >= '0' && c <= '9') || c == '.' || c == 'e' || c == 'E' || c == '+' || c == '-'
}

func TestIsNumberByteMatchesComparisons(t *testing.T) {
	for i := 0; i < 256; i++ {
		c := byte(i)
		if got, want := isNumberByte(c), numberByteCompare(c); got != want {
			t.Errorf("isNumberByte(%#02x) = %v, want %v", c, got, want)
		}
	}
}

// TestSkipNumberSpan pins the span as the maximal run of [0-9.eE+-], an empty one rejected.
func TestSkipNumberSpan(t *testing.T) {
	oracle := func(data []byte, i int) (int, error) {
		start := i
		if uint(i) < uint(len(data)) && data[i] == '-' {
			i++
		}
		for uint(i) < uint(len(data)) {
			c := data[i]
			if (c >= '0' && c <= '9') || c == '.' || c == 'e' || c == 'E' || c == '+' || c == '-' {
				i++
				continue
			}
			break
		}
		if i == start {
			return i, ErrBadNumber
		}
		return i, nil
	}
	bodies := []string{"", "0", "7", "200", "-1", "+5", "1.5", "1e", "1e+308", "1.2.3", "--1", "-",
		"+", ".", "e", "E", "1788087600", "9223372036854775807", "0.000698752666567719",
		"12345678", "123456789", "1234567890123456789012345", "x", "null", "true"}
	tails := []string{"", ",", "]", "}", " ", "x", "\x00", ",1]", "e5", "00000000"}
	for _, b := range bodies {
		for _, tail := range tails {
			in := []byte(b + tail)
			for i := 0; i <= len(in); i++ {
				gotEnd, gotErr := SkipNumber(in, i)
				wantEnd, wantErr := oracle(in, i)
				if gotEnd != wantEnd || (gotErr == nil) != (wantErr == nil) {
					t.Fatalf("SkipNumber(%q, %d) = (%d, %v), want (%d, %v)",
						in, i, gotEnd, gotErr, wantEnd, wantErr)
				}
			}
		}
	}
}
