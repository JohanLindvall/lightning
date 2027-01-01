package json

import "github.com/JohanLindvall/lightning/pkg/unstable"

// Valid reports whether data is a single well-formed JSON value, optionally surrounded by
// whitespace, with no trailing content. It does not allocate.
//
// It accepts exactly what [DecodeAny] accepts, which differs from encoding/json.Valid:
//
//   - Numbers follow the scanner's arithmetic, not the JSON grammar: +1, 01, 5. and .5
//     are accepted, and a magnitude that overflows a float64 (1e309) is rejected.
//   - Every byte <= 0x20 between tokens is whitespace, not just the four JSON names.
//   - A raw control byte inside a string is accepted.
//
// Everything else is checked strictly, including trailing commas, escapes and keywords.
// Duplicate keys, invalid UTF-8 and unpaired surrogate escapes are accepted. Nesting
// deeper than [MaxDepth] is rejected.
//
// For a generated UnmarshalJSON, Valid is a guide rather than an equivalence. The decoder
// is stricter where a value does not fit the type of its field. It is looser where an
// unknown field's value is skipped by balancing brackets, and where an integer field
// reads a run of digits and stops, so that 1.2.3 decodes as 1.
func Valid(data []byte) bool {
	i := unstable.SkipWS(data, 0)
	i, err := unstable.SkipValueStrict(data, i)
	if err != nil {
		return false
	}
	return unstable.SkipWS(data, i) == len(data)
}
