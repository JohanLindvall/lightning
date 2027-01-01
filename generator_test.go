// generator_test.go generates each case's schema into a throwaway module and compiles
// it. The generator's failure mode is exiting 0 after writing a package that does not
// build, which only the compiler catches.
//
// Schemas are raw string literals, so their struct tags are written as interpreted
// strings ("json:\"x\"").
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// probeEmpty is the default probe: the schemas declare package main, which needs a func
// main to build.
const probeEmpty = "package main\n\nfunc main() {}\n"

type genCase struct {
	name   string
	schema string
	// probe, when set, replaces the empty func main with a program whose stdout must
	// equal want. Compare with encoding/json only through a methodless twin (type
	// rootStd Root): json.Unmarshal into a *Root would call lightning.
	probe string
	want  string
	// wantErr, when set, is a substring of the generator's error; nothing is compiled.
	wantErr string
	// wantWarn and wantNoWarn are substrings that must and must not appear in the
	// generator's diagnostics.
	wantWarn   []string
	wantNoWarn []string
	// extra are files written beside data.go, which the generator reads for types but
	// does not generate for.
	extra map[string]string
	// wantMethods, when set, is the exact set of receivers the generated file declares
	// UnmarshalJSON on.
	wantMethods []string
	// vet runs go vet, which catches what compilation accepts, such as
	// self-assignments.
	vet bool
}

