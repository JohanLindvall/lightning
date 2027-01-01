# Lightning documentation

[Home](../README.md) · [Quick start](../README.md#quick-start) · [API reference](https://pkg.go.dev/github.com/JohanLindvall/lightning/pkg/json) · [Contributing](../CONTRIBUTING.md)

## User guides

| Guide | What it covers |
|---|---|
| [Generator](generator.md) | Installation, supported types, root selection, reuse, embedding, and recursive schemas |
| [Tags and directives](options.md) | `nocopy`, `destructive`, alternate names, `lax`, `unwrap`, `number`, custom readers, and root directives |
| [Reading and parsing JSON](json.md) | Lookups, iteration, dynamic values, validity, errors, strings, and numbers |
| [Streaming](streaming.md) | Bounded buffering, callback lifetimes, and forward-only paths |
| [Editing JSON](editing.md) | `Set`, `SetMany`, `SetPaths`, `StripDefaults`, and checked edits |
| [Compatibility](compatibility.md) | Differences from `encoding/json`, input validation, and ownership contracts |
| [Performance and CPUs](performance.md) | Running benchmarks, CPU features, and portable fallbacks |

The [runnable examples](https://pkg.go.dev/github.com/JohanLindvall/lightning/example)
work in your browser; their [source](../example) includes a schema and its generated
decoder.

`pkg/json` is the public API. `pkg/unstable` supports generated decoders and is
not a stable API for application code.

## Developer guides

| Guide | Read when… |
|---|---|
| [Repository layout](development/layout.md) | Finding source files, tests, or benchmark cases |
| [Workflow and conventions](development/workflow.md) | Building, formatting, linting, or preparing an assembly change |
| [Testing](development/testing.md) | Adding regression coverage or changing a contract |
| [Benchmarking](development/benchmarking.md) | Measuring a change or designing a benchmark |
| [Generator internals](development/codegen.md) | Changing templates, type discovery, imports, or generated reads |
| [Runtime internals](development/runtime.md) | Changing numbers, strings, allocation, whitespace, or validation |
| [SIMD and assembly](development/simd.md) | Changing scanners, kernels, or CPU dispatch |
| [Toolkit internals](development/toolkit.md) | Changing lookup, editing, streaming, or escaping |

## Credits

- [simdjson](https://github.com/simdjson/simdjson) (Geoff Langdale and Daniel Lemire)
  and [minio/simdjson-go](https://github.com/minio/simdjson-go): SWAR digit parsing,
  nibble-table classification, and the inside-string bitmask.
- [sonic-rs](https://github.com/cloudwego/sonic-rs) (ByteDance/CloudWeGo) and the
  [JSONSki](https://github.com/AutomataLab/JSONSki) paper: the SIMD container skip.
- William Clinger's fast path and the
  [Eisel–Lemire](https://github.com/fastfloat/fast_float) algorithm (Michael Eisel and
  Daniel Lemire): float parsing.
- [minio/simdjson-go](https://github.com/minio/simdjson-go/tree/master/testdata) and
  [go-json-experiment/jsonbench](https://github.com/go-json-experiment/jsonbench):
  benchmark documents.
