#!/bin/sh
# NSGo 0.7 drops Start when it forwards file and folder picks to Android.
# Build the Go driver and its Java peer together in a private workspace.
set -eu

cd "$(dirname "$0")/.."
root=$PWD
module=github.com/nsgo-dev/nsgo
go mod download "$module"
src=$(go list -m -f '{{.Dir}}' "$module")
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

cp -R "$src" "$tmp/nsgo"
chmod -R u+w "$tmp/nsgo"
(
    cd "$tmp/nsgo"
    git apply --no-index --ignore-space-change "$root/android/picker-start.patch"
    sh internal/platform/android/runtime/build.sh
    cd "$tmp"
    go work init "$root"
    go work edit -replace="$module=./nsgo"
)
GOWORK="$tmp/go.work" NSGO_NO_DELEGATE=1 go tool nsgo "$@"
