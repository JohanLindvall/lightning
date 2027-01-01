.PHONY: all download check lint bench bench-md update-tools fix test generate vet fmt-check bench-test sveasm sveasm-check

GOPATH := $(shell go env GOPATH)
GOBIN := $(GOPATH)/bin
PATH := $(GOBIN):$(PATH)

export PATH

all: fix check

download: go.mod go.sum
	go mod download

check: lint test

# Lint both architectures: build tags hide each one's files from the other's run.
lint: $(GOBIN)/golangci-lint
	GOARCH=amd64 golangci-lint run ./...
	GOARCH=arm64 golangci-lint run ./...

test: conformance/data_unmarshal.go
	go test -cover ./...

# Build the gitignored generated sources.
generate: conformance/data_unmarshal.go

# The conformance tests need this gitignored decoder to compile.
conformance/data_unmarshal.go: conformance/data.go main.go
	go run . conformance/data.go

# Run this for every architecture: asmdecl checks only the assembly of the current GOARCH,
# and `go test` does not run it at all.
vet: conformance/data_unmarshal.go
	go vet ./...

# Covers the bench module and the generated decoders too.
fmt-check:
	@unformatted=$$(gofmt -l .); \
	if [ -n "$$unformatted" ]; then \
		echo "not gofmt-clean (run 'make fix'):"; \
		echo "$$unformatted"; \
		exit 1; \
	fi

# Regenerate the WORD-encoded SVE instructions from the mnemonics in their comments, which
# are the source of truth: the Go assembler has no SVE mnemonics. Run it after editing one.
# It needs an aarch64 GNU assembler (binutils, or binutils-aarch64-linux-gnu elsewhere).
SVEASM_FILES = pkg/unstable/simd_arm64.s pkg/unstable/intrun_arm64.s pkg/unstable/floatrun_arm64.s pkg/unstable/count_arm64.s

sveasm:
	go run ./internal/sveasm -w $(SVEASM_FILES)

# Fail if an encoding and its mnemonic disagree. Not part of `check`, since it needs the
# assembler above.
sveasm-check:
	go run ./internal/sveasm $(SVEASM_FILES)

# bench/ is a separate module, which `make test` does not reach. The other cases' tests need
# files that bench/run_bench.sh writes, and it runs them.
bench-test:
	cd bench && go test -count=1 ./get/

# Run the package microbenchmarks, then the comparison with other JSON libraries.
bench:
	go test -run='^$$' -bench=. -benchmem ./...
	bash bench/run_bench.sh

# Generate the committed results: bench/pkg_results_<arch>.md for the microbenchmarks and
# bench/results_<arch>.md for the comparison.
bench-md:
	BENCHTIME=3s bash pkg_bench.sh
	BENCHTIME=10s bash bench/run_bench.sh

# Phony, so that @latest is fetched every time.
update-tools:
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest

# Installed on demand for `check`.
$(GOBIN)/golangci-lint:
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest

fix:
	gofmt -w .
	go mod tidy
