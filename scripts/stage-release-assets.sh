#!/usr/bin/env bash
# Stage only the exact public package set; reject missing/extra files and name collisions.
set -euo pipefail
src=${1:?artifact directory required}
out=${2:?output directory required}
version=${3:?version required}
[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]] || { echo "Invalid release version" >&2; exit 1; }
[[ ! -e "$out" ]] || { echo "Output already exists: $out" >&2; exit 1; }
mkdir -p "$out"
expected=0
stage() {
  local dir=$1 name=$2
  [[ -f "$src/$dir/$name" && ! -e "$out/$name" ]] || { echo "Missing or duplicate: $dir/$name" >&2; exit 1; }
  cp "$src/$dir/$name" "$out/$name"
  expected=$((expected + 1))
}
for arch in amd64 arm64; do
  base="feishu-shell-bridge-$version-linux-$arch"
  for ext in deb rpm tar.gz; do stage "linux-packages-$arch" "$base-static.$ext"; done
  stage "linux-packages-$arch" "feishu-shell-bridge-$version-linux-alpine-$arch-static.apk"
  stage "linux-packages-$arch" "$base.AppImage"
  stage "macos-package-$arch" "feishu-shell-bridge-$version-darwin-$arch-unsigned.dmg"
  base="feishu-shell-bridge-$version-windows-$arch"
  stage "windows-packages-$arch" "$base-portable-unsigned.zip"
  stage "windows-packages-$arch" "$base-setup-unsigned.exe"
  stage "windows-packages-$arch" "$base-unsigned.msi"
done
actual=$(find "$src" -type f -printf '.' | wc -c)
[[ "$actual" -eq "$expected" ]] || { echo "Unexpected artifacts: $actual files, expected $expected" >&2; exit 1; }
(cd "$out"; export LC_ALL=C; sha256sum -- * > SHA256SUMS; sha256sum -c SHA256SUMS)
