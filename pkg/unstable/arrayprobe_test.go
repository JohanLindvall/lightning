package unstable

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

// TestSkipValueArrayProbeMatchesScalar holds SkipValue's array arm to skipContainer on
// well-formed arrays: its probe of the first sixteen bytes may only affect speed. The shapes
// put a ']' or '"' at every offset the probe covers and one past, after a scalar first
// element, without which the probe is not reached.
func TestSkipValueArrayProbeMatchesScalar(t *testing.T) {
	var docs []string
	for pad := 0; pad < 24; pad++ {
		digits := strings.Repeat("7", pad+1)
		docs = append(docs,
			"["+digits+"]",
			"["+digits+`,"s"]`,
			"["+digits+`,{"k":1}]`,
			"["+digits+",[1,2]]",
			"["+digits+",true,null,1.5e3]",
			"["+digits+`,"a\"b",2]`,
			"[ "+digits+" , \"s\" ]",
		)
	}
	docs = append(docs,
		"[]", "[ ]", "[0]", "[0,1,2,3,4,5,6,7,8,9]",
		"["+strings.Repeat("1,", 600)+"1]",
		`[1,`+strings.Repeat(`"x",`, 200)+`2]`,
		`[1,{"a":[1,2,{"b":"c"}]},"d"]`,
	)
	r := rand.New(rand.NewSource(3))
	for n := 0; n < 3000; n++ {
		var b strings.Builder
		b.WriteByte('[')
		for k, m := 0, 1+r.Intn(6); k < m; k++ {
			if k > 0 {
				b.WriteByte(',')
			}
			switch r.Intn(5) {
			case 0:
				fmt.Fprintf(&b, "%d", r.Int63())
			case 1:
				fmt.Fprintf(&b, `"%s"`, strings.Repeat("v", r.Intn(20)))
			case 2:
				b.WriteString(`{"k":1,"s":"t"}`)
			case 3:
				b.WriteString("[1,2,3]")
			default:
				b.WriteString([]string{"true", "false", "null", "-1.5e-3"}[r.Intn(4)])
			}
		}
		b.WriteByte(']')
		// Only a leading scalar reaches the probe.
		s := b.String()
		if len(s) > 1 && (s[1] == '{' || s[1] == '[' || s[1] == '"') {
			s = "[0," + s[1:]
		}
		docs = append(docs, s)
	}
	// The probe needs sixteen bytes past the first element and the block scan sixty-four, so
	// the tail selects the path.
	for _, tail := range []string{"", " ", strings.Repeat(" ", 17), strings.Repeat(" ", 80)} {
		for _, d := range docs {
			data := []byte(d + tail)
			want, wantErr := skipContainer(data, 0)
			got, gotErr := SkipValue(data, 0)
			if got != want || (gotErr == nil) != (wantErr == nil) {
				t.Fatalf("SkipValue(%q) = (%d, %v), skipContainer = (%d, %v)", data, got, gotErr, want, wantErr)
			}
		}
	}
}
