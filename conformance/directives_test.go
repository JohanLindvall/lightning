package conformance

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
	"unsafe"
)

// Methodless twins; see TestStdlibTwinsAreReflectionOnly.
type (
	compactDocStd   CompactDoc
	compactPlainStd CompactPlain
)

// compactSample is whitespace-free and fills every container of CompactDoc, plus one
// empty map. Every scalar outside a string is a single character, so a space inserted
// outside a string never splits a token.
const compactSample = `{"n":{"name":"a","vals":["x","y"],"m":{"k":1},"a":["p","q"],"any":{"q":1}},` +
	`"items":[{"name":"b","vals":["z"],"m":{},"a":["r","s"],"any":[1,2]}]}`

// TestCompactDirective inserts one space at every inter-token position of
// compactSample: CompactDoc must reject it, and CompactPlain must accept it. Decoding
// compact input proves nothing by itself, since a plain decoder does that too.
//
// The rejections fail if the whitespace skips or the any reader stop honoring the
// directive; one side or the other fails if the two roots share a decoder for
// CompactShared.
func TestCompactDirective(t *testing.T) {
	var got CompactDoc
	if err := got.UnmarshalJSON([]byte(compactSample)); err != nil {
		t.Fatalf("compact root rejected compact input: %v", err)
	}
	var want compactDocStd
	if err := json.Unmarshal([]byte(compactSample), &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, CompactDoc(want)) {
		t.Fatalf("compact decode diverges from encoding/json:\n got %#v\nwant %#v", got, want)
	}

	var plain CompactPlain
	if err := plain.UnmarshalJSON([]byte(compactSample)); err != nil {
		t.Fatalf("plain root rejected compact input: %v", err)
	}
	if !reflect.DeepEqual(CompactShared(plain.N), CompactShared(got.N)) ||
		!reflect.DeepEqual(plain.Items, got.Items) {
		t.Fatalf("plain and compact roots disagree on compact input:\n compact %#v\n plain   %#v", got, plain)
	}

	points := interTokenPositions(compactSample)
	if len(points) < 40 {
		t.Fatalf("sweep covers only %d positions; compactSample lost its shape", len(points))
	}
	for _, pos := range points {
		in := compactSample[:pos] + " " + compactSample[pos:]

		// A failure here means the position was misclassified.
		if !json.Valid([]byte(in)) {
			t.Fatalf("position %d: inserted space produced invalid JSON %q", pos, in)
		}

		var c CompactDoc
		if err := c.UnmarshalJSON([]byte(in)); err == nil {
			t.Errorf("compact root ACCEPTED whitespace at %d: %q\n"+
				"\t(//lightning:compact is not in effect there — the SkipWS elision, "+
				"or DecodeValueCompact inside an `any`)", pos, in)
		}
		var p CompactPlain
		if err := p.UnmarshalJSON([]byte(in)); err != nil {
			t.Errorf("plain root REJECTED whitespace at %d: %q: %v\n"+
				"\t(the plain root inherited compact semantics)", pos, in, err)
		}
	}

	// UnmarshalJSON trims the document's ends whatever the directive says, which is why
	// the sweep excludes those two positions.
	var ends CompactDoc
	if err := ends.UnmarshalJSON([]byte(" \t\n" + compactSample + "\n ")); err != nil {
		t.Errorf("compact root rejected whitespace around the document: %v", err)
	} else if !reflect.DeepEqual(ends, got) {
		t.Errorf("document-end whitespace changed the compact decode:\n got %#v\nwant %#v", ends, got)
	}
}

// interTokenPositions returns every index of a whitespace-free document, except its
// ends, at which an inserted space lands outside a string. Every scalar outside a
// string must be a single character. It panics on a backslash, since it does not parse
// escapes.
func interTokenPositions(doc string) []int {
	if strings.ContainsRune(doc, '\\') {
		panic("interTokenPositions: input must not contain escapes")
	}
	var out []int
	inString := false
	for i := 0; i < len(doc); i++ {
		if doc[i] == '"' {
			// A space before an opening quote is outside the string; one before a
			// closing quote is inside.
			if !inString {
				if i != 0 {
					out = append(out, i)
				}
			}
			inString = !inString
			continue
		}
		if inString || i == 0 {
			continue
		}
		out = append(out, i)
	}
	return out
}

// TestNoCopyListDirective checks that a nocopy slice root's elements alias the input.
func TestNoCopyListDirective(t *testing.T) {
	data := []byte(`["alpha","beta","gamma"]`)
	var l NoCopyList
	if err := l.UnmarshalJSON(data); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(l, NoCopyList{"alpha", "beta", "gamma"}) {
		t.Fatalf("got %#v", l)
	}
	base := uintptr(unsafe.Pointer(&data[0]))
	for _, s := range l {
		p := uintptr(unsafe.Pointer(unsafe.StringData(s)))
		if p < base || p >= base+uintptr(len(data)) {
			t.Errorf("element %q does not alias input (not nocopy)", s)
		}
	}
}

