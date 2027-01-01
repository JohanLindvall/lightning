package unstable

import (
	ejson "encoding/json"
	"fmt"
	"testing"
	"time"
	"unicode/utf8"
)

// Places where these readers deliberately accept more than encoding/json. Each test asserts
// the stdlib's behaviour too, so a change on either side fails here; decide then whether the
// new relationship is wanted. Targets are stdlib types, since a generated UnmarshalJSON would
// make encoding/json call the code under test.

const bslash = `\`

// escU renders r as the JSON escape \uXXXX.
func escU(r rune) string { return bslash + fmt.Sprintf("u%04X", r) }

// TestReadTimeAcceptsEscapedTimestamps pins that ReadTimeOrNull parses the decoded string,
// so a timestamp with \uXXXX escapes is accepted. time.Time.UnmarshalJSON may parse the raw
// bytes instead and reject it (go.dev/issue/47353).
func TestReadTimeAcceptsEscapedTimestamps(t *testing.T) {
	want, err := time.Parse(time.RFC3339, "2021-01-01T00:00:00Z")
	if err != nil {
		t.Fatalf("premise broken: time.Parse rejects the plain form: %v", err)
	}
	wantOffset, err := time.Parse(time.RFC3339, "2021-01-01T02:00:00+02:00")
	if err != nil {
		t.Fatalf("premise broken: time.Parse rejects the plain offset form: %v", err)
	}

	for _, tc := range []struct {
		name string
		doc  string
		want time.Time
	}{{
		name: "zone Z escaped",
		doc:  `"2021-01-01T00:00:00` + escU('Z') + `"`,
		want: want,
	}, {
		name: "digit escaped",
		doc:  `"` + escU('2') + `021-01-01T00:00:00Z"`,
		want: want,
	}, {
		name: "separator T escaped",
		doc:  `"2021-01-01` + escU('T') + `00:00:00Z"`,
		want: want,
	}, {
		name: "colon in the numeric offset escaped",
		doc:  `"2021-01-01T02:00:00+02` + escU(':') + `00"`,
		want: wantOffset,
	}} {
		t.Run(tc.name, func(t *testing.T) {
			data := []byte(tc.doc)

			got, end, err := ReadTimeOrNull(data, 0)
			if err != nil {
				t.Fatalf("ReadTimeOrNull(%s) = %v; want the instant the escape denotes", tc.doc, err)
			}
			if !got.Equal(tc.want) {
				t.Errorf("ReadTimeOrNull(%s) = %v, want %v", tc.doc, got, tc.want)
			}
			if end != len(data) {
				t.Errorf("ReadTimeOrNull(%s) end = %d, want %d", tc.doc, end, len(data))
			}
			// The lax reader uses the same string reader.
			if _, _, err := ReadTimeLaxOrNull(data, 0); err != nil {
				t.Errorf("ReadTimeLaxOrNull(%s) = %v; want it to inherit the leniency", tc.doc, err)
			}

			// Through Go 1.26 time.Time rejected these, as it did not unescape; Go 1.27's
			// encoding/json does. Where the stdlib accepts, the instants must match.
			if !ejson.Valid(data) {
				t.Fatalf("test bug: %s is not valid JSON", tc.doc)
			}
			var std time.Time
			if err := ejson.Unmarshal(data, &std); err == nil {
				if !std.Equal(tc.want) {
					t.Fatalf("encoding/json decodes %s as %v, want %v: the two now disagree on the instant itself", tc.doc, std, tc.want)
				}
				t.Logf("encoding/json also decodes %s: the escape divergence is closed on this toolchain", tc.doc)
			}
		})
	}

	// Without escapes the two agree. If only this half fails, suspect the stdlib: its
	// stricter RFC 3339 checks are compiled out pending go.dev/issue/54580.
	for _, s := range dateCorpus() {
		doc := []byte(`"` + s + `"`)
		got, _, err := ReadTimeOrNull(doc, 0)
		var std time.Time
		serr := ejson.Unmarshal(doc, &std)
		if (err == nil) != (serr == nil) {
			t.Fatalf("escape-free %q: lightning err = %v, encoding/json err = %v; the two must agree when no escape is involved", s, err, serr)
		}
		if err == nil && !got.Equal(std) {
			t.Fatalf("escape-free %q: lightning = %v, stdlib = %v", s, got, std)
		}
	}
}

// TestStringsPassInvalidUTF8Through pins that every decode path returns string contents byte
// for byte, where encoding/json coerces invalid UTF-8 to U+FFFD. The escapers in pkg/json do
// coerce: decoding is lossless, but produced JSON must be valid UTF-8.
func TestStringsPassInvalidUTF8Through(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
	}{
		{"lone 0xff", "a\xffb"},
		{"lone continuation byte", "a\x80b"},
		{"truncated three-byte sequence", "a\xe4\xb8b"},
		{"invalid byte at the end", "ab\xff"},
		{"surrogate half encoded raw", "a\xed\xa0\x80b"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if utf8.ValidString(tc.body) {
				t.Fatalf("test bug: %q is valid UTF-8, so it tests nothing", tc.body)
			}
			doc := `"` + tc.body + `"`

			check := func(what, got string, err error) {
				t.Helper()
				if err != nil {
					t.Fatalf("%s(%q): %v", what, doc, err)
				}
				if got != tc.body {
					t.Errorf("%s(%q) = %q, want the bytes verbatim (%q)", what, doc, got, tc.body)
				}
			}

			s, _, err := ReadStringOrNull([]byte(doc), 0)
			check("ReadStringOrNull", s, err)
			s, _, err = ReadStringNoCopyOrNull([]byte(doc), 0)
			check("ReadStringNoCopyOrNull", s, err)
			s, _, err = ReadStringDestructiveOrNull([]byte(doc), 0)
			check("ReadStringDestructiveOrNull", s, err)
			s, _, err = ReadKey([]byte(doc), 0)
			check("ReadKey", s, err)

			v, _, err := DecodeValue([]byte(doc), 0)
			if err != nil {
				t.Fatalf("DecodeValue(%q): %v", doc, err)
			}
			if got, ok := v.(string); !ok || got != tc.body {
				t.Errorf("DecodeValue(%q) = %#v, want the bytes verbatim (%q)", doc, v, tc.body)
			}

			// The object form covers decodeAnyObject's inline key read.
			obj := `{` + doc + `:` + doc + `}`
			v, _, err = DecodeValue([]byte(obj), 0)
			if err != nil {
				t.Fatalf("DecodeValue(%q): %v", obj, err)
			}
			m, ok := v.(map[string]any)
			if !ok {
				t.Fatalf("DecodeValue(%q) = %#v, want a map", obj, v)
			}
			if got, ok := m[tc.body]; !ok {
				t.Errorf("DecodeValue(%q) keys = %#v, want the key bytes verbatim (%q)", obj, m, tc.body)
			} else if got != any(tc.body) {
				t.Errorf("DecodeValue(%q)[%q] = %#v, want the bytes verbatim", obj, tc.body, got)
			}

			// An escape routes the string through decodeEscaped, which bulk-copies literal runs.
			escBody := tc.body + bslash + "n" + tc.body
			wantEsc := tc.body + "\n" + tc.body
			escDoc := `"` + escBody + `"`
			s, _, err = ReadStringOrNull([]byte(escDoc), 0)
			if err != nil {
				t.Fatalf("ReadStringOrNull(%q): %v", escDoc, err)
			}
			if s != wantEsc {
				t.Errorf("ReadStringOrNull(%q) = %q, want %q (escape decoded, literal runs verbatim)", escDoc, s, wantEsc)
			}
			s, _, err = ReadStringDestructiveOrNull([]byte(escDoc), 0)
			if err != nil {
				t.Fatalf("ReadStringDestructiveOrNull(%q): %v", escDoc, err)
			}
			if s != wantEsc {
				t.Errorf("ReadStringDestructiveOrNull(%q) = %q, want %q", escDoc, s, wantEsc)
			}

			s, err = UnescapeString([]byte(tc.body))
			check("UnescapeString", s, err)

			// Premise: encoding/json accepts the document but returns a coerced string.
			if !ejson.Valid([]byte(doc)) {
				t.Fatalf("premise broken: encoding/json.Valid rejects %q, so the divergence is no longer at the decode", doc)
			}
			var std string
			if err := ejson.Unmarshal([]byte(doc), &std); err != nil {
				t.Fatalf("premise broken: encoding/json rejects %q: %v", doc, err)
			}
			if std == tc.body {
				t.Fatalf("premise broken: encoding/json no longer coerces %q — the divergence has closed", tc.body)
			}
			if !utf8.ValidString(std) {
				t.Fatalf("premise broken: encoding/json returned invalid UTF-8 %q", std)
			}
			var stdMap map[string]any
			if err := ejson.Unmarshal([]byte(obj), &stdMap); err != nil {
				t.Fatalf("premise broken: encoding/json rejects %q: %v", obj, err)
			}
			if _, ok := stdMap[tc.body]; ok {
				t.Fatalf("premise broken: encoding/json no longer coerces object keys")
			}
		})
	}

	// The example quoted by the doc comments of ReadStringOrNull and json.UnescapeString.
	const body = "a\xffb"
	got, _, err := ReadStringOrNull([]byte(`"`+body+`"`), 0)
	if err != nil {
		t.Fatalf("ReadStringOrNull: %v", err)
	}
	if got != body {
		t.Errorf("ReadStringOrNull = %q, want %q", got, body)
	}
	var std string
	if err := ejson.Unmarshal([]byte(`"`+body+`"`), &std); err != nil {
		t.Fatalf("premise broken: %v", err)
	}
	if want := "a�b"; std != want {
		t.Errorf("premise broken: encoding/json = %q, want %q", std, want)
	}
}
