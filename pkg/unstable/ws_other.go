//go:build !amd64

package unstable

// skipWSSpaceShortcut keeps SkipWSRun's all-spaces test off amd64, where the instructions
// it saves matter more than the taken branch it costs; see ws_amd64.go.
const skipWSSpaceShortcut = true
