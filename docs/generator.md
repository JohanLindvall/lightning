# Generator guide

[Home](../README.md) · [Documentation](README.md)

## Installation

Run the generator from a directive in your schema file, so that it uses the version in
your `go.mod`:

```go
//go:generate go run github.com/JohanLindvall/lightning $GOFILE
```

```sh
go get github.com/JohanLindvall/lightning@latest
go generate ./...
go mod tidy
```

Or install the binary and run it directly:

```sh
go install github.com/JohanLindvall/lightning@latest
lightning path/to/data.go
```

Generated code imports `pkg/unstable`, which is not a stable API, so keep the generator
and runtime at the same version and regenerate after upgrading. Commit generated
decoders if downstream builds will not run generation.

## How it works

For each `FOO.go`, the generator writes `FOO_unmarshal.go` with an `UnmarshalJSON`
method for every [root type](#root-types). Types may refer to types in other files of
the same package, but only the input file's types get methods.

A sibling file is skipped with a warning if it imports a package under a different
name than the input file does, because generated code uses the input file's names.

Struct tags name keys as in `encoding/json`, and take these options:

| Struct tag option | Effect |
|---|---|
| `json:"a\|b\|c"` | [accept alternate names](options.md#alternate-field-names) |
| `json:"-"` | skip the field |
| `,nocopy` | [alias the input](options.md#the-nocopy-tag-option) instead of copying |
| `,lax` | [ignore a value of the wrong type](options.md#the-lax-tag-option) |
| `,unwrap` | [decode a document embedded in a string](options.md#the-unwrap-tag-option) |
| `,reader=func` | [call a custom field reader](options.md#the-reader-tag-option) |
| `,number` | [decode numbers in an `any` field as `json.Number`](options.md#the-number-tag-option) |
| `,omitempty` `,omitzero` | accepted and ignored (encode-only) |

Directives in a type's doc comment apply to the whole root:

| Comment directive | Effect |
|---|---|
| [`//lightning:emptyslice`](options.md#lightningemptyslice) | decode `[]` to a non-nil slice |
| [`//lightning:strict`](options.md#lightningstrict) | reject unknown keys |
| [`//lightning:compact`](options.md#lightningcompact) | assume no whitespace between tokens |
| [`//lightning:nocopy`](options.md#lightningnocopy) | alias the keys and elements of a slice or map root |
| [`//lightning:destructive`](options.md#the-lightningdestructive-directive) | unescape strings into the input buffer |
| [`//lightning:arena`](options.md#lightningarena) | allocate small number slices in chunks |
| [`//lightning:root`](#root-types) | generate a method for this type too |

## Supported types

- `string`, `bool`, all sized integers, `float32`, and `float64`, and types defined over
  them, such as `type Severity string`.
- `time.Time` (RFC 3339), `json.RawMessage`, and `json.Number`.
- Structs, slices, arrays, pointers, and maps with string or integer keys. A
  non-numeric name for an integer key is `ErrBadNumber`.
- `any`. Interfaces with methods or type sets are not supported.
- `[]byte`, from base64 or an array of numbers; `[N]byte`, from numbers only.

An array shorter than `[N]T` leaves the remaining elements zero, and extra elements are
discarded.

**Types with their own `UnmarshalJSON`** are delegated to, wherever they appear and
including for `null`. The generator never writes a method for them. Types from other
packages are always delegated to, apart from the three named above, and fail to
compile if they have no such method.

**Embedded structs** are promoted by the same rules as in `encoding/json`, with two
limits:

- A struct from another package cannot be promoted, and fails generation. Name it as a
  field, or give it a [custom reader](options.md#the-reader-tag-option). `time.Time`,
  `json.RawMessage`, and `json.Number` decode as a field named after the type.
- An embedded type with its own `UnmarshalJSON` is decoded as a named field. See the
  [compatibility guide](compatibility.md#differences-from-encodingjson).

### Reusing a decode target

Decoding repeatedly into one value reuses its slices, maps, and pointers, which is the
cheapest way to decode many documents:

```go
var v Log
for _, doc := range docs {
    if err := v.UnmarshalJSON(doc); err != nil {
        return err
    }
    use(&v)
}
```

What remains from the previous document:

- **An absent field keeps its value**, including inside nested structs and non-nil
  pointers. Zero the target yourself if absent should mean zero.
- **An explicit `null` resets the field**, except that nested structs and `[N]T` are left
  as they were. This [differs from `encoding/json`](compatibility.md#differences-from-encodingjson)
  for strings, booleans, numbers, and times.
- **Slices are replaced**, reusing the backing array. Their elements, like those of
  arrays, start from zero.
- **Maps are merged** into the existing entries. Clear the map yourself if it should
  hold only the latest document. Each value read starts from zero.

`encoding/json` instead decodes slice and array elements into what they already hold:

```go
v.UnmarshalJSON([]byte(`{"items":[{"a":1,"b":"one"}]}`))
v.UnmarshalJSON([]byte(`{"items":[{"a":2}]}`))
// Lightning:      v.Items == [{A:2, B:""}]
// encoding/json:  v.Items == [{A:2, B:"one"}]
```

## Root types

A root is a struct, slice, or map type that no other type in the file uses:

```go
type Records []Record          // a JSON array at the root
type ByID    map[string]Record // a JSON object used as a data map
```

If types refer to each other in a cycle that nothing else enters, they are all roots.

Add any `//lightning:` directive to also generate a method for a type that another one
uses. Use `//lightning:root` if you need no other directive.

The same applies to a type defined over another, which otherwise gets no method. Use it
to decode a type's fields from its own `UnmarshalJSON` without recursion:

```go
//lightning:root
type rawRule Rule

func (r *Rule) UnmarshalJSON(data []byte) error {
    if err := (*rawRule)(r).UnmarshalJSON(data); err != nil {
        return err
    }
    return r.validate()
}
```

For a document of unknown shape, use [`json.DecodeAny`](json.md#decoding-into-any).

### Declarations that get no method

Generic types and aliases are skipped with a warning. Fixed-size arrays and defined
scalars are skipped silently, but still work as field types. Generation fails if no root
remains.

A type whose name collides with an identifier in the generated code, such as `data`,
`key`, or `max`, is an error; rename it.

## Recursive types

Schemas may refer to themselves, directly or through other types:

```go
type Node struct {
    Name string  `json:"name"`
    Kids []*Node `json:"kids"`
}
```

Their decoders return `ErrMaxDepth` beyond 10 000 levels, because a Go stack overflow
cannot be recovered from.
