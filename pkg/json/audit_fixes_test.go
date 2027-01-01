package json

import (
	"bytes"
	stdjson "encoding/json"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

// TestCheckedRejectsUnsafeKeys covers the key gate of the checked edit wrappers. A created
// key is written raw between quotes, so one that closes its own string can splice members
// into the document, and the result is well-formed JSON that Valid accepts.
func TestCheckedRejectsUnsafeKeys(t *testing.T) {
	in := []byte(`{"user":"alice","role":"guest"}`)
	const inject = `x":1,"role` // closes the key string and opens a balanced member

	unsafeKeys := []struct {
		name string
		key  string
	}{
		{"injection", inject},
		{"quote", `a"b`},
		{"backslash", `a\b`},
		{"control_byte", "a\x01b"},
		{"newline", "a\nb"},
	}

	for _, uk := range unsafeKeys {
		t.Run("Set/"+uk.name, func(t *testing.T) {
			res, err := SetChecked(in, nil, []byte(`"admin"`), []string{uk.key})
			if !errors.Is(err, ErrUnsafeKey) {
				t.Fatalf("SetChecked(key=%q) = %q, %v; want ErrUnsafeKey", uk.key, res, err)
			}
			if res != nil {
				t.Errorf("SetChecked(key=%q) returned %q with err %v, want nil bytes", uk.key, res, err)
			}
		})
		t.Run("SetMany/"+uk.name, func(t *testing.T) {
			res, err := SetManyChecked(in, nil, [][]byte{[]byte(`"admin"`)}, []string{uk.key})
			if !errors.Is(err, ErrUnsafeKey) {
				t.Fatalf("SetManyChecked(key=%q) = %q, %v; want ErrUnsafeKey", uk.key, res, err)
			}
		})
		t.Run("SetPaths/leaf/"+uk.name, func(t *testing.T) {
			res, err := SetPathsChecked(in, nil, [][]byte{[]byte(`"admin"`)}, [][]string{{uk.key}})
			if !errors.Is(err, ErrUnsafeKey) {
				t.Fatalf("SetPathsChecked(path=[%q]) = %q, %v; want ErrUnsafeKey", uk.key, res, err)
			}
		})
		t.Run("SetPaths/interior/"+uk.name, func(t *testing.T) {
			// An interior path element is written raw too, so every depth must be checked.
			res, err := SetPathsChecked(in, nil, [][]byte{[]byte(`"admin"`)}, [][]string{{uk.key, "leaf"}})
			if !errors.Is(err, ErrUnsafeKey) {
				t.Fatalf("SetPathsChecked(path=[%q leaf]) = %q, %v; want ErrUnsafeKey", uk.key, res, err)
			}
		})
	}

	// Non-ASCII keys need no escaping and are allowed.
	ok := []struct {
		name string
		keys []string
	}{
		{"plain", []string{"role"}},
		{"new_key", []string{"fresh"}},
		{"utf8", []string{"héllo"}},
		{"del_byte", []string{"a\x7fb"}}, // 0x7f is not a JSON escape
		{"empty", []string{""}},
	}
	for _, c := range ok {
		res, err := SetChecked(in, nil, []byte(`"admin"`), c.keys)
		if err != nil {
			t.Errorf("SetChecked(keys=%q) = %v, want success", c.keys, err)
			continue
		}
		var back map[string]any
		if err := stdjson.Unmarshal(res, &back); err != nil {
			t.Errorf("SetChecked(keys=%q) produced %q: %v", c.keys, res, err)
			continue
		}
		if back[c.keys[0]] != "admin" {
			t.Errorf("SetChecked(keys=%q) = %q; key does not read back", c.keys, res)
		}
	}

	// The unchecked Set keeps its documented raw-key behaviour.
	if got := string(Set(in, nil, []byte(`"admin"`), []string{inject})); !strings.Contains(got, `"x":1`) {
		t.Errorf("unchecked Set changed behaviour: %q", got)
	}
}

// TestCheckedWrappersAreDocumented catches a doc comment separated from its function by
// another declaration.
func TestCheckedWrappersAreDocumented(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "checked.go", nil, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse checked.go: %v", err)
	}
	want := map[string]bool{"SetChecked": false, "SetManyChecked": false, "SetPathsChecked": false}
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok {
			continue
		}
		if _, ok := want[fn.Name.Name]; !ok {
			continue
		}
		want[fn.Name.Name] = true
		if fn.Doc == nil {
			t.Errorf("%s has no doc comment attached to its declaration", fn.Name.Name)
			continue
		}
		doc := fn.Doc.Text()
		if !strings.Contains(doc, "ErrUnsafeKey") {
			t.Errorf("%s doc does not document the key precondition:\n%s", fn.Name.Name, doc)
		}
	}
	for name, seen := range want {
		if !seen {
			t.Errorf("%s not found in checked.go", name)
		}
	}
}

