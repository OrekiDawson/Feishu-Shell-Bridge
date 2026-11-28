#!/usr/bin/env bash
set -euo pipefail

if [[ -n "${VERSION:-}" ]]; then
  printf '%s\n' "$VERSION"
elif [[ "${GITHUB_REF_TYPE:-}" == "tag" && -n "${GITHUB_REF_NAME:-}" ]]; then
  printf '%s\n' "$GITHUB_REF_NAME"
elif tag=$(git describe --tags --exact-match 2>/dev/null); then
  printf '%s\n' "$tag"
else
  sha="${GITHUB_SHA:-$(git rev-parse --short=12 HEAD)}"
  printf '0.0.0-dev.%s\n' "${sha:0:12}"
fi
