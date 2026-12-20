#!/bin/sh
# One focused window per mode and VSync setting. Exit 2 for incomplete coverage.
set -eu
export GOWORK=off CGO_ENABLED=0
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
go test -c -o "$dir/polling.test" . || exit 1
go list -m github.com/hajimehoshi/ebiten/v2 || exit 1
status=0
for vsync in on off; do
    for mode in show animate fixed; do
        TGO_TEST_GRAPHICS_POLLING=$mode TGO_BENCH_VSYNC=$vsync "$dir/polling.test" || {
            case $? in
                1) status=1 ;;
                3) if [ "$status" = 0 ]; then status=2; fi ;;
                *) exit 1 ;;
            esac
        }
    done
done
exit "$status"
