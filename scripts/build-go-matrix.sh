#!/usr/bin/env bash
set -u

: "${GO_BIN:=go}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
VERSION="$($ROOT/scripts/version.sh)"
"$ROOT/scripts/generate-platform-matrix.sh" >/dev/null
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
OUT="$ROOT/docs/go-build-matrix.tsv"
go_version="$($GO_BIN version)"
commit="$(git rev-parse HEAD 2>/dev/null || echo unknown)"
{
  printf '# generated_at=%s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
  printf '# go=%s\n' "$go_version"
  printf '# source_commit=%s\n' "$commit"
  printf 'GOOS\tGOARCH\tVARIANT\tCGO_SUPPORTED\tFIRST_CLASS\tBUILD_STATUS\tDETAIL\n'
} > "$OUT"

jq -c '.include[]' .github/go-matrix.json | while read -r item; do
  goos="$(jq -r .goos <<<"$item")"
  goarch="$(jq -r .goarch <<<"$item")"
  cgo="$(jq -r .cgo_supported <<<"$item")"
  first="$(jq -r .first_class <<<"$item")"
  variant="$(jq -r '([.goarm // empty, .gomips // empty, .gomips64 // empty] | join("-"))' <<<"$item")"
  [[ -n "$variant" ]] || variant=default
  suffix=""; [[ "$variant" != default ]] && suffix="-$variant"
  bin="$TMP/${goos}-${goarch}${suffix}"
  log="$TMP/${goos}-${goarch}${suffix}.log"
  envs=("CGO_ENABLED=0" "GOOS=$goos" "GOARCH=$goarch")
  [[ -n "$(jq -r '.goarm // empty' <<<"$item")" ]] && envs+=("GOARM=$(jq -r .goarm <<<"$item")")
  [[ -n "$(jq -r '.gomips // empty' <<<"$item")" ]] && envs+=("GOMIPS=$(jq -r .gomips <<<"$item")")
  [[ -n "$(jq -r '.gomips64 // empty' <<<"$item")" ]] && envs+=("GOMIPS64=$(jq -r .gomips64 <<<"$item")")
  if env "${envs[@]}" "$GO_BIN" build -trimpath -ldflags="-s -w -X main.version=$VERSION" -o "$bin" . >"$log" 2>&1; then
    detail="compiled_cgo0"
    printf '%s\t%s\t%s\t%s\t%s\tPASS\t%s\n' "$goos" "$goarch" "$variant" "$cgo" "$first" "$detail" >> "$OUT"
    printf 'PASS %s/%s%s\n' "$goos" "$goarch" "$suffix"
  else
    detail="$(tr '\n' ' ' <"$log" | sed 's/[[:space:]][[:space:]]*/ /g; s/[[:space:]]*$//' | cut -c1-500)"
    printf '%s\t%s\t%s\t%s\t%s\tFAIL\t%s\n' "$goos" "$goarch" "$variant" "$cgo" "$first" "$detail" >> "$OUT"
    printf 'FAIL %s/%s%s: %s\n' "$goos" "$goarch" "$suffix" "$detail"
  fi
done

"$ROOT/scripts/render-platform-ledger.sh" "$OUT" "$ROOT/platforms.yaml"

echo "Wrote $OUT"