var genCases = []genCase{
	{
		// A directive on a type another root reaches makes it a root too, under its own
		// directives; the copy inside the reaching root keeps that root's.
		name: "a_directive_makes_a_reached_type_a_root_too",
		schema: `package main

type Root struct {
	Items []Item "json:\"items\""
}

//lightning:strict
type Item struct {
	ID int "json:\"id\""
}

type Plain struct {
	N int "json:\"n\""
}

type Holder struct {
	P Plain "json:\"p\""
}
`,
		probe: `package main

import (
	"errors"
	"fmt"

	"github.com/JohanLindvall/lightning/pkg/json"
)

func main() {
	var it Item
	err := it.UnmarshalJSON([]byte("{\"id\":1,\"x\":2}"))
	fmt.Println("alone:", errors.Is(err, json.ErrUnknownKey))
	var r Root
	err = r.UnmarshalJSON([]byte("{\"items\":[{\"id\":1,\"x\":2}]}"))
	fmt.Println("through the root:", err, r.Items[0].ID)
}
`,
		want: `alone: true
through the root: <nil> 1
`,
		wantMethods: []string{"Root", "Item", "Holder"},
		wantNoWarn:  []string{"no effect"},
	},
	{
		// The number option decodes numbers inside an any field, at every depth, as
		// json.Number, like a Decoder with UseNumber. Plain any fields still get
		// float64.
		name: "the_number_tag_option_keeps_numbers_as_written",
		schema: `package main

type Root struct {
	D any "json:\"d,number\""
	N any "json:\"n,number\""
	P any "json:\"p\""
	W int "json:\"w,number\""
}

type rootStd Root
`,
		probe: `package main

import (
	"bytes"
	"encoding/json"
	"fmt"
)

const doc = "{\"d\":0.95,\"n\":{\"a\":[10,1e400x]},\"p\":0.95,\"w\":7}"

func main() {
	var v Root
	err := v.UnmarshalJSON([]byte("{\"d\":0.95,\"n\":{\"a\":[10,12345678901234567890]},\"p\":0.95,\"w\":7}"))
	fmt.Printf("lightning %v %T %v %T %v %T %d\n", v.D, v.D, v.N, v.N.(map[string]any)["a"].([]any)[1], v.P, v.P, v.W)
	var s rootStd
	dec := json.NewDecoder(bytes.NewReader([]byte("{\"d\":0.95,\"n\":{\"a\":[10,12345678901234567890]},\"p\":0.95,\"w\":7}")))
	dec.UseNumber()
	if err := dec.Decode(&s); err != nil {
		panic(err)
	}
	fmt.Printf("stdlib    %v %T %v %T %d\n", s.D, s.D, s.N, s.N.(map[string]any)["a"].([]any)[1], s.W)
	fmt.Println("bad number:", err == nil, v.UnmarshalJSON([]byte(doc)) != nil)
}
`,
		want: `lightning 0.95 json.Number map[a:[10 12345678901234567890]] json.Number 0.95 float64 7
stdlib    0.95 json.Number map[a:[10 12345678901234567890]] json.Number 7
bad number: true true
`,
		wantWarn: []string{`json tag option "number" on field W is ignored`},
	},
	{
		// `type raw Rule` is how a hand-written UnmarshalJSON decodes its own fields
		// without recursing. A type defined over a struct, slice or map is a root with
		// that shape and its own directives, in any declaration order and through
		// chains, while the type it is defined over keeps its hand-written method.
		name: "a_type_defined_over_a_struct_is_a_root",
		schema: `package main

//lightning:strict
type ruleRaw Rule

type Rule struct {
	Name  string "json:\"name\""
	Inner Inner  "json:\"inner\""
	Level Level  "json:\"level\""
}

type Inner struct {
	A int "json:\"a\""
}

type Level string

//lightning:root
type chain ruleRaw

type Records []Inner

//lightning:root
type records2 Records

// twin stays a methodless twin: no directive, no method.
type twin Rule

type Root struct {
	R  Rule   "json:\"r\""
	Rs []Rule "json:\"rs\""
}

type rootStd Root

func (r *Rule) UnmarshalJSON(b []byte) error {
	var raw ruleRaw
	if err := raw.UnmarshalJSON(b); err != nil {
		return err
	}
	*r = Rule(raw)
	r.Name = "seen:" + r.Name
	return nil
}
`,
		probe: `package main

import (
	"encoding/json"
	"errors"
	"fmt"

	ljson "github.com/JohanLindvall/lightning/pkg/json"
)

const doc = "{\"r\":{\"name\":\"a\",\"inner\":{\"a\":1},\"level\":\"high\"},\"rs\":[{\"name\":\"b\",\"inner\":{\"a\":2},\"level\":\"low\"}]}"

func main() {
	var v Root
	if err := v.UnmarshalJSON([]byte(doc)); err != nil {
		panic(err)
	}
	var s rootStd
	if err := json.Unmarshal([]byte(doc), &s); err != nil {
		panic(err)
	}
	fmt.Printf("lightning %+v\nstdlib    %+v\n", v, s)
	var c chain
	fmt.Println("chain:", c.UnmarshalJSON([]byte("{\"name\":\"c\"}")), c.Name)
	var r2 records2
	fmt.Println("records2:", r2.UnmarshalJSON([]byte("[{\"a\":3}]")), r2)
	err := v.UnmarshalJSON([]byte("{\"r\":{\"name\":\"a\",\"bogus\":1}}"))
	fmt.Println("strict through the method:", errors.Is(err, ljson.ErrUnknownKey))
}
`,
		want: `lightning {R:{Name:seen:a Inner:{A:1} Level:high} Rs:[{Name:seen:b Inner:{A:2} Level:low}]}
stdlib    {R:{Name:seen:a Inner:{A:1} Level:high} Rs:[{Name:seen:b Inner:{A:2} Level:low}]}
chain: <nil> c
records2: <nil> [{3}]
strict through the method: true
`,
		wantMethods: []string{"Root", "ruleRaw", "chain", "Records", "records2"},
		wantWarn:    []string{"type Rule has its own UnmarshalJSON"},
		wantNoWarn:  []string{"twin", "rootStd"},
	},
	{
		// A type from another package is delegated to its own UnmarshalJSON in every
		// position. One without the method fails to compile.
		name: "a_type_from_another_package_is_delegated_to",
		schema: `package main

import "lightningprobe/sub"

type Root struct {
	F  sub.Filter            "json:\"f\""
	Fs []sub.Filter          "json:\"fs\""
	P  *sub.Filter           "json:\"p\""
	M  map[string]sub.Filter "json:\"m\""
	N  sub.Filter            "json:\"n\""
}

type rootStd Root
`,
		extra: map[string]string{
			"sub/sub.go": `package sub

import "strconv"

// Filter decodes a number as its Field's length, or null as -1.
type Filter struct{ N int }

func (f *Filter) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		f.N = -1
		return nil
	}
	n, err := strconv.Atoi(string(b))
	f.N = n
	return err
}
`,
		},
		probe: `package main

import (
	"encoding/json"
	"fmt"
)

const doc = "{\"f\":1,\"fs\":[2,3],\"p\":4,\"m\":{\"a\":5},\"n\":null}"

func main() {
	var v Root
	if err := v.UnmarshalJSON([]byte(doc)); err != nil {
		panic(err)
	}
	var s rootStd
	if err := json.Unmarshal([]byte(doc), &s); err != nil {
		panic(err)
	}
	fmt.Printf("lightning %v %v %v %v %v\n", v.F, v.Fs, *v.P, v.M, v.N)
	fmt.Printf("stdlib    %v %v %v %v %v\n", s.F, s.Fs, *s.P, s.M, s.N)
}
`,
		want: `lightning {1} [{2} {3}] {4} map[a:{5}] {-1}
stdlib    {1} [{2} {3}] {4} map[a:{5}] {-1}
`,
	},
	{
		// A type with its own UnmarshalJSON is delegated to in every position, null
		// included, and gets no generated method.
		name: "a_types_own_unmarshaljson_is_called",
		schema: `package main

type Root struct {
	L  Level            "json:\"l\""
	P  *Level           "json:\"p\""
	Ls []Level          "json:\"ls\""
	M  map[string]Level "json:\"m\""
	N  Level            "json:\"n\""
	S  Stamp            "json:\"s\""
}

type rootStd Root

// Own has its own UnmarshalJSON and is also declared here: no method is
// generated for it, and a field of it delegates.
type Own struct {
	V int "json:\"v\""
}

func (o *Own) UnmarshalJSON(b []byte) error { o.V = len(b); return nil }

type Holder struct {
	O Own "json:\"o\""
}
`,
		extra: map[string]string{
			"other.go": `package main

import (
	"encoding/json"
	"strconv"
)

// Level decodes a number or the word "high"; a null is "unset" (-1).
type Level struct{ N int }

func (l *Level) UnmarshalJSON(b []byte) error {
	switch string(b) {
	case "null":
		l.N = -1
		return nil
	case "\"high\"":
		l.N = 3
		return nil
	}
	n, err := strconv.Atoi(string(b))
	l.N = n
	return err
}

type Stamp struct{ S string }

func (s *Stamp) UnmarshalJSON(b []byte) error {
	var raw struct {
		At string "json:\"at\""
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	s.S = "@" + raw.At
	return nil
}
`,
		},
		probe: `package main

import (
	"encoding/json"
	"fmt"
)

const doc = "{\"l\":\"high\",\"p\":null,\"ls\":[1,\"high\"],\"m\":{\"a\":2},\"n\":null,\"s\":{\"at\":\"x\"}}"

func main() {
	var v Root
	if err := v.UnmarshalJSON([]byte(doc)); err != nil {
		panic(err)
	}
	var s rootStd
	if err := json.Unmarshal([]byte(doc), &s); err != nil {
		panic(err)
	}
	fmt.Printf("lightning %v %v %v %v %v %v\n", v.L, v.P == nil, v.Ls, v.M, v.N, v.S)
	fmt.Printf("stdlib    %v %v %v %v %v %v\n", s.L, s.P == nil, s.Ls, s.M, s.N, s.S)
	var h Holder
	fmt.Println("holder:", h.UnmarshalJSON([]byte("{\"o\":{\"v\":1}}")), h.O.V)
	err := v.UnmarshalJSON([]byte("{\"l\":\"nope\"}"))
	fmt.Println("error passes through:", err != nil)
}
`,
		want: `lightning {3} true [{1} {3}] map[a:{2}] {-1} {@x}
stdlib    {3} true [{1} {3}] map[a:{2}] {-1} {@x}
holder: <nil> 7
error passes through: true
`,
		wantMethods: []string{"Root", "Holder"},
		wantWarn:    []string{"type Own has its own UnmarshalJSON and is decoded through it; no method is generated"},
	},
	{
		// Strictness applies at every level the root reaches. A non-strict root sharing
		// the nested type still skips unknown keys.
		name: "strict_refuses_unknown_keys",
		schema: `package main

type Inner struct {
	A int "json:\"a\""
}

//lightning:strict
type Strict struct {
	Inner Inner  "json:\"inner\""
	Name  string "json:\"name\""
}

type Loose struct {
	Inner Inner "json:\"inner\""
}
`,
		probe: `package main

import (
	"errors"
	"fmt"

	"github.com/JohanLindvall/lightning/pkg/json"
)

func main() {
	var s Strict
	fmt.Println("known:", s.UnmarshalJSON([]byte("{\"name\":\"x\",\"inner\":{\"a\":1}}")), s.Name, s.Inner.A)
	err := s.UnmarshalJSON([]byte("{\"name\":\"x\",\"extra\":1}"))
	var uk *json.UnknownKeyError
	fmt.Println("root unknown:", errors.Is(err, json.ErrUnknownKey), errors.As(err, &uk), uk.Key, err)
	err = s.UnmarshalJSON([]byte("{\"inner\":{\"a\":1,\"b\":2}}"))
	fmt.Println("nested unknown:", errors.Is(err, json.ErrUnknownKey), errors.As(err, &uk), uk.Key)
	var l Loose
	fmt.Println("loose:", l.UnmarshalJSON([]byte("{\"inner\":{\"a\":1,\"b\":2},\"extra\":1}")), l.Inner.A)
}
`,
		want: `known: <nil> x 1
root unknown: true true extra json: unknown object key "extra"
nested unknown: true true b
loose: <nil> 1
`,
	},
	{
		// Map keys may be of any integer kind, or of a type defined over a string or an
		// integer, as in encoding/json.
		name: "integer_and_defined_map_keys",
		schema: `package main

type Sev string
type Bucket int32

type ByBucket map[Bucket]int64

type Root struct {
	Hist   map[int32]int64  "json:\"hist\""
	Small  map[uint8]string "json:\"small\""
	BySev  map[Sev]int      "json:\"bySev\""
	Named  ByBucket         "json:\"named\""
}

type rootStd Root
`,
		probe: `package main

import (
	"encoding/json"
	"fmt"
)

const doc = "{\"hist\":{\"37\":2,\"-1\":9},\"small\":{\"255\":\"x\"},\"bySev\":{\"high\":1},\"named\":{\"4\":5}}"

func main() {
	var v Root
	if err := v.UnmarshalJSON([]byte(doc)); err != nil {
		panic(err)
	}
	var s rootStd
	if err := json.Unmarshal([]byte(doc), &s); err != nil {
		panic(err)
	}
	fmt.Printf("lightning %v %v %v %v\n", v.Hist, v.Small, v.BySev, v.Named)
	fmt.Printf("stdlib    %v %v %v %v\n", s.Hist, s.Small, s.BySev, s.Named)
	var r ByBucket
	if err := r.UnmarshalJSON([]byte("{\"1\":2}")); err != nil {
		panic(err)
	}
	fmt.Printf("root %v\n", r)
	var bad Root
	err := bad.UnmarshalJSON([]byte("{\"hist\":{\"x\":1}}"))
	fmt.Printf("bad key: %v\n", err)
}
`,
		want: `lightning map[-1:9 37:2] map[255:x] map[high:1] map[4:5]
stdlib    map[-1:9 37:2] map[255:x] map[high:1] map[4:5]
root map[1:2]
bad key: json: invalid number
`,
	},
	{
		// omitzero, like omitempty, means nothing to a decoder and draws no warning.
		name: "the_stdlib_second_encode_only_option_is_accepted",
		schema: `package main

import "time"

type Root struct {
	At time.Time "json:\"at,omitzero\""
}
`,
		wantNoWarn: []string{"unrecognized json tag option"},
	},
	{
		// Sev is over a scalar that only a sibling declares, and is declared before the
		// type it goes through.
		name: "a_scalar_chain_into_a_sibling_resolves_in_any_order",
		schema: `package main

type Root struct {
	Sev Sev "json:\"sev\""
}

type Sev Level
type Level Base

type rootStd Root
`,
		extra: map[string]string{"other.go": "package main\n\ntype Base string\n"},
		probe: `package main

import "fmt"

func main() {
	var r Root
	fmt.Println(r.UnmarshalJSON([]byte("{\"sev\":\"high\"}")), r.Sev)
}
`,
		want: "<nil> high\n",
	},
	{
		// Types from the package's other files resolve as fields but get no method
		// here. The recursive Node crosses the file boundary and keeps its depth guard.
		name: "types_declared_in_sibling_files_resolve",
		schema: `package main

type Root struct {
	Items []Item          "json:\"items\""
	Sev   Sev             "json:\"sev\""
	Tags  Tags            "json:\"tags\""
	Index Index           "json:\"index\""
	Tree  *Node           "json:\"tree\""
	When  Stamp           "json:\"when\""
}

type rootStd Root
`,
		extra: map[string]string{
			"other.go": `package main

import "time"

//lightning:strict
type Item struct {
	ID int "json:\"id\""
}

type Sev Level
type Level string

type Tags []string

type Index map[string]Item

type Node struct {
	Children []*Node "json:\"c\""
}

type Stamp struct {
	At time.Time "json:\"at\""
}
`,
		},
		probe: `package main

import (
	"encoding/json"
	"fmt"
)

const doc = "{\"items\":[{\"id\":1},{\"id\":2}],\"sev\":\"high\",\"tags\":[\"a\",\"b\"],\"index\":{\"k\":{\"id\":3}},\"tree\":{\"c\":[{\"c\":[{\"c\":null}]}]},\"when\":{\"at\":\"2021-01-02T03:04:05Z\"}}"

func main() {
	var v Root
	if err := v.UnmarshalJSON([]byte(doc)); err != nil {
		panic(err)
	}
	var s rootStd
	if err := json.Unmarshal([]byte(doc), &s); err != nil {
		panic(err)
	}
	fmt.Printf("lightning %v %q %q %v %d %v\n", v.Items, v.Sev, v.Tags, v.Index, len(v.Tree.Children[0].Children), v.When.At)
	fmt.Printf("stdlib    %v %q %q %v %d %v\n", s.Items, s.Sev, s.Tags, s.Index, len(s.Tree.Children[0].Children), s.When.At)
}
`,
		want: `lightning [{1} {2}] "high" ["a" "b"] map[k:{3}] 1 2021-01-02 03:04:05 +0000 UTC
stdlib    [{1} {2}] "high" ["a" "b"] map[k:{3}] 1 2021-01-02 03:04:05 +0000 UTC
`,
		wantMethods: []string{"Root"},
		wantNoWarn:  []string{"no effect"},
	},
	{
		// A named slice or map field decodes like the bare type, null included.
		name: "a_named_slice_or_map_type_may_be_a_field",
		schema: `package main

type Item struct {
	ID int "json:\"id\""
}

type Items []Item
type ByID map[string]Item

type Root struct {
	Items Items   "json:\"items\""
	ByID  ByID    "json:\"byId\""
	P     *Items  "json:\"p\""
	N     Items   "json:\"n\""
}

type rootStd Root
`,
		probe: `package main

import (
	"encoding/json"
	"fmt"
)

const doc = "{\"items\":[{\"id\":1}],\"byId\":{\"a\":{\"id\":2}},\"p\":[{\"id\":3}],\"n\":null}"

func main() {
	var v Root
	if err := v.UnmarshalJSON([]byte(doc)); err != nil {
		panic(err)
	}
	var s rootStd
	if err := json.Unmarshal([]byte(doc), &s); err != nil {
		panic(err)
	}
	fmt.Printf("lightning %v %v %v %v\n", v.Items, v.ByID, *v.P, v.N == nil)
	fmt.Printf("stdlib    %v %v %v %v\n", s.Items, s.ByID, *s.P, s.N == nil)
}
`,
		want: `lightning [{1}] map[a:{2}] [{3}] true
stdlib    [{1}] map[a:{2}] [{3}] true
`,
	},
	{
		// A sibling that imports time or encoding/json under another alias cannot be
		// spelled in the generated file, so it is skipped whole with a warning.
		name: "a_sibling_with_another_import_alias_is_skipped",
		schema: `package main

import "time"

type Root struct {
	At   time.Time "json:\"at\""
	When Stamp     "json:\"when\""
}
`,
		extra: map[string]string{
			"other.go": `package main

import tm "time"

type Stamp struct {
	At tm.Time "json:\"at\""
}
`,
		},
		wantErr:  `unknown type "Stamp"`,
		wantWarn: []string{"other.go: its encoding/json or time import alias differs"},
	},
	{
		// A defined scalar type decodes as its underlying kind in every position a
		// scalar can take, and through chains in either declaration order.
		name: "defined_scalar_types_decode_as_their_kind",
		schema: `package main

type Chain Sev
type Sev string
type Level int32
type Ratio float64
type Flag bool

type Root struct {
	S  Sev              "json:\"s\""
	L  Level            "json:\"l\""
	R  Ratio            "json:\"r\""
	F  Flag             "json:\"f\""
	C  Chain            "json:\"c\""
	Ss []Sev            "json:\"ss\""
	M  map[string]Level "json:\"m\""
	P  *Sev             "json:\"p\""
	NC Sev              "json:\"nc,nocopy\""
	N  Sev              "json:\"n\""
}

type rootStd Root
`,
		probe: `package main

import (
	"encoding/json"
	"fmt"
)

const doc = "{\"s\":\"critical\",\"l\":7,\"r\":1.5,\"f\":true,\"c\":\"chained\",\"ss\":[\"a\",\"b\"],\"m\":{\"k\":3},\"p\":\"pointee\",\"nc\":\"esc\\\"aped\",\"n\":null}"

func main() {
	var v Root
	if err := v.UnmarshalJSON([]byte(doc)); err != nil {
		panic(err)
	}
	var s rootStd
	if err := json.Unmarshal([]byte(doc), &s); err != nil {
		panic(err)
	}
	fmt.Printf("lightning %q %d %v %v %q %q %v %q %q %q\n", v.S, v.L, v.R, v.F, v.C, v.Ss, v.M, *v.P, v.NC, v.N)
	fmt.Printf("stdlib    %q %d %v %v %q %q %v %q %q %q\n", s.S, s.L, s.R, s.F, s.C, s.Ss, s.M, *s.P, s.NC, s.N)
}
`,
		want: `lightning "critical" 7 1.5 true "chained" ["a" "b"] map[k:3] "pointee" "esc\"aped" ""
stdlib    "critical" 7 1.5 true "chained" ["a" "b"] map[k:3] "pointee" "esc\"aped" ""
`,
	},
	{
		// The directive has nothing to govern, but the type still resolves.
		name: "defined_scalar_type_directive_warns",
		schema: `package main

//lightning:compact
type Sev string

type Root struct {
	S Sev "json:\"s\""
}
`,
		wantWarn: []string{"a defined scalar type gets no UnmarshalJSON"},
	},
	{
		// The named decoder and the anonymous struct behind "item" want the same name.
		// The collision depends on field order; the next case has the other order.
		name: "named_and_anonymous_decoder_name_collision",
		schema: `package main

type Item struct {
	ID int "json:\"id\""
}

type Root struct {
	Item struct {
		Label string "json:\"label\""
	} "json:\"item\""
	Items []Item "json:\"items\""
}
`,
	},
	{
		name: "anonymous_before_named_decoder_name",
		schema: `package main

type Item struct {
	ID int "json:\"id\""
}

type Root struct {
	Items []Item "json:\"items\""
	Item  struct {
		Label string "json:\"label\""
	} "json:\"item\""
}
`,
	},
	{
		// Key literals appear in the generated text, so imports must not be decided by
		// scanning it.
		name: "json_key_literals_that_look_like_types",
		schema: `package main

type Root struct {
	A int "json:\"time.Time\""
	B int "json:\"json.Number\""
	C int "json:\"json.RawMessage\""
	D int "json:\"unsafe.Sizeof\""
}
`,
	},
	{
		// These types decode without emitting a qualified name, so importing their
		// packages would fail as unused.
		name: "imported_types_that_are_never_emitted",
		schema: `package main

import (
	"encoding/json"
	"time"
)

type Root struct {
	T  time.Time       "json:\"t\""
	R  json.RawMessage "json:\"r\""
	RN json.RawMessage "json:\"rn,nocopy\""
}
`,
	},
	{
		// The generated file must import encoding/json under the alias the schema uses.
		name: "aliased_encoding_json_import",
		schema: `package main

import ej "encoding/json"

type Root struct {
	N  ej.Number       "json:\"n\""
	R  ej.RawMessage   "json:\"r\""
	Rs []ej.RawMessage "json:\"rs\""
	Ns []ej.Number     "json:\"ns\""
	PN *ej.Number      "json:\"pn\""
	M  map[string]ej.RawMessage "json:\"m\""
}
`,
	},
	{
		name: "aliased_time_import",
		schema: `package main

import gotime "time"

type Root struct {
	T  gotime.Time            "json:\"t\""
	Ts []gotime.Time          "json:\"ts\""
	PT *gotime.Time           "json:\"pt\""
	M  map[string]gotime.Time "json:\"m\""
	L  gotime.Time            "json:\"l,lax\""
}
`,
	},
	{
		// A foreign type named RawMessage must be delegated to its own method, not
		// copied as raw bytes. The probe's method stamps what it was handed.
		name: "foreign_rawmessage_is_not_encoding_json",
		schema: `package main

import "lightningprobe/foreign"

type Root struct {
	R foreign.RawMessage "json:\"r\""
	V foreign.RawValue   "json:\"v\""
}
`,
		extra: map[string]string{
			"foreign/foreign.go": `package foreign

type RawMessage []byte

func (m *RawMessage) UnmarshalJSON(b []byte) error { *m = append([]byte("R:"), b...); return nil }

type RawValue struct{ S string }

func (v *RawValue) UnmarshalJSON(b []byte) error { v.S = "V:" + string(b); return nil }
`,
		},
		probe: `package main

import "fmt"

func main() {
	var v Root
	if err := v.UnmarshalJSON([]byte("{\"r\":{\"x\":1},\"v\":[1,2]}")); err != nil {
		panic(err)
	}
	fmt.Printf("%s %s\n", v.R, v.V.S)
}
`,
		want: "R:{\"x\":1} V:[1,2]\n",
	},
	{
		// A null RawMessage holds the bytes "null", also over a previous document's
		// value in a reused target.
		name: "raw_message_null_matches_stdlib",
		schema: `package main

import "encoding/json"

type Root struct {
	Raw   json.RawMessage "json:\"raw\""
	RawNC json.RawMessage "json:\"rawnc,nocopy\""
}

// rootStd is the methodless twin used for the stdlib comparison.
type rootStd Root
`,
		probe: `package main

import (
	"encoding/json"
	"fmt"
)

const (
	nullDoc = "{\"raw\":null,\"rawnc\":null}"
	keepDoc = "{\"raw\":{\"keep\":1},\"rawnc\":{\"keep\":1}}"
)

func main() {
	var v Root
	if err := v.UnmarshalJSON([]byte(nullDoc)); err != nil {
		panic(err)
	}
	var s rootStd
	if err := json.Unmarshal([]byte(nullDoc), &s); err != nil {
		panic(err)
	}
	fmt.Printf("fresh lightning=%q,%q stdlib=%q,%q\n", v.Raw, v.RawNC, s.Raw, s.RawNC)

	var v2 Root
	if err := v2.UnmarshalJSON([]byte(keepDoc)); err != nil {
		panic(err)
	}
	if err := v2.UnmarshalJSON([]byte(nullDoc)); err != nil {
		panic(err)
	}
	var s2 rootStd
	if err := json.Unmarshal([]byte(keepDoc), &s2); err != nil {
		panic(err)
	}
	if err := json.Unmarshal([]byte(nullDoc), &s2); err != nil {
		panic(err)
	}
	fmt.Printf("reuse lightning=%q,%q stdlib=%q,%q\n", v2.Raw, v2.RawNC, s2.Raw, s2.RawNC)
}
`,
		want: `fresh lightning="null","null" stdlib="null","null"
reuse lightning="null","null" stdlib="null","null"
`,
	},
	{
		// Unknown tag options warn rather than fail, since json tags may carry other
		// packages' options. omitempty is accepted in silence.
		name: "unknown_json_tag_options",
		schema: `package main

type Root struct {
	A string "json:\"a,nocpy\""
	B string "json:\"b,omitempty\""
	C int    "json:\"c,string\""
	D string "json:\"d,nocopy,lax\""
	E string "json:\"-\""
}
`,
		// The options lightning acts on or accepts must draw no diagnostic.
		wantWarn:   []string{`"nocpy"`, "field A", `"string"`, "field C"},
		wantNoWarn: []string{"omitempty", "field B", "field D", "field E"},
	},
	{
		// encoding/json does not use a tag name its tag rule rejects, while lightning
		// matches every name as written. The generator warns; it neither fails nor
		// adopts the stdlib's fallback, which would change the keys an existing decoder
		// answers to. The probe shows the divergence in both directions.
		//
		// '|' is a valid tag character, so alternate names draw no warning.
		name: "invalid_json_tag_names",
		schema: `package main

type Root struct {
	Q    int "json:\"a\\\"b\""
	BS   int "json:\"a\\\\b\""
	NL   int "json:\"a\\nb\""
	OK   int "json:\"ok.name-1/2\""
	Alt  int "json:\"alt|other\""
	Sp   int "json:\"with space\""
}

type rootStd Root
`,
		probe: `package main

import (
	"encoding/json"
	"fmt"
)

const (
	tagKeys   = "{\"a\\\"b\":1,\"a\\\\b\":2,\"a\\nb\":3}"
	fieldKeys = "{\"Q\":1,\"BS\":2,\"NL\":3}"
)

func main() {
	var v Root
	if err := v.UnmarshalJSON([]byte(tagKeys)); err != nil {
		panic(err)
	}
	var s rootStd
	if err := json.Unmarshal([]byte(tagKeys), &s); err != nil {
		panic(err)
	}
	fmt.Printf("tag keys:   lightning=%d,%d,%d stdlib=%d,%d,%d\n", v.Q, v.BS, v.NL, s.Q, s.BS, s.NL)

	var v2 Root
	if err := v2.UnmarshalJSON([]byte(fieldKeys)); err != nil {
		panic(err)
	}
	var s2 rootStd
	if err := json.Unmarshal([]byte(fieldKeys), &s2); err != nil {
		panic(err)
	}
	fmt.Printf("field keys: lightning=%d,%d,%d stdlib=%d,%d,%d\n", v2.Q, v2.BS, v2.NL, s2.Q, s2.BS, s2.NL)
}
`,
		want:       tagProbeWant(),
		wantWarn:   []string{"field Q", "field BS", "field NL", "encoding/json"},
		wantNoWarn: []string{"field OK", "field Alt", "field Sp"},
	},
	{
		// Without a reader option, only the foreign types the generator knows decode
		// when embedded; the next case covers those.
		name: "foreign_embedded_type_is_an_error",
		schema: `package main

import "strings"

type Root struct {
	strings.Builder
	A int "json:\"a\""
}
`,
		wantErr: "unsupported type strings.Builder",
	},
	{
		// The foreign types the generator knows decode as fields named after the type.
		// For where encoding/json differs, see conformance's
		// TestEmbeddedUnmarshalerDivergesFromStdlib.
		name: "known_selector_embeds_decode_as_named_fields",
		schema: `package main

import (
	"encoding/json"
	"time"
)

type Root struct {
	time.Time
	json.Number
	A int "json:\"a\""
}

type Raw struct {
	json.RawMessage
	B int "json:\"b\""
}
`,
		probe: `package main

import "fmt"

func main() {
	var v Root
	if err := v.UnmarshalJSON([]byte("{\"Time\":\"2021-01-02T03:04:05Z\",\"Number\":12,\"a\":7}")); err != nil {
		panic(err)
	}
	fmt.Printf("%s %s %d\n", v.Time.Format("2006-01-02"), v.Number, v.A)
	var r Raw
	if err := r.UnmarshalJSON([]byte("{\"RawMessage\":{\"z\":1},\"b\":8}")); err != nil {
		panic(err)
	}
	fmt.Printf("%s %d\n", r.RawMessage, r.B)
}
`,
		want: "2021-01-02 12 7\n{\"z\":1} 8\n",
	},
	{
		// A directive separated from its type by a blank line, or above the package
		// clause, has no effect and must be reported.
		name: "detached_directives",
		schema: `//lightning:destructive
package main

//lightning:arena

type Detached struct {
	Vals []float64 "json:\"vals\""
}

//lightning:compact
type Attached struct {
	X int "json:\"x\""
}
`,
		wantWarn:   []string{"//lightning:destructive", "//lightning:arena", "not attached to a type declaration"},
		wantNoWarn: []string{"//lightning:compact"},
	},
	{
		name: "detached_unknown_directive",
		schema: `package main

//lightning:arna

type Root struct {
	X int "json:\"x\""
}
`,
		wantWarn: []string{"//lightning:arna"},
	},
	{
		name: "unknown_directive_is_an_error",
		schema: `package main

//lightning:arna
type Root struct {
	X int "json:\"x\""
}
`,
		wantErr: "unknown directive //lightning:arna",
	},
	{
		name: "duplicate_json_name_is_an_error",
		schema: `package main

type Root struct {
	A int "json:\"x\""
	B int "json:\"x\""
}
`,
		wantErr: `json name "x" is mapped more than once`,
	},
	{
		// Every ordinary field shape in one type.
		name: "kitchen_sink",
		schema: `package main

import (
	"encoding/json"
	"time"
)

type Nested struct {
	Name  string "json:\"name\""
	Count int    "json:\"count\""
}

type Embedded struct {
	E1 string "json:\"e1\""
}

type PtrEmbedded struct {
	E2 string "json:\"e2\""
}

type Root struct {
	Embedded
	*PtrEmbedded

	Str  string  "json:\"str\""
	NC   string  "json:\"nc,nocopy\""
	Bool bool    "json:\"bool\""
	I8   int8    "json:\"i8\""
	U16  uint16  "json:\"u16\""
	F32  float32 "json:\"f32\""
	F64  float64 "json:\"f64\""

	Num  json.Number  "json:\"num\""
	PNum *json.Number "json:\"pnum\""

	Time    time.Time  "json:\"time\""
	TimeLax time.Time  "json:\"timeLax,lax\""
	PTime   *time.Time "json:\"ptime\""

	Raw   json.RawMessage "json:\"raw\""
	RawNC json.RawMessage "json:\"rawnc,nocopy\""

	Nested Nested "json:\"nested\""
	Anon   struct {
		X int       "json:\"x\""
		W time.Time "json:\"w\""
	} "json:\"anon\""

	Ints     []int             "json:\"ints\""
	Strs     []string          "json:\"strs\""
	Grid     [][]int           "json:\"grid\""
	Items    []Nested          "json:\"items\""
	PtrItems []*Nested         "json:\"ptrItems\""
	Times    []time.Time       "json:\"times\""
	Raws     []json.RawMessage "json:\"raws\""

	Arr  [3]int    "json:\"arr\""
	UArr [3]uint32 "json:\"uarr\""
	FArr [2]byte   "json:\"farr\""

	Bytes  []byte   "json:\"bytes\""
	Chunks [][]byte "json:\"chunks\""

	M  map[string]int    "json:\"m\""
	MN map[string]Nested "json:\"mn\""

	PI *int    "json:\"pi\""
	PN *Nested "json:\"pn\""

	Any  any   "json:\"any\""
	Anys []any "json:\"anys\""

	Alt      int    "json:\"status|EdgeStatus\""
	Ignored  int    "json:\"-\""
	Embed    Nested "json:\"embedded,unwrap\""
	LaxSkip  int    "json:\"laxSkip,lax\""
	LaxSlice []int  "json:\"laxSlice,lax\""
}

type PointList []struct {
	X int "json:\"x\""
}

type ScoreMap map[string]int

type ByteBlob []byte
`,
	},
	{
		// Each root reaches a shape its directive changes.
		name: "directives",
		schema: `package main

//lightning:compact
type CompactDoc struct {
	X    int      "json:\"x\""
	Strs []string "json:\"strs\""
}

//lightning:nocopy
type NoCopyMap map[string]string

//lightning:destructive
type DestructiveDoc struct {
	Name string   "json:\"name,nocopy\""
	Tags []string "json:\"tags,nocopy\""
}

//lightning:arena
type ArenaDoc struct {
	Pos []float64 "json:\"pos\""
	Rot []int32   "json:\"rot\""
	Kid *ArenaDoc "json:\"kid\""
}
`,
		wantNoWarn: []string{"no effect"},
	},
	{
		// The decoders thread the depth counter, so every signature and call site must
		// agree.
		name: "recursive_types",
		schema: `package main

type Tree struct {
	Name string  "json:\"name\""
	Kids []*Tree "json:\"kids\""
}

type RingRoot struct {
	Start *Ring1 "json:\"start\""
}

type Ring1 struct {
	Name string "json:\"name\""
	Next *Ring2 "json:\"next\""
}

type Ring2 struct {
	Count int    "json:\"count\""
	Back  *Ring1 "json:\"back\""
}
`,
	},
	{
		// Cycles through no struct, where the container decoders count the levels
		// (elemCountsLevel). The guard must work with every variant a root can select:
		// arena, compact, destructive, strict, and a lax field's wrapper.
		name: "named_container_cycles_in_every_variant",
		schema: `package main

type List []List

type Pairs [][2]Pairs

//lightning:compact
type CMap map[string]CMap

//lightning:arena
type AHolder struct {
	L AList     "json:\"l\""
	V []float64 "json:\"v\""
}

type AList []AList

//lightning:destructive
type DHolder struct {
	L DList  "json:\"l\""
	S string "json:\"s,nocopy\""
}

type DList []DList

//lightning:strict
type SHolder struct {
	M SMap "json:\"m,lax\""
}

type SMap map[string]SMap
`,
		probe: `package main

import (
	"errors"
	"fmt"
	"strings"

	"github.com/JohanLindvall/lightning/pkg/unstable"
)

func main() {
	const n = 100000
	arrays := func(n int) []byte { return []byte(strings.Repeat("[", n) + strings.Repeat("]", n)) }
	objects := func(n int) []byte {
		return []byte(strings.Repeat("{\"k\":", n-1) + "{}" + strings.Repeat("}", n-1))
	}
	field := func(key string, v []byte) []byte {
		return append(append([]byte("{\""+key+"\":"), v...), '}')
	}
	report := func(name string, err error) { fmt.Println(name, errors.Is(err, unstable.ErrMaxDepth)) }

	var l List
	report("List", l.UnmarshalJSON(arrays(n)))
	var p Pairs
	report("Pairs", p.UnmarshalJSON([]byte(strings.Repeat("[[", n)+"[]"+strings.Repeat(",[]]]", n))))
	var c CMap
	report("CMap", c.UnmarshalJSON(objects(n)))
	var a AHolder
	report("AHolder", a.UnmarshalJSON(field("l", arrays(n))))
	var d DHolder
	report("DHolder", d.UnmarshalJSON(field("l", arrays(n))))
	var s SHolder
	report("SHolder", s.UnmarshalJSON(field("m", objects(n))))
}
`,
		want: "List true\nPairs true\nCMap true\nAHolder true\nDHolder true\nSHolder true\n",
	},
	{
		// A generic type is skipped with a warning. It is the only type here, so the
		// "no top-level types" error confirms the skip.
		name: "generic_struct_root_is_skipped",
		schema: `package main

type Root[T any] struct {
	A int "json:\"a\""
}
`,
		wantErr:  "no top-level struct, slice or map types found",
		wantWarn: []string{"generic type Root", "type parameters"},
	},
	{
		name: "generic_slice_root_is_skipped",
		schema: `package main

type Root[T any] []int
`,
		wantErr:  "no top-level struct, slice or map types found",
		wantWarn: []string{"generic type Root", "type parameters"},
	},
	{
		// An alias is skipped with a warning: it cannot be given a method.
		name: "alias_to_struct_root_is_skipped",
		schema: `package main

type Root = struct {
	A int "json:\"a\""
}
`,
		wantErr:  "no top-level struct, slice or map types found",
		wantWarn: []string{"type alias Root", "defined type"},
	},
	{
		name: "alias_to_slice_root_is_skipped",
		schema: `package main

type Root = []int
`,
		wantErr:  "no top-level struct, slice or map types found",
		wantWarn: []string{"type alias Root", "defined type"},
	},
	{
		// The skips are per declaration, not per file.
		name: "generic_and_alias_beside_a_real_root",
		schema: `package main

type Pair[T any] struct {
	A T "json:\"a\""
}

type Legacy = Root

type Root struct {
	A int "json:\"a\""
}
`,
		wantWarn: []string{"generic type Pair", "type alias Legacy"},
	},
	{
		// An alias gets no method but must still resolve as a field type.
		name: "alias_to_struct_still_decodes_as_a_field",
		schema: `package main

type Legacy = struct {
	A int "json:\"a\""
}

type Root struct {
	L  Legacy   "json:\"l\""
	Ls []Legacy "json:\"ls\""
}
`,
		probe: `package main

import "fmt"

func main() {
	var v Root
	if err := v.UnmarshalJSON([]byte("{\"l\":{\"a\":1},\"ls\":[{\"a\":2},{\"a\":3}]}")); err != nil {
		panic(err)
	}
	fmt.Printf("%d %d %d\n", v.L.A, v.Ls[0].A, v.Ls[1].A)
}
`,
		want:     "1 2 3\n",
		wantWarn: []string{"type alias Legacy"},
	},
	{
		// An any cannot be assigned to an interface with methods. interface{ any } has
		// none and is accepted; see the next case.
		name: "interface_with_method_is_rejected",
		schema: `package main

type Root struct {
	E interface{ Foo() } "json:\"e\""
}
`,
		wantErr: "unsupported type interface{ Foo() } for v.E",
	},
	{
		name: "interface_with_embedded_name_is_rejected",
		schema: `package main

type Root struct {
	E interface{ error } "json:\"e\""
}
`,
		wantErr: "unsupported type interface{ error } for v.E",
	},
	{
		// The spellings of any, in every position an interface can be reached through.
		name: "empty_interface_spellings_decode",
		schema: `package main

type Root struct {
	A any                       "json:\"a\""
	B interface{}               "json:\"b\""
	C interface{ any }          "json:\"c\""
	D interface{ interface{} }  "json:\"d\""
	S []interface{}             "json:\"s\""
	M map[string]interface{}    "json:\"m\""
	P *interface{}              "json:\"p\""
	L interface{}               "json:\"l,lax\""
}
`,
		probe: `package main

import "fmt"

const doc = "{\"a\":1,\"b\":\"x\",\"c\":true,\"d\":null,\"s\":[1,2],\"m\":{\"k\":3},\"p\":4,\"l\":[5]}"

func main() {
	var v Root
	if err := v.UnmarshalJSON([]byte(doc)); err != nil {
		panic(err)
	}
	fmt.Printf("%v %v %v %v %v %v %v %v\n", v.A, v.B, v.C, v.D, v.S, v.M, *v.P, v.L)
}
`,
		want: "1 x true <nil> [1 2] map[k:3] 4 [5]\n",
	},
	{
		// The generated decoders' parameters and locals would capture a type of the
		// same name, so such names are rejected.
		name: "schema_type_named_like_a_generated_local",
		schema: `package main

type data struct {
	X int "json:\"x\""
}

type Root struct {
	Items []data "json:\"items\""
	P     *data  "json:\"p\""
}
`,
		wantErr: `type name "data" collides with an identifier used by the generated code`,
	},
	{
		// Rejected even though this schema would compile: the reserved set depends on
		// the name alone.
		name: "schema_type_named_data_alone",
		schema: `package main

type data struct {
	X int "json:\"x\""
}
`,
		wantErr: `type name "data" collides with an identifier used by the generated code`,
	},
	{
		// A package-level `unstable` cannot coexist with the import.
		name: "schema_type_named_like_the_scanner_import",
		schema: `package main

type unstable struct {
	X int "json:\"x\""
}

type Root struct {
	U unstable "json:\"u\""
}
`,
		wantErr: `type name "unstable" collides with an identifier used by the generated code`,
	},
	{
		// A package-level `max` shadows the builtin in the capacity hint of a slice
		// that is not presized. The element nests a slice so that slicePresize declines
		// to count it.
		name: "schema_type_named_like_a_builtin",
		schema: `package main

type max struct {
	Xs []int "json:\"xs\""
}

type Root struct {
	Items []max "json:\"items\""
}
`,
		wantErr: `type name "max" collides with an identifier used by the generated code`,
	},
	{
		// Each member is referenced by the other, so neither is an entry type by
		// itself. Every member of a cycle that no emitted type reaches gets a method,
		// whatever else is in the file.
		name: "mutually_recursive_pair_beside_another_type",
		schema: `package main

type Other struct {
	X int "json:\"x\""
}

type MutA struct {
	Name string "json:\"name\""
	B    *MutB  "json:\"b\""
}

type MutB struct {
	Count int   "json:\"count\""
	A     *MutA "json:\"a\""
}
`,
		probe: `package main

import (
	"errors"
	"fmt"
	"strings"

	"github.com/JohanLindvall/lightning/pkg/unstable"
)

func main() {
	var o Other
	if err := o.UnmarshalJSON([]byte("{\"x\":7}")); err != nil {
		panic(err)
	}
	var v MutA
	if err := v.UnmarshalJSON([]byte("{\"name\":\"a\",\"b\":{\"count\":2,\"a\":{\"name\":\"deep\"}}}")); err != nil {
		panic(err)
	}
	// Both cycle members are decodable, not just the one declared first.
	var w MutB
	if err := w.UnmarshalJSON([]byte("{\"count\":5,\"a\":{\"name\":\"z\"}}")); err != nil {
		panic(err)
	}
	fmt.Printf("%d %s %d %s %d %s\n", o.X, v.Name, v.B.Count, v.B.A.Name, w.Count, w.A.Name)

	// The cycle is depth-bounded, not a stack overflow. The nesting has to
	// alternate b/a to keep descending — a repeated "b" would be an unknown key
	// inside MutB and get skipped, never recursing.
	n := unstable.MaxDepth/2 + 10
	deep := strings.Repeat("{\"b\":{\"a\":", n) + "null" + strings.Repeat("}}", n)
	var d MutA
	fmt.Println(errors.Is(d.UnmarshalJSON([]byte(deep)), unstable.ErrMaxDepth))
}
`,
		want: "7 a 2 deep 5 z\ntrue\n",
	},
	{
		// A cycle with nothing else in the file.
		name: "mutually_recursive_pair_alone",
		schema: `package main

type MutA struct {
	Name string "json:\"name\""
	B    *MutB  "json:\"b\""
}

type MutB struct {
	Count int   "json:\"count\""
	A     *MutA "json:\"a\""
}
`,
		probe: `package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	var v MutA
	if err := v.UnmarshalJSON([]byte("{\"name\":\"a\",\"b\":{\"count\":2}}")); err != nil {
		panic(err)
	}
	_, aHas := any(&MutA{}).(json.Unmarshaler)
	_, bHas := any(&MutB{}).(json.Unmarshaler)
	fmt.Printf("%s %d %v %v\n", v.Name, v.B.Count, aHas, bHas)
}
`,
		want: "a 2 true true\n",
	},
	{
		// Leaf is reachable from the cycle but does not reach back, so it is outside
		// the component and gets no method.
		name: "type_below_a_cycle_stays_nested",
		schema: `package main

type CycA struct {
	B    *CycB "json:\"b\""
	Leaf Leaf  "json:\"leaf\""
}

type CycB struct {
	A *CycA "json:\"a\""
}

type Leaf struct {
	N int "json:\"n\""
}
`,
		probe: `package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	var v CycA
	if err := v.UnmarshalJSON([]byte("{\"leaf\":{\"n\":3},\"b\":{\"a\":{\"leaf\":{\"n\":4}}}}")); err != nil {
		panic(err)
	}
	// Both cycle members get the method; Leaf keeps an internal decoder, which
	// is what preserves the reflection baselines — a json.Unmarshaler on it
	// would make encoding/json delegate to lightning and compare it with
	// itself.
	_, aHas := any(&CycA{}).(json.Unmarshaler)
	_, bHas := any(&CycB{}).(json.Unmarshaler)
	_, leafHas := any(&Leaf{}).(json.Unmarshaler)
	fmt.Printf("%d %d %v %v %v\n", v.Leaf.N, v.B.A.Leaf.N, aHas, bHas, leafHas)
}
`,
		want: "3 4 true true false\n",
	},
	{
		// The previous case with Leaf declared first: the result must not depend on
		// declaration order.
		name: "type_below_a_cycle_stays_nested_declared_first",
		schema: `package main

type Leaf struct {
	N int "json:\"n\""
}

type CycA struct {
	B    *CycB "json:\"b\""
	Leaf Leaf  "json:\"leaf\""
}

type CycB struct {
	A *CycA "json:\"a\""
}
`,
		probe: `package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	var v CycA
	if err := v.UnmarshalJSON([]byte("{\"leaf\":{\"n\":3},\"b\":{\"a\":{\"leaf\":{\"n\":4}}}}")); err != nil {
		panic(err)
	}
	_, aHas := any(&CycA{}).(json.Unmarshaler)
	_, bHas := any(&CycB{}).(json.Unmarshaler)
	_, leafHas := any(&Leaf{}).(json.Unmarshaler)
	fmt.Printf("%d %d %v %v %v\n", v.Leaf.N, v.B.A.Leaf.N, aHas, bHas, leafHas)
}
`,
		want: "3 4 true true false\n",
	},
	{
		name: "three_member_cycle",
		schema: `package main

type CycA struct {
	N int   "json:\"n\""
	B *CycB "json:\"b\""
}

type CycB struct {
	N int   "json:\"n\""
	C *CycC "json:\"c\""
}

type CycC struct {
	N int   "json:\"n\""
	A *CycA "json:\"a\""
}
`,
		probe: `package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	var v CycB
	if err := v.UnmarshalJSON([]byte("{\"n\":1,\"c\":{\"n\":2,\"a\":{\"n\":3}}}")); err != nil {
		panic(err)
	}
	_, a := any(&CycA{}).(json.Unmarshaler)
	_, b := any(&CycB{}).(json.Unmarshaler)
	_, c := any(&CycC{}).(json.Unmarshaler)
	fmt.Printf("%d %d %d %v %v %v\n", v.N, v.C.N, v.C.A.N, a, b, c)
}
`,
		want: "1 2 3 true true true\n",
	},
	{
		// Promoting one cycle must leave the other still to be found.
		name: "two_disjoint_cycles",
		schema: `package main

type OneA struct {
	B *OneB "json:\"b\""
}

type OneB struct {
	A *OneA "json:\"a\""
}

type TwoA struct {
	B *TwoB "json:\"b\""
}

type TwoB struct {
	A *TwoA "json:\"a\""
}
`,
		probe: `package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	var v TwoB
	if err := v.UnmarshalJSON([]byte("{\"a\":{\"b\":{}}}")); err != nil {
		panic(err)
	}
	_, a1 := any(&OneA{}).(json.Unmarshaler)
	_, b1 := any(&OneB{}).(json.Unmarshaler)
	_, a2 := any(&TwoA{}).(json.Unmarshaler)
	_, b2 := any(&TwoB{}).(json.Unmarshaler)
	fmt.Printf("%v %v %v %v %v\n", v.A.B != nil, a1, b1, a2, b2)
}
`,
		want: "true true true true true\n",
	},
	{
		// Avoids documented differences from encoding/json: an empty array yields a nil
		// slice, and key matching is case-sensitive.
		name: "stdlib_parity_decode",
		schema: `package main

import "encoding/json"

type Nested struct {
	Name  string "json:\"name\""
	Count int    "json:\"count\""
}

type Root struct {
	Str    string          "json:\"str\""
	I      int             "json:\"i\""
	F      float64         "json:\"f\""
	B      bool            "json:\"b\""
	Num    json.Number     "json:\"num\""
	Raw    json.RawMessage "json:\"raw\""
	Nested Nested          "json:\"nested\""
	Items  []Nested        "json:\"items\""
	Ints   []int           "json:\"ints\""
	Arr    [3]int          "json:\"arr\""
	Bytes  []byte          "json:\"bytes\""
	M      map[string]int  "json:\"m\""
	PI     *int            "json:\"pi\""
	PN     *Nested         "json:\"pn\""
	Any    any             "json:\"any\""
	Absent string          "json:\"absent\""
	Null   *Nested         "json:\"null\""
}

type rootStd Root
`,
		probe: `package main

import (
	"encoding/json"
	"fmt"
	"reflect"
)

const doc = "{\"str\":\"hi \\u00e9\",\"i\":-7,\"f\":1.5,\"b\":true,\"num\":12.25," +
	"\"raw\":{\"a\":[1,2]},\"nested\":{\"name\":\"n\",\"count\":2}," +
	"\"items\":[{\"name\":\"a\",\"count\":1},{\"name\":\"b\",\"count\":2}]," +
	"\"ints\":[1,2,3],\"arr\":[4,5],\"bytes\":\"aGk=\",\"m\":{\"k\":9}," +
	"\"pi\":11,\"pn\":{\"name\":\"p\",\"count\":3}," +
	"\"any\":{\"x\":[1,\"s\",true,null]},\"null\":null,\"extra\":{\"skipped\":[1]}}"

func main() {
	var v Root
	if err := v.UnmarshalJSON([]byte(doc)); err != nil {
		panic(err)
	}
	var s rootStd
	if err := json.Unmarshal([]byte(doc), &s); err != nil {
		panic(err)
	}
	if !reflect.DeepEqual(v, Root(s)) {
		fmt.Printf("MISMATCH\nlightning %+v\nstdlib    %+v\n", v, Root(s))
		return
	}
	fmt.Println("equal")
}
`,
		want: "equal\n",
	},
}

