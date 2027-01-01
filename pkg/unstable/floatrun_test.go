package unstable

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"math/bits"
	"math/rand"
	"strconv"
	"strings"
	"testing"
)

// kernelBody is one selectable body of a number kernel. refines says that the decimal-array
// kernel's Eisel-Lemire refines the product with the power's low word, as eiselLemire64
// does; a body without it declines those numbers.
type kernelBody struct {
	name    string
	refines bool
	use     func()
}

// The host's dispatch flags: a test must never turn on a kernel the CPU lacks.
var floatRunHost, floatRunLongHost = useFloatRun, useFloatRunLong

// floatRunOff selects the scalar loops for a reference run. useFloatRunLong must go too: the
// points walk and the fixed-array reader dispatch on it alone.
func floatRunOff() { useFloatRun, useFloatRunLong = false, false }

// checkFloatRun holds each kernel body to the scalar loop on data[i:], into a fresh target
// and into a reused one whose capacity fills part-way. Values are compared bit for bit.
func checkFloatRun(t *testing.T, data []byte, i int) {
	t.Helper()
	defer restoreKernels()
	type res struct {
		vals []float64
		end  int
		err  error
	}
	run := func(use func(), reuse bool) res {
		use()
		var s []float64
		if reuse {
			s = make([]float64, 2, 5)
		}
		end, err := DecodeFloat64Slice(&s, data, i)
		return res{s, end, err}
	}
	for _, body := range floatRunBodies() {
		for _, reuse := range []bool{false, true} {
			a, b := run(floatRunOff, reuse), run(body.use, reuse)
			same := a.end == b.end && errors.Is(a.err, b.err) && errors.Is(b.err, a.err) && len(a.vals) == len(b.vals)
			for k := 0; same && k < len(a.vals); k++ {
				same = math.Float64bits(a.vals[k]) == math.Float64bits(b.vals[k])
			}
			if !same {
				t.Fatalf("%s reuse=%v: kernel differs on %q at %d:\n scalar: end=%d err=%v vals=%v\n kernel: end=%d err=%v vals=%v",
					body.name, reuse, data, i, a.end, a.err, a.vals, b.end, b.err, b.vals)
			}
		}
	}
}

// walkFloatRun runs the kernel alone over the array whose elements start at data[i],
// resuming after each element it hands back, and returns how many it converted. A
// differential cannot see a kernel that stops early, so every element handed back must be
// one the body declines by design (kernelDeclines).
func walkFloatRun(t *testing.T, name string, data []byte, i int, want []float64, refines bool) int {
	t.Helper()
	out := make([]float64, len(want)+1)
	k, took := 0, 0
	for {
		n, p, closed := parseFloatRun(data, i, out[k:])
		for e := k; e < k+n; e++ {
			if math.Float64bits(out[e]) != math.Float64bits(want[e]) {
				t.Fatalf("%s: element %d = %v (%#x), want %v (%#x)", name, e, out[e], math.Float64bits(out[e]), want[e], math.Float64bits(want[e]))
			}
		}
		k += n
		took += n
		if closed != 0 {
			if k != len(want) || data[p] != ']' {
				t.Fatalf("%s: closed at %d after %d elements, want %d", name, p, k, len(want))
			}
			return took
		}
		j := p
		for j < len(data) && data[j] != ',' && data[j] != ']' {
			j++
		}
		if j == len(data) {
			t.Fatalf("%s: handed back %d, past the array", name, p)
		}
		if elem := strings.TrimSpace(string(data[p:j])); !kernelDeclines(elem, refines) {
			t.Fatalf("%s: the kernel handed back %q (element %d), which it converts", name, elem, k)
		}
		k++ // the scalar loop's
		if data[j] == ']' {
			if k != len(want) {
				t.Fatalf("%s: the array ended after %d elements, want %d", name, k, len(want))
			}
			return took
		}
		i = j + 1
	}
}

