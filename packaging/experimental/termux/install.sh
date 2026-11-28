#!/data/data/com.termux/files/usr/bin/bash
set -euo pipefail
: "${VERSION:=0.1.0}"
BASE_URL="${FEISHU_SHELL_RELEASE_BASE_URL:-https://github.com/oreki/feishu-shell-bridge/releases/download/v${VERSION}}"
PREFIX_DIR="${PREFIX:?Run this installer inside Termux}"
ARCHIVE="feishu-shell-bridge-termux-arm64-experimental.tar.gz"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
curl --fail --location --proto '=https' --tlsv1.2 "$BASE_URL/$ARCHIVE" -o "$tmp/$ARCHIVE"
curl --fail --location --proto '=https' --tlsv1.2 "$BASE_URL/$ARCHIVE.sha256" -o "$tmp/$ARCHIVE.sha256"
(cd "$tmp" && sha256sum -c "$ARCHIVE.sha256")
tar -xzf "$tmp/$ARCHIVE" -C "$tmp"
install -Dm755 "$tmp/feishu-shell-bridge-termux-arm64-experimental" "$PREFIX_DIR/bin/feishu-shell-bridge"
printf '%s\n' "Installed Feishu Shell Bridge to $PREFIX_DIR/bin/feishu-shell-bridge"
printf '%s\n' 'Run: feishu-shell-bridge setup'
