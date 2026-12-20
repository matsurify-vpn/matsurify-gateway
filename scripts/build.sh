#!/bin/sh
set -eu
arch=${1:-amd64}
target=$arch
if [ "$arch" = armv7 ]; then target=arm; export GOARM=7; fi
mkdir -p dist
dir=$(mktemp -d "dist/build-$arch.XXXXXX")
trap 'rm -rf "$dir"' EXIT
scripts/xray.sh "$arch" "$dir"
CGO_ENABLED=0 GOOS=linux GOARCH="$target" go build -trimpath -buildvcs=false -ldflags="-s -w -X main.version=${VERSION:-dev}" -o "$dir/matsurify-gateway" .
cp scripts/matsurify.sh LICENSE NOTICE install.sh .env.example deploy/matsurify-gateway.service "$dir/"
cp -R licenses "$dir/"
if tar --version | grep -q bsdtar; then
  set -- --no-xattrs --no-acls --no-fflags --uid 0 --gid 0 --uname root --gname root
else
  set -- --owner=0 --group=0 --numeric-owner
fi
COPYFILE_DISABLE=1 tar "$@" -czf "dist/matsurify-gateway-linux-$arch.tar.gz" -C "$dir" \
  matsurify-gateway xray LICENSE LICENSE.xray NOTICE licenses matsurify.sh install.sh .env.example matsurify-gateway.service