// TestFloatRunMatchesScalar mixes every element shape the kernel takes with every shape it
// must hand back, over every separator, whitespace and array ending.
func TestFloatRunMatchesScalar(t *testing.T) {
	rng := rand.New(rand.NewSource(11))
	digitsN := func(n int) string {
		var b strings.Builder
		for k := 0; k < n; k++ {
			b.WriteByte(byte('0' + rng.Intn(10)))
		}
		return b.String()
	}
	elem := func() string {
		switch r := rng.Intn(40); {
		case r < 22:
			l1 := 1 + rng.Intn(8)
			l2 := rng.Intn(16 - l1)
			s := digitsN(l1)
			if l2 > 0 {
				s += "." + digitsN(l2)
			}
			if rng.Intn(3) == 0 {
				s = "-" + s
			}
			return s
		case r < 25:
			return digitsN(1+rng.Intn(3)) + "." + digitsN(14+rng.Intn(6)) // 16+ digits
		case r < 28:
			return digitsN(1+rng.Intn(3)) + "." + digitsN(1+rng.Intn(4)) + []string{"e5", "E-3", "e+12"}[rng.Intn(3)]
		case r < 30:
			return "0." + strings.Repeat("0", rng.Intn(9)) + digitsN(1+rng.Intn(6))
		case r < 31:
			return "null"
		case r < 32:
			return []string{"+1", "1.", ".5", "-", "-.5", "--1", "1.2.3", "x", "", "0x10", "\"1\"", "]"}[rng.Intn(12)]
		case r < 34:
			return "00" + digitsN(1+rng.Intn(3)) + "." + digitsN(1+rng.Intn(3)) // leading zeros
		case r < 36:
			return "-0" + []string{"", ".0", ".000"}[rng.Intn(3)]
		default:
			return digitsN(1+rng.Intn(4)) + "." + digitsN(1+rng.Intn(8))
		}
	}
	seps := []string{",", ",", ", ", " ,", " , ", ",\n", ",\n        ", ",\t", ",,", " ", ""}
	closes := []string{"]", "]", " ]", "\n]", ",]", "", "]]", "}"}
	var inputs []string
	inputs = append(inputs,
		"[]", "[ ]", "[1]", "[1.5]", "[-0]", "[-0.0]", "[0.1,0.2,0.3]",
		"[123456789012345]", "[1234567890123456]", "[12345678.1234567]", "[1.23456789012345]",
		"[-9.99999999999999,-0.00000000000001]", "[1e5]", "[1,]", "[1 2]", "[1,,2]",
	)
	for len(inputs) < 5000 {
		n := rng.Intn(60)
		if rng.Intn(6) == 0 {
			n = 60 + rng.Intn(300)
		}
		var b strings.Builder
		b.WriteString([]string{"[", "[", "[ ", "[\n    "}[rng.Intn(4)])
		for k := 0; k < n; k++ {
			if k > 0 {
				b.WriteString(seps[rng.Intn(len(seps))])
			}
			b.WriteString(elem())
		}
		b.WriteString(closes[rng.Intn(len(closes))])
		inputs = append(inputs, b.String())
	}
	for _, in := range inputs {
		lead := strings.Repeat(" ", rng.Intn(5))
		var trail string
		if rng.Intn(3) > 0 {
			trail = strings.Repeat(" }", rng.Intn(50))
		}
		data := []byte(lead + in + trail)
		checkFloatRun(t, data, len(lead))
	}
}