// rawNullDocStd is a methodless twin. json.RawMessage keeps its own UnmarshalJSON,
// which is the behavior to match.
type rawNullDocStd RawNullDoc

// TestRawMessageNull pins a null json.RawMessage to encoding/json's "null" bytes.
// Skipping the assignment instead shows only on a reused target or in a slice.
func TestRawMessageNull(t *testing.T) {
	for _, in := range []string{
		`{"r":null}`,
		`{"r":null,"nc":null}`,
		`{"r":{"a":1},"nc":[1,2],"many":[null,{"b":2},null]}`,
		`{"many":[null]}`,
		`{}`,
	} {
		var std rawNullDocStd
		if err := json.Unmarshal([]byte(in), &std); err != nil {
			t.Fatalf("%s: stdlib: %v", in, err)
		}
		var l RawNullDoc
		if err := l.UnmarshalJSON([]byte(in)); err != nil {
			t.Fatalf("%s: lightning: %v", in, err)
		}
		if !reflect.DeepEqual(RawNullDoc(std), l) {
			t.Errorf("%s:\n stdlib    %#v\n lightning %#v", in, std, l)
		}
	}

	doc1, doc2 := []byte(`{"r":{"a":1},"nc":"keep"}`), []byte(`{"r":null,"nc":null}`)

	var std rawNullDocStd
	if err := json.Unmarshal(doc1, &std); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(doc2, &std); err != nil {
		t.Fatal(err)
	}
	if string(std.R) != "null" || string(std.NC) != "null" {
		t.Fatalf("stdlib premise changed: R=%q NC=%q, want both \"null\"", std.R, std.NC)
	}

	var l RawNullDoc
	if err := l.UnmarshalJSON(doc1); err != nil {
		t.Fatal(err)
	}
	if err := l.UnmarshalJSON(doc2); err != nil {
		t.Fatal(err)
	}
	if string(l.R) != "null" || string(l.NC) != "null" {
		t.Errorf("reused RawMessage kept the previous document's value: R=%q NC=%q, want both \"null\"", l.R, l.NC)
	}
	if !reflect.DeepEqual(RawNullDoc(std), l) {
		t.Errorf("reuse diverges:\n stdlib    %#v\n lightning %#v", std, l)
	}
}

// TestStdlibTwinsAreReflectionOnly guards the stdlib differentials in this package.
// Given a type with a generated UnmarshalJSON, encoding/json would call it and compare
// lightning with itself, so each differential uses a defined twin, `type fooStd Foo`,
// which drops Foo's methods.
//
// A twin's field types keep theirs, so this walks each twin's type graph for
// Unmarshalers. json.RawMessage and time.Time are allowed: their methods are the
// standard library's own.
func TestStdlibTwinsAreReflectionOnly(t *testing.T) {
	twins := []any{
		compactDocStd{}, compactPlainStd{}, rawNullDocStd{},
		arenaDocStd{}, ptrReuseStd{}, byteSliceDocStd{},
		nullDocStd{}, nullLaxDocStd{}, pointListStd{}, scoreMapStd{},
		noCopyListStd{}, byteBlobStd{}, geoDocStd{}, pointRingStd{},
	}
	unmarshaler := reflect.TypeOf((*json.Unmarshaler)(nil)).Elem()
	stdlibOwned := map[reflect.Type]bool{
		reflect.TypeOf(json.RawMessage(nil)): true,
		reflect.TypeOf(time.Time{}):          true,
	}

	seen := map[reflect.Type]bool{}
	var walk func(t *testing.T, path string, ty reflect.Type)
	walk = func(t *testing.T, path string, ty reflect.Type) {
		if seen[ty] {
			return
		}
		seen[ty] = true
		if stdlibOwned[ty] {
			return
		}
		if ty.Implements(unmarshaler) || reflect.PointerTo(ty).Implements(unmarshaler) {
			t.Errorf("%s has type %s, which implements json.Unmarshaler: "+
				"encoding/json would delegate to lightning's decoder and the "+
				"differential would compare it against itself", path, ty)
			return
		}
		switch ty.Kind() {
		case reflect.Struct:
			for i := 0; i < ty.NumField(); i++ {
				walk(t, path+"."+ty.Field(i).Name, ty.Field(i).Type)
			}
		case reflect.Slice, reflect.Array, reflect.Pointer:
			walk(t, path+"[elem]", ty.Elem())
		case reflect.Map:
			walk(t, path+"[key]", ty.Key())
			walk(t, path+"[val]", ty.Elem())
		}
	}
	for _, tw := range twins {
		ty := reflect.TypeOf(tw)
		walk(t, ty.Name(), ty)
	}
}
