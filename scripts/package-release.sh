#!/usr/bin/env bash
# Package a tested Linux amd64 build from a clean dist directory.
set -euo pipefail

version=$(awk '/^Version:/ { print $2 }' packaging/perpane.spec)
tag=${1:-v$version}
if [[ ! $tag =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ || $tag != "v$version" ]]; then
  echo "Expected tag v$version from packaging/perpane.spec, got $tag" >&2
  exit 1
fi

name="perpane-$version-linux-amd64"
out=dist/release
mkdir -p "$out" "dist/$name"
install -m755 dist/perpane "dist/$name/perpane"
install -m644 README.md LICENSE packaging/perpane.{desktop,svg} "dist/$name/"
cp -r docs "dist/$name/"
mkdir -p "dist/$name/packaging"
cp packaging/perpane.svg "dist/$name/packaging/"
tar -C dist --owner=0 --group=0 -czf "$out/$name.tar.gz" "$name"

rpms=(dist/x86_64/perpane-"$version"-*.x86_64.rpm)
if [[ ${#rpms[@]} != 1 || ! -f ${rpms[0]} ]]; then
  echo "Expected one x86_64 RPM for $version in dist/x86_64" >&2
  exit 1
fi
rpm_name=$(basename "${rpms[0]}")
cp "${rpms[0]}" "$out/"
cd "$out"
sha256sum "$rpm_name" "$name.tar.gz" > SHA256SUMS
sha256sum -c SHA256SUMS
