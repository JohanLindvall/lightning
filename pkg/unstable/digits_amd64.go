//go:build amd64

package unstable

// readerWordFold selects how ReadInt64OrNull and ReadUint64OrNull fold a digit run. It is
// off on amd64: digitRun puts the cursor on a load-mask-count-add chain that the next
// member's key scan waits on, where a byte loop advances it under a predicted branch. See
// digits_other.go.
const readerWordFold = false
