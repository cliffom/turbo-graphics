#!/bin/sh
# Reuse one binary and balance which parity runs first across six rounds.
set -eu
export GOWORK=off
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
go test -c -o "$dir/align.test" .
for order in '02468 13579' '13579 02468' '13579 02468' \
             '02468 13579' '02468 13579' '13579 02468'
do
    for digits in $order
    do
        "$dir/align.test" -test.run '^$' -test.benchmem -test.benchtime=100ms \
            -test.bench "^BenchmarkDrawCanvas2x(Alignment|Stores)$/./^x[0-9]?[${digits}]$"
    done
done
