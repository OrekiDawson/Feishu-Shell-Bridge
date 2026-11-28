#!/data/data/com.termux/files/usr/bin/bash
set -euo pipefail

TERMUX_PKG_HOMEPAGE=https://github.com/oreki/feishu-shell-bridge
TERMUX_PKG_DESCRIPTION="Private Feishu WebSocket bridge to a Termux shell"
TERMUX_PKG_LICENSE="MIT"
TERMUX_PKG_MAINTAINER="Feishu Shell Bridge maintainers"
TERMUX_PKG_VERSION="0.1.0"
TERMUX_PKG_REVISION=1
TERMUX_PKG_SRCURL=https://github.com/oreki/feishu-shell-bridge/archive/refs/tags/v${TERMUX_PKG_VERSION}.tar.gz
TERMUX_PKG_SHA256=SKIP
TERMUX_PKG_DEPENDS="bash, termux-services"

termux_step_make() {
  if ! command -v go >/dev/null 2>&1; then
    echo "Termux Go toolchain is required" >&2
    return 1
  fi
  # Termux binaries use the Android/Bionic userland and PREFIX; this is not
  # the stable Linux DEB build. The official builder supplies GOOS/GOARCH.
  GOOS=android GOARCH=arm64 CGO_ENABLED=0 go build -trimpath \
    -ldflags="-s -w -X main.version=v${TERMUX_PKG_VERSION}" \
    -o feishu-shell-bridge .
}

termux_step_make_install() {
  install -Dm755 feishu-shell-bridge "$TERMUX_PREFIX/bin/feishu-shell-bridge"
  install -Dm644 packaging/experimental/termux/service/run \
    "$TERMUX_PREFIX/var/service/feishu-shell-bridge/run"
  install -Dm755 packaging/experimental/termux/bin/feishu-shell-bridge-setup \
    "$TERMUX_PREFIX/bin/feishu-shell-bridge-setup"
}
