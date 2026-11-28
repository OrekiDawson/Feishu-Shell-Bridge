#!/usr/bin/env bash
set -euo pipefail
: "${REPO_ROOT:?Set REPO_ROOT to the Termux repository directory}"
: "${DIST:=stable}"
: "${COMPONENT:=main}"
: "${ARCH:=aarch64}"
command -v dpkg-scanpackages >/dev/null || { echo "dpkg-scanpackages is required" >&2; exit 1; }
pool="$REPO_ROOT/pool/$COMPONENT"
packages="$REPO_ROOT/dists/$DIST/$COMPONENT/binary-$ARCH"
mkdir -p "$pool" "$packages"
cp -f ./*.deb "$pool/"
dpkg-scanpackages "$pool" /dev/null > "$packages/Packages"
gzip -9c "$packages/Packages" > "$packages/Packages.gz"
echo "Generated unsigned Termux APT index at $packages"
