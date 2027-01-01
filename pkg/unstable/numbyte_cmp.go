//go:build amd64

package unstable

// isNumberByte reports whether c continues a number token. On amd64 comparisons are
// faster than numbyte_table.go's table, whose load latency lands on the loop's exit
// branch.
func isNumberByte(c byte) bool {
	return (c >= '0' && c <= '9') || c == '.' || c == 'e' || c == 'E' || c == '+' || c == '-'
}
