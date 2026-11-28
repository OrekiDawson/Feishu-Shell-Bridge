#!/usr/bin/env bash
set -euo pipefail
: "${VERSION:=0.1.0}"
: "${ARCH:=arm64}"
ROOT="$(pwd)"; STAGE="$ROOT/work/macos-stage-$ARCH"; DMGROOT="$ROOT/work/macos-dmg-$ARCH"
rm -rf "$STAGE" "$DMGROOT"; mkdir -p "$STAGE/usr/local/bin" "$STAGE/usr/local/share/feishu-shell-bridge" "$DMGROOT"
CGO_ENABLED=0 GOOS=darwin GOARCH="$ARCH" go build -trimpath -ldflags="-s -w -X main.version=v${VERSION}" -o "$STAGE/usr/local/bin/feishu-shell-bridge" .
cp README.md config.example.yaml "$STAGE/usr/local/share/feishu-shell-bridge/"
pkgbuild --root "$STAGE" --identifier com.oreki.feishu-shell-bridge --version "$VERSION" --install-location / "work/Feishu-Shell-Bridge-${VERSION}-${ARCH}.pkg"
cp "work/Feishu-Shell-Bridge-${VERSION}-${ARCH}.pkg" "$DMGROOT/"
cp README.md "$DMGROOT/安装说明.md"
hdiutil create -volname "Feishu Shell Bridge ${VERSION}" -srcfolder "$DMGROOT" -ov -format UDZO "dist/Feishu-Shell-Bridge-${VERSION}-${ARCH}.dmg"
