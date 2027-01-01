# Measuring performance

[Documentation](../README.md) · [Contributing](../../CONTRIBUTING.md)

## Method

- **Instructions per operation decide; time confirms.** Build with
  `go test -c -ldflags=-funcalign=64`, run one benchmark under `perf stat` with `:u`
  events at `-test.benchtime=Nx` and `3Nx`, and take `(c₃ₙ − cₙ)/2N` to cancel start-up.
  Instruction counts repeat closely, while cycles drift 5–15%. Then check cycles and
  mispredicts: fewer instructions can still lose by lengthening a dependency chain.
  This needs `perf_event_paranoid` ≤ 2. Without counters, compare disassembly.
- **Interleave timing runs.** Rebuild the base, including its decoders, and alternate
  the binaries in ABBA order. Compare with `benchstat`, using `-count=8` or more. Run
  each binary from its case directory. Treat less than 2% as noise.
- **Rule out code layout.** A size change moves everything after it, and
  instruction-identical builds can differ by 5–15% or more.
  - `-funcalign=64` on both sides removes the shifts between functions, but not
    unlucky placement within one. If default and 64-byte alignment disagree, add a
    third alignment and the mispredict counter.
  - If time moved but instructions did not, it is layout. Use a case that never runs the
    changed code as a control.
  - Alignment NOPs inside a hot loop count as instructions; compare the disassembly.
  - Keep hot paths byte-identical when adding cold ones, and put new logic out of line.
- **Check the machine before and after** for stray processes. They slow both arms alike,
  so the deltas still look plausible; watch for unchanged benchmarks moving.
- **Size an idea before building it.** A chain's cumulative share in a profile is not
  all saveable, and isolated microbenchmarks over-predict end-to-end gains. Weigh
  trades by the token lengths in the corpus. If the sign depends on the document, the
  change needs a miss that costs nothing.
- **Profiles around assembly mislead.** Samples after a load or branch are often skid. A
  Go function wrapping an inlined assembly call carries the call's argument setup in
  its own time, so removing its frame does not remove that.
- **Allocated bytes cost time, more than allocation count does.** Run with and without
  `GOGC=off` to separate allocator from collector work. Compare with the `nocopy` twin
  to isolate copying, and with a reused target to isolate growth.

## Benchmarks

- Commit the benchmarks behind a change. Parameterize them by what the cost depends on,
  and use the caller's shapes: long buffers with early matches for scanners, elements
  that straddle blocks for kernels, and values at the end of the buffer.
- The case suite does not show changes to the skip path. Use `BenchmarkSkipContainer`,
  `BenchmarkSkipBlocksVariant`, and `BenchmarkSkipSmall`.
- The destructive row restores its input on each iteration, which understates the gain
  and can look like a regression on skip-heavy cases.
- **Committed tables are single CI runs, never evidence.** Runners vary up to 2× even
  within an architecture, and the arm64 tables do not say whether SVE2 ran. The
  Speedup column survives a change of host; raw times do not.

## Machines

A result on one core does not establish a win on another. Where cores disagree, the
choice is a compile-time constant per architecture, which must hold on both of its
cores. Most x86 hosts run the AVX2 bodies, so a win only in a VBMI body misses them.

- **Zen 4** is bound by both ALU ports and latency. Useful counters are
  `ex_ret_brn_misp`, `ls_bad_status2.stli_other` (failed store forwarding),
  `de_src_op_disp.decoder` (microcode), and `ex_no_retire.not_complete` (waiting on a
  chain). Never branch on the flags of `SHR r, CL`; use `SHRX` and `TEST`. Zen 4 does
  not penalize mixing SSE and AVX, so it cannot clear an amd64 body for Intel.
- **Meteor Lake** (AVX2) is front-end bound in object decoding, so count taken branches.
  Pin runs to P-cores. A broad regression with unchanged instruction counts suggests an
  SSE/AVX assist: read `assists.sse_avx_mix`.
- **Apple M2** (NEON, DotProd) hides short ALU and call-frame savings that Zen 4
  exposes. Filter profiles with `pprof -ignore='kevent|madvise|pthread'`.
- **Neoverse N2** (SVE2, DotProd) is issue-bound, so instructions are cycles and tables
  beat compare chains. Vector `MUL`, `UCVTF`, and `FDIV` share one pipe, and `MATCH` and
  other predicate operations have only one. Under Hyper-V, many events are accepted but
  read zero; check that a counter moves before trusting it.
