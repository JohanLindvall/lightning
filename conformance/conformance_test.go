package conformance

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/JohanLindvall/lightning/pkg/unstable"
)

// TestConformance checks every field of Doc decoded from test.json. Expected values are
// spelled out because encoding/json does not share the unwrap, lax and alternate-name
// options.
func TestConformance(t *testing.T) {
	data, err := os.ReadFile("test.json")
	if err != nil {
		t.Fatalf("read test.json: %v", err)
	}

	var d Doc
	if err := d.UnmarshalJSON(data); err != nil {
		t.Fatalf("UnmarshalJSON: %v", err)
	}

	wantTime := time.Date(2023, 6, 15, 12, 30, 45, 0, time.UTC)
	pnum := json.Number("1.5e10")
	pi := 99

	checks := []struct {
		name string
		got  any
		want any
	}{
		{"Str", d.Str, "hello"},
		{"StrNoCopy", d.StrNoCopy, "world"},
		{"StrUnicode", d.StrUnicode, "café\n\t\"x\""},
		{"Bool", d.Bool, true},

		{"I", d.I, int(-42)},
		{"I8", d.I8, int8(-128)},
		{"I16", d.I16, int16(32000)},
		{"I32", d.I32, int32(-2000000000)},
		{"I64", d.I64, int64(9223372036854775807)},
		{"R", d.R, rune(97)},

		{"U", d.U, uint(42)},
		{"U8", d.U8, uint8(255)},
		{"U16", d.U16, uint16(65535)},
		{"U32", d.U32, uint32(4000000000)},
		{"U64", d.U64, uint64(18446744073709551615)},
		{"Uptr", d.Uptr, uintptr(12345)},
		{"B", d.B, byte(200)},

		{"F32", d.F32, float32(3.14)},
		{"F64", d.F64, float64(2.718281828459045)},

		{"Num", d.Num, json.Number("12345678901234567890")},
		{"PNum", d.PNum, &pnum},

		{"Raw", string(d.Raw), `{"a":1,"b":[2,3]}`},
		{"RawNoCopy", string(d.RawNoCopy), `[1,2,3]`},

		{"Nested", d.Nested, Nested{Name: "n1", Count: 5}},
		{"Anon.X", d.Anon.X, 7},
		{"Anon.Y", d.Anon.Y, "why"},

		{"Ints", d.Ints, []int{1, 2, 3, 4}},
		{"Strs", d.Strs, []string{"a", "b", "c"}},
		{"Floats", d.Floats, []float64{1.5, 2.5, 3.5}},
		{"Grid", d.Grid, [][]int{{1, 2}, {3, 4, 5}}},
		{"Items", d.Items, []Nested{{Name: "i1", Count: 1}, {Name: "i2", Count: 2}}},
		{"PtrItems", d.PtrItems, []*Nested{{Name: "p1", Count: 1}, nil, {Name: "p2", Count: 2}}},
		{"Arr", d.Arr, [3]int{10, 20, 30}},
		{"UArr", d.UArr, [3]uint32{7, 8, 4000000000}},

		{"M", d.M, map[string]int{"x": 1, "y": 2}},
		{"MM", d.MM, map[string][]uint64{"p": {1, 2}, "q": {3}}},

		{"PI", d.PI, &pi},
		{"PN", d.PN, &Nested{Name: "pp", Count: 8}},

		{"Any", d.Any, float64(3.5)},
		{"Anys", d.Anys, []any{true, "x", float64(2)}},

		// test.json uses the alternate name "EdgeStatus".
		{"Status", d.Status, 503},
		// test.json has an "Ignored" key.
		{"Ignored", d.Ignored, 0},
		{"Embedded", d.Embedded, Nested{Name: "emb", Count: 3}},
		// test.json holds a string.
		{"LaxSkip", d.LaxSkip, 0},
	}

	for _, c := range checks {
		if !reflect.DeepEqual(c.got, c.want) {
			t.Errorf("%s = %#v, want %#v", c.name, c.got, c.want)
		}
	}

	if !d.Time.Equal(wantTime) {
		t.Errorf("Time = %v, want %v", d.Time, wantTime)
	}
	if !d.TimeLax.Equal(wantTime) {
		t.Errorf("TimeLax = %v, want %v", d.TimeLax, wantTime)
	}
}

// TestTrailingCommaRejected covers every decoder shape.
func TestTrailingCommaRejected(t *testing.T) {
	cases := []string{
		`{"str":"x",}`,                        // object member loop
		`{"ints":[1,2,]}`,                     // batched int slice
		`{"floats":[1.5,]}`,                   // batched float slice
		`{"strs":["a",]}`,                     // generated slice loop
		`{"items":[{"name":"a","count":1},]}`, // struct-element slice loop
		`{"arr":[10,20,30,]}`,                 // fixed-size array loop
		`{"uarr":[1,2,3,]}`,                   // batched uint fixed array
		`{"m":{"x":1,}}`,                      // map member loop
		`{"grid":[[1,2],]}`,                   // nested slice loop
		`{"anys":[1,]}`,                       // dynamic array
		`{"any":{"k":1,}}`,                    // dynamic object
	}
	for _, in := range cases {
		if json.Unmarshal([]byte(in), new(map[string]any)) == nil {
			t.Fatalf("stdlib accepted %q — test premise wrong", in)
		}
		var d Doc
		if err := d.UnmarshalJSON([]byte(in)); err == nil {
			t.Errorf("UnmarshalJSON(%q) accepted a trailing comma", in)
		}
	}
	for _, in := range []string{`{}`, `{"ints":[]}`, `{"strs":[]}`, `{"m":{}}`, `{"anys":[]}`, `{"arr":[]}`} {
		var d Doc
		if err := d.UnmarshalJSON([]byte(in)); err != nil {
			t.Errorf("UnmarshalJSON(%q): %v", in, err)
		}
	}
}

