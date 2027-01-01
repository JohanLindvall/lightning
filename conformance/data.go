// Package conformance holds schemas covering every field type, tag option and directive
// the generator supports. data_unmarshal.go is generated from this file by go generate.
package conformance

import (
	"encoding/json"
	"time"
)

//go:generate go run github.com/JohanLindvall/lightning data.go

// Nested is used as a field, a slice element, a map value and a pointee.
type Nested struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// Doc covers the supported field types. test.json fills every field.
type Doc struct {
	Str        string `json:"str"`
	StrNoCopy  string `json:"strNoCopy,nocopy"`
	StrUnicode string `json:"strUnicode"` // exercises \uXXXX and escapes

	Bool bool `json:"bool"`

	I   int   `json:"i"`
	I8  int8  `json:"i8"`
	I16 int16 `json:"i16"`
	I32 int32 `json:"i32"`
	I64 int64 `json:"i64"`
	R   rune  `json:"r"`

	U    uint    `json:"u"`
	U8   uint8   `json:"u8"`
	U16  uint16  `json:"u16"`
	U32  uint32  `json:"u32"`
	U64  uint64  `json:"u64"`
	Uptr uintptr `json:"uptr"`
	B    byte    `json:"b"`

	F32 float32 `json:"f32"`
	F64 float64 `json:"f64"`

	Num  json.Number  `json:"num"`
	PNum *json.Number `json:"pnum"`

	// lax accepts Unix timestamps and space-separated forms as well as RFC 3339.
	Time    time.Time `json:"time"`
	TimeLax time.Time `json:"timeLax,lax"`

	Raw       json.RawMessage `json:"raw"`
	RawNoCopy json.RawMessage `json:"rawNoCopy,nocopy"`

	Nested Nested `json:"nested"`
	Anon   struct {
		X int    `json:"x"`
		Y string `json:"y"`
	} `json:"anon"`

	// []*Nested also exercises the []*T presize.
	Ints     []int     `json:"ints"`
	Strs     []string  `json:"strs"`
	Floats   []float64 `json:"floats"`
	Grid     [][]int   `json:"grid"`
	Items    []Nested  `json:"items"`
	PtrItems []*Nested `json:"ptrItems"`

	// Unsigned elements go through the batched DecodeUintArray.
	Arr  [3]int    `json:"arr"`
	UArr [3]uint32 `json:"uarr"`

	M  map[string]int      `json:"m"`
	MM map[string][]uint64 `json:"mm"`

	PI *int    `json:"pi"`
	PN *Nested `json:"pn"`

	Any  any   `json:"any"`
	Anys []any `json:"anys"`

	// Either key fills this field.
	Status int `json:"status|EdgeStatus"`

	Ignored int `json:"-"`

	// The JSON value is a string whose contents are themselves JSON.
	Embedded Nested `json:"embedded,unwrap"`

	// test.json holds a string here; lax skips it, leaving zero.
	LaxSkip int `json:"laxSkip,lax"`
}

// PointList is a named slice root.
type PointList []struct {
	X   int    `json:"x"`
	Y   int    `json:"y"`
	Tag string `json:"tag"`
}

// GeoDoc holds the slices of [N]float64 that the generator routes to
// unstable.DecodeFloat64Points: plain, nested and lax.
type GeoDoc struct {
	Ring2   [][2]float64   `json:"ring2"`
	Ring3   [][3]float64   `json:"ring3"`
	Polygon [][][2]float64 `json:"polygon"`
	Lax     [][2]float64   `json:"lax,lax"`
	Tail    int            `json:"tail"`
}

// PointRing is the DecodeFloat64Points reader at a named root.
type PointRing [][2]float64

// ScoreMap is a named map root.
type ScoreMap map[string]int

//lightning:nocopy
type NoCopyMap map[string]string

// DestructiveDoc's nocopy strings unescape into the input buffer, which they alias and
// mutate.
//
//lightning:destructive
type DestructiveDoc struct {
	Name string   `json:"name,nocopy"`
	Tags []string `json:"tags,nocopy"`
}

// ArenaDoc covers every arena carve path: several small slices per element, element
// kinds narrower than 8 bytes, a slice over the carve threshold, null and empty arrays.
// ArenaKey is a named struct so that the arena is threaded through a nested decoder.
//
//lightning:arena
type ArenaDoc struct {
	Keys []ArenaKey `json:"keys"`
	Name string     `json:"name"`
}

type ArenaKey struct {
	Pos  []float64 `json:"pos"`
	Rot  []int32   `json:"rot"`
	Cnt  []uint16  `json:"cnt"`
	Big  []float64 `json:"big"`
	Time float64   `json:"time"`
}

// ArenaTree is recursive as well as arena, so its decoders take both the depth counter
// and the arena pointer, which every signature and call site must pass in the same
// order.
//
//lightning:arena
type ArenaTree struct {
	Vals []float64    `json:"vals"`
	Kids []*ArenaTree `json:"kids"`
}

