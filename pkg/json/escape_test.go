package json

import (
	ejson "encoding/json"
	"math/rand"
	"strings"
	"testing"
	"unicode/utf8"
)

// escapeReference is a byte-at-a-time reference for EscapeStringInto. Like encoding/json, it
// replaces each byte that is not part of a well-formed UTF-8 sequence with U+FFFD.
func escapeReference(s []byte) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		c := s[i]
		if c >= utf8.RuneSelf {
			r, size := utf8.DecodeRune(s[i:])
			if r == utf8.RuneError && size == 1 {
				b.WriteString("�")
			} else {
				b.Write(s[i : i+size])
			}
			i += size
			continue
		}
		switch {
		case c == '"':
			b.WriteString(`\"`)
		case c == '\\':
			b.WriteString(`\\`)
		case c == '\t':
			b.WriteString(`\t`)
		case c == '\r':
			b.WriteString(`\r`)
		case c == '\n':
			b.WriteString(`\n`)
		case c < 0x20:
			b.WriteString(`\u00`)
			b.WriteByte(hexAlphabet[c>>4])
			b.WriteByte(hexAlphabet[c&0xf])
		default:
			b.WriteByte(c)
		}
		i++
	}
	return b.String()
}

// TestEscapeStringIntoReference checks the escapers against escapeReference over every byte
// value, UTF-8 corner cases and a fuzz biased toward bytes that need escaping.
func TestEscapeStringIntoReference(t *testing.T) {
	check := func(in []byte) {
		t.Helper()
		want := escapeReference(in)
		if got := string(EscapeStringInto(in, nil)); got != want {
			t.Fatalf("EscapeStringInto(%q) = %q, want %q", in, got, want)
		}
		// EscapeString has its own dispatch, so check it too.
		var sb strings.Builder
		EscapeString(in, &sb)
		if got := sb.String(); got != want {
			t.Fatalf("EscapeString(%q) = %q, want %q", in, got, want)
		}
	}

	for v := 0; v < 256; v++ {
		check([]byte{byte(v)})
		// Embed across the 8-byte word boundary. A lone high byte must become U+FFFD.
		buf := append([]byte("clean123"), byte(v))
		buf = append(buf, "clean456"...)
		check(buf)
	}

	// Valid sequences, and ill-formed ones rejected byte by byte, straddling the scanner
	// boundaries: the 8-byte SWAR word, the 16/32-byte SIMD blocks and minVectorRun.
	utf8Cases := [][]byte{
		[]byte("héllo"),
		[]byte("héllo \"wörld\"\n"),
		[]byte("日本語のテキスト"),
		[]byte("emoji \U0001F600 tail"),
		[]byte("\xc3"),                        // truncated 2-byte sequence
		[]byte("abc\xc3"),                     // truncated at end of input
		[]byte("\x80tail"),                    // bare continuation byte first
		[]byte("a\xed\xa0\x80b"),              // surrogate half (rejected per byte)
		[]byte("a\xc0\xafb"),                  // overlong encoding
		[]byte("a\xf5\x80\x80\x80b"),          // out of range
		[]byte("\xc3\x28"),                    // bad continuation
		[]byte("ok\xffbad\xfe"),               // 0xff/0xfe never appear in UTF-8
		[]byte(strings.Repeat("x", 47) + "é"), // straddles minVectorRun
		[]byte(strings.Repeat("x", 48) + "é" + strings.Repeat("y", 48)),
		[]byte(strings.Repeat("x", 63) + "\xc3\xa9"),                       // straddles a 64-byte grid
		[]byte(strings.Repeat("x", 31) + "\xc3" + strings.Repeat("y", 32)), // invalid at block edge
		[]byte(strings.Repeat("é", 40)),                                    // dense valid multibyte
		[]byte(strings.Repeat("\xff", 40)),                                 // dense invalid
		[]byte("\"quote\x80then\\slash"),                                   // escapes around invalid
		[]byte("é\"é"),                                                     // escape between valid multibyte
	}
	for _, c := range utf8Cases {
		check(c)
	}

	r := rand.New(rand.NewSource(1))
	for n := 0; n < 5000; n++ {
		b := make([]byte, r.Intn(40))
		for i := range b {
			switch r.Intn(4) {
			case 0:
				b[i] = byte(r.Intn(0x20)) // control byte
			case 1:
				b[i] = []byte{'"', '\\'}[r.Intn(2)]
			default:
				b[i] = byte(0x20 + r.Intn(0xe0)) // printable / high byte
			}
		}
		check(b)
	}

	// Mix whole runes with raw high bytes and escapes, which the fuzz above rarely does.
	for n := 0; n < 5000; n++ {
		var b []byte
		for k := r.Intn(16); k > 0; k-- {
			switch r.Intn(6) {
			case 0:
				b = utf8.AppendRune(b, rune(0x80+r.Intn(0x2FFFF)))
			case 1:
				b = append(b, byte(0x80+r.Intn(0x80))) // raw high byte
			case 2:
				b = append(b, []byte{'"', '\\', '\n', 0x01}[r.Intn(4)])
			default:
				b = append(b, byte(0x20+r.Intn(0x5f))) // clean ASCII
			}
		}
		check(b)
	}
}

