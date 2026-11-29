#!/data/data/com.termux/files/usr/bin/bash
set -euo pipefail
# There is no verified stable Termux release yet. Require explicit opt-in.
: "${VERSION:?Specify VERSION explicitly; this installer is EXPERIMENTAL / UNTESTED / UNSIGNED}"
VERSION="${VERSION#v}"
[[ "$VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]] || { echo "Invalid version" >&2; exit 1; }
BASE_URL="${FEISHU_SHELL_RELEASE_BASE_URL:-https://github.com/OrekiDawson/Feishu-Shell-Bridge/releases/download/v${VERSION}}"
PREFIX_DIR="${PREFIX:?Run this installer inside Termux}"
[[ "$(uname -m)" == aarch64 ]] || { echo "This installer requires ARM64 Termux" >&2; exit 1; }
printf '%s\n' "EXPERIMENTAL / UNTESTED / UNSIGNED: Termux v$VERSION" >&2
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
# Only a confirmed 404 permits fallback; network and server failures must abort.
download() {
  local name=$1 status
  if status=$(curl --silent --show-error --location --proto '=https' --tlsv1.2 --write-out '%{http_code}' "$BASE_URL/$name" -o "$tmp/$name"); then
    case "$status" in
      200) return 0 ;;
      404) rm -f "$tmp/$name"; return 44 ;;
      *) echo "HTTP $status downloading $name" >&2; return 1 ;;
    esac
  else
    echo "Download failed: $name" >&2
    return 1
  fi
}
binary="feishu-shell-bridge-${VERSION}-android-termux-arm64-experimental"
ARCHIVE="$binary.tar.gz"
if download "$ARCHIVE"; then
  :
else
  rc=$?
  [[ "$rc" == 44 ]] || exit "$rc"
  binary="feishu-shell-bridge-termux-arm64-experimental"
  ARCHIVE="$binary.tar.gz"
  download "$ARCHIVE" || { echo "No compatible experimental archive for v$VERSION" >&2; exit 1; }
fi
# Always use the checksum belonging to the selected archive; never mix names.
download "$ARCHIVE.sha256" || { echo "Missing or unavailable checksum for $ARCHIVE" >&2; exit 1; }
read -r digest _ < "$tmp/$ARCHIVE.sha256"
[[ "$digest" =~ ^[0-9a-fA-F]{64}$ ]] || { echo "Invalid SHA-256 record" >&2; exit 1; }
(cd "$tmp" && printf '%s  %s\n' "$digest" "$ARCHIVE" | sha256sum -c -)
# Extract only the expected binary, not arbitrary archive entries.
tar -xOzf "$tmp/$ARCHIVE" "$binary" > "$tmp/$binary"
[[ -s "$tmp/$binary" ]] || { echo "Empty binary" >&2; exit 1; }
install -Dm755 "$tmp/$binary" "$PREFIX_DIR/bin/feishu-shell-bridge"
printf '%s\n' "Installed EXPERIMENTAL / UNTESTED / UNSIGNED Feishu Shell Bridge v$VERSION to $PREFIX_DIR/bin/feishu-shell-bridge"
printf '%s\n' 'SHA-256 verified; this is not a digital signature or a runtime test.' 'Run: feishu-shell-bridge setup'
