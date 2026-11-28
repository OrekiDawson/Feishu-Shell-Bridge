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
  | select(.GOARCH != "386" and .GOARCH != "arm" and .GOARCH != "mips" and .GOARCH != "mipsle")
  | select(.GOOS != "android" or .GOARCH == "arm64")
  | select(.GOOS != "openbsd" or .GOARCH != "riscv64")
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

echo "Generated .github/go-dist-list.json and .github/go-matrix.json"
echo "Matrix entries: $(jq '.include | length' .github/go-matrix.json)"
