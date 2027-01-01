//go:build amd64

package unstable

// skipWSSpaceShortcut selects SkipWSRun's per-word test for an all-spaces word. It is off
// on amd64, where the test's extra taken branch costs more than the operations it skips.
// See ws_other.go.
const skipWSSpaceShortcut = false