// TestSetPathsFirstOccurrenceWins pins SetPaths to Set's duplicate-key rule: only the first
// occurrence is edited, whether or not the other paths are found.
func TestSetPathsFirstOccurrenceWins(t *testing.T) {
	cases := []struct {
		name    string
		in      string
		paths   [][]string
		rawVal  [][]byte
		want    string
		sameKey []string // key path to cross-check against Set, nil to skip
	}{
		{
			name:    "nested_frame",
			in:      `{"o":{"k":1,"k":2}}`,
			paths:   [][]string{{"o", "k"}},
			rawVal:  [][]byte{[]byte("9")},
			want:    `{"o":{"k":9,"k":2}}`,
			sameKey: []string{"o", "k"},
		},
		{
			name:   "nested_frame_with_absent_path",
			in:     `{"o":{"k":1,"k":2}}`,
			paths:  [][]string{{"o", "k"}, {"zz"}},
			rawVal: [][]byte{[]byte("9"), []byte("0")},
			want:   `{"o":{"k":9,"k":2},"zz":0}`,
		},
		{
			name:    "root_frame",
			in:      `{"k":1,"k":2}`,
			paths:   [][]string{{"k"}},
			rawVal:  [][]byte{[]byte("9")},
			want:    `{"k":9,"k":2}`,
			sameKey: []string{"k"},
		},
		{
			// The absent path suppresses the all-matched early exit.
			name:   "root_frame_with_absent_path",
			in:     `{"k":1,"k":2}`,
			paths:  [][]string{{"k"}, {"z"}},
			rawVal: [][]byte{[]byte("9"), []byte("0")},
			want:   `{"k":9,"k":2,"z":0}`,
		},
		{
			// Only the first "o" is descended.
			name:    "duplicate_parent",
			in:      `{"o":{"k":1},"o":{"k":2}}`,
			paths:   [][]string{{"o", "k"}},
			rawVal:  [][]byte{[]byte("9")},
			want:    `{"o":{"k":9},"o":{"k":2}}`,
			sameKey: []string{"o", "k"},
		},
		{
			// The first occurrence is not an object: Set replaces it with the remaining path as
			// nested objects and never looks at the second.
			name:    "duplicate_parent_nonobject_first",
			in:      `{"o":5,"o":{"k":1}}`,
			paths:   [][]string{{"o", "k"}},
			rawVal:  [][]byte{[]byte("9")},
			want:    `{"o":{"k":9},"o":{"k":1}}`,
			sameKey: []string{"o", "k"},
		},
		{
			name:    "triple",
			in:      `{"a":{"b":{"c":1,"c":2,"c":3}}}`,
			paths:   [][]string{{"a", "b", "c"}},
			rawVal:  [][]byte{[]byte("9")},
			want:    `{"a":{"b":{"c":9,"c":2,"c":3}}}`,
			sameKey: []string{"a", "b", "c"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := string(SetPaths([]byte(c.in), nil, c.rawVal, c.paths))
			if got != c.want {
				t.Errorf("SetPaths(%q) = %q, want %q", c.in, got, c.want)
			}
			if c.sameKey != nil {
				set := string(Set([]byte(c.in), nil, c.rawVal[0], c.sameKey))
				if got != set {
					t.Errorf("SetPaths(%q) = %q but Set(%q) = %q — the multi-path form must agree with Set", c.in, got, c.in, set)
				}
			}
		})
	}

	// A failure under only some builds (-race, say) points at setObject's per-frame backing
	// array: appends from nil are stack-placed only when inlining allows it.
	out := make([]byte, 0, 256)
	in := []byte(`{"o":{"k":1,"k":2},"other":[1,2,3]}`)
	paths := [][]string{{"o", "k"}, {"zz"}}
	rawVal := [][]byte{[]byte("9"), []byte("0")}
	if n := testing.AllocsPerRun(50, func() { out = SetPaths(in, out, rawVal, paths) }); n != 0 {
		t.Errorf("SetPaths allocs/op = %v, want 0", n)
	}
}

