#!/usr/bin/env bash
set -euo pipefail

: "${GO_BIN:=go}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
mkdir -p .github

dist_json="$($GO_BIN tool dist list -json)"
printf '%s\n' "$dist_json" > .github/go-dist-list.json

# The bridge needs process execution and a terminal. Do not put iOS, WASM,
# Plan 9 or wasip1 in the executable matrix: they are valid Go targets but do
# not provide the required host-shell/PTY contract for this program.
printf '%s\n' "$dist_json" | jq -c '{include: ([.[]
  | select(.CgoSupported == true)
  | select(.GOOS != "ios")
  | {goos:.GOOS, goarch:.GOARCH, cgo_supported:.CgoSupported, first_class:.FirstClass}
  | . as $item
  | if $item.goarch == "arm" then
      [5, 6, 7] | map($item + {goarm:(tostring)})
    elif ($item.goarch == "mips" or $item.goarch == "mipsle") then
      [$item, ($item + {gomips:"softfloat"})]
    elif ($item.goarch == "mips64" or $item.goarch == "mips64le") then
      [$item, ($item + {gomips64:"softfloat"})]
    else [$item]
    end
] | add)}' > .github/go-matrix.json

go_version="$($GO_BIN version)"
commit="$(git rev-parse HEAD 2>/dev/null || echo unknown)"
{
  echo "# Generated from: $GO_BIN tool dist list -json"
  echo "# Go: $go_version"
  echo "# Source commit at generation: $commit"
  echo "# Native/runtime/package/Feishu states are tracked independently."
  echo "platforms:"
  printf '%s\n' "$dist_json" | jq -r '.[] | "  - os: \(.GOOS)\n    arch: \(.GOARCH)\n    cgo_supported: \(.CgoSupported)\n    first_class: \(.FirstClass)\n    source_supported: true\n    cross_compiled: pending\n    native_built: not_tested\n    package_generated: not_applicable\n    package_validated: not_tested\n    install_tested: not_tested\n    runtime_tested: not_tested\n    feishu_connected: not_tested"'
  echo "  - os: ios"
  echo "    arch: amd64/arm64"
  echo "    source_supported: constrained"
  echo "    cross_compiled: excluded"
  echo "    runtime_tested: unsupported-for-host-shell"
  echo "    note: iOS sandbox does not provide arbitrary host Shell access"
  echo "  - os: js/wasm"
  echo "    arch: wasm"
  echo "    source_supported: constrained"
  echo "    cross_compiled: excluded"
  echo "    runtime_tested: unsupported-for-host-shell"
  echo "    note: no host process/PTY contract"
  echo "  - os: plan9"
  echo "    arch: 386/amd64/arm"
  echo "    source_supported: constrained"
  echo "    cross_compiled: excluded"
  echo "    runtime_tested: unsupported-for-host-shell"
  echo "    note: current PTY and SDK contract not available"
} > platforms.yaml

echo "Generated .github/go-dist-list.json, .github/go-matrix.json and platforms.yaml"
echo "Matrix entries: $(jq '.include | length' .github/go-matrix.json)"
