#!/bin/sh
set -eu
cd "$(dirname "$0")"
mkdir -p dist
export GOOS=windows CGO_ENABLED=0
for arch in amd64 arm64; do
  name=$arch
  if [ "$arch" = amd64 ]; then name=x64; fi
  export GOARCH=$arch
  go build -trimpath -ldflags="-H=windowsgui" -o "dist/iphone-pad-$name.exe" .
  go build -trimpath -tags direct -ldflags="-H=windowsgui" -o "dist/iphone-pad-direct-$name.exe" .
done
