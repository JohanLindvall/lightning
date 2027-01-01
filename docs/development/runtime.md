# Runtime internals

[Documentation](../README.md) · [Contributing](../../CONTRIBUTING.md)

Contracts and performance constraints for `pkg/unstable`.

## Numbers

- **Floats** try Clinger's fast path, then Eisel-Lemire, then `strconv`, and must match
  `strconv` bit for bit. `ReadFloat64OrNull` is a straight-line fast path for common
  shapes. Anything else goes whole to `readFloatSlow`, which is both fallback and oracle
  and owns null and errors. The fast path must beat it on every shape in
  `BenchmarkScanFloatShapes`.
- Leading fraction zeros do not count toward the 19-digit budget.
- **Integer readers wrap on overflow** and stop after the digits. arm64 folds a word at a
  time. amd64 keeps a byte loop with an eight-digit step, because a word fold lengthens
  the cursor's chain.
  - Don't simplify `n *= 5; n = int64(d) + n<<1`, which compiles to fewer instructions
    than `n*10 + d`.
  - Keep `ParseInt` and `ParseUint` written out; a shared generic body is much slower.
- **`ParseInt` and `ParseUint` know the token length** and check overflow. They must not
  read outside their argument.
- **Batched array readers** must match the generated loop exactly: null, overflow, and
  errors. They store the result on every return, errors included.
- `ReadNumberOrNull`, `ReadFloat64OrNull`, and `Valid` accept the same numbers, including
  `01`. `SkipNumber` measures a token without validating it.

## Strings

- **Escaped strings are carved from a pooled chunk**, exactly sized and never reused.
  Chunk size is bounded by the document and by `escapeChunkMax`, and large strings get
  their own allocation. Preserve this bound on retention. Keep no adaptive state in the
  pooled object, since pools empty at every collection. The gain is in garbage
  collection, which `BenchmarkEscapeScratch` cannot show.
- **`NoBackslash4/8/16` windows must cover every byte.** A wrong bound silently returns
  escapes verbatim.
- The invalid marker in `hexNibble` must sit at bit 16, above any combination of four
  valid digits.
- **Destructive unescaping is safe because output only shrinks**, so writes trail reads
  and never reach the closing quote. Only `nocopy` strings change.

## Slices: presize, growth, reuse, arena

- **Presize counts are hints.** A miscount costs memory, never correctness. Each is
  clamped to what its bytes could hold, so that crafted input cannot buy more memory
  than an honest document of the same size.
- **`slicePresize` declines elements that are expensive to skip**, because the decoder
  would walk them twice.
- **Growth doubles** through `GrowSlice`; plain `append` grows more slowly and copies more.
  Root slices, and nested slices of elements with pointers, extrapolate from progress
  through the JSON instead. `ScanWorth` gates the extra scan that the nested case needs.
- **Decode elements in place** in the new slot; a local that is then appended allocates
  per element.
- **Reuse.** Slices keep their backing, maps merge, arrays are zeroed first, and non-nil
  pointers are reused. Slices in map values or `lax` fields decode into fresh storage.
- A failed base64 decode must publish the prefix it wrote: the old length would splice
  two documents.
- **Arena** slices have `len == cap`, so that appending cannot overwrite a neighbor.
  Never call `Reset`; readers rely on zeroed, unshared regions.

## Whitespace

- **Every byte `<= 0x20` is whitespace, everywhere.** Anything that trims or bounds a
  token must use the same rule, or it disagrees with the rest of the library.
- `SkipWSRun` must stay inlinable on both architectures. Its all-spaces shortcut is on
  only for arm64, since the extra branch costs more on amd64.

## Dynamic `any`, `Valid`, depth bounds

- **`anyState`** is the pooled working memory of one dynamic decode. Elements wait on its
  stacks until their container closes, so that containers get their exact size.
  Carves follow the escaped-string rules: exclusive, never reused, bounded retention. A
  long string must not take a header from a shared chunk, or a neighbor would pin its
  body. `release` must clear what was written.
- Maps with `nocopy` keys, and arena roots, keep the generated loop.
- **`Valid(data)` is true exactly when `DecodeAny` accepts `data`**
  (`FuzzValidMatchesDecodeAny`). It wraps `SkipValueStrict`, which `lax` fields also use.
  Since `Valid` ignores the end offset, test that separately: a wrong one makes a `lax`
  field resume mid-value.
- Error offsets are part of the contract. `Valid` reports a bad `\u` at the `u`, and
  `readUnicodeEscape` at the first hex digit, so don't merge them.
- **Every recursive walker carries a depth**, because a stack overflow is fatal. The block
  skip is iterative and accepts any depth.
- **Generated recursion is bounded only where a type cycle exists**
  (`computeDepthThreading`). Struct decoders count a level, and so do container decoders
  whose element is a named slice or map type on a cycle, which covers cycles without a
  struct. `g.reserve` records this before the body is generated, because a
  recursive call inside it must use the same signature.

## Time

`ReadTimeOrNull` unescapes before parsing. `time.Parse` copies its input into its errors,
so passing it aliased input is safe.
