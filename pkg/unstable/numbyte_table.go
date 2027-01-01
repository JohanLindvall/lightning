//go:build !amd64

package unstable

// isNumberByte reports whether c continues a number token. Off amd64 a table is faster
// than numbyte_cmp.go's comparisons, all of which must fail on the byte that ends a
// token.
func isNumberByte(c byte) bool { return numberByte[c] }

var numberByte = [256]bool{
	'0': true, '1': true, '2': true, '3': true, '4': true,
	'5': true, '6': true, '7': true, '8': true, '9': true,
	'.': true, 'e': true, 'E': true, '+': true, '-': true,
}
