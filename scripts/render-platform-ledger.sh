#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
TSV="${1:-$ROOT/docs/go-build-matrix.tsv}"
OUT="${2:-$ROOT/platforms.yaml}"

{
  echo "# Machine-readable platform ledger"
  echo "# Source: $TSV"
  echo "platforms:"
  tail -n +5 "$TSV" | while IFS=$'\t' read -r os arch variant cgo first status detail; do
    [[ -n "$os" ]] || continue
    if [[ "$status" == PASS ]]; then cross=yes; else cross=no; fi
    detail_yaml="$(printf '%s' "$detail" | sed 's/\\/\\\\/g; s/"/\\"/g')"
    printf '  - os: %s\n    arch: %s\n    variant: %s\n    cgo_supported: %s\n    first_class: %s\n    source_supported: yes\n    cross_compiled: %s\n    native_built: not_tested\n    package_generated: not_applicable\n    package_validated: not_tested\n    install_tested: not_tested\n    runtime_tested: not_tested\n    feishu_connected: not_tested\n    build_detail: "%s"\n' "$os" "$arch" "$variant" "$cgo" "$first" "$cross" "$detail_yaml"
  done
  cat <<'EOF'
  - os: ios
    arch: amd64/arm64
    source_supported: constrained
    cross_compiled: excluded
    native_built: not_tested
    package_generated: not_applicable
    package_validated: not_tested
    install_tested: not_tested
    runtime_tested: unsupported-for-host-shell
    feishu_connected: not_tested
    note: iOS sandbox does not provide arbitrary host Shell access
  - os: js/wasm
    arch: wasm
    source_supported: constrained
    cross_compiled: excluded
    native_built: not_tested
    package_generated: not_applicable
    package_validated: not_tested
    install_tested: not_tested
    runtime_tested: unsupported-for-host-shell
    feishu_connected: not_tested
    note: no host process/PTY contract
  - os: plan9
    arch: 386/amd64/arm
    source_supported: constrained
    cross_compiled: excluded
    native_built: not_tested
    package_generated: not_applicable
    package_validated: not_tested
    install_tested: not_tested
    runtime_tested: unsupported-for-host-shell
    feishu_connected: not_tested
    note: current PTY and SDK contract not available
EOF
} > "$OUT"
echo "Rendered $OUT"