// TestGetPathsFirstOccurrenceWins pins GetPaths to Get's duplicate-key rule: only the first
// occurrence of a parent key is descended.
func TestGetPathsFirstOccurrenceWins(t *testing.T) {
	const dup = `{"o":{"a":1},"o":{"b":2}}`
	for _, path := range [][]string{{"o", "a"}, {"o", "b"}, {"o"}} {
		want, _, gerr := Get([]byte(dup), path...)
		got, err := GetPaths([]byte(dup), [][]string{path}, nil)
		if err != nil {
			t.Fatalf("GetPaths(%q) error: %v", path, err)
		}
		if gerr != nil {
			// Get reports a missing path as an error; GetPaths reports it as nil.
			if got[0] != nil {
				t.Errorf("Get(%q) = %v but GetPaths = %q; the two must agree", path, gerr, got[0])
			}
			continue
		}
		if !bytes.Equal(got[0], want) {
			t.Errorf("GetPaths(%q) = %q, Get = %q; the two must agree", path, got[0], want)
		}
	}

	// Only the first "o" is descended, so "b" stays absent.
	got, err := GetPaths([]byte(dup), [][]string{{"o", "a"}, {"o", "b"}}, nil)
	if err != nil {
		t.Fatalf("GetPaths: %v", err)
	}
	if string(got[0]) != "1" || got[1] != nil {
		t.Errorf("GetPaths([o a],[o b]) = [%q %q], want [\"1\" nil]", got[0], got[1])
	}

	// The first parent is not an object: Get stops there, so GetPaths must report the path
	// absent instead of trying the later duplicate.
	if _, _, err := Get([]byte(`{"o":5,"o":{"a":1}}`), "o", "a"); err == nil {
		t.Fatal("premise: Get should refuse to descend a non-object")
	}
	got, err = GetPaths([]byte(`{"o":5,"o":{"a":1}}`), [][]string{{"o", "a"}}, nil)
	if err != nil {
		t.Fatalf("GetPaths: %v", err)
	}
	if got[0] != nil {
		t.Errorf("GetPaths([o a]) on a non-object first duplicate = %q, want nil (Get reports ErrExpectObject)", got[0])
	}

	got, err = GetPaths([]byte(`{"o":{"k":1,"k":2}}`), [][]string{{"o", "k"}}, nil)
	if err != nil {
		t.Fatalf("GetPaths: %v", err)
	}
	if string(got[0]) != "1" {
		t.Errorf("GetPaths on duplicate leaf = %q, want \"1\"", got[0])
	}

	// Duplicate requested paths are all filled.
	plain := []byte(`{"a":{"b":1,"c":2},"d":3}`)
	paths := [][]string{{"a", "b"}, {"a", "c"}, {"d"}, {"a", "b"}, {"nope"}}
	got, err = GetPaths(plain, paths, nil)
	if err != nil {
		t.Fatalf("GetPaths: %v", err)
	}
	for n, want := range []string{"1", "2", "3", "1", ""} {
		if string(got[n]) != want {
			t.Errorf("GetPaths[%d] = %q, want %q", n, got[n], want)
		}
	}

	out := make([][]byte, len(paths))
	if n := testing.AllocsPerRun(50, func() { out, _ = GetPaths(plain, paths, out) }); n != 0 {
		t.Errorf("GetPaths allocs/op = %v, want 0", n)
	}
}

