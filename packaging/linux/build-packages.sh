#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"; cd "$ROOT"
: "${VERSION:=$($ROOT/scripts/version.sh)}"
: "${GOARCH:=amd64}"
export VERSION GOARCH
mkdir -p dist/packages
CGO_ENABLED=0 GOOS=linux GOARCH="$GOARCH" go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o feishu-shell-bridge .
for format in deb rpm apk; do nfpm package --config packaging/nfpm.yaml --packager "$format" --target "dist/packages/feishu-shell-bridge_${VERSION}_${GOARCH}.${format}"; done
tar -czf "dist/packages/feishu-shell-bridge_${VERSION}_linux_${GOARCH}.tar.gz" feishu-shell-bridge config.example.yaml packaging/systemd/feishu-shell-bridge.service README.md
if command -v appimagetool >/dev/null 2>&1; then mkdir -p AppDir/usr/bin AppDir/usr/share/applications; cp feishu-shell-bridge AppDir/usr/bin/; cat > AppDir/AppRun <<'APP_RUN'
#!/bin/sh
exec "$(dirname "$0")/usr/bin/feishu-shell-bridge" "$@"
APP_RUN
chmod +x AppDir/AppRun; cat > AppDir/usr/share/applications/feishu-shell-bridge.desktop <<'DESKTOP'
[Desktop Entry]
Name=Feishu Shell Bridge
Exec=feishu-shell-bridge
Type=Application
Categories=Utility;
DESKTOP
cp AppDir/usr/share/applications/feishu-shell-bridge.desktop AppDir/feishu-shell-bridge.desktop
appimagetool AppDir "dist/packages/Feishu-Shell-Bridge-${VERSION}-linux-${GOARCH}.AppImage"; fi
