# Reading and parsing JSON

[Home](../README.md) · [Documentation](README.md)

Use `github.com/JohanLindvall/lightning/pkg/json` without generating a decoder.
Signatures are in the [API reference](https://pkg.go.dev/github.com/JohanLindvall/lightning/pkg/json).

## API at a glance

| Goal | Functions |
|---|---|
| Read | [`Lookup`, `Get`, `GetMany`, `GetPaths`, `ObjectEach`, `ArrayEach`, `ArrayEachIndex`](#key-lookups) |
| Interpret | [`KindOf`, `String`, `Bool`](#key-lookups), [`ParseInt`, `ParseUint`, `ParseFloat`](#number-parsing), [`DecodeAny`, `DecodeAnyNumber`](#decoding-into-any) |
| Edit | [`Set`, `SetMany`, `SetPaths`](editing.md#setting-a-value), [`StripDefaults`](editing.md#stripping-default-fields), and their [`…Checked` forms](editing.md#checked-edits) |
| Escape | [`EscapeString`, `EscapeStringInto`, `UnescapeString`, `UnescapeStringInto`, `UnescapeStringCopy`](#string-escaping-and-unescaping) |
| Validate | [`Valid`](#checking-validity) |
| Stream | [`NewReader`](streaming.md#streaming) |

The readers, walkers, and `DecodeAny` have `…Compact` twins that assume there is no
whitespace between tokens, as in `json.Marshal` output. They are faster, but may fail
on input that breaks the assumption. Whitespace around the document is still accepted.

## Key lookups

These functions find values without decoding the rest of the document:

```go
keys := []string{"ClientIP", "EdgeResponseStatus", "RayID"}
vals, err := json.GetMany(data, keys, scratch[:0])
// vals[0] == []byte(`"203.0.113.23"`), vals[1] == []byte("599"), …
```

Returned values are raw tokens that **alias the input**, so keep it unchanged while
using them. Strings keep their quotes and escapes; containers span their brackets.

- `Get` walks a path of object keys and returns the value and its offset. `Lookup`
  omits the offset. Without keys, they return the root value. A missing key is
  `ErrKeyNotFound`.
- `GetMany` reads several root keys in one pass, and `GetPaths` several nested paths.
  Each result slot matches its request; an absent key leaves `nil`, not an error.
- On malformed input, `GetPaths` may return an error along with results. Each path
  still resolves as if it had been requested alone.
- `ObjectEach`, `ArrayEach`, and `ArrayEachIndex` call a function for each member or
  element of the container at a path. A `null` there is treated as an empty container.
- `KindOf` classifies a value by its first byte, and matches literals whole. It does
  not validate the rest of the value.
- `String` decodes a string token. Without escapes, the result aliases the input.
- `Bool` reads `true` or `false`. Anything else, `null` included, is `ErrExpectBool`.

Return `ErrStop` from a callback to end a walk early without an error. Any other
error stops the walk and is returned:

```go
var first []byte
err := json.ArrayEach(data, func(v []byte) error {
    if matches(v) {
        first = v
        return json.ErrStop
    }
    return nil
})
```

## Decoding into `any`

`DecodeAny` produces the same Go types as `encoding/json` does for `any`.
`DecodeAnyNumber` keeps numbers as `json.Number`. Content after the value is an error,
and so is nesting deeper than 10 000 levels (`ErrMaxDepth`).

The result never aliases the input. Numbers and short strings share small chunks, so
retaining one value from a large result can keep a few KiB alive. Copy such values,
with `strings.Clone` for example, if you keep a few from many documents. This also
applies to `any`, `[]any`, and `map[string]any` fields in generated decoders.

## Checking validity

`Valid` reports whether the input is one well-formed value by Lightning's rules,
without allocating. It accepts exactly what `DecodeAny` accepts.

It differs from `encoding/json.Valid` here:

| Input | `Valid` | `encoding/json.Valid` | Why |
|---|:--:|:--:|---|
| `01`, `+1`, `.5`, `5.` | ✅ | ❌ | numbers are checked by parsing them, not by grammar |
| `"…<0x09>…"` (raw control byte) | ✅ | ❌ | strings stop only at `"` and `\` |
| `{"a":<0x00>1}` | ✅ | ❌ | every byte `<= 0x20` is whitespace |
| `1e309` | ❌ | ✅ | overflows `float64` |

Duplicate keys, invalid UTF-8, and unpaired surrogates are accepted.

`Valid` does not predict whether a generated `UnmarshalJSON` will succeed. A generated
decoder also rejects values of the wrong type. It is more lenient in two places:
values of unknown fields are skipped without validation, so `{"zzz":[1,,2]}` decodes
if there is no `zzz` field, and integer fields stop after the digits, so
`{"n":1.2.3}` reads `n` as `1`.

## Errors

Errors are exported sentinels, such as `ErrKeyNotFound`, `ErrInvalidJSON`, and
`ErrTruncated`; match them with `errors.Is`. Errors from a [stream's](streaming.md#streaming)
underlying reader are wrapped, so `errors.Is` reaches those too.

## String escaping and unescaping

These functions work on a string body, without its quotes.

| Function | Result |
|---|---|
| `UnescapeString` | aliases the input if it has no escapes, otherwise a new string |
| `UnescapeStringInto` | aliases the input if it has no escapes, otherwise the output buffer |
| `UnescapeStringCopy` | always an independent string, for values that outlive the input |
| `EscapeString` | writes to a `strings.Builder` |
| `EscapeStringInto` | appends to a slice |

`UnescapeStringInto` can decode in place with `in[:0]` as its output, since unescaping
never lengthens a string. Escaping can lengthen one up to six times, so the output of
`EscapeStringInto` must not overlap its input.

Escaping covers `"`, `\`, and control bytes, and replaces invalid UTF-8 with U+FFFD as
`encoding/json` does. `/` is left as is.

## Number parsing

`ParseFloat`, `ParseInt`, and `ParseUint` parse a whole token without surrounding
whitespace. They also read quoted numbers once the quotes are removed.

- `ParseFloat` returns the same value as `strconv.ParseFloat`.
- All three accept a leading `+` and leading zeros.
- The integer parsers return `ErrBadNumber` for a fraction, an exponent, or a value
  outside the type. They never truncate. `ParseUint` rejects `-`.
