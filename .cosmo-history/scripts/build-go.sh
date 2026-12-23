#!/usr/bin/env bash
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
source_root=${GO_SOURCE:-/home/nik/golang}
goroot="$root/.toolchain/go"

if [[ ! -f "$source_root/VERSION" ]] || [[ $(head -n1 "$source_root/VERSION") != go1.26.1 ]]; then
  echo "GO_SOURCE must point to Go 1.26.1 source (got $source_root)" >&2
  exit 1
fi

rm -rf "$goroot"
mkdir -p "$goroot" "$root/bin"
cp -a "$source_root/." "$goroot/"
cp "$root/cmd/go-cosmo/cosmo.go" "$goroot/src/cmd/go/cosmo.go"
patch -d "$goroot" -p1 < "$root/cmd/go-cosmo/main.patch"

(
  cd "$goroot/src"
  GOROOT_BOOTSTRAP=${GOROOT_BOOTSTRAP:-/usr/local/go} ./make.bash
)
"$goroot/bin/go" build -o "$root/bin/go" cmd/go
