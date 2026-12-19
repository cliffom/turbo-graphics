#!/bin/sh
# Keep each window focused. Each process reports its own user and system CPU.
set -eu
export GOWORK=off CGO_ENABLED=0
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
go test -c -o "$dir/window.test" .
for vsync in on off; do
    for idle in 0 1; do
        for mode in baseline fixed unlimited; do
            TGO_BENCH_GRAPHICS_WINDOW=$mode TGO_BENCH_VSYNC=$vsync TGO_BENCH_IDLE=$idle \
                /usr/bin/time -p "$dir/window.test"
        done
    done
done
