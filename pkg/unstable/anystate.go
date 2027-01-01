package unstable

import (
	"encoding/json"
	"math/bits"
	"slices"
	"sync"
	"unsafe"
)

// anyState is what one dynamic decode (DecodeValue and its variants) works
// with besides the document. Building a tree of `any` is mostly allocation:
// a box per number, a box and a body per string, a copy per key, and the
// garbage of every slice and map that grew to its size. The state removes the
// parts of that which are not the result:
//
//   - vals and members hold the elements of the containers still open, so a
//     slice is made at its exact size and a map with its member count, and
//     neither ever grows;
//   - keys remembers recent object keys, so the records of an array share one
//     copy of each key instead of making one per record;
//   - floats, strs and body are the chunks number boxes, string headers and
//     short string bodies are carved from, instead of one object each.
//
// A carve is exclusive and never reused, exactly like escapeScratch's, so the
// only observable difference from a fresh allocation is how much memory ONE
// surviving value keeps alive. The constants below bound that: a number pins
// its chunk of boxes; a string pins its chunk of headers and, through the
// other headers there, the bodies they point to — at most anyStrChunk bodies
// of at most anyMaxCarve bytes, which is why a longer string gets a header
// and a body of its own. A map, a slice and a key never come from a chunk.
//
// The state is pooled: Get hands it out exclusively, for a whole decode, and a
// decode calls nothing that could re-enter it.
type anyState struct {
	vals    []any
	members []anyMember
	// The deepest each stack was when a container closed, so release clears
	// what the decode wrote and no more.
	maxVals, maxMembers int

	// The chunks and how much of each is used. Counts rather than reslices:
	// storing a pointer back per box costs a write barrier whenever the
	// collector is marking, which during a large decode is often.
	floats  *[anyFloatChunk]float64
	strs    *[anyStrChunk]string
	body    []byte
	nfloats int
	nstrs   int
	nbody   int

	keys [anyKeySlots]anyKey
}

// anyKey is a remembered key with its first and last eight bytes (the whole
// of a shorter one, and 0), which decide equality up to 16 bytes by themselves.
type anyKey struct {
	head, tail uint64
	s          string
}

type anyMember struct {
	key string
	val any
}

const (
	anyFloatChunk = 64      // boxes: 512 B, no pointers
	anyStrChunk   = 32      // headers: 512 B
	anyBodyChunk  = 2 << 10 // bytes of string bodies
	anyMaxCarve   = 128     // a longer string gets its own header and body
	anyMinRun     = 16      // boxes left for a run to start in
	anyKeySlots   = 256     // a power of two; see internKey
	anyMaxKey     = 32      // a longer key is not remembered
	anyStackKeep  = 1 << 20 // bytes of either stack the pool may hold on to
)

var anyStatePool = sync.Pool{New: func() any { return new(anyState) }}

// release returns d to the pool, dropping its references to the values it
// handed out: they belong to the caller, and a pooled state must not keep
// them alive.
func (d *anyState) release() {
	// A failed decode leaves its open containers on the stacks.
	d.vals = resetStack(d.vals, max(d.maxVals, len(d.vals)))
	d.members = resetStack(d.members, max(d.maxMembers, len(d.members)))
	d.maxVals, d.maxMembers = 0, 0
	anyStatePool.Put(d)
}

// resetStack empties s, whose first used elements have been written, or drops
// it if it has grown past what the pool should hold on to.
func resetStack[T any](s []T, used int) []T {
	if uintptr(cap(s))*unsafe.Sizeof(*new(T)) > anyStackKeep {
		return nil
	}
	clear(s[:used])
	return s[:0]
}

// eface is the runtime's layout of an `any`: a type word and, for a type that
// is not itself a pointer, a pointer to the value. Spelling it out is what
// lets a boxed value live in a chunk; the conversion any(x) always allocates.
type eface struct {
	typ, data unsafe.Pointer
}

func typeWord(v any) unsafe.Pointer { return (*eface)(unsafe.Pointer(&v)).typ }

var (
	float64Type = typeWord(float64(0))
	stringType  = typeWord("")
	numberType  = typeWord(json.Number(""))
	sliceType   = typeWord([]any(nil))
)

// boxFloat is any(f) with the box carved from d's chunk.
func (d *anyState) boxFloat(f float64) any {
	if d == nil {
		return f
	}
	if d.floats == nil || uint(d.nfloats) >= anyFloatChunk {
		d.floats, d.nfloats = new([anyFloatChunk]float64), 0
	}
	p := &d.floats[d.nfloats]
	d.nfloats++
	*p = f
	return *(*any)(unsafe.Pointer(&eface{float64Type, unsafe.Pointer(p)}))
}

