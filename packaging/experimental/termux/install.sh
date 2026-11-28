#!/data/data/com.termux/files/usr/bin/bash
set -euo pipefail
: "${VERSION:=0.1.0-experimental.1}"
BASE_URL="${FEISHU_SHELL_RELEASE_BASE_URL:-https://github.com/OrekiDawson/Feishu-Shell-Bridge/releases/download/v${VERSION}}"
PREFIX_DIR="${PREFIX:?Run this installer inside Termux}"
[[ "$(uname -m)" == aarch64 ]] || { echo "This installer requires ARM64 Termux" >&2; exit 1; }
if [[ "$VERSION" == 0.1.0-experimental.1 ]]; then
  # Preserve the existing historical release's asset name.
  binary="feishu-shell-bridge-termux-arm64-experimental"
else
  binary="feishu-shell-bridge-${VERSION}-android-termux-arm64-experimental"
fi
ARCHIVE="$binary.tar.gz"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
curl --fail --location --proto '=https' --tlsv1.2 "$BASE_URL/$ARCHIVE" -o "$tmp/$ARCHIVE"
curl --fail --location --proto '=https' --tlsv1.2 "$BASE_URL/$ARCHIVE.sha256" -o "$tmp/$ARCHIVE.sha256"
read -r digest _ < "$tmp/$ARCHIVE.sha256"
[[ "$digest" =~ ^[0-9a-fA-F]{64}$ ]] || { echo "Invalid SHA-256 record" >&2; exit 1; }
(cd "$tmp" && printf '%s  %s\n' "$digest" "$ARCHIVE" | sha256sum -c -)
tar -xzf "$tmp/$ARCHIVE" -C "$tmp"
install -Dm755 "$tmp/$binary" "$PREFIX_DIR/bin/feishu-shell-bridge"
printf '%s\n' "Installed Feishu Shell Bridge to $PREFIX_DIR/bin/feishu-shell-bridge"
printf '%s\n' 'Run: feishu-shell-bridge setup'
