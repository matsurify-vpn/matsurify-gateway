#!/bin/sh
set -eu
for arch in amd64 arm64 armv7 386 riscv64; do
  scripts/build.sh "$arch"
done
cp install.sh deploy/kubernetes.yaml compose.yaml dist/
(cd dist && sha256sum matsurify-gateway-linux-*.tar.gz install.sh kubernetes.yaml compose.yaml > SHA256SUMS)
