//go:build !amd64

package unstable

// readerWordFold makes the single-value integer readers fold digits a word at a time
// (digitRun). digits_amd64.go turns it off, where a byte loop is faster.
const readerWordFold = true
