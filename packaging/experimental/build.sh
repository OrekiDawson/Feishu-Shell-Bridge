#!/usr/bin/env bash
set -euo pipefail
: "${GOOS:?GOOS is required}"; : "${GOARCH:?GOARCH is required}"
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"; cd "$ROOT"; mkdir -p dist/experimental
: "${VERSION:=$($ROOT/scripts/version.sh)}"
if ! go tool dist list | grep -qx "${GOOS}/${GOARCH}"; then echo "UNSUPPORTED ${GOOS}/${GOARCH}"; exit 2; fi
go_version="$(go version)"; commit="$(git rev-parse HEAD 2>/dev/null || echo unknown)"; # The current experimental matrix uses Go's default CPU variants; record actual build settings.
binary="feishu-shell-bridge-${VERSION}-${GOOS}-${GOARCH}-experimental"
CGO_ENABLED=0 GOOS="$GOOS" GOARCH="$GOARCH" go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o "dist/experimental/$binary" .
tarball="dist/experimental/${binary}.tar.gz"; tar -czf "$tarball" -C dist/experimental "$binary" -C "$ROOT" README.md INSTALL.en.md INSTALL.zh-CN.md
(cd dist/experimental; sha256sum "$(basename "$tarball")" > "$(basename "$tarball").sha256")
go version -m "dist/experimental/$binary" > "dist/experimental/${binary}.buildinfo"
cat > "dist/experimental/${binary}.status" <<EOF
TARGET=${GOOS}/${GOARCH}
SOURCE_SUPPORTED=YES
CROSS_COMPILED=YES
NATIVE_BUILT=NO
PACKAGE_GENERATED=YES (TAR.GZ fallback; native package not claimed)
PACKAGE_VALIDATED=NO
INSTALL_UNTESTED=YES
RUNTIME_UNTESTED=YES
FEISHU_CONNECTED=NO
GO_VERSION=${go_version}
SOURCE_COMMIT=${commit}
EOF
echo "CROSS_COMPILED ${GOOS}/${GOARCH}; PACKAGE_GENERATED TAR.GZ; INSTALL_UNTESTED; RUNTIME_UNTESTED"
