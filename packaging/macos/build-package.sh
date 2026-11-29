#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"; cd "$ROOT"
: "${VERSION:=$($ROOT/scripts/version.sh)}"
: "${ARCH:=arm64}"
STAGE="$ROOT/work/macos-stage-$ARCH"; DMGROOT="$ROOT/work/macos-dmg-$ARCH"
rm -rf "$STAGE" "$DMGROOT"; mkdir -p "$STAGE/usr/local/bin" "$STAGE/usr/local/share/feishu-shell-bridge" "$DMGROOT" dist
CGO_ENABLED=0 GOOS=darwin GOARCH="$ARCH" go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o "$STAGE/usr/local/bin/feishu-shell-bridge" .
expected_arch=x86_64; [[ "$ARCH" == arm64 ]] && expected_arch=arm64
test "$(lipo -archs "$STAGE/usr/local/bin/feishu-shell-bridge")" = "$expected_arch"
cp README.md config.example.yaml "$STAGE/usr/local/share/feishu-shell-bridge/"
pkgbuild --root "$STAGE" --identifier com.oreki.feishu-shell-bridge --version "$VERSION" --install-location / "work/feishu-shell-bridge-${VERSION}-darwin-${ARCH}-unsigned.pkg"
cp "work/feishu-shell-bridge-${VERSION}-darwin-${ARCH}-unsigned.pkg" "$DMGROOT/"
cp README.md "$DMGROOT/安装说明.md"
hdiutil create -volname "Feishu Shell Bridge ${VERSION}" -srcfolder "$DMGROOT" -ov -format UDZO "dist/feishu-shell-bridge-${VERSION}-darwin-${ARCH}-unsigned.dmg"