// tagProbeStd mirrors the Root of invalid_json_tag_names for the names whose treatment
// depends on the toolchain, so the stdlib's answer is computed at run time: through Go
// 1.26 it discards an invalid tag and uses the field name; Go 1.27 ignores a field
// whose name holds a quote or backslash, and accepts the newline name as written.
type tagProbeStd struct {
	Q  int `json:"a\"b"` //nolint:staticcheck // deliberately a name encoding/json's tag rule rejects
	BS int `json:"a\\b"` //nolint:staticcheck // deliberately a name encoding/json's tag rule rejects
	NL int `json:"a\nb"`
}

func tagProbeWant() string {
	var s, s2 tagProbeStd
	_ = json.Unmarshal([]byte("{\"a\\\"b\":1,\"a\\\\b\":2,\"a\\nb\":3}"), &s)
	_ = json.Unmarshal([]byte("{\"Q\":1,\"BS\":2,\"NL\":3}"), &s2)
	if s.Q == 1 && s.BS == 2 && s.NL == 3 {
		return "premise broken: encoding/json now matches every invalid tag name as written; the divergence has closed\n"
	}
	return fmt.Sprintf("tag keys:   lightning=1,2,3 stdlib=%d,%d,%d\nfield keys: lightning=0,0,0 stdlib=%d,%d,%d\n",
		s.Q, s.BS, s.NL, s2.Q, s2.BS, s2.NL)
}

