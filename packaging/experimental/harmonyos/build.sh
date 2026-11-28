#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../../.." && pwd)"
cd "$ROOT"
: "${VERSION:=$($ROOT/scripts/version.sh)}"
OUT="${OUT_DIR:-$ROOT/dist/experimental/harmonyos}"
mkdir -p "$OUT"

ohos_go="${OHOS_GO:-}"
if [[ -z "$ohos_go" ]]; then
  if command -v ohos-go >/dev/null 2>&1; then ohos_go="$(command -v ohos-go)"; fi
fi
if [[ -z "$ohos_go" || ! -x "$ohos_go" ]]; then
  cat > "$OUT/harmonyos-pc-arm64.status" <<EOF
TARGET=harmonyos/arm64
SOURCE_SUPPORTED=YES
CROSS_COMPILED=NO
NATIVE_BUILT=NO
PACKAGE_GENERATED=NO
PACKAGE_VALIDATED=NO
INSTALL_UNTESTED=YES
RUNTIME_UNTESTED=YES
FEISHU_CONNECTED=NO
STATUS=TOOLCHAIN_MISSING
NOTE=OpenHarmony Go toolchain and Native SDK are required; no Linux binary was substituted.
EOF
  echo "TOOLCHAIN_MISSING harmonyos/arm64 (no native artifact generated)"
  exit 2
fi

if [[ -z "${OHOS_SDK_NATIVE:-}" || ! -d "${OHOS_SDK_NATIVE}" ]]; then
  echo "TOOLCHAIN_MISSING: OHOS_SDK_NATIVE must point to the OpenHarmony Native SDK" >&2
  exit 2
fi

binary="$OUT/feishu-shell-bridge-harmonyos-arm64-experimental"
CGO_ENABLED=0 "$ohos_go" build -trimpath -ldflags="-s -w -X main.version=v${VERSION}" -o "$binary" .

if command -v file >/dev/null 2>&1; then file "$binary" | tee "$OUT/elf-inspection.txt"; fi
if command -v readelf >/dev/null 2>&1; then
  readelf -h "$binary" > "$OUT/elf-header.txt"
  readelf -d "$binary" > "$OUT/elf-dynamic.txt" || true
fi
tarball="$OUT/feishu-shell-bridge-harmonyos-arm64-experimental.tar.gz"
tar -czf "$tarball" -C "$OUT" "$(basename "$binary")"
sha256sum "$tarball" > "$tarball.sha256"
commit="$(git rev-parse HEAD 2>/dev/null || echo unknown)"
cat > "$OUT/feishu-shell-bridge-harmonyos-arm64.status" <<EOF
TARGET=harmonyos/arm64
SOURCE_SUPPORTED=YES
CROSS_COMPILED=YES
NATIVE_BUILT=NO
PACKAGE_GENERATED=YES (TAR.GZ fallback; HNP/HAP/APP not generated)
PACKAGE_VALIDATED=NO
INSTALL_UNTESTED=YES
RUNTIME_UNTESTED=YES
FEISHU_CONNECTED=NO
SIGNING=UNSIGNED
GO_VERSION=$($ohos_go version 2>/dev/null || true)
SOURCE_COMMIT=$commit
EOF
echo "CROSS_COMPILED harmonyos/arm64; SIGNING=UNSIGNED; RUNTIME_UNTESTED"