func TestSliceRoot(t *testing.T) {
	var got PointList
	if err := got.UnmarshalJSON([]byte(`[{"x":1,"y":2,"tag":"a"},{"x":3,"y":4,"tag":"b"}]`)); err != nil {
		t.Fatal(err)
	}
	want := PointList{{X: 1, Y: 2, Tag: "a"}, {X: 3, Y: 4, Tag: "b"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
	var n PointList
	if err := n.UnmarshalJSON([]byte(`null`)); err != nil || n != nil {
		t.Fatalf("null: got %#v err %v, want nil", n, err)
	}
}

func TestMapRoot(t *testing.T) {
	var got ScoreMap
	if err := got.UnmarshalJSON([]byte(`{"a":1,"b":2,"c":3}`)); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, ScoreMap{"a": 1, "b": 2, "c": 3}) {
		t.Fatalf("got %#v", got)
	}
	var n ScoreMap
	if err := n.UnmarshalJSON([]byte(`null`)); err != nil || n != nil {
		t.Fatalf("null: got %#v err %v", n, err)
	}
}

// TestNoCopyDirective checks that a nocopy map root's keys alias the input.
func TestNoCopyDirective(t *testing.T) {
	data := []byte(`{"alpha":"one","beta":"two"}`)
	var m NoCopyMap
	if err := m.UnmarshalJSON(data); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(m, NoCopyMap{"alpha": "one", "beta": "two"}) {
		t.Fatalf("got %#v", m)
	}
	base := uintptr(unsafe.Pointer(&data[0]))
	for k := range m {
		kp := uintptr(unsafe.Pointer(unsafe.StringData(k)))
		if kp < base || kp >= base+uintptr(len(data)) {
			t.Errorf("key %q does not alias input (not nocopy)", k)
		}
	}
}

// TestDestructiveDirective checks that an escaped string is unescaped into the input
// buffer, aliasing and mutating it.
func TestDestructiveDirective(t *testing.T) {
	orig := `{"name":"a\/b\tc","tags":["plain","x\ny"]}`
	data := []byte(orig)
	var d DestructiveDoc
	if err := d.UnmarshalJSON(data); err != nil {
		t.Fatal(err)
	}
	if d.Name != "a/b\tc" || len(d.Tags) != 2 || d.Tags[0] != "plain" || d.Tags[1] != "x\ny" {
		t.Fatalf("got %#v", d)
	}
	base := uintptr(unsafe.Pointer(&data[0]))
	np := uintptr(unsafe.Pointer(unsafe.StringData(d.Name)))
	if np < base || np >= base+uintptr(len(data)) {
		t.Errorf("name %q does not alias input (not decoded in place)", d.Name)
	}
	if string(data) == orig {
		t.Errorf("input was not mutated; in-place unescape did not write through")
	}

	// Null clears a nocopy string, a documented divergence, and nils a slice, as in
	// encoding/json.
	seeded := DestructiveDoc{Name: "keep", Tags: []string{"t"}}
	nulls := []byte(`{"name":null,"tags":null}`)
	if err := seeded.UnmarshalJSON(nulls); err != nil {
		t.Fatal(err)
	}
	if seeded.Name != "" {
		t.Errorf("null into a destructive nocopy string: %q, want the zero value", seeded.Name)
	}
	if seeded.Tags != nil {
		t.Errorf("null left a slice field at %v, want nil", seeded.Tags)
	}
	// The null is read after the in-place unescape has written to the buffer.
	mixed := []byte(`{"tags":["a\tb","c\nd"],"name":null}`)
	seeded2 := DestructiveDoc{Name: "keep2"}
	if err := seeded2.UnmarshalJSON(mixed); err != nil {
		t.Fatal(err)
	}
	if seeded2.Name != "" || len(seeded2.Tags) != 2 || seeded2.Tags[0] != "a\tb" {
		t.Errorf("got %#v", seeded2)
	}
}

// arenaDocStd is a methodless twin. ArenaKey is nested, so it has no method to strip.
type arenaDocStd ArenaDoc

// TestArenaDirective checks that the arena changes only where backings live: values
// match encoding/json, appending to one slice leaves its siblings intact, and reuse
// replaces the contents.
func TestArenaDirective(t *testing.T) {
	doc := `{
	  "name": "anim",
	  "keys": [
	    {"pos": [1.5, 2.5, 3.5], "rot": [-1, 2, -3], "cnt": [7], "time": 0.25},
	    {"pos": [4, 5], "rot": [], "cnt": [1, 2, 3, 4], "time": 0.5},
	    {"pos": null, "rot": [9], "big": [` + bigInts(100) + `], "time": 0.75}
	  ]
	}`
	var got ArenaDoc
	if err := got.UnmarshalJSON([]byte(doc)); err != nil {
		t.Fatal(err)
	}
	var want arenaDocStd
	if err := json.Unmarshal([]byte(doc), &want); err != nil {
		t.Fatal(err)
	}
	// lightning decodes [] to a nil slice; encoding/json's is empty but non-nil.
	want.Keys[1].Rot = nil
	if !reflect.DeepEqual(got, ArenaDoc(want)) {
		t.Fatalf("arena decode diverges from encoding/json:\n got %#v\nwant %#v", got, want)
	}

	if cap(got.Keys[0].Pos) != len(got.Keys[0].Pos) {
		t.Fatalf("exact count should leave len == cap, got len %d cap %d", len(got.Keys[0].Pos), cap(got.Keys[0].Pos))
	}
	grown := append(got.Keys[0].Pos, make([]float64, 64)...)
	for i := range grown {
		grown[i] = -1
	}
	if !reflect.DeepEqual(got.Keys[0].Rot, []int32{-1, 2, -3}) ||
		!reflect.DeepEqual(got.Keys[1].Pos, []float64{4, 5}) ||
		!reflect.DeepEqual(got.Keys[1].Cnt, []uint16{1, 2, 3, 4}) {
		t.Fatalf("append to one arena slice disturbed a sibling: %#v", got.Keys)
	}

	doc2 := `{"name":"anim2","keys":[{"pos":[9.5],"rot":[4,5],"cnt":[],"time":1}]}`
	if err := got.UnmarshalJSON([]byte(doc2)); err != nil {
		t.Fatal(err)
	}
	var want2 arenaDocStd
	if err := json.Unmarshal([]byte(doc2), &want2); err != nil {
		t.Fatal(err)
	}
	want2.Keys[0].Cnt = nil // [] decodes to nil
	if !reflect.DeepEqual(got, ArenaDoc(want2)) {
		t.Fatalf("arena reuse decode diverges:\n got %#v\nwant %#v", got, want2)
	}

	var tree ArenaTree
	if err := tree.UnmarshalJSON([]byte(`{"vals":[1,2],"kids":[{"vals":[3],"kids":[{"vals":[4,5,6]}]}]}`)); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(tree.Vals, []float64{1, 2}) ||
		!reflect.DeepEqual(tree.Kids[0].Kids[0].Vals, []float64{4, 5, 6}) {
		t.Fatalf("arena tree misdecoded: %#v", tree)
	}
	var deep ArenaTree
	if err := deep.UnmarshalJSON(nestTree(unstable.MaxDepth + 10)); err == nil || !errors.Is(err, unstable.ErrMaxDepth) {
		t.Fatalf("deep arena tree: want ErrMaxDepth, got %v", err)
	}
}

// bigInts renders "0,1,…,n-1". A large n crosses the arena's carve threshold, so the
// slice is allocated directly.
func bigInts(n int) string {
	b := make([]byte, 0, 4*n)
	for i := 0; i < n; i++ {
		if i > 0 {
			b = append(b, ',')
		}
		b = append(b, []byte(fmt.Sprintf("%d", i))...)
	}
	return string(b)
}

// nestTree builds n nested Tree levels around a leaf: {"kids":[{"kids":[…]}]}.
func nestTree(n int) []byte {
	var b []byte
	for i := 0; i < n; i++ {
		b = append(b, `{"name":"x","kids":[`...)
	}
	b = append(b, `{"name":"leaf"}`...)
	for i := 0; i < n; i++ {
		b = append(b, ']', '}')
	}
	return b
}

// TestRecursiveTypeDepthLimit checks that deep nesting returns ErrMaxDepth rather than
// overflowing the goroutine stack, which recover cannot catch.
func TestRecursiveTypeDepthLimit(t *testing.T) {
	var tr Tree
	if err := tr.UnmarshalJSON(nestTree(100)); err != nil {
		t.Fatalf("100 levels should decode: %v", err)
	}
	depth, n := 0, &tr
	for n != nil {
		depth++
		if len(n.Kids) == 0 {
			break
		}
		n = n.Kids[0]
	}
	if depth != 101 { // 100 wrappers plus the leaf
		t.Errorf("decoded depth = %d, want 101", depth)
	}
	if n.Name != "leaf" {
		t.Errorf("deepest node Name = %q, want \"leaf\"", n.Name)
	}

	for _, levels := range []int{unstable.MaxDepth + 1, 2_000_000} {
		var deep Tree
		err := deep.UnmarshalJSON(nestTree(levels))
		if !errors.Is(err, unstable.ErrMaxDepth) {
			t.Errorf("%d levels: err = %v, want ErrMaxDepth", levels, err)
		}
	}
}

// TestMutuallyRecursiveTypeDepthLimit covers a two-type cycle reached from a root
// outside it, so the cycle search must follow edges rather than spot a direct
// self-reference.
func TestMutuallyRecursiveTypeDepthLimit(t *testing.T) {
	nest := func(n int) []byte {
		var b []byte
		b = append(b, `{"start":`...)
		for i := 0; i < n; i++ {
			b = append(b, `{"name":"a","next":{"count":1,"back":`...)
		}
		b = append(b, `null`...)
		for i := 0; i < n; i++ {
			b = append(b, '}', '}')
		}
		b = append(b, '}')
		return b
	}

	var r RingRoot
	if err := r.UnmarshalJSON(nest(50)); err != nil {
		t.Fatalf("50 rings should decode: %v", err)
	}
	if r.Start == nil || r.Start.Name != "a" || r.Start.Next == nil || r.Start.Next.Count != 1 {
		t.Fatalf("got %#v", r.Start)
	}

	var deep RingRoot
	if err := deep.UnmarshalJSON(nest(1_000_000)); !errors.Is(err, unstable.ErrMaxDepth) {
		t.Errorf("1M rings: err = %v, want ErrMaxDepth", err)
	}
}

// The builders below return a document nested n levels deep in their shape's own unit,
// with an empty innermost container.

// nestArrays gives [[[]]] for n = 3.
func nestArrays(n int) []byte {
	return []byte(strings.Repeat("[", n) + strings.Repeat("]", n))
}

// nestObjects gives {"k":{"k":{}}} for n = 3.
func nestObjects(n int) []byte {
	return []byte(strings.Repeat(`{"k":`, n-1) + "{}" + strings.Repeat("}", n-1))
}

// nestAlternating alternates arrays and objects, array first: [{"k":[]}] for n = 3.
func nestAlternating(n int) []byte {
	var b []byte
	for d := 0; d < n-1; d++ {
		if d%2 == 0 {
			b = append(b, '[')
		} else {
			b = append(b, `{"k":`...)
		}
	}
	if (n-1)%2 == 0 {
		b = append(b, "[]"...)
	} else {
		b = append(b, "{}"...)
	}
	for d := n - 2; d >= 0; d-- {
		if d%2 == 0 {
			b = append(b, ']')
		} else {
			b = append(b, '}')
		}
	}
	return b
}

// nestPairs gives n PairList levels: [[[[],[]]],[]] for n = 2.
func nestPairs(n int) []byte {
	return []byte(strings.Repeat("[[", n) + "[]" + strings.Repeat(",[]]]", n))
}

// TestNamedContainerCycleDepthLimit covers cycles through no struct, where the slice,
// array and map decoders must count the levels. Testing MaxDepth and MaxDepth+1 pins
// where each level is counted.
func TestNamedContainerCycleDepthLimit(t *testing.T) {
	inField := func(key string, inner func(int) []byte) func(int) []byte {
		return func(n int) []byte {
			// The struct is the first level.
			return append(append([]byte(`{"`+key+`":`), inner(n-1)...), '}')
		}
	}
	cases := []struct {
		name   string
		decode func([]byte) error
		doc    func(n int) []byte
	}{
		{"NestList", func(b []byte) error { var v NestList; return v.UnmarshalJSON(b) }, nestArrays},
		{"NestMap", func(b []byte) error { var v NestMap; return v.UnmarshalJSON(b) }, nestObjects},
		{"ListOfMaps", func(b []byte) error { var v ListOfMaps; return v.UnmarshalJSON(b) }, nestAlternating},
		{"PairList", func(b []byte) error { var v PairList; return v.UnmarshalJSON(b) }, nestPairs},
		{"CycleHolder.list", func(b []byte) error { var v CycleHolder; return v.UnmarshalJSON(b) }, inField("list", nestArrays)},
		{"CycleHolder.map", func(b []byte) error { var v CycleHolder; return v.UnmarshalJSON(b) }, inField("map", nestObjects)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			for _, n := range []int{2, 100, unstable.MaxDepth} {
				if err := c.decode(c.doc(n)); err != nil {
					t.Errorf("%d levels: %v", n, err)
				}
			}
			for _, n := range []int{unstable.MaxDepth + 1, 2_000_000} {
				if err := c.decode(c.doc(n)); !errors.Is(err, unstable.ErrMaxDepth) {
					t.Errorf("%d levels: err = %v, want ErrMaxDepth", n, err)
				}
			}
		})
	}

	var l NestList
	if err := l.UnmarshalJSON(nestArrays(100)); err != nil {
		t.Fatal(err)
	}
	depth := 1
	for len(l) > 0 {
		l, depth = l[0], depth+1
	}
	if depth != 100 {
		t.Errorf("NestList decoded %d levels, want 100", depth)
	}
	var m NestMap
	if err := m.UnmarshalJSON(nestObjects(100)); err != nil {
		t.Fatal(err)
	}
	depth = 1
	for len(m) > 0 {
		m, depth = m["k"], depth+1
	}
	if depth != 100 {
		t.Errorf("NestMap decoded %d levels, want 100", depth)
	}
}

