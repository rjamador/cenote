#!/usr/bin/env bash
# Builds the programs of a release in dist/. Usage: build-release.sh v0.1.0
set -euo pipefail
cd "$(dirname "$0")/.."
version=${1:?usage: build-release.sh <version>}

rm -rf dist
mkdir dist
for target in darwin/amd64 darwin/arm64 linux/amd64 linux/arm64 windows/amd64 windows/arm64; do
  os=${target%/*} arch=${target#*/}
  name=cenote
  if [ "$os" = windows ]; then name=cenote.exe; fi
  CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath \
    -ldflags "-s -w -X main.version=$version" -o "dist/$name" ./cmd/cenote
  tar -czf "dist/cenote_${version#v}_${os}_${arch}.tar.gz" -C dist "$name" -C .. LICENSE README.md
  rm "dist/$name"
done
cd dist
if command -v sha256sum >/dev/null; then sha256sum -- *.tar.gz; else shasum -a 256 -- *.tar.gz; fi >checksums.txt