func TestGenerate(t *testing.T) {
	t.Parallel()

	repo, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	goMod := probeGoMod(t, repo)
	goSum, err := os.ReadFile(filepath.Join(repo, "go.sum"))
	if err != nil {
		t.Fatal(err)
	}

	for _, c := range append(slices.Clone(genCases), genOverrideCases...) {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			probe := c.probe
			if probe == "" {
				probe = probeEmpty
			}
			writeFile(t, dir, "go.mod", goMod)
			writeFile(t, dir, "go.sum", string(goSum))
			writeFile(t, dir, "data.go", c.schema)
			writeFile(t, dir, "probe.go", probe)
			for name, src := range c.extra {
				writeFile(t, dir, name, src)
			}

			var warn bytes.Buffer
			err := generateTo(filepath.Join(dir, "data.go"), &warn)
			warnings := warn.String()
			t.Logf("generator diagnostics:\n%s", warnings)

			switch {
			case c.wantErr == "" && err != nil:
				t.Fatalf("generate: %v", err)
			case c.wantErr != "" && err == nil:
				t.Fatalf("generate succeeded; want error containing %q", c.wantErr)
			case c.wantErr != "" && !strings.Contains(err.Error(), c.wantErr):
				t.Fatalf("generate error = %v; want it to contain %q", err, c.wantErr)
			}
			for _, w := range c.wantWarn {
				if !strings.Contains(warnings, w) {
					t.Errorf("diagnostics missing %q; got:\n%s", w, warnings)
				}
			}
			for _, w := range c.wantNoWarn {
				if strings.Contains(warnings, w) {
					t.Errorf("diagnostics contain %q but should not; got:\n%s", w, warnings)
				}
			}
			if c.wantErr != "" {
				return
			}
			if c.wantMethods != nil {
				var got []string
				for _, m := range unmarshalerRe.FindAllStringSubmatch(readFile(t, dir, "data_unmarshal.go"), -1) {
					got = append(got, m[1])
				}
				slices.Sort(got)
				want := slices.Clone(c.wantMethods)
				slices.Sort(want)
				if !slices.Equal(got, want) {
					t.Errorf("UnmarshalJSON receivers %v, want %v", got, want)
				}
			}

			if c.vet {
				if out, err := goTool(dir, "vet", "./..."); err != nil {
					t.Fatalf("generated package fails go vet: %v\n%s", err, out)
				}
			}
			if c.probe == "" {
				if out, err := goTool(dir, "build", "-o", os.DevNull, "."); err != nil {
					t.Fatalf("generated package does not compile: %v\n%s\n--- generated ---\n%s",
						err, out, readFile(t, dir, "data_unmarshal.go"))
				}
				return
			}
			out, err := goTool(dir, "run", ".")
			if err != nil {
				t.Fatalf("go run: %v\n%s\n--- generated ---\n%s",
					err, out, readFile(t, dir, "data_unmarshal.go"))
			}
			if out != c.want {
				t.Errorf("probe output:\n%s\nwant:\n%s", out, c.want)
			}
		})
	}
}

