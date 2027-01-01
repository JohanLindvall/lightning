package json

import "testing"

// TestEscapedKeysAllReaders covers the fallback of get.go's inlined key read, which hands a
// key with a backslash to unstable.ReadKey. A bug there would only show as a key not found.
func TestEscapedKeysAllReaders(t *testing.T) {
	// `sl/ash` uses \/, an escape whose decoded byte needs none.
	doc := []byte(`{"plain":1,"esc\"key":2,"tab\there":3,"sl\/ash":4,` +
		`"nest":{"in\"ner":5}}`)

	t.Run("Get and Lookup", func(t *testing.T) {
		for _, tc := range []struct{ key, want string }{
			{"plain", "1"}, {`esc"key`, "2"}, {"tab\there", "3"}, {"sl/ash", "4"},
		} {
			got, _, err := Get(doc, tc.key)
			if err != nil || string(got) != tc.want {
				t.Errorf("Get(%q) = %s, %v; want %s", tc.key, got, err, tc.want)
			}
			if got, err := Lookup(doc, tc.key); err != nil || string(got) != tc.want {
				t.Errorf("Lookup(%q) = %s, %v; want %s", tc.key, got, err, tc.want)
			}
		}
		// One level down, through objectField's descent.
		if got, err := Lookup(doc, "nest", `in"ner`); err != nil || string(got) != "5" {
			t.Errorf(`Lookup(nest, in"ner) = %s, %v; want 5`, got, err)
		}
	})

	t.Run("GetMany", func(t *testing.T) {
		keys := []string{"plain", `esc"key`, "tab\there", "sl/ash", "absent"}
		vals, err := GetMany(doc, keys, nil)
		if err != nil {
			t.Fatal(err)
		}
		for n, w := range []string{"1", "2", "3", "4", ""} {
			if string(vals[n]) != w {
				t.Errorf("GetMany[%d] (%q) = %q, want %q", n, keys[n], vals[n], w)
			}
		}
	})

	t.Run("GetPaths", func(t *testing.T) {
		paths := [][]string{{`esc"key`}, {"nest", `in"ner`}, {"sl/ash"}}
		vals, err := GetPaths(doc, paths, nil)
		if err != nil {
			t.Fatal(err)
		}
		for n, w := range []string{"2", "5", "4"} {
			if string(vals[n]) != w {
				t.Errorf("GetPaths[%d] (%v) = %q, want %q", n, paths[n], vals[n], w)
			}
		}
	})

	t.Run("ObjectEach", func(t *testing.T) {
		got := map[string]string{}
		if err := ObjectEach(doc, func(k string, v []byte) error {
			got[k] = string(v)
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		for k, w := range map[string]string{
			"plain": "1", `esc"key`: "2", "tab\there": "3", "sl/ash": "4",
		} {
			if got[k] != w {
				t.Errorf("ObjectEach[%q] = %q, want %q", k, got[k], w)
			}
		}
	})
}

// TestMalformedKeysAllReaders checks that the inlined fast path hands a truncated or badly
// escaped key to unstable.ReadKey instead of aliasing past the end.
func TestMalformedKeysAllReaders(t *testing.T) {
	// Absent from every document: readers return once the requested keys are found, so a
	// present key would hide the damage after it.
	const absent = "zzz"
	for _, bad := range []string{
		`{"unterminated`,      // no close quote at all
		`{"esc\`,              // ends inside an escape
		`{"a\q":1}`,           // invalid escape in the key
		`{"a":1,"unterminat`,  // truncated on a later member: fast path ran first
		`{"a":1,"b\u00":2}`,   // short \u escape on a later member
		`{"ok":1,"bad\uZZZZ"`, // bad hex on a later member
	} {
		if _, _, err := Get([]byte(bad), absent); err == nil {
			t.Errorf("Get(%q) succeeded, want an error", bad)
		}
		if _, err := GetMany([]byte(bad), []string{absent}, nil); err == nil {
			t.Errorf("GetMany(%q) succeeded, want an error", bad)
		}
		if _, err := GetPaths([]byte(bad), [][]string{{absent}}, nil); err == nil {
			t.Errorf("GetPaths(%q) succeeded, want an error", bad)
		}
		if err := ObjectEach([]byte(bad), func(string, []byte) error { return nil }); err == nil {
			t.Errorf("ObjectEach(%q) succeeded, want an error", bad)
		}
	}
}