// TestNonRecursiveTypesTakeNoDepthParam decodes the cycle-free roots, whose decoders
// carry no depth counter.
func TestNonRecursiveTypesTakeNoDepthParam(t *testing.T) {
	raw, err := os.ReadFile("test.json")
	if err != nil {
		t.Fatal(err)
	}
	var d Doc
	if err := d.UnmarshalJSON(raw); err != nil {
		t.Fatal(err)
	}
	var pl PointList
	if err := pl.UnmarshalJSON([]byte(`[{"x":1,"y":2,"tag":"a"}]`)); err != nil {
		t.Fatal(err)
	}
	var sm ScoreMap
	if err := sm.UnmarshalJSON([]byte(`{"a":1}`)); err != nil {
		t.Fatal(err)
	}
}

// TestSliceReuseReplaces checks that decoding into a non-empty slice replaces its
// contents, as in encoding/json, rather than appending to them.
func TestSliceReuseReplaces(t *testing.T) {
	first := []byte(`{"ints":[1,2,3],"strs":["a","b","c"],"floats":[1.5,2.5],` +
		`"grid":[[1,2],[3,4]],"items":[{"name":"x","count":1},{"name":"y","count":2}],` +
		`"ptrItems":[{"name":"p","count":9}],"anys":[1,2,3]}`)
	second := []byte(`{"ints":[9],"strs":["z"],"floats":[9.5],"grid":[[9]],` +
		`"items":[{"name":"q","count":8}],"ptrItems":[{"name":"r","count":7}],"anys":[9]}`)

	var d Doc
	if err := d.UnmarshalJSON(first); err != nil {
		t.Fatal(err)
	}
	if err := d.UnmarshalJSON(second); err != nil {
		t.Fatal(err)
	}

	if got, want := d.Ints, []int{9}; !reflect.DeepEqual(got, want) {
		t.Errorf("Ints = %v, want %v (accumulated instead of replaced)", got, want)
	}
	if got, want := d.Strs, []string{"z"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Strs = %v, want %v", got, want)
	}
	if got, want := d.Floats, []float64{9.5}; !reflect.DeepEqual(got, want) {
		t.Errorf("Floats = %v, want %v", got, want)
	}
	if got, want := d.Grid, [][]int{{9}}; !reflect.DeepEqual(got, want) {
		t.Errorf("Grid = %v, want %v", got, want)
	}
	if len(d.Items) != 1 || d.Items[0].Name != "q" || d.Items[0].Count != 8 {
		t.Errorf("Items = %+v, want one element {q 8}", d.Items)
	}
	if len(d.PtrItems) != 1 || d.PtrItems[0].Name != "r" {
		t.Errorf("PtrItems = %+v, want one element {r 7}", d.PtrItems)
	}
	if got, want := d.Anys, []any{9.0}; !reflect.DeepEqual(got, want) {
		t.Errorf("Anys = %v, want %v", got, want)
	}

	var pl PointList
	if err := pl.UnmarshalJSON([]byte(`[{"x":1,"y":1,"tag":"a"},{"x":2,"y":2,"tag":"b"}]`)); err != nil {
		t.Fatal(err)
	}
	if err := pl.UnmarshalJSON([]byte(`[{"x":9,"y":9,"tag":"z"}]`)); err != nil {
		t.Fatal(err)
	}
	if len(pl) != 1 || pl[0].Tag != "z" {
		t.Errorf("PointList = %+v, want one element tagged z", pl)
	}

	// The decoder mutates its input, so each decode gets its own buffer.
	var dd DestructiveDoc
	for _, s := range []string{`{"tags":["a","b"]}`, `{"tags":["z"]}`} {
		if err := dd.UnmarshalJSON([]byte(s)); err != nil {
			t.Fatal(err)
		}
	}
	if got, want := dd.Tags, []string{"z"}; !reflect.DeepEqual(got, want) {
		t.Errorf("nocopy Tags = %v, want %v", got, want)
	}
}

