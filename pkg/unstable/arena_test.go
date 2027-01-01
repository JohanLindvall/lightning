package unstable

import (
	"fmt"
	"math/rand"
	"reflect"
	"testing"
	"unsafe"
)

// TestArenaSliceParity holds the ...Arena readers to their plain counterparts: contents,
// index, error, and the partial progress left in *out on error.
func TestArenaSliceParity(t *testing.T) {
	inputs := []string{
		`[1,2,3]`,
		`[1.5, -2.25e3, 0.0006988752666567719]`,
		`[ ]`,
		`[]`,
		`null`,
		`[null,4,null]`,
		"[\n  1,\n  2\n]",
		`[1,2,]`,                    // trailing comma
		`[1,2`,                      // truncated
		`[1,"x",3]`,                 // malformed element; partial progress must match
		`[999999999999999999999,1]`, // overflow wrap parity
		`x`,
		``,
	}
	// A long array crosses arenaMaxCarve and falls back to make.
	long := "[0"
	for i := 1; i < 200; i++ {
		long += fmt.Sprintf(",%d", i)
	}
	inputs = append(inputs, long+"]")

	for _, in := range inputs {
		t.Run(in[:min(len(in), 24)], func(t *testing.T) {
			var pf, af []float64
			// An arena is typed, so each element kind needs its own.
			af64, ai32, au16 := NewArena[float64](), NewArena[int32](), NewArena[uint16]()
			pe, perr := DecodeFloat64Slice(&pf, []byte(in), 0)
			ae, aerr := DecodeFloat64SliceArena(&af, []byte(in), 0, &af64)
			if pe != ae || !errIs(perr, aerr) || !reflect.DeepEqual(pf, af) {
				t.Errorf("float64 %q: plain (%v,%v,%v) arena (%v,%v,%v)", in, pf, pe, perr, af, ae, aerr)
			}

			var pi, ai []int32
			pe, perr = DecodeIntSlice(&pi, []byte(in), 0)
			ae, aerr = DecodeIntSliceArena(&ai, []byte(in), 0, &ai32)
			if pe != ae || !errIs(perr, aerr) || !reflect.DeepEqual(pi, ai) {
				t.Errorf("int32 %q: plain (%v,%v,%v) arena (%v,%v,%v)", in, pi, pe, perr, ai, ae, aerr)
			}

			var pu, au []uint16
			pe, perr = DecodeUintSlice(&pu, []byte(in), 0)
			ae, aerr = DecodeUintSliceArena(&au, []byte(in), 0, &au16)
			if pe != ae || !errIs(perr, aerr) || !reflect.DeepEqual(pu, au) {
				t.Errorf("uint16 %q: plain (%v,%v,%v) arena (%v,%v,%v)", in, pu, pe, perr, au, ae, aerr)
			}
		})
	}
}

func errIs(a, b error) bool {
	return (a == nil) == (b == nil) && (a == nil || a.Error() == b.Error())
}

// TestArenaCarveExclusive pins that each carve owns its full capacity, so appending to one
// slice can never touch a neighbour from the same chunk.
func TestArenaCarveExclusive(t *testing.T) {
	arena := NewArena[float64]()
	var slices [][]float64
	for k := 0; k < 300; k++ { // 900 elements over 512-element chunks: crosses boundaries
		in := fmt.Sprintf("[%d,%d,%d]", k, k+1, k+2)
		var s []float64
		if _, err := DecodeFloat64SliceArena(&s, []byte(in), 0, &arena); err != nil {
			t.Fatal(err)
		}
		if len(s) != 3 || cap(s) != 3 {
			t.Fatalf("carve %d: len %d cap %d, want 3/3 (exact count ⇒ len == cap)", k, len(s), cap(s))
		}
		slices = append(slices, s)
	}
	grown := append(slices[0], make([]float64, 100)...)
	_ = grown
	for k, s := range slices {
		if s[0] != float64(k) || s[1] != float64(k+1) || s[2] != float64(k+2) {
			t.Fatalf("carve %d corrupted after neighbour append: %v", k, s)
		}
	}
}

// TestArenaCarveAlignmentAndKinds checks that interleaved carves of narrow element kinds are
// aligned for their type and decode correctly.
func TestArenaCarveAlignmentAndKinds(t *testing.T) {
	ai32, au16, af := NewArena[int32](), NewArena[uint16](), NewArena[float64]()
	for k := 0; k < 100; k++ {
		var i32 []int32
		var u16 []uint16
		var f []float64
		if _, err := DecodeIntSliceArena(&i32, []byte(`[-1,2,-3,4,-5]`), 0, &ai32); err != nil {
			t.Fatal(err)
		}
		if _, err := DecodeUintSliceArena(&u16, []byte(`[1,2,3]`), 0, &au16); err != nil {
			t.Fatal(err)
		}
		if _, err := DecodeFloat64SliceArena(&f, []byte(`[1.5]`), 0, &af); err != nil {
			t.Fatal(err)
		}
		if uintptr(unsafe.Pointer(unsafe.SliceData(i32)))%unsafe.Alignof(i32[0]) != 0 ||
			uintptr(unsafe.Pointer(unsafe.SliceData(u16)))%unsafe.Alignof(u16[0]) != 0 ||
			uintptr(unsafe.Pointer(unsafe.SliceData(f)))%unsafe.Alignof(f[0]) != 0 {
			t.Fatalf("iteration %d: misaligned carve", k)
		}
		if !reflect.DeepEqual(i32, []int32{-1, 2, -3, 4, -5}) ||
			!reflect.DeepEqual(u16, []uint16{1, 2, 3}) ||
			!reflect.DeepEqual(f, []float64{1.5}) {
			t.Fatalf("iteration %d: wrong contents %v %v %v", k, i32, u16, f)
		}
	}
}

