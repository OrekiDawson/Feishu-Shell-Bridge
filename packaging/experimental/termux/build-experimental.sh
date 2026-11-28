#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../../.." && pwd)"; cd "$ROOT"
: "${VERSION:=$($ROOT/scripts/version.sh)}"
OUT="${OUT_DIR:-$ROOT/dist/experimental/termux}"; mkdir -p "$OUT"
target="${GOOS:-android}/${GOARCH:-arm64}"
if ! go tool dist list | grep -qx "$target"; then
  cat > "$OUT/termux-${GOARCH:-arm64}.status" <<EOF
TARGET=$target
SOURCE_SUPPORTED=YES
CROSS_COMPILED=NO
NATIVE_BUILT=NO
PACKAGE_GENERATED=NO
PACKAGE_VALIDATED=NO
INSTALL_UNTESTED=YES
RUNTIME_UNTESTED=YES
FEISHU_CONNECTED=NO
STATUS=TOOLCHAIN_MISSING
NOTE=Android-aware Go/NDK toolchain required; Linux binary was not substituted.
EOF
  echo "TOOLCHAIN_MISSING $target (no Termux artifact generated)"
  exit 2
fi
binary="$OUT/feishu-shell-bridge-termux-${GOARCH:-arm64}-experimental"
CGO_ENABLED=0 GOOS="${GOOS:-android}" GOARCH="${GOARCH:-arm64}" go build -trimpath \
  -ldflags="-s -w -X main.version=v${VERSION}" -o "$binary" .
file "$binary" > "$OUT/elf-inspection.txt" 2>&1 || true
tarball="$OUT/$(basename "$binary").tar.gz"
tar -czf "$tarball" -C "$OUT" "$(basename "$binary")"
sha256sum "$tarball" > "$tarball.sha256"
cat > "$OUT/$(basename "$binary").status" <<EOF
TARGET=$target
SOURCE_SUPPORTED=YES
CROSS_COMPILED=YES
NATIVE_BUILT=NO
PACKAGE_GENERATED=YES (portable TAR.GZ; Termux DEB requires official termux-packages builder)
PACKAGE_VALIDATED=NO
INSTALL_UNTESTED=YES
RUNTIME_UNTESTED=YES
FEISHU_CONNECTED=NO
ANDROID_BIONIC=REQUIRES_DEVICE_CHECK
EOF
echo "CROSS_COMPILED $target; PACKAGE_GENERATED TAR.GZ; RUNTIME_UNTESTED"
