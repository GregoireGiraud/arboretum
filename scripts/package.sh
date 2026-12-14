#!/usr/bin/env bash
set -euo pipefail
version=${1:-dev}
[[ "$version" =~ ^(dev|v0\.[0-9]+\.[0-9]+)$ ]]
mkdir -p bin/dist
for arch in amd64 arm64; do
    CGO_ENABLED=0 GOOS=linux GOARCH=$arch go build -trimpath -ldflags "-X main.version=$version" -o "bin/$arch/arb" ./cmd/arb
    tar czf "bin/dist/arboretum-$version-linux-$arch.tar.gz" README.md LICENSE -C "bin/$arch" arb
done
cd bin/dist
sha256sum arboretum-"$version"-linux-{amd64,arm64}.tar.gz > SHA256SUMS
sha256sum -c SHA256SUMS
