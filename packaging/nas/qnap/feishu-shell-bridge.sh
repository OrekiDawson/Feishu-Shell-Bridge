#!/bin/sh
set -eu
ACTION="${1:-start}"
BIN="${QPKG_ROOT:-/share/CACHEDEV1_DATA/.qpkg/feishu-shell-bridge}/feishu-shell-bridge"
case "$ACTION" in
  start) exec "$BIN" ;;
  stop) pkill -f "$BIN" || true ;;
  restart) "$0" stop; "$0" start ;;
  *) echo "usage: $0 {start|stop|restart}" >&2; exit 2 ;;
esac
