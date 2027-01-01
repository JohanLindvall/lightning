package unstable

// structuralMask sets the high bit of each byte lane of w that holds '"', '[', ']', '{'
// or '}'. Only the lowest set lane is certain to be a match: a borrow out of a matching
// lane can flag the one above it.
//
// The brackets of a kind differ only in bit 0x20, so ORing it in folds '[' onto '{' and
// ']' onto '}' exactly, and two tests cover all four.
func structuralMask(w uint64) uint64 {
	const (
		lo    = 0x0101010101010101
		hi    = 0x8080808080808080
		bit5  = lo * 0x20
		quote = lo * '"'
		open  = lo * '{'
		close = lo * '}'
	)
	t := w | bit5
	a := t ^ open
	b := t ^ close
	c := w ^ quote
	return ((a-lo)&^a | (b-lo)&^b | (c-lo)&^c) & hi
}
