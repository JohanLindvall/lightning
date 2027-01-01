# Compatibility and input contracts

[Home](../README.md) · [Documentation](README.md)

Read this before replacing `encoding/json`, reusing decoded values, or processing untrusted input.

## Differences from `encoding/json`

- **An explicit `null` clears a leaf field.** A `string`, `bool`, number,
  `json.Number`, or `time.Time` field is set to its zero value, where `encoding/json`
  leaves it alone. Other kinds match: a slice, map, pointer, or `any` becomes nil, a
  `json.RawMessage` takes the literal `null`, and a nested struct or `[N]T` is
  untouched. This matters only if the target starts out non-zero.
- **Key matching is exact and case-sensitive.** There is no case-insensitive fallback,
  so a mis-cased key is unknown and silently skipped. List the spellings you need:
  `json:"items|Items|ITEMS"`.
- **An empty array can leave a nil slice nil.** Use
  [`//lightning:emptyslice`](options.md#lightningemptyslice) when the distinction matters.
- **The `,string` tag option is not implemented.** The generator warns, and a quoted
  number fails with `ErrBadNumber`. Declare the field as a `string` and convert, or use
  [`unwrap`](options.md#the-unwrap-tag-option) for an embedded document.
- **Slice and array elements are reset before being decoded**, where `encoding/json`
  decodes into what they already hold. See
  [Reusing a decode target](generator.md#reusing-a-decode-target).
- **Out-of-range numbers do not fail.** Integers wrap (`300` in an `int8` stores `44`)
  and a `float32` saturates to ±Inf. Only a negative number in an unsigned field
  is an error. Decode into a wider type or `json.Number` and check the range
  yourself if it matters.
- **Number syntax is more lenient**: `01`, `+1`, `.5`, and `5.` are accepted. `1e309` is
  rejected. See [Checking validity](json.md#checking-validity).
- **Tag names are honored as written**, including names `encoding/json` considers
  invalid, such as one containing a quote. The generator warns about these.
- **An embedded type's `UnmarshalJSON` does not take over the struct.** Go promotes
  the embedded method, so `encoding/json` hands the whole document to it: with an
  embedded `time.Time` it fails, and with a `json.RawMessage` it silently leaves the
  sibling fields zero. Lightning decodes the embed as a field named after its type, and
  the siblings normally.
- **Errors are [sentinels](json.md#errors).** There is no `*json.UnmarshalTypeError` or
  `*json.SyntaxError`. Strict decoding returns an `*UnknownKeyError` with the key, and
  errors from custom readers and delegated unmarshalers are returned as supplied.
- **Invalid UTF-8 is passed through when decoding**, so a decoded string may not be
  valid UTF-8. Unpaired surrogate escapes become U+FFFD, and so does invalid UTF-8
  when escaping, as in `encoding/json`.
- **Escaped timestamps are unescaped before parsing.** Whether the standard library
  accepts them depends on the Go toolchain.
- **Duplicate keys: the toolkit takes the first.** Generated decoders keep the last, as
  `encoding/json` does, but lookups and edits in [`pkg/json`](../pkg/json) use the first
  occurrence. `ObjectEach` visits every one.
- **A failed base64 decode into a reused `[]byte`** leaves the prefix that decoded,
  not the previous value.

Trailing commas are rejected and unknown keys are skipped, as in `encoding/json`. Use
[`//lightning:strict`](options.md#lightningstrict) to reject unknown keys.

## Limits and untrusted input

- **Skipped values are not validated.** Unknown fields and the toolkit's walkers skip
  values by balancing brackets, so malformed content inside a skipped value, such as
  `[1,,2]` or `1.2.3`, can go unnoticed. The outcome for such input can depend on the
  CPU. Check untrusted documents with [`Valid`](json.md#checking-validity), and use the
  [`…Checked` edit functions](editing.md#checked-edits).
- **Nesting is limited to 10 000 levels**, as in `encoding/json`. `DecodeAny`, `Valid`,
  and decoders for [recursive schemas](generator.md#recursive-types) return
  `ErrMaxDepth` beyond that. Lookups and `Set` do not recurse per level, so they can
  read deeper documents. No input can cause a stack overflow.
- **Memory use follows the element type, not just the input size.** An array of `{}`
  decoded into a large struct needs many times its JSON size, as in `encoding/json`.
  Size your request limit against your widest element type. Preallocation is an
  estimate, bounded by the number of elements the input could hold.
- **Ranges and UTF-8 are not checked**; see the [differences](#differences-from-encodingjson).
- **Some options affect buffer ownership**:
  [`nocopy`](options.md#the-nocopy-tag-option) aliases the input,
  [`destructive`](options.md#the-lightningdestructive-directive) overwrites it, and
  retaining a slice decoded with [`arena`](options.md#lightningarena) keeps its chunk
  alive.