// TestOnlyRecursiveDecodersTakeDepth checks that the nesting limit costs nothing where it
// cannot apply: only the decoders of types on a reference cycle, or leading to one, carry
// a depth parameter.
func TestOnlyRecursiveDecodersTakeDepth(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeFile(t, dir, "data.go", `package main

type Leaf struct {
	N int "json:\"n\""
}

type Flat struct {
	Leaves []Leaf          "json:\"leaves\""
	ByName map[string]Leaf "json:\"byName\""
}

type Node struct {
	Leaf Leaf    "json:\"leaf\""
	Kids []*Node "json:\"kids\""
}

type Holder struct {
	Root Node "json:\"root\""
	Flat Flat "json:\"flat\""
}
`)
	var warn bytes.Buffer
	if err := generateTo(filepath.Join(dir, "data.go"), &warn); err != nil {
		t.Fatalf("generate: %v", err)
	}
	got := map[string]bool{}
	for _, m := range decoderRe.FindAllStringSubmatch(readFile(t, dir, "data_unmarshal.go"), -1) {
		got[m[1]] = strings.Contains(m[2], "depth int")
	}
	want := map[string]bool{
		"Leaf": false, "Leaves": false, "ByNameMap": false, "Flat": false,
		"Node": true, "PtrNodeSlice": true, "Holder": true,
	}
	if !maps.Equal(got, want) {
		t.Errorf("decoders taking a depth = %v, want %v", got, want)
	}
}

