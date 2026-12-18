#!/usr/bin/env bash
set -euo pipefail
mkdir -p packages

package() {
  local name=$1 app=$2
  local archive="packages/pocket-pad-$name.zip"
  test -e "dist/$app"
  test ! -e "$archive"
  zip -q "$archive" README.md README.zh-CN.md SECURITY.md LICENSE THIRD_PARTY_NOTICES.txt
  (cd dist && zip -qr "../$archive" "$app")
  unzip -tq "$archive"
}

case "$1" in
  macos)
    package macos-universal-https 'Pocket Pad.app'
    package macos-universal-direct 'Pocket Pad Direct.app'
    ;;
  windows)
    for arch in x64 arm64; do
      package "windows-$arch-https" "iphone-pad-$arch.exe"
      package "windows-$arch-direct" "iphone-pad-direct-$arch.exe"
    done
    ;;
  *) exit 2 ;;
esac