// TestEscapeStringMatchesStdlibCoercion compares decoded values, since encoding/json also
// HTML-escapes and spells the replacement character \ufffd. Ill-formed inputs are checked to
// be coerced by encoding/json, so that the comparison is not vacuous.
func TestEscapeStringMatchesStdlibCoercion(t *testing.T) {
	corpus := [][]byte{
		[]byte("plain ascii"),
		[]byte("héllo \"wörld\"\n"),
		[]byte("日本語 emoji \U0001F600"),
		[]byte("\xc3"),               // truncated 2-byte sequence
		[]byte("abc\xc3"),            // truncated at end
		[]byte("\x80tail"),           // bare continuation byte
		[]byte("a\xed\xa0\x80b"),     // surrogate half
		[]byte("a\xc0\xafb"),         // overlong
		[]byte("a\xf5\x80\x80\x80b"), // out of range
		[]byte("ok\xffbad\xfe"),
		[]byte(strings.Repeat("\xff", 40)),
		[]byte("\"quote\x80then\\slash\tand\x01ctl"),
	}
	for _, bc := range escapeBenchCases {
		corpus = append(corpus, bc.in)
	}
	sawCoercion := false
	for _, in := range corpus {
		stdEnc, err := ejson.Marshal(string(in))
		if err != nil {
			t.Fatalf("stdlib Marshal(%q): %v", in, err)
		}
		var want string
		if err := ejson.Unmarshal(stdEnc, &want); err != nil {
			t.Fatalf("stdlib round-trip of %q: %v", in, err)
		}
		if !utf8.Valid(in) {
			if want == string(in) {
				t.Fatalf("premise broken: stdlib did not coerce ill-formed %q", in)
			}
			sawCoercion = true
		}
		doc := append(EscapeStringInto(in, []byte{'"'}), '"')
		var got string
		if err := ejson.Unmarshal(doc, &got); err != nil {
			t.Fatalf("EscapeStringInto(%q) produced %q, not a decodable JSON string: %v", in, doc, err)
		}
		if got != want {
			t.Fatalf("EscapeStringInto(%q) decodes to %q, encoding/json's escaping decodes to %q", in, got, want)
		}
	}
	if !sawCoercion {
		t.Fatal("test bug: corpus held no ill-formed input, the differential proved nothing")
	}
}

// TestEscapeStringIntoOutBuffers covers out as nil, non-empty (the result is appended) and
// reused. out == s[:0] is not covered: escaping lengthens, so overlap is forbidden.
func TestEscapeStringIntoOutBuffers(t *testing.T) {
	const prefix = `{"k":"`
	for _, bc := range escapeBenchCases {
		t.Run(bc.name, func(t *testing.T) {
			want := escapeReference(bc.in)
			orig := string(bc.in)

			if got := string(EscapeStringInto(bc.in, nil)); got != want {
				t.Errorf("nil out: got %q, want %q", got, want)
			}

			if got := string(EscapeStringInto(bc.in, []byte(prefix))); got != prefix+want {
				t.Errorf("out with content: got %q, want %q", got, prefix+want)
			}

			for _, capacity := range []int{0, 1, 6*len(bc.in) + 8} {
				buf := make([]byte, 0, capacity)
				if got := string(EscapeStringInto(bc.in, buf[:0])); got != want {
					t.Errorf("reused out (cap %d): got %q, want %q", capacity, got, want)
				}
			}

			if string(bc.in) != orig {
				t.Errorf("input mutated: %q -> %q", orig, bc.in)
			}
		})
	}
}