// decoderRe finds the generated decoders, named without their prefix, and their parameters.
var decoderRe = regexp.MustCompile(`(?m)^func lightning\w*?decode(\w+)\((.*?)\) \(`)

// unmarshalerRe finds the types given an UnmarshalJSON, which shows what entryTypes
// decided.
var unmarshalerRe = regexp.MustCompile(`func \(v \*(\w+)\) UnmarshalJSON`)

// TestEntryTypesOrderIndependent checks that which types get an UnmarshalJSON does not
// depend on declaration order, which the table above cannot see because each case fixes
// one. It only generates: compiling every permutation would be slow.
func TestEntryTypesOrderIndependent(t *testing.T) {
	t.Parallel()

	cycleA := `type CycA struct {
	B *CycB "json:\"b\""
}`
	cycleB := `type CycB struct {
	A    *CycA "json:\"a\""
	Leaf *Leaf "json:\"leaf\""
}`
	leaf := `type Leaf struct {
	N int "json:\"n\""
}`
	oneA := `type OneA struct {
	B *OneB "json:\"b\""
}`
	oneB := `type OneB struct {
	A    *OneA "json:\"a\""
	Hang *Hang "json:\"hang\""
}`
	twoA := `type TwoA struct {
	B *TwoB "json:\"b\""
}`
	twoB := `type TwoB struct {
	A *TwoA "json:\"a\""
}`
	hang := `type Hang struct {
	N int "json:\"n\""
}`

	cases := []struct {
		name  string
		decls []string
		// want omits Leaf and Hang, which are reachable from a cycle but do not reach
		// back into it.
		want []string
	}{
		{
			name:  "cycle_with_hanging_record",
			decls: []string{cycleA, cycleB, leaf},
			want:  []string{"CycA", "CycB"},
		},
		{
			name:  "two_disjoint_cycles_with_hanging_record",
			decls: []string{oneA, oneB, twoA, twoB, hang},
			want:  []string{"OneA", "OneB", "TwoA", "TwoB"},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			perms := permutations(c.decls)
			for _, perm := range perms {
				schema := "package main\n\n" + strings.Join(perm, "\n\n") + "\n"
				writeFile(t, dir, "data.go", schema)
				var warn bytes.Buffer
				if err := generateTo(filepath.Join(dir, "data.go"), &warn); err != nil {
					t.Fatalf("generate: %v\n--- schema ---\n%s", err, schema)
				}
				var got []string
				for _, m := range unmarshalerRe.FindAllStringSubmatch(readFile(t, dir, "data_unmarshal.go"), -1) {
					got = append(got, m[1])
				}
				slices.Sort(got)
				if !slices.Equal(got, c.want) {
					t.Fatalf("declaration order changed which types get UnmarshalJSON:\ngot  %v\nwant %v\n--- schema ---\n%s",
						got, c.want, schema)
				}
			}
			t.Logf("%d declaration orders, all yielding %v", len(perms), c.want)
		})
	}
}

