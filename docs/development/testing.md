# Testing rules

[Documentation](../README.md) · [Contributing](../../CONTRIBUTING.md)

## Testing rules

- **Standard-library comparisons need a methodless twin.** With a generated
  `UnmarshalJSON`, `json.Unmarshal` calls Lightning. Compare against `type FooStd Foo`,
  without a `//lightning:` directive, which would give it a method.
  `TestStdlibTwinsAreReflectionOnly` enforces this. A twin still inherits methods
  promoted from embedded fields.
- **Pin deliberate divergences** with tests that fail if the divergence widens or
  closes, such as `TestValidDivergesFromStdlib`, and keep the
  [compatibility guide](../compatibility.md) in sync. Where standard-library behavior
  depends on the toolchain, compute its answer at run time.
- **Check that a differential reaches the shapes you care about**: duplicate keys,
  reused targets, whitespace inside kept members. A kernel that stops early passes any
  differential, so also assert that it consumed the whole input.
- **Oracles share nothing with the code under test**, including tables and scanners. The
  error sentinel and the end offset are both part of the contract.
- **Run every dispatch arm a change touches.**
  - The host runs only its widest body. Flip the `use…` flags to test narrower ones, but
    only to bodies the CPU has, or the test dies with SIGILL. A reference run must
    clear every flag the code reads, or the kernel is compared with itself.
  - One x86 machine can run them all. Build each test binary with `go test -c` and run
    it from its package directory:

    | Emulator | Arms |
    |---|---|
    | `sde64 -skx`, `-icx` or `-spr` | AVX-512BW without VBMI, and with it |
    | `qemu-x86_64 -cpu Haswell-v4`, `Nehalem`, `qemu64` | AVX2, SSE4.2, SSE2 |
    | `qemu-aarch64 -cpu cortex-a72`, `neoverse-n1` | NEON without and with DotProd |
    | `qemu-aarch64 -cpu neoverse-n2`, `max,sve-default-vector-length=64` | SVE2, 128-bit and 512-bit |
    | `qemu-riscv64`, `qemu-s390x` | pure Go, little- and big-endian |
  - Assembly is verified only once it has run; `go vet` checks only frame offsets.
    Emulators verify correctness, never speed.
- **Test new assembly bodies and window bounds against guard pages**
  (`TestAssemblyStaysInBounds`, `TestNumberKernelsStayInBounds`). Patterns must put the
  farthest load in a window's last lanes, or a wrong bound faults nowhere.
- **Fixed-window fast paths fail silently**, for example by returning escapes verbatim.
  Test every position at every length around each boundary, with the buffer's capacity
  ending at the input.
- **Resumable scanners need every chunk split**: sizes around 64, and boundaries inside
  strings. A dropped carry still passes at sizes 1, 7, and whole.
- **Allocator tests keep each buffer and read it again.** Never compare addresses, since
  freed ones recur. Zero-allocation assertions must also hold under `-race`, which
  changes inlining; use a fixed `[N]T` backing in the frame.
- **Test order-dependent logic with permutations.**
- **Generator changes**:
  - Add new shapes to `TestGenerate`. A `wantNoWarn` substring must not appear in the
    case name, which is part of the temporary path in diagnostics.
  - Compare the parent's and the tree's generator over conformance and every bench
    schema, running inside each case's directory. Output and diagnostics must be
    identical except where intended.
  - If output changes, regenerate `example/event_unmarshal.go`.
- **Prove a comment-only change** by comparing disassembly without addresses and line
  numbers; raw binaries always differ.
- **Sabotage new tests**: break the guarded code and watch them fail. Copy the file
  aside first, since `git checkout <file>` also discards your uncommitted work.
- **Test that an in-place mode gives the same bytes as a fresh buffer.**
- **Before blaming your change** for a divergence or regression, rerun the input on the
  parent commit. Build after merging parallel branches: two branches adding the same
  identifier merge cleanly and then fail to compile.
