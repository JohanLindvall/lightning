# Repository layout

[Documentation](../README.md) · [Contributing](../../CONTRIBUTING.md)

- `main.go`: the generator. Tests are in `generator_test.go`; `TestGenerate` is the
  generate-then-compile table.
- `conformance/`: end-to-end tests against a generated decoder, which `make generate`
  rebuilds. All `*_unmarshal.go` files are gitignored except the example's.
- `example/`: the schema, committed decoder, and runnable examples shown on pkg.go.dev.
- `pkg/json`: the public API, built on `pkg/unstable`.
- `pkg/unstable`: the runtime for generated decoders, where most performance work
  happens. Number readers, arrays and growth, strings, dynamic values, validation, and
  skipping each have their own files. `*_{amd64,arm64}.go` hold the CPU dispatch flags,
  and `*_other.go`, `simd_scalar.go`, and `skipfast_noasm.go` the portable fallbacks.
- `internal/sveasm`: derives `WORD`-encoded arm64 instructions from their comments; see
  [Conventions](workflow.md#conventions).
- `bench/`: a separate module, which keeps competitor libraries out of the main
  module's dependencies. It has one directory per case. `run_bench.sh` runs the
  comparison suite, and `pkg_bench.sh` in the repository root runs the main module's
  microbenchmarks.