// TestFloatRunShapes checks every (integer digits, fraction digits) split, signed and
// unsigned, at every lane of the window, against strconv.ParseFloat bit for bit.
func TestFloatRunShapes(t *testing.T) {
	if len(floatRunBodies()) == 0 {
		t.Skip("no SIMD decimal-run kernel on this machine")
	}
	defer restoreKernels()
	pad := strings.Repeat(" ", 96)
	rng := rand.New(rand.NewSource(5))
	for _, body := range floatRunBodies() {
		body.use()
		for l1 := 1; l1 <= 19; l1++ {
			for l2 := 0; l1+l2 <= 19; l2++ {
				for lane := 0; lane < 64; lane += 1 + rng.Intn(3) {
					for _, neg := range []bool{false, true} {
						var b strings.Builder
						if neg {
							b.WriteByte('-')
						}
						for k := 0; k < l1; k++ {
							b.WriteByte(byte('0' + rng.Intn(10)))
						}
						if l2 > 0 {
							b.WriteByte('.')
							for k := 0; k < l2; k++ {
								b.WriteByte(byte('0' + rng.Intn(10)))
							}
						}
						num := b.String()
						want, err := strconv.ParseFloat(num, 64)
						if err != nil {
							t.Fatal(err)
						}
						data := []byte(strings.Repeat(" ", lane) + num + "," + pad)
						out := make([]float64, 2)
						n, p, closed := parseFloatRun(data, 0, out)
						if n == 0 && p == lane && kernelDeclines(num, body.refines) {
							continue // declined by design: the scalar loop's
						}
						if n != 1 || math.Float64bits(out[0]) != math.Float64bits(want) || closed != 0 || p <= lane+len(num) {
							t.Fatalf("%s: %q at lane %d: n=%d v=%v (%#x) p=%d closed=%d, want %v (%#x)",
								body.name, num, lane, n, out[0], math.Float64bits(out[0]), p, closed, want, math.Float64bits(want))
						}
						// The same number as an array's last element, closed by ']'.
						data = []byte(strings.Repeat(" ", lane) + num + "]" + pad)
						n, p, closed = parseFloatRun(data, 0, out)
						if n != 1 || math.Float64bits(out[0]) != math.Float64bits(want) || closed != 1 || p != lane+len(num) {
							t.Fatalf("%s: %q] at lane %d: n=%d v=%v p=%d closed=%d, want %v p=%d closed", body.name, num, lane, n, out[0], p, closed, want, lane+len(num))
						}
					}
				}
			}
		}
	}
}

// TestFloatRunWindows requires the kernel to take long uniform arrays whole, at every
// alignment of its 64-byte window and 48-byte step.
func TestFloatRunWindows(t *testing.T) {
	if len(floatRunBodies()) == 0 {
		t.Skip("no SIMD decimal-run kernel on this machine")
	}
	defer restoreKernels()
	seps := []string{",", ", ", " ,", " , ", ",\n", ",\n        ", ",\n                        ", ",\t"}
	// Short shapes (Clinger) and long ones (16-19 digits: Eisel-Lemire).
	shapes := []struct{ l1, l2 int }{{1, 0}, {1, 1}, {1, 12}, {2, 6}, {3, 3}, {1, 14}, {8, 7}, {15, 0},
		{2, 15}, {3, 14}, {1, 17}, {16, 0}, {9, 10}, {1, 18}, {18, 1}, {4, 15}}
	digits := rand.New(rand.NewSource(71))
	for _, sep := range seps {
		for _, sh := range shapes {
			var b strings.Builder
			b.WriteByte('[')
			const count = 200
			want := make([]float64, count)
			for k := 0; k < count; k++ {
				if k > 0 {
					b.WriteString(sep)
				}
				// Random digits put a long shape's mantissa past 2^53 and give a short one
				// an occasional leading zero.
				var v strings.Builder
				if k%3 == 0 {
					v.WriteByte('-')
				}
				for d := 0; d < sh.l1+sh.l2; d++ {
					if d == sh.l1 {
						v.WriteByte('.')
					}
					v.WriteByte(byte('0' + digits.Intn(10)))
				}
				b.WriteString(v.String())
				want[k], _ = strconv.ParseFloat(v.String(), 64)
			}
			b.WriteString("]")
			arr := b.String()
			for lead := 0; lead < 64; lead += 1 + lead/8 {
				// In half the arrays the window continues past the ']', so that a later comma
				// could be taken for the last element's.
				tail := strings.Repeat(" ", 96)
				if lead%2 == 1 {
					tail = `, "next": [1, 2], "x": 3}` + tail
				}
				data := []byte(strings.Repeat(" ", lead) + arr + tail)
				checkFloatRun(t, data, lead)
				for _, body := range floatRunBodies() {
					body.use()
					name := fmt.Sprintf("%s: sep %q shape %v lead %d", body.name, sep, sh, lead)
					if took := walkFloatRun(t, name, data, lead+1, want, body.refines); sh.l1+sh.l2 <= 15 && took != count {
						t.Fatalf("%s: the kernel took %d of %d short numbers", name, took, count)
					}
				}
			}
		}
	}
}