// TestSliceReuseKeepsBacking checks that reuse keeps the backing array and does not
// allocate.
func TestSliceReuseKeepsBacking(t *testing.T) {
	doc := []byte(`{"ints":[1,2,3,4,5,6,7,8],"floats":[1,2,3,4]}`)
	var d Doc
	if err := d.UnmarshalJSON(doc); err != nil {
		t.Fatal(err)
	}
	intsAddr, intsCap := &d.Ints[0], cap(d.Ints)
	fltAddr, fltCap := &d.Floats[0], cap(d.Floats)

	if err := d.UnmarshalJSON(doc); err != nil {
		t.Fatal(err)
	}
	if &d.Ints[0] != intsAddr || cap(d.Ints) != intsCap {
		t.Errorf("Ints backing array replaced on reuse (cap %d -> %d)", intsCap, cap(d.Ints))
	}
	if &d.Floats[0] != fltAddr || cap(d.Floats) != fltCap {
		t.Errorf("Floats backing array replaced on reuse (cap %d -> %d)", fltCap, cap(d.Floats))
	}
	if n := testing.AllocsPerRun(50, func() {
		if err := d.UnmarshalJSON(doc); err != nil {
			t.Fatal(err)
		}
	}); n != 0 {
		t.Errorf("reuse allocated %v times per decode, want 0", n)
	}
}

// TestLongKeyDispatch covers the chunked key comparison; LongKeys describes what each
// name exercises.
func TestLongKeyDispatch(t *testing.T) {
	full := []byte(`{
		"s": 1,
		"exactly16bytes__": 2,
		"seventeenBytes_17": 3,
		"sharedPrefix16xxA": 4,
		"sharedPrefix16xxB": 5,
		"differentButSame": 6,
		"aKeyOfThirtyThreeBytesExactly_333": "x",
		"shortAlt": 7
	}`)
	var lk LongKeys
	if err := lk.UnmarshalJSON(full); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name string
		got  int
		want int
	}{
		{"Short", lk.Short, 1},
		{"Exactly16Bytes__", lk.Exactly16Bytes__, 2},
		{"SeventeenBytes_1", lk.SeventeenBytes_1, 3},
		{"SharedPrefixA", lk.SharedPrefixA, 4},
		{"SharedPrefixB", lk.SharedPrefixB, 5},
		{"SameLenOther", lk.SameLenOther, 6},
		{"Alt (short spelling)", lk.Alt, 7},
	} {
		if c.got != c.want {
			t.Errorf("%s = %d, want %d", c.name, c.got, c.want)
		}
	}
	if lk.ThirtyThreePlus != "x" {
		t.Errorf("ThirtyThreePlus = %q, want \"x\"", lk.ThirtyThreePlus)
	}

	var alt LongKeys
	if err := alt.UnmarshalJSON([]byte(`{"aVeryMuchLongerAlternateName":9}`)); err != nil {
		t.Fatal(err)
	}
	if alt.Alt != 9 {
		t.Errorf("Alt via long alternate name = %d, want 9", alt.Alt)
	}

	// Near misses against real names must not set any field.
	for _, doc := range []string{
		`{"sharedPrefix16xxC":1}`,                 // same length, last chunk differs
		`{"sharedPrefix16xx":1}`,                  // one byte short of two names
		`{"sharedPrefix16xxAB":1}`,                // one byte long
		`{"exactly16bytes_":1}`,                   // 15 bytes
		`{"exactly16bytes___":1}`,                 // 17 bytes
		`{"aKeyOfThirtyThreeBytesExactly_33x":1}`, // 33 bytes, last chunk differs
		`{"aVeryMuchLongerAlternateNam":1}`,       // 27 bytes
		`{"differentButSamX":1}`,                  // 16 bytes, last byte differs
	} {
		var z LongKeys
		if err := z.UnmarshalJSON([]byte(doc)); err != nil {
			t.Errorf("%s: unexpected error %v", doc, err)
			continue
		}
		if z != (LongKeys{}) {
			t.Errorf("%s: set a field (%+v), want all zero", doc, z)
		}
	}
}

// TestLaxDecoderIsolation checks that a plain root does not inherit a destructive or
// compact sibling's semantics through a shared lax field type.
func TestLaxDecoderIsolation(t *testing.T) {
	orig := `{"s":"a\nb"}`
	data := []byte(orig)
	var p LaxSharedPlain
	if err := p.UnmarshalJSON(data); err != nil {
		t.Fatal(err)
	}
	if p.S != "a\nb" {
		t.Fatalf("plain root decoded %q, want %q", p.S, "a\nb")
	}
	if string(data) != orig {
		t.Fatalf("plain root mutated its input: %q", data)
	}

	ddata := []byte(orig)
	var d LaxSharedDestructive
	if err := d.UnmarshalJSON(ddata); err != nil {
		t.Fatal(err)
	}
	if d.S != "a\nb" {
		t.Fatalf("destructive root decoded %q, want %q", d.S, "a\nb")
	}
	if string(ddata) == orig {
		t.Fatal("destructive root did not mutate its input (in-place unescape lost)")
	}

	var ap LaxSharedAnyPlain
	if err := ap.UnmarshalJSON([]byte(`{"v": { "a" : 1 }}`)); err != nil {
		t.Fatal(err)
	}
	if ap.V == nil {
		t.Fatal("plain root left V nil: lax decoder leaked compact semantics")
	}
}

// TestUnwrapWhitespaceBody checks that an empty or all-whitespace wrapped body leaves
// the field zero, and does not read past the end of the body.
func TestUnwrapWhitespaceBody(t *testing.T) {
	cases := []string{
		`{"p":" "}`,
		`{"p":"   \t\n  "}`,
		`{"p":""}`,
		`{"s":" "}`,
		`{"p":" ","s":"\t"}`,
	}
	for _, in := range cases {
		var u UnwrapPtr
		if err := u.UnmarshalJSON([]byte(in)); err != nil {
			t.Errorf("UnmarshalJSON(%q): %v", in, err)
			continue
		}
		if u.P != nil || u.S != nil {
			t.Errorf("UnmarshalJSON(%q): fields not zero: %#v", in, u)
		}
	}
	var u UnwrapPtr
	if err := u.UnmarshalJSON([]byte(`{"p":" {\"count\": 7} ","s":"\"hi\""}`)); err != nil {
		t.Fatal(err)
	}
	if u.P == nil || u.P.Count != 7 || u.S == nil || *u.S != "hi" {
		t.Fatalf("got %#v", u)
	}
}

// ptrReuseStd is a methodless twin; see TestStdlibTwinsAreReflectionOnly.
type ptrReuseStd PtrReuse

