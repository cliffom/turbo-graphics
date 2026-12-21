#!/bin/sh
# Each process measures a full round, including adjacent x=7 and x=8 draws.
set -eu
export GOWORK=off
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
go test -c -o "$dir/align.test" .
for reverse in 0 1 0 1 0 1; do
    TGO_BENCH_ALIGNMENT_REVERSE=$reverse "$dir/align.test" \
        -test.run '^$' -test.benchmem -test.benchtime=100ms \
        -test.bench '^BenchmarkDrawCanvas2x(Alignment|Stores)$'
done