// TestFloatRunRandomValues compares random numbers of the kernel's shape with strconv, bit
// for bit.
func TestFloatRunRandomValues(t *testing.T) {
	if len(floatRunBodies()) == 0 {
		t.Skip("no SIMD decimal-run kernel on this machine")
	}
	defer restoreKernels()
	for _, body := range floatRunBodies() {
		body.use()
		t.Run(body.name, func(t *testing.T) { testFloatRunRandomValues(t, body.refines) })
	}
}

func testFloatRunRandomValues(t *testing.T, refines bool) {
	rng := rand.New(rand.NewSource(99))
	const per = 500
	iters := 4000
	if testing.Short() {
		iters = 200
	}
	want := make([]float64, per)
	took := 0
	for it := 0; it < iters; it++ {
		var b strings.Builder
		b.WriteByte('[')
		for k := 0; k < per; k++ {
			if k > 0 {
				b.WriteByte(',')
			}
			l := 1 + rng.Intn(19)
			l1 := 1 + rng.Intn(l)
			var num strings.Builder
			if rng.Intn(2) == 0 {
				num.WriteByte('-')
			}
			for d := 0; d < l1; d++ {
				num.WriteByte(byte('0' + rng.Intn(10)))
			}
			if l > l1 {
				num.WriteByte('.')
				for d := 0; d < l-l1; d++ {
					num.WriteByte(byte('0' + rng.Intn(10)))
				}
			}
			want[k], _ = strconv.ParseFloat(num.String(), 64)
			b.WriteString(num.String())
		}
		b.WriteString("]" + strings.Repeat(" ", 96))
		took += walkFloatRun(t, fmt.Sprintf("iteration %d", it), []byte(b.String()), 1, want, refines)
	}
	// Declines are the halfway values and, for a body that does not refine, the products
	// eiselLemire64 refines.
	if took < iters*per*99/100 {
		t.Fatalf("the kernel converted %d of %d numbers; declines should be rare", took, iters*per)
	}
}

// TestFloatRunStopsAtSign pins that the kernel never stops past an element's '-', whatever
// made it stop: the scalar loop would read the remaining digits as a positive number.
func TestFloatRunStopsAtSign(t *testing.T) {
	if len(floatRunBodies()) == 0 {
		t.Skip("no SIMD decimal-run kernel on this machine")
	}
	defer restoreKernels()
	for _, body := range floatRunBodies() {
		body.use()
		testFloatRunStopsAtSign(t)
	}
}

func testFloatRunStopsAtSign(t *testing.T) {
	pad := strings.Repeat(" ", 96)
	for _, c := range []struct {
		in     string
		avail  int
		wantN  int
		wantP  int
		closed int
	}{
		{"[1,-2,3]", 1, 1, 3, 0},
		{"[1, -2,3]", 1, 1, 4, 0},
		{"[1,-2]", 1, 1, 3, 0},
		{"[1, -2 ]", 1, 1, 4, 0},
		{"[-1e5,2]", 4, 0, 1, 0},
		{"[1,-1e5,2]", 4, 1, 3, 0},
		{"[1,-1.,2]", 4, 1, 3, 0},
		{"[1,-x,2]", 4, 1, 3, 0},
		{"[1,-,2]", 4, 1, 3, 0},
		{"[1,-1.5 x,2]", 4, 1, 3, 0},
		{"[1,-1.5 x]", 4, 1, 3, 0},
		{"[1,-123456789012345678901]", 4, 1, 3, 0}, // 21 digits: past either body
	} {
		out := make([]float64, c.avail)
		data := []byte(c.in + pad)
		n, p, closed := parseFloatRun(data, 1, out)
		// wantP is the element's first non-whitespace byte, where amd64 stops. arm64 may
		// stop at the start of the whitespace before it, which the scalar loop skips.
		if p < c.wantP && len(bytes.TrimLeft(data[p:c.wantP], " \t\n\r")) == 0 {
			p = c.wantP
		}
		if n != c.wantN || p != c.wantP || closed != c.closed {
			t.Errorf("%q (room %d): n=%d p=%d closed=%d, want n=%d p=%d closed=%d", c.in, c.avail, n, p, closed, c.wantN, c.wantP, c.closed)
		}
	}
}

