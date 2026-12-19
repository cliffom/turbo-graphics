#!/bin/sh
# Build the public examples the way an offline project consumes the library.
set -eu
export GOWORK=off
module=$(go list -m)
project=$(mktemp -d)
trap 'rm -rf "$project"' EXIT

cp -R examples "$project/"
cp graphicstest/example_test.go "$project/"
root=$PWD
cd "$project"
go mod init drawing
go mod edit -replace "$module=$root"
go mod tidy
go mod vendor
test -s "vendor/$module/LICENSE"
export GOPROXY=off GOMODCACHE="$project/empty-cache" CGO_ENABLED=0
go build -mod=vendor ./...
go test -mod=vendor -count=1 ./...
