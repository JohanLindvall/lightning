// Package example is the README's opening example: a schema, its generated decoder
// (event_unmarshal.go, committed so the package builds anywhere), and runnable examples
// that check it against encoding/json.
package example

import "time"

// Your own module would run the published generator:
//
//	//go:generate go run github.com/JohanLindvall/lightning@latest $GOFILE
//
// Inside this repository the generator is the local main package, so the directive below
// has no version. TestExampleDecoderIsCurrent fails when the committed decoder is stale.

//go:generate go run github.com/JohanLindvall/lightning $GOFILE

// Event is the struct from the README.
type Event struct {
	ID   int64     `json:"id"`
	Kind string    `json:"kind"`
	At   time.Time `json:"at"`
	Tags []string  `json:"tags"`
}
