package unstable

import (
	"errors"
	"math/rand"
	"strings"
	"testing"
)

// The host's dispatch flags: a test must never turn on a walk the CPU lacks.
var validRunHost, validPointsHost = useValidRun, useValidPoints

// validRunOff selects the scalar walk for a reference run.
func validRunOff() { useValidRun, useValidPoints = false, false }

// validNumbers holds plain decimals, which validNumberRun passes over, and elements it must
// hand back to the scalar walk, some valid and some not.
var validNumbers = []string{
	"0", "-0", "7", "-12", "1234567", "0.5", "-0.25", "3.14159265358979", "-65.613616999999977",
	"43.420273000000009", "00012", "-007.50", "123456789012345678901234567890",
	"1.000000000000000000000000000000000000000000001",
	"1e5", "-2.5E-3", "6.02e+23", "1e309", "-1e-400", "+1", ".5", "5.", "-.5", "--5", "-", "1.2.3",
	"1-2", "0x10", "Infinity", "NaN", "null", "true", "\"7\"", "[1]", "{}", "[]",
	strings.Repeat("9", 70), strings.Repeat("1", 400), "1" + strings.Repeat("0", 320),
}

func genValidArray(rng *rand.Rand, count int, bad bool) string {
	var b strings.Builder
	b.WriteString([]string{"[", "[ ", "[\n  ", "[\x01"}[rng.Intn(4)])
	for k := 0; k < count; k++ {
		if k > 0 {
			if bad && rng.Intn(30) == 0 {
				b.WriteString([]string{",,", " ", "", ";"}[rng.Intn(4)])
			} else {
				b.WriteString([]string{",", ", ", " , ", ",\n    ", "\t,\t", ",\x00"}[rng.Intn(6)])
			}
		}
		if bad && rng.Intn(8) == 0 {
			b.WriteString(validNumbers[rng.Intn(len(validNumbers))])
			continue
		}
		switch r := rng.Intn(6); {
		case r < 2:
			b.WriteString(validNumbers[rng.Intn(10)])
		case r < 4:
			b.WriteString(strings.Repeat("-", rng.Intn(2)) + strings.Repeat("9", 1+rng.Intn(20)) + "." + strings.Repeat("3", 1+rng.Intn(20)))
		default:
			b.WriteString(strings.Repeat("-", rng.Intn(2)) + strings.Repeat("1", 1+rng.Intn(18)))
		}
	}
	if bad && rng.Intn(10) == 0 {
		b.WriteString(",")
	}
	b.WriteString([]string{"]", " ]", "\n]", "]"}[rng.Intn(4)])
	return b.String()
}

