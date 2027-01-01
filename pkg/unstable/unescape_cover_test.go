package unstable

import (
	stdjson "encoding/json"
	"strings"
	"testing"
)

// TestUnescapeFindsEveryEscape checks that the fixed windows the unescapers read at a body's
// ends cover every byte of a body up to 32 long. A gap would silently return escapes
// verbatim, so an escape is tried at every position of every length.
func TestUnescapeFindsEveryEscape(t *testing.T) {
	check := func(body string) {
		t.Helper()
		var want string
		if err := stdjson.Unmarshal([]byte(`"`+body+`"`), &want); err != nil {
			t.Fatalf("%q: not a body encoding/json accepts: %v", body, err)
		}
		// Capacity stops at the body, so a window reading past it leaves the allocation.
		in := make([]byte, len(body))
		copy(in, body)
		got, err := UnescapeString(in)
		if err != nil {
			t.Fatalf("UnescapeString(%q) = %v", body, err)
		}
		if got != want {
			t.Fatalf("UnescapeString(%q) = %q, want %q", body, got, want)
		}
		in2 := make([]byte, len(body))
		copy(in2, body)
		out := make([]byte, 0, len(body))
		got, err = UnescapeStringInto(in2, out)
		if err != nil {
			t.Fatalf("UnescapeStringInto(%q) = %v", body, err)
		}
		if got != want {
			t.Fatalf("UnescapeStringInto(%q) = %q, want %q", body, got, want)
		}
	}
	for n := 0; n <= 40; n++ {
		filler := strings.Repeat("a", n)
		check(filler)
		for p := 0; p+2 <= n; p++ {
			for _, esc := range []string{`\n`, `\\`, `\"`, `\/`, `\t`} {
				check(filler[:p] + esc + filler[p+2:])
			}
		}
		for p := 0; p+6 <= n; p++ {
			check(filler[:p] + `é` + filler[p+6:])
		}
	}
}
