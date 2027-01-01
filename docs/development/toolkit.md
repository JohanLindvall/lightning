# JSON toolkit internals

[Documentation](../README.md) · [Contributing](../../CONTRIBUTING.md)

Implementation guidance for `pkg/json`.

## pkg/json toolkit

- **Walkers dispatch short values at the call site** instead of calling `SkipValue`,
  whose frame costs as much as the scan. Missing a byte is harmless, but claiming one
  that `SkipValue` treats differently is a bug. The array walkers are
  sensitive to layout; judge edits by instruction counts. The walkers in `set.go` keep
  `skipValueOrEnd`, which already inlines.
- **Scalar readers are small leaves**, where one surviving bounds check costs a frame. See
  [bounds checks](codegen.md#codegen-patterns-and-bounds-checks).
- **`GetPaths` resolves each path as if it were requested alone.** A failed descent is
  skipped again leniently, the walk continues, and the first error is returned. It
  cannot stop once every path is found, unlike `SetMany`, because later content can
  still be an error.
- **Setters do not allocate with a reused `out`.** Keep scratch sets in fixed arrays in
  the frame, since under `-race` appends to nil slices reach the heap. Only the root
  frame may exit early; a nested one owes its parent the offset of the closing `}`.
- **`StripDefaults` in place** relies on no write landing on bytes the walk will read
  again.
  - Containers are written speculatively and rewound if they strip to nothing. Decide
    whether to keep a member first, and snapshot its original span if the output
    aliases the input.
  - The snapshot's end comes from `SkipValue`, which can disagree with the walk on
    malformed input, so keep the guarded fallback.
  - A member that empties rewinds to just past its comma. A whitespace-only object in an
    array must not abort the walk.
  - Keep `emitField` inlinable and the whitespace skips in `handle` expanded; put new
    arms out of line.
- **Checked wrappers test keys before the edit.** An injected member is well-formed JSON,
  so validating the result would not catch it.
- `pkg/json` re-exports every error sentinel (`TestSentinelsMatchable`).

## Streaming reader

- **Scan each value once.** A value already buffered is settled with `SkipValue`;
  otherwise `ValueScanner` resumes after each refill. Rerunning `SkipValue` would be
  quadratic. After a successful scan, only a number ending exactly at the end of the
  buffer is undecided.
- **Skipping never refills to make a value fit**, so that unwanted siblings larger than
  the buffer stream past. The probe is capped so its cost follows the value, not the
  buffer.
- **`ValueScanner` has two modes.** `Reset` matches the scalar skip exactly. `ResetFast`
  uses the block scan and inherits its differences on malformed input, which is
  acceptable only where the in-memory walkers would use `SkipValue`. The block scan
  always starts outside strings, so the scanner must leave any string a chunk begins in.
- **Consume nothing before a fallback** from an inlined fast path.
- **Decode a member's key after its value**, relative to the hold position, because
  compaction moves both.
- **Paths are forward only**, because the buffer is a bounded window. The cursor state is
  described beside the `Reader` fields.

## Escaping

- **Choose SWAR or vector once per run.** Deciding per word, or inside `indexEscape`, is
  slower. The threshold is per architecture.
- **Invalid UTF-8 becomes U+FFFD.** The scan also stops at non-ASCII bytes until the first
  one, where a single `utf8.Valid` decides how to handle the rest. In `EscapeString`, a
  remainder first reached at an escape has not been checked yet, so it must go through
  `EscapeStringInto`, not `escapeValidInto`.
- `SwarNeedsEscapeOrNonASCII` guarantees only its lowest set bit.
- **There is no in-place escaping**, since output grows. Check the size direction before
  borrowing a buffer convention from a sibling function.
- Decoding passes invalid UTF-8 through; see the [compatibility guide](../compatibility.md).
