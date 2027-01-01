# Contributing to Lightning

Documentation fixes, small reproductions, tests, and implementation changes are
all welcome; you do not need SIMD or assembly experience. For a new API or a broad
optimization, open an issue describing the use case first. Small fixes can go
straight to a pull request.

The [repository map](docs/development/layout.md) helps you find the relevant code,
and the [documentation index](docs/README.md) links the user and developer guides.

## Set up a checkout

Install Go 1.25 or newer, Git, and Make, then clone the repository or your fork:

```sh
git clone https://github.com/JohanLindvall/lightning.git
cd lightning
make generate
go test ./...
```

`make generate` builds the ignored conformance decoder, which the tests and static
analysis need.

## Make and check a change

Read [AGENTS.md](AGENTS.md) for the task-specific guides, and keep user-facing
behavior in the [user documentation](docs/README.md).

For code changes, run:

```sh
make generate
make fmt-check
make check
GOARCH=amd64 go vet ./...
GOARCH=arm64 go vet ./...
```

`make check` lints for both architectures and runs the tests. `make fix` formats
the code and tidies the module.

For documentation-only changes, check relative links and examples, then run
`make generate`, `go test ./...`, and `make fmt-check`.

Additional checks depend on the change:

| Change | What to check |
|---|---|
| Generator | Generate-then-compile cases, a comparison of both generators across schemas, and the committed example. See [testing rules](docs/development/testing.md). |
| Runtime or toolkit behavior | Errors, offsets, reused targets, and documented differences. See [testing rules](docs/development/testing.md). |
| Assembly or CPU dispatch | Every affected body on a supported CPU or emulator, plus the assembly checks in [the workflow](docs/development/workflow.md). |
| Benchmark module | `make bench-test`; `bench/` is a separate module and may need a newer Go toolchain. |
| Performance | The [measurement guide](docs/development/benchmarking.md), with reproducible results. |

## Report an issue

[Open an issue](https://github.com/JohanLindvall/lightning/issues/new/choose) with the
smallest example that shows the problem; the template lists what to include. Check
the [compatibility guide](docs/compatibility.md) when comparing against the standard
library, and remove credentials and private data from reproductions.

## Submit a pull request

Describe the problem, the resulting behavior, and the checks you ran, including any
you could not run. For a performance change, include the workload, CPU, Go version,
and paired measurements; a single timing run or a comparison between CI snapshots is
not evidence.

Only `example/event_unmarshal.go` is committed decoder output. Update it with
`cd example && go generate` when generator output changes. Keep other generated files
and local benchmark results out of the pull request; CI owns the tables in `bench/`.
