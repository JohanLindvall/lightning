package example_test

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/JohanLindvall/lightning/example"
)

// "debug" has no field in Event, so it is skipped, as encoding/json skips it.
var data = []byte(`{
	"id": 42,
	"kind": "deploy",
	"at": "2026-10-06T12:00:00Z",
	"tags": ["prod", "eu-west"],
	"debug": {"trace": [1, 2, 3]}
}`)

// eventStd has Event's fields but not its methods, so encoding/json decodes it by
// reflection.
type eventStd example.Event

// Example decodes a document through the generated method and checks the result
// against encoding/json.
func Example() {
	var e example.Event
	if err := e.UnmarshalJSON(data); err != nil {
		panic(err)
	}
	fmt.Println(e.ID, e.Kind, e.At.Format(time.RFC3339), e.Tags)

	// json.Unmarshal calls the generated method too.
	var viaUnmarshal example.Event
	if err := json.Unmarshal(data, &viaUnmarshal); err != nil {
		panic(err)
	}

	var std eventStd
	if err := json.Unmarshal(data, &std); err != nil {
		panic(err)
	}
	got, _ := json.Marshal(e)
	again, _ := json.Marshal(viaUnmarshal)
	want, _ := json.Marshal(std)
	fmt.Println("same as encoding/json:", string(got) == string(want) && string(again) == string(want))

	// Output:
	// 42 deploy 2026-10-06T12:00:00Z [prod eu-west]
	// same as encoding/json: true
}

// Example_allocations counts the heap allocations of one decode. It has no Output section
// because the standard library's count changes between Go versions.
func Example_allocations() {
	lightning := testing.AllocsPerRun(100, func() {
		var e example.Event
		_ = e.UnmarshalJSON(data)
	})
	stdlib := testing.AllocsPerRun(100, func() {
		var e eventStd
		_ = json.Unmarshal(data, &e)
	})
	fmt.Printf("allocations per decode: lightning %.0f, encoding/json %.0f\n", lightning, stdlib)
}