// TestFloatRunEiselLemire fuzzes the long conversion with 16- to 19-digit numbers, some with
// leading zeros that bring the mantissa back under 2^53. walkFloatRun then checks that the
// kernel converted all but the elements it declines by design.
func TestFloatRunEiselLemire(t *testing.T) {
	if len(floatRunBodies()) == 0 {
		t.Skip("no SIMD decimal-run kernel on this machine")
	}
	defer restoreKernels()
	for _, body := range floatRunBodies() {
		body.use()
		t.Run(body.name, func(t *testing.T) { testFloatRunEiselLemire(t, body.refines) })
	}
}

func testFloatRunEiselLemire(t *testing.T, refines bool) {
	rng := rand.New(rand.NewSource(1234))
	const per = 400
	iters := 3000
	if testing.Short() {
		iters = 150
	}
	var took, total int
	for it := 0; it < iters; it++ {
		var b strings.Builder
		b.WriteByte('[')
		want := make([]float64, per)
		for k := 0; k < per; k++ {
			if k > 0 {
				b.WriteString([]string{",", ", "}[rng.Intn(2)])
			}
			l := 16 + rng.Intn(4)
			if rng.Intn(10) == 0 {
				l = 1 + rng.Intn(19)
			}
			l1 := 1 + rng.Intn(l)
			var num strings.Builder
			if rng.Intn(2) == 0 {
				num.WriteByte('-')
			}
			for d := 0; d < l1; d++ {
				c := byte('0' + rng.Intn(10))
				if d == 0 && l1 > 1 && rng.Intn(4) != 0 {
					c = byte('1' + rng.Intn(9))
				}
				num.WriteByte(c)
			}
			if l > l1 {
				num.WriteByte('.')
				zeros := 0
				if rng.Intn(5) == 0 {
					zeros = rng.Intn(l - l1)
				}
				for d := 0; d < l-l1; d++ {
					if d < zeros {
						num.WriteByte('0')
					} else {
						num.WriteByte(byte('0' + rng.Intn(10)))
					}
				}
			}
			want[k], _ = strconv.ParseFloat(num.String(), 64)
			b.WriteString(num.String())
		}
		b.WriteString("]" + strings.Repeat(" ", 160)) // past the last window
		data := []byte(b.String())
		var s []float64
		if _, err := DecodeFloat64Slice(&s, data, 0); err != nil {
			t.Fatal(err)
		}
		for k := 0; k < per; k++ {
			if math.Float64bits(s[k]) != math.Float64bits(want[k]) {
				t.Fatalf("iteration %d element %d: %v (%#x), want %v (%#x)", it, k, s[k], math.Float64bits(s[k]), want[k], math.Float64bits(want[k]))
			}
		}
		took += walkFloatRun(t, fmt.Sprintf("iteration %d", it), data, 1, want, refines)
		total += per
	}
	// Declines are not uniform: a value exactly representable in binary is just undershot by
	// the truncated power of ten, leaving the product's low bits all ones, so short fractions
	// decline more often.
	if took < total*98/100 {
		t.Fatalf("the kernel converted %d of %d numbers; declines should be rare", took, total)
	}
	// A body that refines still declines the halfway cases among the long integers, so this
	// rate does not tell the bodies apart; walkFloatRun does.
}

