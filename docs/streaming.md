# Streaming JSON

[Home](../README.md) · [Documentation](README.md)

Walk an `io.Reader` through a bounded buffer with `github.com/JohanLindvall/lightning/pkg/json`.

## Streaming

A `Reader` walks a document as it arrives, instead of buffering it whole for the
[in-memory walkers](json.md#key-lookups):

```go
r := json.NewReader(resp.Body)
err := r.ArrayEach(func(series []byte) error {
    // series is one complete element, in the reader's buffer
    return json.ArrayEach(series, handlePoint, "values")
}, "data", "result")
```

`ArrayEach`, `ObjectEach`, and `Get` follow the in-memory contracts for paths, errors,
`ErrStop`, and null containers. `Elements` is `ArrayEach` as a range-over-func
iterator. `Reset` starts another document with the same buffer. `Consumed` and
`Buffered` let you hand the rest of the stream to another reader.

**A value is valid only until the callback returns**, because the next refill may
overwrite it. Copy anything you keep: `UnescapeStringCopy` for a string body,
`strings.Clone` for a key, `append([]byte(nil), v...)` for raw bytes.

**Memory is bounded by the largest value you visit.** The buffer starts at
`WithBufferSize` (64 KiB by default) and grows only when one value does not fit. A
value over `WithMaxElement` (64 MiB by default) fails with `ErrElementTooLarge`.
Values the walk does not want are streamed past without being buffered whole.

Editing, `StripDefaults`, `Valid`, `DecodeAny`, and generated `UnmarshalJSON` methods
need the whole document and do not stream.

**Several paths, forward only.** Each call continues from where the previous one
stopped, so request paths in document order:

```go
status, _ := r.Get("status")
kind, _ := r.Get("data", "resultType")
_ = r.ArrayEach(series, "data", "result")
stats, _ := r.Get("data", "stats")   // follows result inside data
warnings, _ := r.Get("warnings")     // follows data
```

A key the walk has already passed, or one inside a value already read whole, returns
`ErrKeyNotFound`. A miss consumes the rest of the object it searched. After a call
without keys has walked the root, nothing is left to find.
