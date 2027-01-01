# Tags and directives

[Home](../README.md) · [Documentation](README.md)

Field tags apply to one field. A `//lightning:` directive in a type's doc comment
applies to every decoder generated for that root, including nested types. A type
shared by several roots follows the directives of the root decoding it.

## The `nocopy` tag option

String and `json.RawMessage` fields copy their bytes by default. With `nocopy`, they
alias the input, which you must keep unchanged while using the result:

```go
type Log struct {
    RayID string          `json:"RayID,nocopy"`
    Body  json.RawMessage `json:"Body,nocopy"`
}
```

`nocopy` propagates through slices, maps, and pointers, but not into structs, whose
own tags apply.

Strings with escapes still need memory. They are carved from shared chunks of up to
16 KiB, so a retained string can keep its chunk alive. This applies with or without
`nocopy`.

## The `//lightning:destructive` directive

Unescape `nocopy` strings **into the input buffer**, so that even escaped strings cost
no allocation:

```go
//lightning:destructive
type Log struct {
    RayID   string `json:"RayID,nocopy"`
    Message string `json:"Message,nocopy"`
}
```

This destroys the input: it is no longer valid JSON afterward, and must not be read
again or shared. Use it when you own the buffer and discard it after decoding.

## Alternate field names

Separate several names with `|`. Any of them fills the field, and the last occurrence
in the document wins:

```go
type Log struct {
    EdgeResponseStatus int64 `json:"EdgeResponseStatus|AnotherField"`
}
```

Options follow as usual: `json:"Name|Title,nocopy"`.

## The `lax` tag option

A value of the wrong type normally fails the decode. With `lax`, it is skipped and the
field is left unchanged:

```go
type Log struct {
    Status int64 `json:"Status,lax"` // a non-number Status is ignored
}
```

A mismatch anywhere inside the value skips the whole field. Malformed JSON, such as
`[1,]`, is still an error.

On `time.Time`, including inside slices, maps, and pointers, `lax` also accepts a
space instead of `T`, and Unix timestamps as numbers or numeric strings. It infers
seconds, milliseconds, or microseconds from the magnitude, and normalizes the result
to UTC.

## The `unwrap` tag option

Decode a JSON document embedded in a string:

```go
type Envelope struct {
    Name    string  `json:"name"`
    Payload Message `json:"payload,unwrap"`
}
```

Both `"{\"id\":7}"` and its base64 form `"eyJpZCI6N30="` fill `Payload`. Base64 uses
the standard alphabet, with or without padding. A `null`, empty, or all-whitespace
string leaves the field at its zero value. Content after the embedded value is an
error.

With `nocopy`, strings in the embedded document alias the decoded buffer and keep it
alive.

## The `number` tag option

Decode the numbers in an `any` field, at any depth, as `json.Number` instead of
`float64`, like `UseNumber` in `encoding/json`:

```go
type Param struct {
    Default any `json:"default,number"` // 0.95 stays "0.95"
}
```

It applies only to fields of type `any`; elsewhere it warns and is ignored.

## The `reader` tag option

Decode a field with your own function, for example to intern repeated strings:

```go
type DayCost struct {
    Date string  `json:"date,reader=readDate"`
    Cost float64 `json:"cost"`
}

func readDate(data []byte, i int) (string, int, error) {
    return unstable.ReadStringOrNull(data, i)
}
```

The signature is `func([]byte, int) (T, int, error)`, with `T` assignable to the
field. The function can come from an imported package, such as `readers.ReadDate`, but
the tag does not count as a use of the import.

The reader receives the index of the value's first byte and returns the index just
after the value, or the error position. It must parse the whole value, handle null,
and copy any input it retains. It is not called for an absent key, and the field is
assigned only on success. It takes precedence over the type's `UnmarshalJSON`, and an
embedded field with a reader is decoded as a named field.

`reader` combines with alternate names, `lax`, and `unwrap`, but not with `nocopy` or
`number`.

## Comment directives

### `//lightning:emptyslice`

Distinguish an empty array from null:

```go
//lightning:emptyslice
type Export struct {
    Days []DayCost `json:"days"`
}
```

`{"days":[]}` gives a non-nil empty slice, `{"days":null}` gives nil, and `{}` leaves
the field unchanged. Without the directive, `[]` leaves a nil slice nil.

### `//lightning:strict`

Fail on unknown keys at any level, like `DisallowUnknownFields`:

```go
//lightning:strict
type Config struct {
    Listen string `json:"listen"`
}
```

The error is an `*UnknownKeyError` naming the key, and matches `ErrUnknownKey`.

### `//lightning:compact`

Assume there is no whitespace between tokens, as in `json.Marshal` output, and skip
the checks for it:

```go
//lightning:compact
type Log struct {
    RayID  string `json:"RayID"`
    Status int64  `json:"Status"`
}
```

Input that breaks the assumption returns an error. Whitespace around the whole
document is still accepted.

### `//lightning:nocopy`

A slice or map root has no field to tag. This directive aliases its own string
elements or map keys to the input, with the same contract as the
[tag](#the-nocopy-tag-option):

```go
//lightning:nocopy
type Index map[string]Record
```

Structs inside it keep their own field tags. On a struct root, use field tags instead.

### `//lightning:arena`

Carve small `float64` and integer slices from shared chunks instead of allocating each
one. This suits documents with many thousands of tiny arrays, such as meshes and
animations:

```go
//lightning:arena
type Animation struct {
    Keys []Key `json:"keys"`
}
type Key struct {
    Pos []float64 `json:"pos"`
    Rot []float64 `json:"rot"`
}
```

One retained slice keeps its whole 4 KiB chunk alive, so use this when you discard the
result as a unit. The results are ordinary slices, and appending to one does not
affect its neighbors.