// altEscaping names the unescapeCases whose input uses an escape the escaper does not emit,
// so only the round trip is checked.
var altEscaping = map[string]bool{"slash": true, "backspace formfeed": true}

func Test_unit_EscapeString(t *testing.T) {
	// Escape the decoded form of every valid UnescapeString case.
	for _, tt := range unescapeCases {
		if tt.wantErr {
			continue
		}
		t.Run(tt.name, func(t *testing.T) {
			decoded := []byte(tt.want)

			var sb strings.Builder
			EscapeString(decoded, &sb)
			escaped := sb.String()

			if !altEscaping[tt.name] && escaped != tt.in {
				t.Fatalf("EscapeString(%q) = %q, want %q", tt.want, escaped, tt.in)
			}

			if into := string(EscapeStringInto(decoded, nil)); into != escaped {
				t.Fatalf("EscapeStringInto = %q, EscapeString = %q", into, escaped)
			}

			got, err := UnescapeString([]byte(escaped))
			if err != nil {
				t.Fatalf("UnescapeString(%q): %v", escaped, err)
			}
			if got != tt.want {
				t.Fatalf("round-trip got %q, want %q (escaped to %q)", got, tt.want, escaped)
			}
		})
	}
}

// escapeBenchCases are raw string values over a range of escape densities.
var escapeBenchCases = []struct {
	name string
	in   []byte
}{
	{"short_clean", []byte("user@example.com")},
	{"sentence_clean", []byte("The quick brown fox jumps over the lazy dog.")},
	{"url_clean", []byte("https://example.com/path/to/resource?q=search&page=2")},
	{"log_line_clean", []byte(strings.Repeat("2026-06-09T12:00:00Z INFO request handled ", 8))},
	{"path_with_backslash", []byte(`C:\Users\jl\src\lightning\pkg\support`)},
	{"json_in_json", []byte(`{"id":42,"name":"widget","tags":["a","b"]}`)},
	{"prose_with_quotes", []byte("She said \"hello\" and then\nwalked away.")},
	{"control_bytes", []byte("line1\nline2\tcol\r\x00\x01\x02\x1f end")},
	{"mostly_clean_one_quote", []byte(strings.Repeat("plain text content ", 16) + `"`)},
	{"unicode_clean", []byte(strings.Repeat("Motörhead spelade i Köln — 日本語テキスト här. ", 4))},
	{"unicode_with_quotes", []byte("Hon sa \"hej\" på svenska,\nsen 中文字 och é och \\ till slut.")},
	{"invalid_utf8_one_byte", []byte(strings.Repeat("plain text content ", 16) + "\xff")},
	{"invalid_utf8_dense", []byte(strings.Repeat("ok\xff\xc3(bad\x80 ", 12))},
}

// BenchmarkEscapeString escapes onto a reused strings.Builder; EscapeString allocates a
// scratch slice per call.
func BenchmarkEscapeString(b *testing.B) {
	for _, bc := range escapeBenchCases {
		b.Run(bc.name, func(b *testing.B) {
			var sb strings.Builder
			b.SetBytes(int64(len(bc.in)))
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				sb.Reset()
				EscapeString(bc.in, &sb)
			}
			_ = sb.String()
		})
	}
}

// BenchmarkEscapeStringInto escapes into a buffer sized for the worst case, so that append
// never reallocates.
func BenchmarkEscapeStringInto(b *testing.B) {
	for _, bc := range escapeBenchCases {
		b.Run(bc.name, func(b *testing.B) {
			out := make([]byte, 0, 6*len(bc.in)+8)
			b.SetBytes(int64(len(bc.in)))
			b.ReportAllocs()
			var sink []byte
			for i := 0; i < b.N; i++ {
				sink = EscapeStringInto(bc.in, out[:0])
			}
			_ = sink
		})
	}
}

// The clean prefix and the escaped tail must reach a fresh Builder in one
// allocation, not one each.
func TestEscapeStringGrowsBuilderOnce(t *testing.T) {
	for _, in := range []string{"a clean prefix then \"quotes\"", "caf\u00e9 then \"quotes\"", "a clean prefix then \xff"} {
		s := []byte(in)
		if n := testing.AllocsPerRun(100, func() {
			var b strings.Builder
			EscapeString(s, &b)
		}); n != 1 {
			t.Errorf("EscapeString(%q): %v allocations, want 1", in, n)
		}
	}
}
