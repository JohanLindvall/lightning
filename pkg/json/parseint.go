package json

import "github.com/JohanLindvall/lightning/pkg/unstable"

// ParseInt parses b as an int64. b must be exactly one integer token with no surrounding
// whitespace: an optional '-' or '+' followed by decimal digits, leading zeros allowed.
// Anything else, including a fraction, an exponent or a magnitude outside int64, is
// ErrBadNumber.
func ParseInt(b []byte) (int64, error) { return unstable.ParseInt(b) }

// ParseUint parses b as a uint64, with [ParseInt]'s grammar except that a '-' is
// ErrBadNumber.
func ParseUint(b []byte) (uint64, error) { return unstable.ParseUint(b) }