// kernelDeclines reports whether a kernel body's long conversion (LONGTAIL2, LONGCONV or the
// arm64 kernel's) hands s back by design. It restates the assembly's conditions: every body
// declines an exact halfway value; where eiselLemire64 would refine the product (low nine
// bits all ones and xLo + man wrapping), a refining body declines only if it is still
// ambiguous afterwards, and any other body declines outright.
func kernelDeclines(s string, refines bool) bool {
	s = strings.TrimPrefix(s, "-")
	ip, fp, _ := strings.Cut(s, ".")
	man, err := strconv.ParseUint(ip+fp, 10, 64)
	if err != nil || len(ip+fp) > 19 || man>>53 == 0 {
		return false // not this body's shape, or Clinger's, which never declines
	}
	man <<= bits.LeadingZeros64(man)
	pow := detailedPowersOfTen[-len(fp)-detailedPowersOfTenMinExp10]
	xHi, xLo := bits.Mul64(man, pow[1])
	if xHi&0x1FF == 0x1FF && xLo+man < man {
		if !refines {
			return true
		}
		yHi, yLo := bits.Mul64(man, pow[0])
		mergedHi, mergedLo := xHi, xLo+yHi
		if mergedLo < xLo {
			mergedHi++
		}
		if mergedHi&0x1FF == 0x1FF && mergedLo+1 == 0 && yLo+man < man {
			return true
		}
		xHi, xLo = mergedHi, mergedLo
	}
	msb := xHi >> 63
	return xLo == 0 && xHi&0x1FF == 0 && (xHi>>(msb+9))&3 == 1
}

// needsRefine reports whether eiselLemire64 refines s's product with the power's low word.
func needsRefine(s string) bool {
	s = strings.TrimPrefix(s, "-")
	ip, fp, _ := strings.Cut(s, ".")
	man, err := strconv.ParseUint(ip+fp, 10, 64)
	if err != nil || len(ip+fp) > 19 || man>>53 == 0 {
		return false
	}
	man <<= bits.LeadingZeros64(man)
	xHi, xLo := bits.Mul64(man, detailedPowersOfTen[-len(fp)-detailedPowersOfTenMinExp10][1])
	return xHi&0x1FF == 0x1FF && xLo+man < man
}

// TestFloatRunRefines pins that a refining body converts the numbers needing the power's low
// word itself, in the flat and the points walk. Declining them would still decode correctly,
// so no differential would notice.
func TestFloatRunRefines(t *testing.T) {
	defer restoreKernels()
	ran := false
	for _, body := range floatRunBodies() {
		if body.refines {
			body.use()
			ran = true
			t.Run(body.name, testFloatRunRefines)
		}
	}
	if !ran {
		t.Skip("no body that refines on this machine")
	}
}

func testFloatRunRefines(t *testing.T) {
	rng := rand.New(rand.NewSource(46))
	var nums []string
	for tries := 0; len(nums) < 2000 && tries < 2000000; tries++ {
		// A six-decimal coordinate printed back with fifteen fraction digits, such as
		// "43.420273000000009".
		v, _ := strconv.ParseFloat(fmt.Sprintf("%d.%06d", rng.Intn(360)-180, rng.Intn(1000000)), 64)
		num := strconv.FormatFloat(v, 'f', 15, 64)
		if len(strings.Trim(strings.ReplaceAll(strings.TrimPrefix(num, "-"), ".", ""), "0")) > 19 {
			continue
		}
		if needsRefine(num) && !kernelDeclines(num, true) {
			nums = append(nums, num)
		}
	}
	if len(nums) < 100 {
		t.Fatalf("premise: only %d numbers need the refinement", len(nums))
	}
	pad := strings.Repeat(" ", 100)
	out := make([]float64, 4)
	for _, num := range nums {
		want, err := strconv.ParseFloat(num, 64)
		if err != nil {
			t.Fatal(err)
		}
		n, _, closed := parseFloatRun([]byte("["+num+","+num+"]"+pad), 1, out)
		if n != 2 || closed != 1 || math.Float64bits(out[0]) != math.Float64bits(want) || math.Float64bits(out[1]) != math.Float64bits(want) {
			t.Fatalf("flat %s: n=%d closed=%d %v, want %v", num, n, closed, out[:n], want)
		}
		np, _, closed := parseFloatPoints([]byte("[["+num+","+num+"]]"+pad), 1, out, 2)
		if np != 1 || closed != 1 || math.Float64bits(out[0]) != math.Float64bits(want) || math.Float64bits(out[1]) != math.Float64bits(want) {
			t.Fatalf("points %s: np=%d closed=%d %v, want %v", num, np, closed, out[:2], want)
		}
	}
}

