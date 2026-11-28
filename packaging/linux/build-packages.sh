#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"; cd "$ROOT"
: "${VERSION:=$($ROOT/scripts/version.sh)}"
: "${GOARCH:=amd64}"
export VERSION GOARCH
mkdir -p dist/packages
CGO_ENABLED=0 GOOS=linux GOARCH="$GOARCH" go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o feishu-shell-bridge .
# Verify the Go payload before calling it static; the AppImage runtime is separate.
go version -m feishu-shell-bridge | grep -F "GOARCH=$GOARCH"
go version -m feishu-shell-bridge | grep -F "GOOS=linux"
if readelf -l feishu-shell-bridge | grep 'INTERP' || readelf -d feishu-shell-bridge | grep '(NEEDED)'; then
  echo "Unexpected dynamic Linux payload" >&2; exit 1
fi
base="feishu-shell-bridge-${VERSION}-linux-${GOARCH}"
for format in deb rpm; do
  nfpm package --config packaging/nfpm.yaml --packager "$format" --target "dist/packages/${base}-static.${format}"
done
nfpm package --config packaging/nfpm.yaml --packager apk --target "dist/packages/feishu-shell-bridge-${VERSION}-linux-alpine-${GOARCH}-static.apk"
tar -czf "dist/packages/${base}-static.tar.gz" feishu-shell-bridge config.example.yaml packaging/systemd/feishu-shell-bridge.service README.md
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
appimagetool AppDir "dist/packages/${base}.AppImage"; fi