// TestPointerFieldReuse checks that a non-nil pointer field keeps its pointee,
// including pointee fields the document omits, and that null still nils it.
func TestPointerFieldReuse(t *testing.T) {
	doc := []byte(`{"p":{"name":"x"}}`)

	sp := &Nested{Name: "old", Count: 5}
	sn := 3
	std := ptrReuseStd{P: (*Nested)(sp), N: &sn}
	if err := json.Unmarshal(doc, &std); err != nil {
		t.Fatal(err)
	}
	if std.P != sp || std.P.Name != "x" || std.P.Count != 5 || std.N != &sn || *std.N != 3 {
		t.Fatalf("stdlib premise changed: %#v (pointee reuse no longer stdlib semantics?)", std)
	}

	lp := &Nested{Name: "old", Count: 5}
	ln := 3
	l := PtrReuse{P: lp, N: &ln}
	if err := l.UnmarshalJSON(doc); err != nil {
		t.Fatal(err)
	}
	if l.P != lp {
		t.Error("pointer field was reallocated; want pointee reuse")
	}
	if l.P.Name != "x" || l.P.Count != 5 {
		t.Errorf("pointee = %#v, want Name=x Count=5", *l.P)
	}
	if l.N != &ln || *l.N != 3 {
		t.Error("untouched pointer field must keep its pointee")
	}

	if err := l.UnmarshalJSON([]byte(`{"p":null,"n":9}`)); err != nil {
		t.Fatal(err)
	}
	if l.P != nil || l.N == nil || *l.N != 9 {
		t.Fatalf("got %#v", l)
	}
}

// byteSliceDocStd is a methodless twin; see TestStdlibTwinsAreReflectionOnly.
type byteSliceDocStd ByteSliceDoc

// TestByteSliceStdlibParity checks that []byte accepts base64 strings and numeric
// arrays, and [N]byte only the array.
func TestByteSliceStdlibParity(t *testing.T) {
	cases := []string{
		`{"b":"AQID"}`,                      // base64 string
		`{"b":[1,2,3]}`,                     // numeric array
		`{"b":null}`,                        // null -> nil
		`{"b":""}`,                          // empty base64 -> empty slice
		`{"fixed":[7,8,9]}`,                 // [N]byte numeric
		`{"many":["AQ==","Ag==",[3],null]}`, // elements of [][]byte are []byte too
	}
	for _, in := range cases {
		var std byteSliceDocStd
		stdErr := json.Unmarshal([]byte(in), &std)
		var l ByteSliceDoc
		lErr := l.UnmarshalJSON([]byte(in))
		if (stdErr == nil) != (lErr == nil) {
			t.Errorf("%s: error disagreement: stdlib %v, lightning %v", in, stdErr, lErr)
			continue
		}
		if stdErr == nil && !reflect.DeepEqual(ByteSliceDoc(std), l) {
			t.Errorf("%s:\n stdlib    %#v\n lightning %#v", in, std, l)
		}
	}
	var blob ByteBlob
	if err := blob.UnmarshalJSON([]byte(`"aGVsbG8="`)); err != nil || string(blob) != "hello" {
		t.Errorf("ByteBlob base64 root: %q, %v", blob, err)
	}
	if err := blob.UnmarshalJSON([]byte(`[104,105]`)); err != nil || string(blob) != "hi" {
		t.Errorf("ByteBlob numeric root: %q, %v", blob, err)
	}

	for _, in := range []string{`{"b":"!!!not base64!!!"}`, `{"fixed":"AQID"}`} {
		var std byteSliceDocStd
		if json.Unmarshal([]byte(in), &std) == nil {
			t.Fatalf("stdlib accepted %s — premise wrong", in)
		}
		var l ByteSliceDoc
		if l.UnmarshalJSON([]byte(in)) == nil {
			t.Errorf("lightning accepted %s, stdlib rejects it", in)
		}
	}
}

// TestLaxFixedArrays checks that valid arrays fill from the front, leave zeros when
// short and skip any surplus, and that a mistyped value leaves the array zero.
func TestLaxFixedArrays(t *testing.T) {
	var l LaxArrays
	if err := l.UnmarshalJSON([]byte(`{"f":[1.5,2.5],"i":[-3,4,99],"u":[7]}`)); err != nil {
		t.Fatal(err)
	}
	if l.F != [3]float64{1.5, 2.5, 0} || l.I != [2]int32{-3, 4} || l.U != [4]uint16{7, 0, 0, 0} {
		t.Fatalf("got %#v", l)
	}
	var m LaxArrays
	if err := m.UnmarshalJSON([]byte(`{"f":"nope","i":{"x":1},"u":[9]}`)); err != nil {
		t.Fatal(err)
	}
	if m.F != [3]float64{} || m.I != [2]int32{} || m.U != [4]uint16{9} {
		t.Fatalf("got %#v", m)
	}
}

// Methodless twins; see TestStdlibTwinsAreReflectionOnly.
type nullDocStd NullDoc

type nullLaxDocStd NullLaxDoc

// seedNullDoc sets every field to a non-zero value, so that a null overwriting it
// shows.
func seedNullDoc() NullDoc {
	p := 42
	return NullDoc{
		Str: "keep", StrNC: "keepNC", Bool: true,
		I: 1, I8: 2, I64: 3, U: 4, U16: 5, F32: 6.5, F64: 7.5,
		Num: json.Number("8.5"), NumNC: json.Number("9.5"),
		Time:   time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC),
		Nested: Nested{Name: "n", Count: 11},
		Arr:    [3]int{1, 2, 3},
		Sl:     []int{1, 2}, Strs: []string{"a"},
		M: map[string]int{"a": 1}, P: &p, A: "any",
		R: json.RawMessage(`{"old":1}`),
	}
}

// zeroNullLeaves applies lightning's one departure from encoding/json's null rule to a
// stdlib result: null zeroes a scalar, json.Number or time.Time instead of leaving it
// alone. See readInto in main.go for why.
func zeroNullLeaves(d *NullDoc) {
	d.Str, d.StrNC, d.Bool = "", "", false
	d.I, d.I8, d.I64, d.U, d.U16 = 0, 0, 0, 0, 0
	d.F32, d.F64 = 0, 0
	d.Num, d.NumNC = "", ""
	d.Time = time.Time{}
}

