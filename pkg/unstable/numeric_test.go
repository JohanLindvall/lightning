package unstable

import "testing"

func TestParseFloatShapes(t *testing.T) {
	for in, want := range map[string]float64{
		"0":      0,
		"1":      1,
		"-1":     -1,
		"+2":     2,
		"3.5":    3.5,
		"0.001":  0.001,
		"12e2":   1200,
		"12E2":   1200,
		"1.5e-1": 0.15,
		// Outside the Clinger exponent range [-22, 22] but an exact (<= 19 digit)
		// mantissa: Eisel-Lemire's.
		"1e-23": 1e-23,
		// What Eisel-Lemire declines, strconv's.
		"1e23":                 1e23,                 // exactly halfway
		"12345678901234567890": 12345678901234567890, // more than 19 digits
	} {
		if got, err := ParseFloat([]byte(in)); err != nil || got != want {
			t.Errorf("ParseFloat(%q) = %v, %v, want %v", in, got, err, want)
		}
	}
	for _, in := range []string{
		"",        // empty
		"1e",      // missing exp digits
		"1e+",     // missing exp digits after sign
		"1e99999", // no float64 holds it
		".",       // no digits
		"1x",      // trailing junk
		"null",    // a reader's zero value, but not a number
	} {
		if got, err := ParseFloat([]byte(in)); err != ErrBadNumber {
			t.Errorf("ParseFloat(%q) = %v, %v, want ErrBadNumber", in, got, err)
		}
	}
}