// TestValidNumberRunMatchesScalar holds SkipValueStrict to itself without the numeric-array
// walk, offset and error, over generated documents, some truncated.
func TestValidNumberRunMatchesScalar(t *testing.T) {
	if len(validRunBodies()) == 0 {
		t.Skip("no numeric-array validation kernel on this machine")
	}
	defer restoreKernels()
	check := func(doc string) {
		data := []byte(doc)
		i := SkipWS(data, 0)
		validRunOff()
		we, werr := SkipValueStrict(data, i)
		for _, body := range validRunBodies() {
			body.use()
			ge, gerr := SkipValueStrict(data, i)
			if ge != we || !errors.Is(gerr, werr) || !errors.Is(werr, gerr) {
				t.Fatalf("%s kernel (%d, %v), scalar (%d, %v) on %q", body.name, ge, gerr, we, werr, doc)
			}
		}
	}
	rng := rand.New(rand.NewSource(8))
	for it := 0; it < 20000; it++ {
		bad := rng.Intn(3) == 0
		count := rng.Intn(12)
		if rng.Intn(5) == 0 {
			count = 12 + rng.Intn(300)
		}
		arr := genValidArray(rng, count, bad)
		var doc string
		switch rng.Intn(4) {
		case 0:
			doc = arr
		case 1:
			doc = `{"a":` + arr + `,"b":[` + genValidArray(rng, rng.Intn(5), bad) + `, 3]}`
		case 2:
			doc = "[" + arr + "," + genValidArray(rng, rng.Intn(40), bad) + "]"
		default:
			doc = `{"k": [` + arr + `], "t": true}`
		}
		doc += []string{"", " ", strings.Repeat(" ", 70), "x"}[rng.Intn(4)]
		check(doc)
		if rng.Intn(20) == 0 {
			for k := 0; k < len(doc) && k < 300; k++ {
				check(doc[:k])
			}
		}
	}
	// Coordinate rings, regular and odd, nested in a polygon and followed by more document,
	// and a ring whose points would sit one level past MaxDepth.
	for it := 0; it < 4000; it++ {
		odd := rng.Intn(3) == 0
		sep := []string{",", ", ", ",\n        ", " , ", ",\n" + strings.Repeat(" ", 70)}[rng.Intn(5)]
		ring := genRing(rng, 2+rng.Intn(2), rng.Intn(60), sep, odd)
		doc := []string{ring, `{"coordinates":[` + ring + `, ` + ring + `]}`, "[" + ring + "]"}[rng.Intn(3)]
		doc += []string{"", strings.Repeat(" ", 70), ",x"}[rng.Intn(3)]
		check(doc)
		if rng.Intn(10) == 0 {
			for k := 0; k < len(doc) && k < 400; k++ {
				check(doc[:k])
			}
		}
	}
	// Near-valid soup: a mostly valid mix of numbers and points, then a few random bytes.
	const alphabet = "0123-.,[] "
	for it := 0; it < 60000; it++ {
		doc := []byte("[")
		for size := 1 + rng.Intn(150); len(doc) < size; {
			doc = append(doc, []string{"1,", "-2.5,", "[3],", "[4, 5.5],", "6 ,", "0.25,", "          ,7,"}[rng.Intn(7)]...)
		}
		doc = append(doc, "8]]"...)
		for k := rng.Intn(4); k > 0; k-- {
			doc[1+rng.Intn(len(doc)-1)] = alphabet[rng.Intn(len(alphabet))]
		}
		check(string(doc) + strings.Repeat(" ", 64))
	}
	for _, shape := range []string{"canada", "geometry", "citylots"} {
		check(string(pointRing(shape, 300)))
	}
	deep := strings.Repeat("[", MaxDepth-1) + "[[1,2],[3,4]]" + strings.Repeat("]", MaxDepth-1)
	check(deep + strings.Repeat(" ", 64))
	check(strings.Repeat("[", MaxDepth-2) + "[[1,2],[3,4]]" + strings.Repeat("]", MaxDepth-2) + strings.Repeat(" ", 64))

	check(strings.Repeat("[", MaxDepth) + "1,[2]" + strings.Repeat("]", MaxDepth) + strings.Repeat(" ", 64))
	check(strings.Repeat("[", MaxDepth-1) + "1,[2],3" + strings.Repeat("]", MaxDepth-1) + strings.Repeat(" ", 64))

	// Every element shape, alone and after a long decimal run, at every offset in a window.
	for _, num := range validNumbers {
		for pad := 0; pad < 70; pad++ {
			check("[" + strings.Repeat(" ", pad) + num + "]" + strings.Repeat(" ", 64))
			check("[" + strings.Repeat("1,", pad) + num + ",2]" + strings.Repeat(" ", 64))
		}
	}
}