// Tree is self-referential: its decoder and its []*Tree decoder call each other, so
// both carry the depth counter bounded by unstable.MaxDepth.
type Tree struct {
	Name string  `json:"name"`
	Kids []*Tree `json:"kids"`
}

// RingRoot reaches the Ring1/Ring2 cycle without being on it, so it only passes the
// depth counter down.
type RingRoot struct {
	Start *Ring1 `json:"start"`
}

// Ring1 and Ring2 form a two-type cycle, with no direct self-reference.
type Ring1 struct {
	Name string `json:"name"`
	Next *Ring2 `json:"next"`
}

type Ring2 struct {
	Count int    `json:"count"`
	Back  *Ring1 `json:"back"`
}

// NestList, NestMap and the ListOfMaps/MapOfLists pair are cycles through no struct, so
// the slice and map decoders must count the levels.
type NestList []NestList

type NestMap map[string]NestMap

type ListOfMaps []MapOfLists

type MapOfLists map[string]ListOfMaps

// PairList reaches itself through an anonymous array, so the array decoder counts the
// levels.
type PairList [][2]PairList

// CycleHolder reaches named-container cycles through its fields.
type CycleHolder struct {
	List HeldList `json:"list"`
	Map  HeldMap  `json:"map"`
}

type HeldList []HeldList

type HeldMap map[string]HeldMap

// LongKeys has names longer than 16 bytes, which selects the `switch len(key)` dispatch
// comparing names in chunks of at most 16 bytes. It covers names of one, two and three
// chunks, equal-length names sharing their first chunk (SharedPrefixA/B), alternate
// names in different length buckets (Alt), and a bucket that keeps its nested
// `switch key` (Short).
type LongKeys struct {
	Short            int    `json:"s"`
	Exactly16Bytes__ int    `json:"exactly16bytes__"`
	SeventeenBytes_1 int    `json:"seventeenBytes_17"`
	SharedPrefixA    int    `json:"sharedPrefix16xxA"`
	SharedPrefixB    int    `json:"sharedPrefix16xxB"`
	SameLenOther     int    `json:"differentButSame"`
	ThirtyThreePlus  string `json:"aKeyOfThirtyThreeBytesExactly_333"`
	Alt              int    `json:"shortAlt|aVeryMuchLongerAlternateName"`
}

// LaxSharedDestructive and LaxSharedPlain share a lax field type but must not share its
// decoder. The destructive root is declared first so that a leak would reach the plain
// one.
//
//lightning:destructive
type LaxSharedDestructive struct {
	S string `json:"s,nocopy,lax"`
}

type LaxSharedPlain struct {
	S string `json:"s,nocopy,lax"`
}

// LaxSharedCompact and LaxSharedAnyPlain are the same check for the compact directive.
//
//lightning:compact
type LaxSharedCompact struct {
	V any `json:"v,lax"`
}

type LaxSharedAnyPlain struct {
	V any `json:"v,lax"`
}

// CompactShared holds one of every container the generator emits an inter-token SkipWS
// into, plus an `any` field, whose reader has a compact variant.
//
// The slice and array elements are strings because numeric ones use the batched
// readers, which accept whitespace even under //lightning:compact and would weaken
// TestCompactDirective.
type CompactShared struct {
	Name string         `json:"name"`
	Vals []string       `json:"vals"`
	M    map[string]int `json:"m"`
	A    [2]string      `json:"a"`
	Any  any            `json:"any"`
}

// CompactDoc rejects whitespace between tokens, in its own decoders and in those of
// every type it reaches. CompactPlain is the same shape without the directive; the two
// must not share CompactShared's decoder. CompactDoc is declared first so that a leak
// would reach CompactPlain.
//
//lightning:compact
type CompactDoc struct {
	N     CompactShared   `json:"n"`
	Items []CompactShared `json:"items"`
}

// CompactPlain is the control for the rejections asserted of CompactDoc.
type CompactPlain struct {
	N     CompactShared   `json:"n"`
	Items []CompactShared `json:"items"`
}

// NoCopyList's string elements alias the input.
//
//lightning:nocopy
type NoCopyList []string

// RawNullDoc pins a null json.RawMessage to encoding/json's result: the four bytes
// "null", also over a previous value.
type RawNullDoc struct {
	R    json.RawMessage   `json:"r"`
	NC   json.RawMessage   `json:"nc,nocopy"`
	Many []json.RawMessage `json:"many"`
}

// UnwrapPtr covers unwrap on pointer fields, whose null probe reads data[i] unguarded,
// so the unwrap closure must return before it when the body is all whitespace.
type UnwrapPtr struct {
	P *Nested `json:"p,unwrap"`
	S *string `json:"s,unwrap"`
}