// boxString is any(string(b)), or any(json.Number(b)) for numberType, with the
// header and the body carved from d's chunks when b is short.
func (d *anyState) boxString(b []byte, typ unsafe.Pointer) any {
	if d == nil || len(b) > anyMaxCarve {
		if typ == numberType {
			return json.Number(b)
		}
		return string(b)
	}
	if d.strs == nil || uint(d.nstrs) >= anyStrChunk {
		d.strs, d.nstrs = new([anyStrChunk]string), 0
	}
	if len(d.body)-d.nbody < len(b) {
		d.body, d.nbody = make([]byte, anyBodyChunk), 0
	}
	p := &d.strs[d.nstrs]
	d.nstrs++
	body := d.body[d.nbody : d.nbody+len(b)]
	d.nbody += len(b)
	copy(body, b)
	*p = unsafeStr(body)
	return *(*any)(unsafe.Pointer(&eface{typ, unsafe.Pointer(p)}))
}

// internKey returns data[s:e] as a string of its own, the same one as last
// time when the key is still in its slot. The records of an array repeat their
// keys, and so do the documents of a stream — the slots outlive the decode.
// What they hold is bounded by anyKeySlots*anyMaxKey bytes, and a slot's
// string is its own allocation, so a key never pins a chunk.
func (d *anyState) internKey(data []byte, s, e int) string {
	n := e - s
	if n > anyMaxKey || uint(s+8) > uint(len(data)) {
		return string(data[s:e])
	}
	head, tail := load64(data, s), uint64(0)
	if n >= 8 {
		tail = load64(data, e-8)
	} else {
		head &= 1<<(8*uint(n)) - 1
	}
	k := &d.keys[((head^bits.RotateLeft64(tail, 29))+uint64(n))*0x9E3779B97F4A7C15>>56]
	if k.head == head && k.tail == tail && len(k.s) == n && (n <= 16 || k.s == string(data[s:e])) {
		return k.s
	}
	k.head, k.tail, k.s = head, tail, string(data[s:e])
	return k.s
}

// closeArray pops the elements above base off the stack as an []any, or
// leaves them there at depth 0 (see decodeAnyArray).
func (d *anyState) closeArray(base, depth int) any {
	if depth == 0 {
		return nil
	}
	d.maxVals = max(d.maxVals, len(d.vals))
	a := boxArray(d.vals[base:])
	d.vals = d.vals[:base]
	return a
}

// boxArray is any(a) for a fresh copy a of vals, which is not empty. An any
// holding a slice is a pointer to a header that points to the elements — two
// objects — so for pairs and triples, which are most of the arrays in the
// benchmark corpus (coordinates, above all), the two are allocated as one:
// same lifetime, no chunk, and len == cap, so an append by the caller moves
// the elements out as it always did.
func boxArray(vals []any) any {
	var p *[]any
	switch len(vals) {
	case 2:
		x := &struct {
			hdr   []any
			elems [2]any
		}{elems: [2]any(vals)}
		x.hdr = x.elems[:]
		p = &x.hdr
	case 3:
		x := &struct {
			hdr   []any
			elems [3]any
		}{elems: [3]any(vals)}
		x.hdr = x.elems[:]
		p = &x.hdr
	default:
		a := make([]any, len(vals))
		copy(a, vals)
		return a
	}
	return *(*any)(unsafe.Pointer(&eface{sliceType, unsafe.Pointer(p)}))
}

// floatRun reads the run of plain decimal numbers at data[i] with the SIMD
// kernel the []float64 readers use, converting straight into d's chunk of
// boxes, and pushes the boxed values. It returns the array's ']' when closed,
// and otherwise where the scalar loop resumes: i itself if the kernel took
// nothing, else just past a comma or in the whitespace after it.
func (d *anyState) floatRun(data []byte, i int) (p int, closed bool) {
	p = i
	for {
		if d.floats == nil || d.nfloats > anyFloatChunk-anyMinRun {
			// Too few boxes left for the kernel's blocks.
			d.floats, d.nfloats = new([anyFloatChunk]float64), 0
		}
		boxes := d.floats[d.nfloats:]
		k, end, c := parseFloatRun(data, p, boxes)
		if k == 0 {
			return p, false
		}
		vals := slices.Grow(d.vals, k)
		for j := range boxes[:k] {
			vals = append(vals, *(*any)(unsafe.Pointer(&eface{float64Type, unsafe.Pointer(&boxes[j])})))
		}
		d.vals = vals
		full := k == len(boxes)
		d.nfloats += k
		p = end
		if c != 0 || !full {
			return p, c != 0
		}
	}
}