// permutations returns every ordering of in, so keep in small.
func permutations(in []string) [][]string {
	if len(in) <= 1 {
		return [][]string{slices.Clone(in)}
	}
	var out [][]string
	for i := range in {
		rest := make([]string, 0, len(in)-1)
		rest = append(rest, in[:i]...)
		rest = append(rest, in[i+1:]...)
		for _, p := range permutations(rest) {
			out = append(out, append([]string{in[i]}, p...))
		}
	}
	return out
}

// probeGoMod derives the throwaway module's go.mod from the repo's, replacing lightning
// with this working tree. It keeps the repo's requirements because module-graph pruning
// makes the probe declare pkg/unstable's dependencies itself.
func probeGoMod(t *testing.T, repo string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(repo, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "module ") {
			out.WriteString("module lightningprobe\n")
			continue
		}
		out.WriteString(line)
		out.WriteByte('\n')
	}
	fmt.Fprintf(&out, "\nrequire %s v0.0.0\n\nreplace %s => %s\n", lightningMod, lightningMod, repo)
	return out.String()
}

const lightningMod = "github.com/JohanLindvall/lightning"

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, dir, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return "<" + err.Error() + ">"
	}
	return string(b)
}

// goTool runs the go command in dir with the network off. Everything the probe needs is
// in the working tree or the module cache, so a fetch would mean the probe module is
// wrong.
func goTool(dir string, args ...string) (string, error) {
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod", "GOPROXY=off")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err != nil {
		return stdout.String() + stderr.String(), err
	}
	return stdout.String(), nil
}

// TestExampleDecoderIsCurrent checks the committed example/event_unmarshal.go against
// the generator. It is committed because pkg.go.dev, which runs the example, cannot
// generate it.
//
// The copy keeps the module path, directory and input name go generate sees, since the
// header and function names depend on them.
func TestExampleDecoderIsCurrent(t *testing.T) {
	goMod, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(filepath.Join("example", "event.go"))
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join("example", "event_unmarshal.go"))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	dir := filepath.Join(root, "example")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), goMod, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "event.go"), src, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	if err := generateTo("event.go", io.Discard); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("event_unmarshal.go")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("example/event_unmarshal.go no longer matches the generator's output; regenerate it with: cd example && go generate")
	}
}