// PtrReuse covers decoding into non-nil pointer fields, whose pointees are reused
// rather than replaced, as in encoding/json.
type PtrReuse struct {
	P *Nested `json:"p"`
	N *int    `json:"n"`
}

// ByteSliceDoc covers []byte, which accepts a base64 string or a numeric array, and
// [N]byte, which accepts only the array.
type ByteSliceDoc struct {
	B     []byte   `json:"b"`
	Fixed [3]byte  `json:"fixed"`
	Many  [][]byte `json:"many"`
}

// ByteBlob is a named byte-slice root, which accepts base64 like []byte.
type ByteBlob []byte

// NullDoc has one field of every kind, because the effect of an explicit null depends
// on the kind: a scalar, json.Number or time.Time is zeroed (unlike encoding/json), a
// struct or fixed-size array is left alone, a slice, map, pointer or any becomes nil,
// and a json.RawMessage holds "null". The nocopy fields use different readers.
type NullDoc struct {
	Str    string          `json:"str"`
	StrNC  string          `json:"strNC,nocopy"`
	Bool   bool            `json:"bool"`
	I      int             `json:"i"`
	I8     int8            `json:"i8"`
	I64    int64           `json:"i64"`
	U      uint            `json:"u"`
	U16    uint16          `json:"u16"`
	F32    float32         `json:"f32"`
	F64    float64         `json:"f64"`
	Num    json.Number     `json:"num"`
	NumNC  json.Number     `json:"numNC,nocopy"`
	Time   time.Time       `json:"time"`
	Nested Nested          `json:"nested"`
	Arr    [3]int          `json:"arr"`
	Sl     []int           `json:"sl"`
	Strs   []string        `json:"strs"`
	M      map[string]int  `json:"m"`
	P      *int            `json:"p"`
	A      any             `json:"a"`
	R      json.RawMessage `json:"r"`
}

// NullLaxDoc is NullDoc's lax twin. A lax field decodes into a scratch value and then
// commits it, and that commit must treat null as the plain field does.
type NullLaxDoc struct {
	Str    string          `json:"str,lax"`
	I      int             `json:"i,lax"`
	F64    float64         `json:"f64,lax"`
	Num    json.Number     `json:"num,lax"`
	Time   time.Time       `json:"time,lax"`
	Nested Nested          `json:"nested,lax"`
	Arr    [3]int          `json:"arr,lax"`
	Sl     []int           `json:"sl,lax"`
	M      map[string]int  `json:"m,lax"`
	P      *int            `json:"p,lax"`
	A      any             `json:"a,lax"`
	R      json.RawMessage `json:"r,lax"`
}

// LaxKinds and StrictKinds are the same shape with and without lax, covering every
// branch of the lax value decoder: lax must swallow a type mismatch that strict
// rejects, and both must reject a syntax error. X follows the lax field in every test
// document, to show that decoding continued.
type LaxKinds struct {
	Sl  []int          `json:"sl,lax"`
	St  Nested         `json:"st,lax"`
	M   map[string]int `json:"m,lax"`
	T   time.Time      `json:"t,lax"`
	Arr [2]int         `json:"arr,lax"`
	N   int            `json:"n,lax"`
	X   int            `json:"x"`
}

type StrictKinds struct {
	Sl  []int          `json:"sl"`
	St  Nested         `json:"st"`
	M   map[string]int `json:"m"`
	T   time.Time      `json:"t"`
	Arr [2]int         `json:"arr"`
	N   int            `json:"n"`
	X   int            `json:"x"`
}

// LaxArrays covers lax fixed-size scalar arrays, which use the same batched readers as
// plain ones.
type LaxArrays struct {
	F [3]float64 `json:"f,lax"`
	I [2]int32   `json:"i,lax"`
	U [4]uint16  `json:"u,lax"`
}

// EmbedTime embeds a type with its own UnmarshalJSON. Go promotes that method to the
// outer struct, so encoding/json hands it the whole document; lightning promotes fields
// only, and decodes the embed as a field named after its type.
type EmbedTime struct {
	time.Time
	A int `json:"a"`
}

// EmbedRaw is the same shape with a promoted UnmarshalJSON that accepts anything, so
// encoding/json captures the whole document without an error.
type EmbedRaw struct {
	json.RawMessage
	B int `json:"b"`
}

// EmbedNumber is the control: json.Number has no UnmarshalJSON through Go 1.26, so both
// decoders agree. In Go 1.27 it has an unmarshaler, and the embed diverges like
// time.Time.
type EmbedNumber struct {
	json.Number
	C int `json:"c"`
}

// UnwrapTrailing covers content after the wrapped document's top-level value, which is
// an error, under lax too.
type UnwrapTrailing struct {
	W Nested `json:"w,unwrap"`
	L Nested `json:"l,unwrap,lax"`
	X int    `json:"x"`
}

// UnwrapRoot has Nested's shape but is a root: the reference behavior for the same
// bytes decoded unwrapped.
type UnwrapRoot struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}
