#!/bin/sh
set -eu

: "${COSMOCC:?set COSMOCC to the absolute path of cosmocc}"
case "$COSMOCC" in
  /*) ;;
  *) echo "launcher/build.sh: COSMOCC must be an absolute path" >&2; exit 2 ;;
esac
if [ ! -x "$COSMOCC" ]; then
  echo "launcher/build.sh: COSMOCC is not executable: $COSMOCC" >&2
  exit 2
fi

launcher_dir=$(CDPATH= cd "$(dirname "$0")" && pwd)
root=$(dirname "$launcher_dir")
mkdir -p "$root/bin"
exec "$COSMOCC" -mcosmo -Os -o "$root/bin/launcher.com" \
  "$launcher_dir/launcher.c"