// TestGetPathsFillsEveryEmptyPath pins that every empty path selects the root.
func TestGetPathsFillsEveryEmptyPath(t *testing.T) {
	data := []byte(`{"a":1}`)
	got, err := GetPaths(data, [][]string{{}, {}}, nil)
	if err != nil {
		t.Fatalf("GetPaths: %v", err)
	}
	for n := range got {
		if string(got[n]) != `{"a":1}` {
			t.Errorf("GetPaths(empty,empty)[%d] = %q, want the root value", n, got[n])
		}
	}

	got, err = GetPaths(data, [][]string{nil, {"a"}, {}}, nil)
	if err != nil {
		t.Fatalf("GetPaths: %v", err)
	}
	if string(got[0]) != `{"a":1}` || string(got[1]) != "1" || string(got[2]) != `{"a":1}` {
		t.Errorf("GetPaths(nil,[a],empty) = [%q %q %q]", got[0], got[1], got[2])
	}
}

// TestStripDefaultsWhitespaceOnlyContainer covers "{ }" as an array element. Falling into
// eject() there would copy the rest of the input through unstripped, behind valid JSON.
func TestStripDefaultsWhitespaceOnlyContainer(t *testing.T) {
	defaults := [][]byte{[]byte("1")}
	cases := []struct {
		name, in, want string
	}{
		{"array_element_object", `[{ },{"a":1,"b":2}]`, `[{"b":2}]`},
		{"array_element_array", `[[ ],{"a":1,"b":2}]`, `[{"b":2}]`},
		{"nested_array", `[[{ }],{"a":1,"b":2}]`, `[{"b":2}]`},
		{"trailing_element", `[{"a":1,"b":2},{ }]`, `[{"b":2}]`},
		{"whitespace_run", "[{\n  \t},{\"a\":1,\"b\":2}]", `[{"b":2}]`},
		{"object_field", `{"x":{ },"a":1,"b":2}`, `{"b":2}`},
		{"deep", `{"o":[{ },{"a":1,"c":3}]}`, `{"o":[{"c":3}]}`},
		{"root_object", `{ }`, ``},
		{"root_array", `[ ]`, ``},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := string(StripDefaults([]byte(c.in), nil, defaults, nil, RemoveWhitespace))
			if got != c.want {
				t.Errorf("StripDefaults(%q, RemoveWhitespace) = %q, want %q", c.in, got, c.want)
			}
			if got != "" && !stdjson.Valid([]byte(got)) {
				t.Errorf("StripDefaults(%q) = %q is not valid JSON", c.in, got)
			}
		})
	}

	// PreserveWhitespace must strip the same data.
	for _, in := range []string{`[{ }, {"a": 1, "b": 2}]`, `{"x": { }, "a": 1, "b": 2}`} {
		pw := StripDefaults([]byte(in), nil, defaults, nil, PreserveWhitespace)
		rw := StripDefaults([]byte(in), nil, defaults, nil, RemoveWhitespace)
		var compacted bytes.Buffer
		if len(pw) > 0 {
			if err := stdjson.Compact(&compacted, pw); err != nil {
				t.Fatalf("preserve output %q is not valid JSON: %v", pw, err)
			}
		}
		if compacted.String() != string(rw) {
			t.Errorf("StripDefaults(%q): preserve(compacted) = %q, remove = %q", in, compacted.String(), rw)
		}
		if strings.Contains(compacted.String(), `"a":1`) {
			t.Errorf("StripDefaults(%q, PreserveWhitespace) = %q kept the default member", in, pw)
		}
	}
}