// BenchmarkValidNumbers runs SkipValueStrict over flat arrays, coordinate rings, and short
// arrays inside objects.
func BenchmarkValidNumbers(b *testing.B) {
	for _, sh := range []struct{ name, doc string }{
		{"flat", "[" + strings.Repeat("0.0636837780476,", 3999) + "0.0636837780476]"},
		{"canada", string(pointRing("canada", 1000))},
		{"geometry", string(pointRing("geometry", 1000))},
		{"objects", "[" + strings.Repeat(`{"pos":[1.5,-2.25,0.75],"rot":[0,0,0,1]},`, 499) + `{"pos":[1,2,3],"rot":[0,0,0,1]}]`},
	} {
		data := []byte(sh.doc)
		b.Run(sh.name, func(b *testing.B) {
			b.SetBytes(int64(len(data)))
			for i := 0; i < b.N; i++ {
				if _, err := SkipValueStrict(data, 0); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// TestValidNumberRunTakesArrays pins that the walk itself closes arrays of plain decimals.
// One that handed every element back would pass the differential.
func TestValidNumberRunTakesArrays(t *testing.T) {
	if len(validRunBodies()) == 0 {
		t.Skip("no numeric-array validation kernel on this machine")
	}
	defer restoreKernels()
	rng := rand.New(rand.NewSource(9))
	for it := 0; it < 3000; it++ {
		arr := genValidArray(rng, 1+rng.Intn(200), false)
		data := []byte(arr + strings.Repeat(" ", 64))
		i := SkipWS(data, 1)
		if data[i] != '-' && data[i]-'0' > 9 {
			continue // opens with a control byte the generator uses as whitespace
		}
		for _, body := range validRunBodies() {
			body.use()
			p, closed := validNumberRun(data, i)
			if closed != 1 || p != len(arr)-1 {
				t.Fatalf("%s %q: p=%d closed=%d, want the ']' at %d", body.name, arr, p, closed, len(arr)-1)
			}
		}
	}
}

// TestValidNumberRunResumes pins that the walk hands back at the element it cannot take, not
// at the array's start.
func TestValidNumberRunResumes(t *testing.T) {
	if len(validRunBodies()) == 0 {
		t.Skip("no numeric-array validation kernel on this machine")
	}
	defer restoreKernels()
	for _, body := range validRunBodies() {
		body.use()
		for n := 1; n < 60; n++ {
			arr := "[" + strings.Repeat("1.5,", n)
			data := []byte(arr + "1e5,2]" + strings.Repeat(" ", 64))
			if p, closed := validNumberRun(data, 1); closed != 0 || p != len(arr) {
				t.Fatalf("%s: after %d numbers: p=%d closed=%d, want %d", body.name, n, p, closed, len(arr))
			}
		}
	}
}

// TestValidPointsRunTakesRings is the same for the ring walk, which may hand back only points
// that do not fit a window from their '['.
func TestValidPointsRunTakesRings(t *testing.T) {
	if len(validRunBodies()) == 0 {
		t.Skip("no coordinate-ring validation walk on this machine")
	}
	defer restoreKernels()
	for _, body := range validRunBodies() {
		body.use()
		t.Run(body.name, testValidPointsRunTakesRings)
	}
}

func testValidPointsRunTakesRings(t *testing.T) {
	rng := rand.New(rand.NewSource(10))
	rings := []string{string(pointRing("canada", 500)), string(pointRing("geometry", 500)), string(pointRing("citylots", 500))}
	for it := 0; it < 2000; it++ {
		sep := []string{",", ", ", ",\n        ", ",\n" + strings.Repeat(" ", 70)}[rng.Intn(4)]
		rings = append(rings, genRing(rng, 2+rng.Intn(2), 1+rng.Intn(80), sep, false))
	}
	for _, r := range rings {
		r = strings.TrimRight(r, " ")
		data := []byte(r + strings.Repeat(" ", 64))
		for i := SkipWS(data, 1); ; {
			p, closed := validPointsRun(data, i)
			if closed == 1 {
				if p != len(r)-1 {
					t.Fatalf("%.100q: closed at %d, want the ']' at %d", r, p, len(r)-1)
				}
				break
			}
			q := SkipWS(data, p)
			e, err := SkipValue(data, q)
			if err != nil || data[q] != '[' || e-q <= 64 {
				t.Fatalf("%.100q: handed back %q at %d, which fits a window", r, data[q:min(e, len(data))], p)
			}
			j := SkipWS(data, e)
			if data[j] == ']' {
				break
			}
			i = SkipWS(data, j+1)
		}
	}
}