// TestNullFieldsDivergeFromStdlib pins the null rule on seeded targets, the only place
// the divergence shows. The expectation is the stdlib result with zeroNullLeaves
// applied, so the test fails whether the divergence widens or closes.
func TestNullFieldsDivergeFromStdlib(t *testing.T) {
	allNull := []byte(`{"str":null,"strNC":null,"bool":null,"i":null,"i8":null,` +
		`"i64":null,"u":null,"u16":null,"f32":null,"f64":null,"num":null,` +
		`"numNC":null,"time":null,"nested":null,"arr":null,"sl":null,"strs":null,` +
		`"m":null,"p":null,"a":null,"r":null}`)

	t.Run("seeded", func(t *testing.T) {
		std := nullDocStd(seedNullDoc())
		if err := json.Unmarshal(allNull, &std); err != nil {
			t.Fatalf("stdlib: %v", err)
		}
		if std.Str != "keep" || std.I != 1 || std.Time.IsZero() || std.Nested.Count != 11 || std.Arr != [3]int{1, 2, 3} {
			t.Fatalf("stdlib premise changed: %+v", std)
		}
		l := seedNullDoc()
		if err := l.UnmarshalJSON(allNull); err != nil {
			t.Fatalf("lightning: %v", err)
		}
		want := NullDoc(std)
		zeroNullLeaves(&want)
		if !reflect.DeepEqual(want, l) {
			t.Errorf("null into a seeded target is not stdlib-with-zeroed-leaves:\n want      %+v\n lightning %+v", want, l)
		}
		// Spelled out so that the divergence is legible here.
		if l.Str != "" || l.I != 0 || !l.Time.IsZero() || l.Num != "" {
			t.Errorf("a null leaf should store the zero value: %+v", l)
		}
		if l.Nested.Count != 11 || l.Arr != [3]int{1, 2, 3} {
			t.Errorf("a null nested struct or fixed array must be left alone: %+v %v", l.Nested, l.Arr)
		}
	})

	t.Run("fresh", func(t *testing.T) {
		var std nullDocStd
		if err := json.Unmarshal(allNull, &std); err != nil {
			t.Fatalf("stdlib: %v", err)
		}
		var l NullDoc
		if err := l.UnmarshalJSON(allNull); err != nil {
			t.Fatalf("lightning: %v", err)
		}
		if !reflect.DeepEqual(NullDoc(std), l) {
			t.Errorf("null into a fresh target diverges:\n stdlib    %+v\n lightning %+v", std, l)
		}
	})

	t.Run("reuse", func(t *testing.T) {
		full := []byte(`{"str":"one","strNC":"oneNC","bool":true,"i":10,"i8":11,` +
			`"i64":12,"u":13,"u16":14,"f32":1.5,"f64":2.5,"num":3.5,"numNC":4.5,` +
			`"time":"2021-03-04T05:06:07Z","nested":{"name":"x","count":9},` +
			`"arr":[7,8,9],"sl":[1],"strs":["s"],"m":{"k":1},"p":5,"a":"aa","r":{"z":1}}`)
		var std nullDocStd
		if err := json.Unmarshal(full, &std); err != nil {
			t.Fatalf("stdlib: %v", err)
		}
		if err := json.Unmarshal(allNull, &std); err != nil {
			t.Fatalf("stdlib: %v", err)
		}
		var l NullDoc
		if err := l.UnmarshalJSON(full); err != nil {
			t.Fatalf("lightning: %v", err)
		}
		if err := l.UnmarshalJSON(allNull); err != nil {
			t.Fatalf("lightning: %v", err)
		}
		if l.Str != "" || l.I != 0 {
			t.Errorf("a null over a reused target should clear the scalar: %+v", l)
		}
		want := NullDoc(std)
		zeroNullLeaves(&want)
		if !reflect.DeepEqual(want, l) {
			t.Errorf("null over a reused target is not stdlib-with-zeroed-leaves:\n want      %+v\n lightning %+v", want, l)
		}
	})

	t.Run("lax", func(t *testing.T) {
		// A lax field commits a scratch value, and that commit must treat null as the
		// plain field does.
		laxNull := []byte(`{"str":null,"i":null,"f64":null,"num":null,"time":null,` +
			`"nested":null,"arr":null,"sl":null,"m":null,"p":null,"a":null,"r":null}`)
		p := 42
		seed := NullLaxDoc{
			Str: "keep", I: 1, F64: 2.5, Num: json.Number("3.5"),
			Time:   time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC),
			Nested: Nested{Name: "n", Count: 11}, Arr: [3]int{1, 2, 3},
			Sl: []int{1}, M: map[string]int{"a": 1}, P: &p, A: "any",
			R: json.RawMessage(`{"old":1}`),
		}
		std := nullLaxDocStd(seed)
		if err := json.Unmarshal(laxNull, &std); err != nil {
			t.Fatalf("stdlib: %v", err)
		}
		l := seed
		if err := l.UnmarshalJSON(laxNull); err != nil {
			t.Fatalf("lightning: %v", err)
		}
		want := NullLaxDoc(std)
		want.Str, want.I, want.F64, want.Num, want.Time = "", 0, 0, "", time.Time{}
		if !reflect.DeepEqual(want, l) {
			t.Errorf("null into a seeded lax target is not stdlib-with-zeroed-leaves:\n want      %+v\n lightning %+v", want, l)
		}

		var plain NullDoc
		plain.Str, plain.I, plain.F64 = "keep", 1, 2.5
		plain.Nested, plain.Arr = Nested{Name: "n", Count: 11}, [3]int{1, 2, 3}
		if err := plain.UnmarshalJSON([]byte(`{"str":null,"i":null,"f64":null,"nested":null,"arr":null}`)); err != nil {
			t.Fatalf("lightning: %v", err)
		}
		if plain.Str != l.Str || plain.I != l.I || plain.F64 != l.F64 ||
			plain.Nested != l.Nested || plain.Arr != l.Arr {
			t.Errorf("json:\"x\" and json:\"x,lax\" disagree on null:\n plain %+v\n lax   %+v", plain, l)
		}
	})

	t.Run("elements", func(t *testing.T) {
		// A null element must be zero-filled, not left holding a stale value from a
		// reused backing array.
		in := []byte(`{"sl":[1,null,3],"strs":["a",null],"m":{"a":1,"b":null},"nested":{"name":null,"count":null}}`)
		var std nullDocStd
		if err := json.Unmarshal(in, &std); err != nil {
			t.Fatalf("stdlib: %v", err)
		}
		var l NullDoc
		if err := l.UnmarshalJSON(in); err != nil {
			t.Fatalf("lightning: %v", err)
		}
		if !reflect.DeepEqual(NullDoc(std), l) {
			t.Errorf("null elements diverge:\n stdlib    %+v\n lightning %+v", std, l)
		}
		if !reflect.DeepEqual(l.Sl, []int{1, 0, 3}) || !reflect.DeepEqual(l.Strs, []string{"a", ""}) {
			t.Errorf("null elements are not zero-filled: %v %v", l.Sl, l.Strs)
		}
		if l.M["b"] != 0 {
			t.Errorf("null map value is not zero: %v", l.M)
		}

		// Over a seeded target the stdlib is no reference: it decodes an element into
		// whatever the backing array holds, while lightning resets the element first.
		s := seedNullDoc()
		if err := s.UnmarshalJSON(in); err != nil {
			t.Fatalf("lightning: %v", err)
		}
		if !reflect.DeepEqual(s.Sl, []int{1, 0, 3}) {
			t.Errorf("a null element over a seeded slice must reset, got %v", s.Sl)
		}
		// Nulls for the nested struct's own fields clear them; a null for the whole
		// struct leaves it alone.
		if s.Nested.Name != "" || s.Nested.Count != 0 {
			t.Errorf("null leaves inside a seeded nested struct should clear: %+v", s.Nested)
		}
		w := seedNullDoc()
		if err := w.UnmarshalJSON([]byte(`{"nested":null}`)); err != nil {
			t.Fatalf("lightning: %v", err)
		}
		if w.Nested.Name != "n" || w.Nested.Count != 11 {
			t.Errorf("a null for the whole nested struct must leave it alone: %+v", w.Nested)
		}
	})
}

// Methodless twins; see TestStdlibTwinsAreReflectionOnly.
type pointListStd PointList

type scoreMapStd ScoreMap

type noCopyListStd NoCopyList

type byteBlobStd ByteBlob

