#!/usr/bin/env bash
set -euo pipefail

if (($# < 4)); then
  echo "usage: $0 BINARY LOG_PREFIX TIMEOUT_SECONDS [PROGRAM ARGS...]" >&2
  exit 2
fi

binary=$1
prefix=$2
deadline=$3
shift 3
cpu=${CPU:-3}
mkdir -p "$(dirname "$prefix")"
sha_before=$(sha256sum "$binary" | awk '{print $1}')
{
  echo "binary=$binary"
  echo "sha256=$sha_before"
  printf 'command='
  printf '%q ' "$binary" "$@"
  echo
  echo "cpu=$cpu"
  echo "start=$(date -Is)"
  uptime
  free -h | sed -n '1,3p'
  for kind in cpu memory io; do echo "$kind $(head -1 "/proc/pressure/$kind")"; done
} >"$prefix.resource"

/usr/bin/time -v timeout --signal=TERM --kill-after=10s "$deadline" \
  taskset -c "$cpu" nice -n 19 "$binary" "$@" >"$prefix.out" 2>"$prefix.err"
rc=$?
set -e
sha_after=$(sha256sum "$binary" | awk '{print $1}')
{
  echo "exit=$rc"
  echo "end=$(date -Is)"
  uptime
  free -h | sed -n '1,3p'
  for kind in cpu memory io; do echo "$kind $(head -1 "/proc/pressure/$kind")"; done
  echo "sha256_after=$sha_after"
} >>"$prefix.resource"

if [[ $sha_before != "$sha_after" ]]; then
  echo "artifact digest changed" >&2
  exit 1
fi
exit "$rc"
