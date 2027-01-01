package json

import "github.com/JohanLindvall/lightning/pkg/unstable"

// Kind is what a JSON value is.
type Kind uint8

const (
	// KindInvalid is an empty input or a leading byte no JSON value begins with.
	KindInvalid Kind = iota
	// KindNull is the literal null.
	KindNull
	// KindBool is the literal true or false.
	KindBool
	// KindNumber is a value that opens like a number: a digit or a sign.
	KindNumber
	// KindString is a value that opens with a quote.
	KindString
	// KindArray is a value that opens with '['.
	KindArray
	// KindObject is a value that opens with '{'.
	KindObject
)

var kindNames = [...]string{"invalid", "null", "bool", "number", "string", "array", "object"}

// String names the kind, lower-case, for messages and tests.
func (k Kind) String() string {
	if int(k) < len(kindNames) {
		return kindNames[k]
	}
	return "invalid"
}

// KindOf classifies a JSON value: a whole document, or the raw bytes a read function such
// as [Get] or [ArrayEach] returned.
//
// Surrounding whitespace, every byte <= 0x20, is tolerated. A literal is matched whole,
// so nul and truex are KindInvalid. A string, number, array or object is classified by
// its opening byte alone; [Valid] says whether it is well-formed. A number opens with a
// digit, '-' or '+'.
func KindOf(raw []byte) Kind {
	i := unstable.SkipWS(raw, 0)
	if uint(i) >= uint(len(raw)) {
		return KindInvalid
	}
	c := raw[i]
	if k := kindOfByte[c]; k != kindLiteral {
		return Kind(k)
	}
	// A literal must be all that remains but whitespace. The guards are spelled uint(i+N)
	// <= uint(len(raw)) because the compiler cannot drop the slice bounds check for
	// len(raw)-i >= N.
	switch c {
	case 'n':
		if uint(i+4) <= uint(len(raw)) && string(raw[i:i+4]) == "null" && unstable.SkipWS(raw, i+4) == len(raw) {
			return KindNull
		}
	case 't':
		if uint(i+4) <= uint(len(raw)) && string(raw[i:i+4]) == "true" && unstable.SkipWS(raw, i+4) == len(raw) {
			return KindBool
		}
	default:
		if uint(i+5) <= uint(len(raw)) && string(raw[i:i+5]) == "false" && unstable.SkipWS(raw, i+5) == len(raw) {
			return KindBool
		}
	}
	return KindInvalid
}

// kindLiteral marks, in kindOfByte, the bytes that may open a literal.
const kindLiteral = 0xff

var kindOfByte = [256]uint8{
	'"': uint8(KindString),
	'{': uint8(KindObject),
	'[': uint8(KindArray),
	'-': uint8(KindNumber), '+': uint8(KindNumber),
	'0': uint8(KindNumber), '1': uint8(KindNumber), '2': uint8(KindNumber),
	'3': uint8(KindNumber), '4': uint8(KindNumber), '5': uint8(KindNumber),
	'6': uint8(KindNumber), '7': uint8(KindNumber), '8': uint8(KindNumber),
	'9': uint8(KindNumber),
	'n': kindLiteral, 't': kindLiteral, 'f': kindLiteral,
	// Every other byte is zero, KindInvalid.
}