// TestNullRootMatchesStdlib covers a null document, which the generated UnmarshalJSON
// handles before calling the root decoder. Receivers are seeded because a nil one
// passes either way.
func TestNullRootMatchesStdlib(t *testing.T) {
	null := []byte("null")

	t.Run("slice_root", func(t *testing.T) {
		l := PointList{{X: 1, Y: 2, Tag: "a"}}
		std := pointListStd(l)
		if err := json.Unmarshal(null, &std); err != nil {
			t.Fatalf("stdlib: %v", err)
		}
		if std != nil {
			t.Fatalf("stdlib premise changed: %v", std)
		}
		if err := l.UnmarshalJSON(null); err != nil {
			t.Fatalf("lightning: %v", err)
		}
		if l != nil {
			t.Errorf("null left a seeded slice root at %v, want nil as the stdlib gives", l)
		}
	})

	t.Run("map_root", func(t *testing.T) {
		m := ScoreMap{"a": 1}
		std := scoreMapStd(m)
		if err := json.Unmarshal(null, &std); err != nil {
			t.Fatalf("stdlib: %v", err)
		}
		if std != nil {
			t.Fatalf("stdlib premise changed: %v", std)
		}
		if err := m.UnmarshalJSON(null); err != nil {
			t.Fatalf("lightning: %v", err)
		}
		if m != nil {
			t.Errorf("null left a seeded map root at %v, want nil", m)
		}
	})

	t.Run("directive_and_byte_roots", func(t *testing.T) {
		nl := NoCopyList{"a", "b"}
		nlStd := noCopyListStd(nl)
		if err := json.Unmarshal(null, &nlStd); err != nil {
			t.Fatalf("stdlib: %v", err)
		}
		if err := nl.UnmarshalJSON(null); err != nil {
			t.Fatalf("lightning: %v", err)
		}
		if nl != nil || nlStd != nil {
			t.Errorf("NoCopyList: lightning %v, stdlib %v; want both nil", nl, nlStd)
		}
		nm := NoCopyMap{"a": "b"}
		if err := nm.UnmarshalJSON(null); err != nil {
			t.Fatalf("lightning: %v", err)
		}
		if nm != nil {
			t.Errorf("NoCopyMap: %v, want nil", nm)
		}
		bb := ByteBlob{1, 2, 3}
		bbStd := byteBlobStd(bb)
		if err := json.Unmarshal(null, &bbStd); err != nil {
			t.Fatalf("stdlib: %v", err)
		}
		if err := bb.UnmarshalJSON(null); err != nil {
			t.Fatalf("lightning: %v", err)
		}
		if bb != nil || bbStd != nil {
			t.Errorf("ByteBlob: lightning %v, stdlib %v; want both nil", bb, bbStd)
		}
	})

	t.Run("struct_root_is_a_no_op", func(t *testing.T) {
		n := 7
		seed := PtrReuse{P: &Nested{Name: "keep", Count: 3}, N: &n}
		std := ptrReuseStd(seed)
		if err := json.Unmarshal(null, &std); err != nil {
			t.Fatalf("stdlib: %v", err)
		}
		if std.P == nil || std.P.Name != "keep" || std.N == nil {
			t.Fatalf("stdlib premise changed: %+v", std)
		}
		l := seed
		if err := l.UnmarshalJSON(null); err != nil {
			t.Fatalf("lightning: %v", err)
		}
		if l.P == nil || l.P.Name != "keep" || l.N == nil || *l.N != 7 {
			t.Errorf("null zeroed a struct root: %+v", l)
		}
	})
}

// TestLaxRejectsSyntaxErrors checks that lax tolerates type mismatches only.
// StrictKinds confirms that each input fails without lax too.
func TestLaxRejectsSyntaxErrors(t *testing.T) {
	cases := []struct {
		name string
		in   string
	}{
		{"slice_trailing_comma", `{"sl":[1,],"x":9}`},
		{"slice_missing_commas", `{"sl":[1 2 3],"x":9}`},
		{"slice_double_comma", `{"sl":[1,,2],"x":9}`},
		{"slice_truncated", `{"sl":[1,2`},
		{"slice_unbalanced", `{"sl":[1,2},"x":9}`},
		{"slice_bad_keyword", `{"sl":[tru],"x":9}`},
		// The mismatch triggers the skip, which must then notice the syntax error.
		{"slice_mismatch_then_garbage", `{"sl":["a"e],"x":9}`},
		{"slice_mismatch_trailing_comma", `{"sl":["a",],"x":9}`},
		{"struct_trailing_comma", `{"st":{"name":"a",},"x":9}`},
		{"struct_missing_colon", `{"st":{"name" "a"},"x":9}`},
		{"struct_unquoted_key", `{"st":{name:"a"},"x":9}`},
		{"struct_truncated", `{"st":{"name":"a"`},
		{"struct_bad_escape", `{"st":{"name":"a\q"},"x":9}`},
		{"struct_unterminated_string", `{"st":{"name":"a},"x":9}`},
		{"map_trailing_comma", `{"m":{"a":1,},"x":9}`},
		{"map_missing_value", `{"m":{"a":},"x":9}`},
		{"map_truncated", `{"m":{"a":1`},
		{"array_trailing_comma", `{"arr":[1,],"x":9}`},
		{"array_missing_commas", `{"arr":[1 2],"x":9}`},
		{"time_bad_escape", `{"t":"2020-01-02T03:04:05Z\q","x":9}`},
		{"time_mismatch_trailing_comma", `{"t":["a",],"x":9}`},
		{"scalar_bad_unicode_escape", `{"n":"\uZZZZ","x":9}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var s StrictKinds
			if err := s.UnmarshalJSON([]byte(c.in)); err == nil {
				t.Fatalf("premise: the non-lax decoder ACCEPTED %s, so it is not a syntax error", c.in)
			}
			var l LaxKinds
			if err := l.UnmarshalJSON([]byte(c.in)); err == nil {
				t.Errorf("lax accepted malformed JSON %s (decoded %+v); lax must swallow "+
					"type mismatches only", c.in, l)
			}
		})
	}
}

// TestLaxSwallowsTypeMismatches checks that a well-formed value of the wrong type, even
// with the mismatch nested inside it, leaves the field zero and decoding continues.
func TestLaxSwallowsTypeMismatches(t *testing.T) {
	cases := []struct {
		name string
		in   string
	}{
		{"slice_is_string", `{"sl":"nope","x":9}`},
		{"slice_is_object", `{"sl":{"a":1},"x":9}`},
		{"slice_element_is_string", `{"sl":["a"],"x":9}`},
		{"slice_element_is_array", `{"sl":[[1]],"x":9}`},
		{"slice_element_is_object", `{"sl":[{"a":1},2],"x":9}`},
		{"struct_is_number", `{"st":42,"x":9}`},
		{"struct_is_array", `{"st":[1,2],"x":9}`},
		{"struct_field_is_wrong_type", `{"st":{"name":5,"count":1},"x":9}`},
		{"struct_field_is_container", `{"st":{"name":{"deep":[1,2]}},"x":9}`},
		{"map_is_array", `{"m":[1,2],"x":9}`},
		{"map_value_is_string", `{"m":{"a":"b"},"x":9}`},
		{"map_value_is_object", `{"m":{"a":{"b":1}},"x":9}`},
		{"time_is_not_a_date", `{"t":"not a date","x":9}`},
		{"time_is_object", `{"t":{"a":1},"x":9}`},
		{"time_is_bool", `{"t":true,"x":9}`},
		{"array_is_string", `{"arr":"x","x":9}`},
		{"array_element_is_string", `{"arr":["a","b"],"x":9}`},
		{"scalar_is_string", `{"n":"7","x":9}`},
		{"scalar_is_object", `{"n":{"a":1},"x":9}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var s StrictKinds
			if err := s.UnmarshalJSON([]byte(c.in)); err == nil {
				t.Fatalf("premise: the non-lax decoder ACCEPTED %s, so it is not a mismatch", c.in)
			}
			var l LaxKinds
			if err := l.UnmarshalJSON([]byte(c.in)); err != nil {
				t.Fatalf("lax rejected a well-formed value of the wrong type %s: %v", c.in, err)
			}
			if l.X != 9 {
				t.Errorf("%s: decoding did not continue past the lax field (X=%d, want 9)", c.in, l.X)
			}
			want := LaxKinds{X: 9}
			if !reflect.DeepEqual(l, want) {
				t.Errorf("%s: lax left the field set: %+v", c.in, l)
			}
		})
	}
}

// Methodless twins; see TestStdlibTwinsAreReflectionOnly. The embedded field's own
// method still promotes to the twin, which is the stdlib behavior under test.
type (
	embedTimeStd   EmbedTime
	embedRawStd    EmbedRaw
	embedNumberStd EmbedNumber
)

