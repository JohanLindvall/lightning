# Development workflow

[Documentation](../README.md) · [Contributing](../../CONTRIBUTING.md)

Run commands from the repository root. The [Makefile](../../Makefile) lists the targets.

## Commands

- `make lint` covers both architectures, because `unused` sees only the files selected
  by build tags.
- `make vet` checks only the host's assembly. Also run `GOARCH=arm64 go vet ./...` or
  `GOARCH=amd64 go vet ./...` for the other architecture.
- `make sveasm-check` needs an aarch64 GNU `as`: `$SVEAS`, `aarch64-linux-gnu-as`, or a
  native one.
- `make bench-test` runs the `bench/` tests, which `go test ./...` cannot reach.
- Inline costs: `go build -gcflags=-m=2`. They differ per architecture, so check both.
- Remaining bounds checks: `go build -gcflags=-d=ssa/check_bce ./pkg/...`.
- **Before pushing assembly**, run:
  - `GOTOOLCHAIN=go1.25.0 go build -a ./... && GOTOOLCHAIN=go1.25.0 go vet ./...`, the
    `go.mod` minimum. Without `-a`, the build cache can hide a failure.
  - `go test -race ./...`, `make lint`, and `make sveasm-check`.
  - Every dispatch arm the change touches; see [Testing rules](testing.md#testing-rules).
- **At the end of a session**, run `go test ./...` and `make fmt-check`.

## Conventions

- **Edits come in two tiers.** `Set`, `SetMany`, `SetPaths`, and `StripDefaults` are best
  effort and return only a `[]byte`. Don't add error returns or validity checks to
  them; that belongs in the `…Checked` wrappers. New edit operations take the same shape.
- **The `go` directive is the assembler minimum.** Use a `WORD` encoding for any
  mnemonic that toolchain does not accept, including SVE instructions.
- **Never hand-encode a `WORD`.** In the Makefile's `SVEASM_FILES`, the comment is the
  source of truth: write `WORD $0x00000000 // <mnemonic>` and run `make sveasm`. A second
  `//` starts prose. Inside a `#define`, write `/* <mnemonic> */` before the
  continuation backslash.
- **No legacy SSE instruction, `RET`, or tail `JMP` while the upper halves of Y0–Y15 or
  Z0–Z15 are dirty.** Intel can take a microcode assist each time; AMD measurements
  cannot detect it. The usual culprit is a GP-to-XMM `MOVQ` or `MOVL`, which Go encodes
  as legacy SSE: use `VMOVQ`, or broadcast from memory. `TestNoSSEAfterAVX` checks the
  source; on Intel, `perf record -e cpu_core/assists.sse_avx_mix/u` must record nothing.
- **Committed benchmark tables come from CI.** Never regenerate them locally.
- **Bench `data.go` files declare one top-level `Benchmark` type** with anonymous nested
  structs, so that `type benchmarkStd Benchmark` is a reflection-only baseline.
