# Performance and CPU support

[Home](../README.md) · [Documentation](README.md)

Performance depends on the schema, input, allocation strategy, CPU, and toolchain,
so measure your own data.

## Benchmarks

The [`bench/`](../bench) module compares Lightning with `encoding/json`, easyjson,
sonic, goccy/go-json, and json/v2.

| Architecture | Decoder comparisons | Toolkit and runtime benchmarks |
|---|---|---|
| amd64 | [Results](../bench/results_amd64.md) | [Results](../bench/pkg_results_amd64.md) |
| arm64 | [Results](../bench/results_arm64.md) | [Results](../bench/pkg_results_arm64.md) |

These tables are single-run CI snapshots. Compare ratios within a run; a difference
between snapshots can simply reflect a different runner.

### Run locally

A focused runtime benchmark, from the repository root:

```sh
go test -run='^$' -bench=BenchmarkReadIntShapes -benchmem -count=8 ./pkg/unstable
```

The comparison suite:

```sh
BENCHTIME=3s BENCHCOUNT=8 bash bench/run_bench.sh
```

The suite needs network access for input documents and may need a newer Go toolchain
than the main module. Keep its output out of pull requests. To evaluate a code
change, follow the [measurement guide](development/benchmarking.md).

## SIMD scanning

Native code finds string ends, escapes, and structural bytes, skips whole containers,
and parses number arrays. The [SIMD developer guide](development/simd.md) covers the
kernels.

### CPU requirements

Features are detected at run time; no build tags are needed, and no optional feature
is required. Other architectures use portable implementations.

| Architecture | Features | Used for |
|---|---|---|
| amd64 | SSE2 (baseline) | Short strings, and a fallback for the scans below |
| amd64 | AVX2 | Long string runs and structural scanning |
| amd64 | AVX2 with PCLMULQDQ, BMI1, BMI2, and POPCNT | Whole-container skip |
| amd64 | AVX-512BW with the skip kernel's other requirements | Wider container skip |
| amd64 | AVX2 and BMI2 | Number-array kernels |
| amd64 | AVX-512 VBMI with each kernel's base features | Decimal, coordinate, and structural variants |
| arm64 | NEON (baseline) | String, structural, and escape scanners, and whole-container skip |
| arm64 | DotProd | Number-array kernels |
| arm64 | SVE2 | String, structural, and escape scanners |

All variants agree on well-formed input. Skipping does not validate, so its behavior
on malformed input can depend on the CPU. Use the [validation and checked
APIs](compatibility.md#limits-and-untrusted-input) where that matters.
