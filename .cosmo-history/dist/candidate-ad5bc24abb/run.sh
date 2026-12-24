#!/bin/sh
set -u
ROOT=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd -P) || exit 2
MODE=${1:-full}
case "$MODE" in full|--verify-only) ;; *) echo 'usage: ./run.sh [--verify-only]' >&2; exit 2;; esac
STAMP=$(date -u +%Y%m%dT%H%M%SZ)-$$
OUT=${COSMO_RETEST_RESULTS:-$ROOT/results}/$STAMP
mkdir -p "$OUT/home" "$OUT/tmp" "$OUT/cache" || exit 2
OUT=$(CDPATH= cd -- "$OUT" && pwd -P) || exit 2
SHORT_TMP=$ROOT/tmp-$$
mkdir -p "$SHORT_TMP" || exit 2
REPORT=$OUT/report.txt
ulimit -c 0
ulimit -t 180
ulimit -n 256
mkdir -p "$OUT/tools"
for cmd in sh perl timeout uname awk head date mkdir cat grep tee sleep cmp sed curl wget sw_vers sysctl dd gzip chmod mv cc env nice shasum sha256sum openssl; do
  for dir in /usr/bin /bin /usr/sbin /sbin; do
    if [ -x "$dir/$cmd" ]; then ln -s "$dir/$cmd" "$OUT/tools/$cmd"; break; fi
  done
done
export PATH=$OUT/tools
export HOME=$OUT/home TMPDIR=$SHORT_TMP XDG_CACHE_HOME=$OUT/cache XDG_CONFIG_HOME=$OUT/home/.config XDG_DATA_HOME=$OUT/home/.local/share CLANG_MODULE_CACHE_PATH=$OUT/cache/clang CFFIXED_USER_HOME=$OUT/home LC_ALL=C LANG=C TZ=UTC
export GOMAXPROCS=1 GOMEMLIMIT=512MiB
printf 'host=%s\nmachine=%s\nmode=%s\n' "$(uname -s)" "$(uname -m)" "$MODE" >"$REPORT"
printf 'max_cpu=1\ngo_heap_soft_limit=512MiB\nper_check_cpu_seconds=180\nper_check_wall_seconds=360\nmax_descriptors=256\n' >>"$REPORT"
if [ "$(uname -s)" = Darwin ]; then sw_vers >>"$REPORT" 2>&1; sysctl -in sysctl.proc_translated >>"$REPORT" 2>/dev/null || :; fi
hash(){ if command -v shasum >/dev/null 2>&1; then shasum -a 256 "$1" | awk '{print $1}'; else sha256sum "$1" | awk '{print $1}'; fi; }
failed=0
while read -r expected name; do
  [ -n "$name" ] || continue
  got=$(hash "$ROOT/$name") || exit 2
  if [ "$got" != "$expected" ]; then echo "HASH FAIL $name" | tee -a "$REPORT"; exit 1; fi
  echo "HASH BEFORE $name $got" >>"$REPORT"
done <"$ROOT/SHA256SUMS"
if [ "$MODE" = --verify-only ]; then echo "VERIFY PASS; report=$REPORT"; exit 0; fi
check(){
  name=$1; shift
  echo "BEGIN $name" | tee -a "$REPORT"
  rc=0
  if command -v perl >/dev/null 2>&1; then
    (cd "$ROOT" && perl "$ROOT/timeout.pl" 360 "$@") >"$OUT/$name.stdout" 2>"$OUT/$name.stderr" || rc=$?
  else
    (cd "$ROOT" && timeout -s KILL 360 sh -c '"$@"' cosmo-check "$@") >"$OUT/$name.stdout" 2>"$OUT/$name.stderr" || rc=$?
  fi
  printf '%s\n' "$rc" >"$OUT/$name.status"
  echo "EXIT $name $rc" | tee -a "$REPORT"
  grep -E -- '^(--- PASS:|--- FAIL:|--- SKIP:|    --- PASS:|    --- FAIL:|    --- SKIP:)' "$OUT/$name.stdout" >>"$REPORT" || :
  if [ "$rc" != 0 ]; then failed=1; head -30 "$OUT/$name.stdout"; head -35 "$OUT/$name.stderr" >&2; fi
}
case $(uname -m) in arm64|aarch64) ARCH=arm64;; amd64|x86_64) ARCH=amd64;; *) exit 2;; esac
export ARCH
for name in smoke runtime testprog syscall ofd gojq age hugo caddy go-httpbin restic ncruces-sqlite modernc-example modernc-tests; do
  [ "$name:$ARCH" != testprog:amd64 ] || { echo 'NOT-APPLICABLE testprog amd64' >>"$REPORT"; continue; }
  check "$name" sh "$ROOT/check" "$name"
done
while read -r expected name; do
  [ -n "$name" ] || continue
  got=$(hash "$ROOT/$name") || exit 2
  echo "HASH AFTER $name $got" >>"$REPORT"
  if [ "$got" != "$expected" ]; then failed=1; fi
done <"$ROOT/SHA256SUMS"
echo "failures=$failed" >>"$REPORT"
if [ "$failed" = 0 ]; then echo 'OVERALL PASS' | tee -a "$REPORT"; else echo 'OVERALL FAIL' | tee -a "$REPORT"; fi
echo "report=$REPORT"
exit "$failed"