// TestFloatRunFixedArrays holds DecodeFloat64Array to itself with the kernel off, over JSON
// arrays shorter than, equal to and longer than the target.
func TestFloatRunFixedArrays(t *testing.T) {
	defer restoreKernels()
	rng := rand.New(rand.NewSource(77))
	elems := []string{"1", "-2.5", "0.000123", "-65.613616999999977", "43.420273000000009", "1e5", "null", "12345678901234567890", "-0.0", "3.14159265358979"}
	for it := 0; it < 3000; it++ {
		m := rng.Intn(7)
		var b strings.Builder
		b.WriteString("[")
		for k := 0; k < m; k++ {
			if k > 0 {
				b.WriteString([]string{",", ", ", " ,\n  "}[rng.Intn(3)])
			}
			b.WriteString(elems[rng.Intn(len(elems))])
		}
		b.WriteString([]string{"]", " ]", ",]", "]]"}[rng.Intn(4)])
		tail := []string{"", strings.Repeat(" ", 80), `, [1,2], "k": 3}` + strings.Repeat(" ", 70)}[rng.Intn(3)]
		data := []byte(b.String() + tail)
		for slots := 1; slots <= 5; slots++ {
			type res struct {
				vals []float64
				end  int
				err  error
			}
			run := func(use func()) res {
				use()
				out := make([]float64, slots)
				for k := range out {
					out[k] = 99 // the reader must clear what it does not fill
				}
				end, err := DecodeFloat64Array(out, data, 0)
				return res{out, end, err}
			}
			for _, body := range floatRunBodies() {
				a, c := run(floatRunOff), run(body.use)
				same := a.end == c.end && errors.Is(a.err, c.err) && errors.Is(c.err, a.err)
				for k := 0; same && k < slots; k++ {
					same = math.Float64bits(a.vals[k]) == math.Float64bits(c.vals[k])
				}
				if !same {
					t.Fatalf("%s [%d]float64 on %q:\n scalar: end=%d err=%v %v\n kernel: end=%d err=%v %v", body.name, slots, data, a.end, a.err, a.vals, c.end, c.err, c.vals)
				}
			}
		}
	}
}

// BenchmarkFloatRunShapes runs the kernel alone: short decimals (Clinger) and 17-digit
// coordinates (Eisel-Lemire), compact and ", "-separated.
func BenchmarkFloatRunShapes(b *testing.B) {
	if !useFloatRun {
		b.Skip("no SIMD decimal-run kernel on this machine")
	}
	for _, sh := range []struct {
		name, num, sep string
		long           bool // 16-19 digits, which only a useFloatRunLong body takes
	}{
		{"short", "0.0636837780476", ",", false},
		{"short_space", "-0.0636837780476", ", ", false},
		{"digits6", "0.270354", ",", false},
		{"long17", "-65.613616999999977", ",", true},
		{"long16", "37.80848009696725", ",", true},
	} {
		data := []byte("[" + strings.Repeat(sh.num+sh.sep, 3999) + sh.num + "]" + strings.Repeat(" ", 96))
		out := make([]float64, 4000)
		b.Run(sh.name, func(b *testing.B) {
			if sh.long && !useFloatRunLong {
				b.Skip("no body for 16-19-digit numbers on this machine")
			}
			b.SetBytes(int64(len(data)))
			for i := 0; i < b.N; i++ {
				if n, _, _ := parseFloatRun(data, 1, out); n != 4000 {
					b.Fatal(n)
				}
			}
		})
	}
}