// TestArenaThresholdBypass pins that a backing over arenaMaxCarve bytes never comes from a
// chunk, which it would mostly use up and keep pinned.
func TestArenaThresholdBypass(t *testing.T) {
	arena := NewArena[float64]()
	var small []float64
	if _, err := DecodeFloat64SliceArena(&small, []byte(`[1,2]`), 0, &arena); err != nil {
		t.Fatal(err)
	}
	storedBefore := arena.Size()
	in := "[0"
	for i := 1; i <= arenaMaxCarve/8; i++ { // one element over the threshold
		in += fmt.Sprintf(",%d", i)
	}
	var big []float64
	if _, err := DecodeFloat64SliceArena(&big, []byte(in+"]"), 0, &arena); err != nil {
		t.Fatal(err)
	}
	if arena.Size() != storedBefore {
		t.Fatalf("big carve consumed arena: stored %d -> %d", storedBefore, arena.Size())
	}
	if len(big) != arenaMaxCarve/8+1 || big[len(big)-1] != float64(arenaMaxCarve/8) {
		t.Fatalf("big slice misdecoded: len %d", len(big))
	}
	in = "[0"
	for i := 1; i < arenaMaxCarve/8; i++ {
		in += fmt.Sprintf(",%d", i)
	}
	var edge []float64
	if _, err := DecodeFloat64SliceArena(&edge, []byte(in+"]"), 0, &arena); err != nil {
		t.Fatal(err)
	}
	if arena.Size() == storedBefore {
		t.Fatalf("threshold-sized carve did not come from the arena")
	}
}

// TestArenaReuseKeepsBacking pins that decoding into a non-nil slice replaces its contents in
// the existing backing, without carving again.
func TestArenaReuseKeepsBacking(t *testing.T) {
	arena := NewArena[float64]()
	var s []float64
	if _, err := DecodeFloat64SliceArena(&s, []byte(`[1,2,3]`), 0, &arena); err != nil {
		t.Fatal(err)
	}
	p0 := unsafe.SliceData(s)
	storedBefore := arena.Size()
	if _, err := DecodeFloat64SliceArena(&s, []byte(`[7,8]`), 0, &arena); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(s, []float64{7, 8}) {
		t.Fatalf("reuse did not replace: %v", s)
	}
	if unsafe.SliceData(s) != p0 {
		t.Fatalf("reuse reallocated the backing")
	}
	if arena.Size() != storedBefore {
		t.Fatalf("reuse carved again: stored %d -> %d", storedBefore, arena.Size())
	}
}

// TestArenaRandomizedParity compares the readers over random arrays either side of the carve
// threshold.
func TestArenaRandomizedParity(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	arena := NewArena[float64]()
	for iter := 0; iter < 2000; iter++ {
		n := rng.Intn(80)
		in := "["
		for i := 0; i < n; i++ {
			if i > 0 {
				in += ","
			}
			switch rng.Intn(4) {
			case 0:
				in += "null"
			case 1:
				in += fmt.Sprintf("%d", rng.Int63n(1e12)-5e11)
			default:
				in += fmt.Sprintf("%g", (rng.Float64()-0.5)*1e6)
			}
		}
		in += "]"
		var pf, af []float64
		pe, perr := DecodeFloat64Slice(&pf, []byte(in), 0)
		ae, aerr := DecodeFloat64SliceArena(&af, []byte(in), 0, &arena)
		if pe != ae || !errIs(perr, aerr) || !reflect.DeepEqual(pf, af) {
			t.Fatalf("iter %d %q: plain (%v,%v) arena (%v,%v)", iter, in, pe, perr, ae, aerr)
		}
	}
}

// BenchmarkDecodeSmallSlices decodes many 3-element arrays into nil slices. The plain/arena
// delta is the per-slice allocation cost that //lightning:arena removes.
func BenchmarkDecodeSmallSlices(b *testing.B) {
	docs := make([][]byte, 512)
	for i := range docs {
		docs[i] = []byte(fmt.Sprintf("[%d.5,%d.25,%d.125]", i, i+1, i+2))
	}
	b.Run("plain", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			var s []float64
			if _, err := DecodeFloat64Slice(&s, docs[i%len(docs)], 0); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("arena", func(b *testing.B) {
		b.ReportAllocs()
		arena := NewArena[float64]()
		for i := 0; i < b.N; i++ {
			var s []float64
			if _, err := DecodeFloat64SliceArena(&s, docs[i%len(docs)], 0, &arena); err != nil {
				b.Fatal(err)
			}
		}
	})
}
