# SIMD and assembly

[Documentation](../README.md) · [Contributing](../../CONTRIBUTING.md)

Read the [assembly conventions](workflow.md#conventions) and [dispatch testing rules](testing.md#testing-rules) before editing a kernel.

## Native number kernels

Kernels parse integer arrays, decimal arrays, and coordinate rings, walk numbers for
`Valid`, and count elements for presizing. Each `use…` flag selects a body by CPU
feature; other architectures use scalar code.

- **A kernel takes only its own grammar** and stops anywhere else at a point the scalar
  loop can resume from. Values must be bit-identical, and every error comes from scalar
  code.
- **Select bodies in assembly** where the Go wrapper must stay inlinable: read the flag
  and branch, or tail-jump to another symbol. A body with a stack frame cannot be
  tail-jumped to. One reached only by a tail jump still needs a Go declaration for
  `go vet`.
- **Callers budget refusals.** An unproductive call costs a strike and a productive one
  resets the count, so a hopeless array costs one call and a helpful kernel survives
  one refusal. Judge a refusal by its consequence: at a ring's first point, it sends
  the whole ring to scalar code.
- **Keep loads and the sign off the cursor's chain**, and on arm64 classify the next
  block while walking the current one.
- **`Valid` walks must not accept more than the scalar walk.** A missing rule accepts bad
  JSON; an extra one only hands back early. Measure `ValidShapes/deep` when changing
  the probe that runs after every nested `[`.
- **Eisel-Lemire shortcuts in the decimal kernel** hold only for its domain of at most 19
  digits without an exponent. Test rounding that carries into the exponent, and the
  rare low-bit patterns that need refinement.

Traps:

- A comma after the array's `]` belongs to the enclosing container. Neither counts nor
  capacity bounds may include it.
- `SHRX` sets no flags. `LSL` by 64 shifts by 0. Zero `UDOT`'s accumulator first.
- An empty `out` may have a nil base.
- Restart an element that straddles windows at its first non-whitespace byte, or a long
  whitespace run loops forever.
- A stop after a `-` must back up over it.
- After a ring hands back, restore the saved count, or the point is decoded twice.

## SIMD scanning and skipping

- **`indexCloseOrEscape` must inline.** It is the hottest call in object decoding. Keep
  its wrapper to one unconditional assembly call; dispatch happens inside.
- **The amd64 string scanner starts in SSE2** and switches to AVX2 only for long strings,
  so that short ones never pay for `VZEROUPPER`. Don't make it pure AVX2. It shares
  the `SCANNER` macro with the escape scanners. Its short path is sensitive to layout;
  change it only with a measured win on cloudflare-compact.
- **Short inputs may load outside the slice but never outside its page**, as in the Go
  runtime's `IndexByte`.
- **SVE2 bodies are vector-length agnostic.** Each match set must fill every 128-bit
  segment. Predicate operations are the bottleneck on N2, so use `WHILELO` only for
  tails.
- **`structuralMask` is exact only in its lowest flagged lane.**
- **The container skip** scans 64-byte blocks: it masks out string contents and balances
  only the container's own kind of bracket. Objects and arrays of containers or strings
  use it; arrays that look numeric use `skipContainer`, which also enforces `MaxDepth`
  for nested arrays. Inputs under 64 bytes are walked bytewise.
  - Carry bits between blocks even when the work for a block without quotes or
    backslashes is skipped.
  - The final partial block rereads the last 64 bytes and shifts the bitmaps. It must be
    a shift, not a mask, so that the carried bits stay at bit 0.
  - On arm64, the scan stays NEON even on SVE2 cores, where moving predicates to general
    registers is too expensive.
- **The fast and scalar skips agree only on well-formed input.** The header of
  `skipfast.go` is the authoritative list of differences, which tests pin.
- **`go vet` does not check frame references inside macros**, so a wrong result offset in
  `maskBlock` passes. The variant differential in `TestSkipBlocksVariants` covers it.