// TestFloatRunRoundsIntoExponent covers mantissas that round up to 2^53, where LONGCONV lets
// the carry land in the exponent field. The kernel must convert each itself, or the carry
// path would go untested.
func TestFloatRunRoundsIntoExponent(t *testing.T) {
	if len(floatRunBodies()) == 0 {
		t.Skip("no SIMD decimal-run kernel on this machine")
	}
	defer restoreKernels()
	for _, body := range floatRunBodies() {
		body.use()
		t.Run(body.name, func(t *testing.T) { testFloatRunRoundsIntoExponent(t, body.refines) })
	}
}

func testFloatRunRoundsIntoExponent(t *testing.T, refines bool) {
	nums := []string{
		"0.999999999999999999", "1.999999999999999999", "3.99999999999999999", "7.99999999999999999",
		"18014398509481983", "36028797018963967", "9223372036854775807", "4611686018427387903",
		"0.99999999999999999", "63.9999999999999999", "1023.99999999999999",
	}
	pad := strings.Repeat(" ", 100)
	for _, num := range nums {
		for _, s := range []string{num, "-" + num} {
			want, err := strconv.ParseFloat(s, 64)
			if err != nil {
				t.Fatal(err)
			}
			if math.Float64bits(want)&(1<<52-1) != 0 {
				t.Fatalf("%s: premise: %v is not a power of two", s, want)
			}
			if kernelDeclines(s, refines) {
				t.Fatalf("%s: the kernel declines it, so its carry goes untested", s)
			}
			out := make([]float64, 4)
			n, _, closed := parseFloatRunV([]byte("["+s+","+s+"]"+pad), 1, out)
			if n != 2 || closed != 1 || math.Float64bits(out[0]) != math.Float64bits(want) || math.Float64bits(out[1]) != math.Float64bits(want) {
				t.Errorf("flat %s: n=%d closed=%d %v, want %v", s, n, closed, out[:n], want)
			}
			np, _, closed := parseFloatPoints([]byte("[["+s+","+s+"]]"+pad), 1, out, 2)
			if np != 1 || closed != 1 || math.Float64bits(out[0]) != math.Float64bits(want) || math.Float64bits(out[1]) != math.Float64bits(want) {
				t.Errorf("points %s: np=%d closed=%d %v, want %v", s, np, closed, out[:2*np], want)
			}
		}
	}
}

// BenchmarkDecodeFloat64Array compares the fixed-array reader with the kernel on and off,
// since one call per array has little to amortize.
func BenchmarkDecodeFloat64Array(b *testing.B) {
	defer restoreKernels()
	pad := strings.Repeat(" ", 96)
	for _, sh := range []struct{ name, doc string }{
		{"short3", "[1.5,-2.25,0.125]"},
		{"coord2", "[-65.613616999999977,43.420273000000009]"},
		{"pretty3", "[\n  12.5,\n  -3.75,\n  0.5\n]"},
	} {
		data := []byte(sh.doc + pad)
		for _, on := range []bool{false, true} {
			name := sh.name + "/scalar"
			if on {
				name = sh.name + "/kernel"
			}
			b.Run(name, func(b *testing.B) {
				if on && !floatRunLongHost {
					b.Skip("no long-number kernel body on this machine")
				}
				restoreKernels()
				if !on {
					floatRunOff()
				}
				var out [3]float64
				n := 3
				if sh.name == "coord2" {
					n = 2
				}
				for b.Loop() {
					if _, err := DecodeFloat64Array(out[:n], data, 0); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}
