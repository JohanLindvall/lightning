# Editing JSON

[Home](../README.md) · [Documentation](README.md)

Edit raw JSON with `github.com/JohanLindvall/lightning/pkg/json`. Use the
[checked forms](#checked-edits) when inputs or keys are untrusted.

## Stripping default fields

`StripDefaults` drops object members and array elements whose value is a default, and
any container that this leaves empty:

```go
defaults := [][]byte{[]byte(""), []byte("0"), []byte("none"), []byte("false")}
keep := [][]byte{[]byte("WallTimeMs")} // retained even when the value is a default
scratch = json.StripDefaults(record, scratch[:0], defaults, keep, json.AssumeCompact)
// {"a":0,"b":"x","e":"","WallTimeMs":0}  ->  {"b":"x","WallTimeMs":0}
```

- A default is compared with the bare token: a string's contents without quotes, or
  the literal number or keyword. Include `[]byte("")` to drop empty strings.
- Dropping array elements reindexes the array.
- Empty `{}` and `[]` are always dropped, whatever `defaults` holds.
- `keep` names object keys. It overrides every rule above for that member, and has no
  effect on array elements.
- The result can be empty, if everything in the document is a default.

Pass `input[:0]` as `output` to strip in place, or a reused buffer to avoid
allocation. Otherwise `input` is not modified.

The whitespace mode is one of:

- `RemoveWhitespace` (the zero value): accept any whitespace, write compact output.
- `AssumeCompact`: faster, but misreads input with whitespace between tokens.
- `PreserveWhitespace`: keep whitespace around surviving content, except between a
  value and the comma after it.

## Setting a value

`Set` edits one path, `SetMany` several keys of the root object, and `SetPaths`
several nested paths. Each rewrites the document once:

```go
// {"a":{"b":1}}  ->  {"a":{"b":1},"c":[true]}
out = json.Set(doc, out[:0], []byte("[true]"), []string{"c"})

// {"a":1,"b":2}  ->  {"a":1,"b":9,"c":3}
out = json.SetMany(doc, out[:0], [][]byte{[]byte("9"), []byte("3")}, []string{"b", "c"})

// {"a":{"b":1}}  ->  {"a":{"b":9,"c":8}}
out = json.SetPaths(doc, out[:0], [][]byte{[]byte("9"), []byte("8")},
	[][]string{{"a", "b"}, {"a", "c"}})
```

- Missing members and intermediate objects are created. A non-object in the way is
  replaced by an object.
- An empty path replaces the whole document. In `SetPaths`, when one path is a prefix
  of another, the shorter wins.
- A key requested twice uses its first entry. A duplicate key in the document has its
  first occurrence edited.
- Surplus keys or paths without a matching `rawVal` are ignored.
- Each `rawVal` is inserted verbatim and must be one well-formed JSON value.
- **Created keys are written without escaping.** A key containing `"`, `\`, or a
  control byte corrupts the document, and a crafted key such as `x":1,"role` injects
  members. Never build a path from untrusted input with these functions.
- `out` must not alias `in`. Reuse it to avoid allocation.

## Checked edits

The functions above are best effort: on malformed input they return a passthrough or
a partial rewrite rather than an error. `SetChecked`, `SetManyChecked`,
`SetPathsChecked`, and `StripDefaultsChecked` validate the arguments and the result
with [`Valid`](json.md#checking-validity), and return an error:

```go
out, err := json.SetChecked(untrusted, out[:0], []byte(`{"ok":true}`), []string{"result"})
if err != nil {
    return err
}
```

| Error | Cause |
|---|---|
| `ErrInvalidJSON` | Malformed document, inserted value, or result |
| `ErrValueCount` | Fewer values than keys or paths |
| `ErrUnsafeKey` | A key or path element that would need escaping |

On error the returned slice is `nil`. `AssumeCompact` remains your promise and is not
checked. Stripping everything is not an error: `StripDefaultsChecked` returns an
empty slice in every whitespace mode, so test `len()` before forwarding the result.