// TestEmbeddedUnmarshalerDivergesFromStdlib pins both sides of a deliberate divergence:
// an embedded type's UnmarshalJSON takes over the whole struct in encoding/json, while
// lightning decodes the embed as a named field.
func TestEmbeddedUnmarshalerDivergesFromStdlib(t *testing.T) {
	// time.Time's UnmarshalJSON requires a string, so the stdlib fails the document.
	doc := []byte(`{"Time":"2021-01-02T03:04:05Z","a":7}`)
	var std embedTimeStd
	if err := json.Unmarshal(doc, &std); err == nil {
		t.Fatalf("stdlib premise changed: %#v decoded without error; the promoted "+
			"(*time.Time).UnmarshalJSON no longer hijacks the struct?", std)
	}
	var v EmbedTime
	if err := v.UnmarshalJSON(doc); err != nil {
		t.Fatalf("lightning: %v", err)
	}
	if v.A != 7 || !v.Equal(time.Date(2021, 1, 2, 3, 4, 5, 0, time.UTC)) {
		t.Errorf("got %+v, want the embed decoded as a named field and A=7", v)
	}

	// json.RawMessage's UnmarshalJSON accepts anything, so the stdlib captures the
	// whole document in the embed and leaves B zero.
	rdoc := []byte(`{"RawMessage":{"z":1},"b":8}`)
	var rstd embedRawStd
	if err := json.Unmarshal(rdoc, &rstd); err != nil {
		t.Fatalf("stdlib: %v", err)
	}
	if string(rstd.RawMessage) != string(rdoc) || rstd.B != 0 {
		t.Fatalf("stdlib premise changed: got %+v, want the whole document in the embed", rstd)
	}
	var r EmbedRaw
	if err := r.UnmarshalJSON(rdoc); err != nil {
		t.Fatalf("lightning: %v", err)
	}
	if string(r.RawMessage) != `{"z":1}` || r.B != 8 {
		t.Errorf("got %+v, want RawMessage={\"z\":1} B=8", r)
	}

	// Control: through Go 1.26 json.Number has no unmarshaler to promote, so the two
	// agree. Go 1.27 gives it one, and the embed diverges like time.Time.
	ndoc := []byte(`{"Number":12,"c":9}`)
	var n EmbedNumber
	if err := n.UnmarshalJSON(ndoc); err != nil {
		t.Fatalf("lightning: %v", err)
	}
	if n.Number != "12" || n.C != 9 {
		t.Errorf("lightning %+v, want Number=12 C=9", n)
	}
	var nstd embedNumberStd
	if err := json.Unmarshal(ndoc, &nstd); err != nil {
		t.Logf("encoding/json rejects the document (%v): json.Number carries a promoted unmarshaler on this toolchain, so the embed diverges like time.Time", err)
		return
	}
	if n != EmbedNumber(nstd) {
		t.Errorf("lightning %+v, stdlib %+v: embedding a type without an unmarshaler must agree", n, nstd)
	}
}

// TestUnwrapRejectsTrailingContent holds a wrapped document to the rule for a root:
// content after the top-level value is ErrInvalidJSON.
func TestUnwrapRejectsTrailingContent(t *testing.T) {
	bad := []string{
		`{"count":7} trailing garbage`,
		`{"count":7}{"count":8}`,
		`{"count":7} null`,
		`{"count":7},`,
		`{"count":7} }`,
	}
	for _, body := range bad {
		var root UnwrapRoot
		rootErr := root.UnmarshalJSON([]byte(body))
		if !errors.Is(rootErr, unstable.ErrInvalidJSON) {
			t.Fatalf("root decode of %q: err = %v, want ErrInvalidJSON (reference behavior changed)", body, rootErr)
		}
		var u UnwrapTrailing
		err := u.UnmarshalJSON([]byte(wrap(body)))
		if !errors.Is(err, unstable.ErrInvalidJSON) {
			t.Errorf("unwrap of %q: err = %v, want ErrInvalidJSON like the root decode", body, err)
		}
	}

	// Surrounding whitespace is not trailing content.
	for _, body := range []string{`{"count":7}`, "  {\"count\":7}\t\n ", "\n{\"count\":7}"} {
		var root UnwrapRoot
		if err := root.UnmarshalJSON([]byte(body)); err != nil {
			t.Fatalf("root decode of %q: %v (reference behavior changed)", body, err)
		}
		var u UnwrapTrailing
		if err := u.UnmarshalJSON([]byte(wrap(body))); err != nil {
			t.Errorf("unwrap of %q: %v", body, err)
			continue
		}
		if u.W.Count != 7 || u.X != 9 {
			t.Errorf("unwrap of %q: got %+v, want W.Count=7 X=9", body, u)
		}
	}

	// An empty or all-whitespace body is no value and no error.
	for _, body := range []string{``, `   `, "\t\n"} {
		var u UnwrapTrailing
		if err := u.UnmarshalJSON([]byte(wrap(body))); err != nil {
			t.Errorf("unwrap of empty body %q: %v", body, err)
			continue
		}
		if u.W != (Nested{}) || u.X != 9 {
			t.Errorf("unwrap of empty body %q: got %+v, want the zero field and X=9", body, u)
		}
	}

	// lax still swallows a wrapped value of the wrong type, but not trailing content.
	var lax UnwrapTrailing
	if err := lax.UnmarshalJSON([]byte(wrapKey("l", `[1,2]`))); err != nil {
		t.Errorf("lax unwrap of a mistyped value: %v, want it swallowed", err)
	} else if lax.L != (Nested{}) || lax.X != 9 {
		t.Errorf("lax unwrap of a mistyped value: got %+v, want the zero field and X=9", lax)
	}
	for _, body := range []string{`[1,2] trailing`, `{"count":7} trailing`} {
		var u UnwrapTrailing
		if err := u.UnmarshalJSON([]byte(wrapKey("l", body))); !errors.Is(err, unstable.ErrInvalidJSON) {
			t.Errorf("lax unwrap of %q: err = %v, want ErrInvalidJSON (lax tolerates mismatches, not malformed JSON)", body, err)
		}
	}
}

// wrap builds a document whose "w" member is body as a JSON string.
func wrap(body string) string { return wrapKey("w", body) }

// wrapKey is wrap for a chosen member.
func wrapKey(key, body string) string {
	q, err := json.Marshal(body)
	if err != nil {
		panic(err)
	}
	return `{"` + key + `":` + string(q) + `,"x":9}`
}

// TestUnknownFieldSkipMatchesSkipValue checks that the generated skip, which dispatches
// on the leading byte (skipUnknown in main.go), accepts what unstable.SkipValue accepts
// and resumes at the same offset, for malformed values too.
func TestUnknownFieldSkipMatchesSkipValue(t *testing.T) {
	values := []string{
		`"a string"`, `"with \" an escape"`, `""`, `123`, `-1.5e10`, `0`,
		`{"a":1}`, `{}`, `{"n":{"d":[1,2]}}`, `[1,2,3]`, `[]`, `[[{"k":"v"}]]`,
		`true`, `false`, `null`,
		// Bytes around the '[' the dispatch splits at, and shapes SkipValue's default
		// arm takes.
		`[`, `]`, `{`, `}`, `\`, `^`, `_`, "`", `~`, `x`, `Z`, `@`, `+5`, `.5`,
		`-`, `e`, `1.2.3`, `tru`, `nul`, `fals`, `"unterminated`,
	}
	for _, v := range values {
		doc := []byte(`{"unknown":` + v + `,"str":"after"}`)
		const at = len(`{"unknown":`)

		wantEnd, wantErr := unstable.SkipValue(doc, at)

		var got Doc
		err := got.UnmarshalJSON(doc)
		if wantErr != nil {
			if err == nil {
				t.Errorf("%s: decode accepted a value SkipValue rejected (%v)", v, wantErr)
			}
			continue
		}
		if wantEnd != len(doc)-len(`,"str":"after"}`) {
			// SkipValue consumed a different span, so the rest cannot parse: only the
			// error matters.
			if err == nil {
				t.Errorf("%s: decode accepted, but SkipValue ended at %d not %d",
					v, wantEnd, len(doc)-len(`,"str":"after"}`))
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: decode failed (%v) though SkipValue accepted", v, err)
			continue
		}
		if got.Str != "after" {
			t.Errorf("%s: resumed wrong — Str = %q, want %q", v, got.Str, "after")
		}
	}
}
