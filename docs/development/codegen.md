# Generator internals

[Documentation](../README.md) · [Contributing](../../CONTRIBUTING.md)

Read alongside the templates and comments in `main.go`.

## Codegen patterns and bounds checks

These apply to generator templates and the runtime.

- **Test cursors unsigned**: `uint(i) < uint(len(data))`. The compiler cannot prove a
  cursor returned by a reader non-negative, so a signed test leaves a check on every
  `data[i]`. Confirm an idiom with `check_bce` before relying on it:
  - Probing two bytes needs two tests; `uint(i)+1 < uint(n)` keeps both checks.
  - For a word load in a loop, test `uint(i) > uint(len(data))` once, then loop while
    `i <= len(data)-8`. Writing `i+8 <= len(data)` keeps a check per word.
  - Keep a check that sits off a latency-bound chain if removing it would add an
    operation to the chain.
- **Pass offsets, not reslices.** Scanners take a start and return an absolute index. Load
  `data[i:i+8]`, never `data[i:]`. The escape scanners are a deliberate exception.
- **`load64` and `load32` are unchecked** on amd64 and arm64. The caller proves the
  window.
- **`unsafeStr` has no empty-slice guard**, so an empty `nocopy` string may point into the
  input.
- **AArch64 immediates.** Logical operations encode only repeating bitmask constants.
  Others are rebuilt at every use, including inside loops. Run 32-bit SWAR tests in
  64-bit registers, and check the disassembly.
- **Return where you decide.** Testing a returned flag later costs a branch even when
  inlined. Copy a short shared body rather than calling it.
- **Keep data-dependent counts off the cursor's chain.** Object decoding serializes on
  the cursor. A constant advance or predicted branch lets the next loads start early;
  a computed count does not.
- **Recheck inlining on both architectures** after editing small hot functions. The
  design relies on `SkipWSRun`, `SkipNumber`, `SkipObject`, `CountArrayScalars`, and
  `IndexCloseOrEscape` being inlined, and several are near the budget of 80.

## Inline generated reads

Decoders write the common case of whitespace skips, key reads, and unknown-field
dispatch inline, and call `pkg/unstable` for the rest.

- **Inline only reads that happen once per loop.** Repeating a block per struct field
  makes wide decoders outgrow the inliner's budget, and then `IndexCloseOrEscape` stops
  inlining.
- Inlining pays when it skips work or a dispatch around short work, not when it only
  removes a frame around an assembly call.
- The block must be written out in the caller; a helper wrapping it is too large to
  inline.
- `skipUnknown` must partition values exactly as `SkipValue` does, so that the two agree
  on malformed input. An extra arm for objects does not pay for its code growth.

## Generator rules

- **Every memo key carries the variant.** Otherwise roots with different directives
  share a decoder, and a plain root can inherit in-place unescaping. `g.reserve` adds
  the prefix and directives; its caller supplies every other input to the body: the
  `nocopy` and `lax` suffixes, map key type, and `root:` marker.
- **Reserve decoder names** with `g.reserve` or `g.uniq`, never by setting `g.used`.
- **Adding a local to a template means adding it to `reservedIdents`**, so that a schema
  type with that name is rejected. A known gap: redeclaring a predeclared type, as in
  `type uint16 struct{…}`, is not detected.
- **Imports are flagged where a qualified name is emitted**, using the schema's own
  qualifier. Never scan the output, which contains JSON keys.
- **Directives warn where they cannot act**, or when a blank line detaches them from
  their type. An unknown name is an error when attached and a warning when detached.
- **Root selection must not depend on declaration order.** A type is a root when
  everything that reaches it is also reachable from it. A type defined over another is a
  root only with a directive, because the same spelling is the methodless twin.
- **Hand-written unmarshalers get the raw span**, null included, as in the standard
  library. `collectUnmarshalers` never reads a `_unmarshal.go`. For a foreign type
  without the method, the resulting compile error is the intended check.
- **Sibling types register by name only**, never in `g.order`. The reaching root emits
  their decoders under its own directives.
- **Defined scalars use the kind's own reader** and a conversion, so that null and
  `nocopy` behave as for the plain kind.
- **Strict mode copies the unknown key** into the error, which outlives the input.
- **`,number` is limited to `any` fields**; threading it into containers would affect
  every element decoder.
- **Invalid tag names are honored with a warning.** Rejecting them or adopting a
  standard-library fallback would change which key an existing decoder answers to.
- **Long keys.** The compiler inlines string comparisons only up to 16 bytes, so structs
  with longer keys switch on length and compare in chunks.
- **Trailing commas are rejected** through a first-iteration flag in every container
  loop. Wide decoders are sensitive to layout, so don't reshape the loop without
  measurements across alignments.
- **`,lax` skips a failed value with `SkipValueStrict`**, not `SkipValue`, so that
  malformed values stay errors and the outcome does not depend on the CPU.
- **Nulls.** Readers return the zero value for null, and generated code assigns it
  unconditionally, which avoids a test per leaf field. A field must behave the same
  with and without `lax` (`nullAssigns`), so change both paths and the
  [compatibility guide](../compatibility.md) together.
- **`,unwrap` bodies are whole documents.** Trailing content is an error even under
  `lax`.
- **Generated code has no comments** except its header. Explain templates in `main.go`.
  They are `fmt.Sprintf` strings, so escape `%`.
