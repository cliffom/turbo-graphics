#!/bin/sh
# Compare the original and periodic renderers in separate focused windows.
set -eu
export GOWORK=off CGO_ENABLED=0
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
go test -c -o "$dir/redraw.test" .
order="1 0"
if [ "${1:-}" = "--reverse" ]; then order="0 1"; fi
for vsync in on off; do
    for fps in 120 0; do
        for mode in show fixed animate; do
            for stock in $order; do
                TGO_BENCH_GRAPHICS_WINDOW=$mode TGO_BENCH_VSYNC=$vsync TGO_BENCH_FPS=$fps \
                    TGO_BENCH_IDLE=0 TGO_BENCH_STOCK=$stock /usr/bin/time -p "$dir/redraw.test"
            done
            if [ "$order" = "1 0" ]; then order="0 1"; else order="1 0"; fi
        done
    done
done
