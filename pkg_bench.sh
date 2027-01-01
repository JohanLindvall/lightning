#!/usr/bin/env bash
# Run the main module's microbenchmarks. Raw output goes to bench/pkg_results.txt and is
# rendered to bench/pkg_results_<goarch>.md.
#
# Usage: [BENCHTIME=10s] [BENCHCOUNT=6] pkg_bench.sh
set -u

cd "$(dirname "$0")"

RESULTS="bench/pkg_results.txt"
# Per architecture, so runs on different CPUs do not clobber each other's results.
RESULTSMD="bench/pkg_results_$(go env GOARCH).md"

# go test's -benchtime and -count, with Go's defaults.
BENCHTIME="${BENCHTIME:-1s}"
BENCHCOUNT="${BENCHCOUNT:-1}"

{
	echo "# lightning main-module benchmarks"
	echo "# generated $(date -u +%Y-%m-%dT%H:%M:%SZ)"
	echo "# $(go version)"
	echo
} > "$RESULTS"

# An optional first argument filters the benchmarks. -run='^$' skips the tests. ./pkg/...
# holds every benchmark, and unlike ./... needs no gitignored decoders. The suite outlasts
# the default test timeout.
status=0
if go test -run='^$' -bench="${1:-.}" -benchmem -timeout=0 -benchtime="$BENCHTIME" -count="$BENCHCOUNT" ./pkg/... >> "$RESULTS" 2>&1; then
	echo "  ok"
else
	echo "  benchmark failed (see ${RESULTS})" >&2
	status=1
fi

# Go's benchmark `cpu:` line is "unknown" on arm64, so detect the model separately.
CPUNAME="$( (cd bench && go run ./cpuname) 2>/dev/null || true)"

if command -v python3 >/dev/null 2>&1; then
	python3 bench/pkg_results_md.py "$RESULTS" "$RESULTSMD" "$CPUNAME" || true
fi

echo
echo "results written to ${RESULTS} and ${RESULTSMD}"
exit $status
