#!/usr/bin/env bash
# Build the product-check download for the current Apple Silicon Mac.
set -euo pipefail

if [[ $# != 1 || -e $1 || -L $1 ]]; then
	echo 'Usage: package-product-check.sh <new output directory>' >&2
	exit 2
fi

root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd -P)
mkdir -- "$1"
output=$(CDPATH='' cd -- "$1" && pwd -P)
cd "$root"

if [[ $(go env GOOS)/$(go env GOARCH) != darwin/arm64 ]]; then
	echo 'Build the product-check download on an Apple Silicon Mac.' >&2
	rmdir -- "$output"
	exit 1
fi

work=$(mktemp -d)
trap 'rm -r -- "$work"' EXIT
name=khoist-product-check
mkdir "$work/$name"
CGO_ENABLED=0 go build -trimpath -o "$work/$name/" ./cmd/product-check
install -m 0644 website/public/examples/harbour-product.yaml LICENSE "$work/$name/"

archive=$name-darwin-arm64.tar.gz
tar -czf "$output/$archive" -C "$work" "$name"
(cd "$output" && shasum -a 256 "$archive" >"$archive.sha256")
