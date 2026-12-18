#!/bin/sh
set -eu
cd "$(dirname "$0")"
mkdir -p dist
name=iphone-pad-mac
tags=""
case "${1:-}" in
  direct) name=iphone-pad-direct-mac; tags=direct ;;
  "") ;;
  *) echo "Usage: $0 [direct]" >&2; exit 2 ;;
esac
tmp=$(mktemp -d)
trap 'rm -f "$tmp/arm64" "$tmp/amd64" "$tmp/iphone-pad-mac"; rmdir "$tmp"' EXIT
export MACOSX_DEPLOYMENT_TARGET=15.0
for arch in arm64 amd64; do
  CGO_ENABLED=1 GOOS=darwin GOARCH="$arch" go build -tags "$tags" -trimpath -o "$tmp/$arch" .
done
lipo -create "$tmp/arm64" "$tmp/amd64" -output "$tmp/iphone-pad-mac"
codesign --force --sign - "$tmp/iphone-pad-mac"
codesign --verify --all-architectures "$tmp/iphone-pad-mac"
mv "$tmp/iphone-pad-mac" "dist/$name"

# Finder launches this menu-bar bundle without opening Terminal.
app="dist/Pocket Pad.app"
identifier="local.pocketpad.https"
if [ "$tags" = direct ]; then
  app="dist/Pocket Pad Direct.app"
  identifier="local.pocketpad.direct"
fi
mkdir -p "$app/Contents/MacOS"
cp "dist/$name" "$app/Contents/MacOS/PocketPad"
cat > "$app/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
<key>CFBundleName</key><string>Pocket Pad</string>
<key>CFBundleIdentifier</key><string>$identifier</string>
<key>CFBundleExecutable</key><string>PocketPad</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleShortVersionString</key><string>2.4</string>
<key>CFBundleVersion</key><string>24</string>
<key>NSAppleEventsUsageDescription</key><string>在手机媒体面板查看音乐信息并控制播放进度。</string>
<key>LSMinimumSystemVersion</key><string>15.0</string>
<key>LSUIElement</key><true/>
<key>NSLocalNetworkUsageDescription</key><string>连接同一局域网内已配对的 iPhone 以控制此 Mac。</string>
</dict></plist>
PLIST
plutil -lint "$app/Contents/Info.plist"
codesign --force --sign - "$app"
codesign --verify --all-architectures "$app"
