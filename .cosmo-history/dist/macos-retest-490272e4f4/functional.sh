#!/bin/sh
set -eu
name=$1
ROOT=$2
WORK=$3
mkdir -p "$WORK"
cd "$WORK"
case "$name" in
restic)
  mkdir -p input/sub
  printf 'portable alpha\n' >input/a
  printf 'portable beta\n' >input/sub/b
  export RESTIC_PASSWORD=cosmo-local-test RESTIC_REPOSITORY=$WORK/repo RESTIC_CACHE_DIR=$WORK/cache
  "$ROOT/restic.com" init
  "$ROOT/restic.com" backup input
  "$ROOT/restic.com" check
  "$ROOT/restic.com" restore latest --target restore
  cmp input/a restore/input/a
  cmp input/sub/b restore/input/sub/b
  echo RESTIC-ROUNDTRIP-PASS
  ;;
caddy)
  port=${COSMO_RETEST_PORT:-18181}
  printf '{\n admin off\n}\nhttp://127.0.0.1:%s {\n respond "CADDY-MAC-RETEST"\n}\n' "$port" >Caddyfile
  "$ROOT/caddy.com" run --config Caddyfile --adapter caddyfile >server.stdout 2>server.stderr &
  pid=$!
  trap 'kill -TERM "$pid" 2>/dev/null || :; wait "$pid" 2>/dev/null || :' EXIT HUP INT TERM
  ok=0
  for i in 1 2 3 4 5 6 7 8 9 10; do
    if ! kill -0 "$pid" 2>/dev/null; then cat server.stderr >&2; wait "$pid"; exit 1; fi
    if command -v curl >/dev/null 2>&1; then
      curl --max-time 3 -fsS "http://127.0.0.1:$port/" >response 2>client.stderr && ok=1
    else
      wget -T 3 -qO response "http://127.0.0.1:$port/" 2>client.stderr && ok=1
    fi
    [ "$ok" = 0 ] || break
    sleep 1
  done
  cat response
  test "$ok" = 1
  test "$(cat response)" = CADDY-MAC-RETEST
  kill -TERM "$pid"
  rc=0; wait "$pid" || rc=$?
  trap - EXIT HUP INT TERM
  cat server.stderr
  echo "SERVER-EXIT=$rc"
  test "$rc" = 0
  grep -q 'shutdown complete' server.stderr
  echo CADDY-HTTP-PASS
  ;;
*) exit 2;;
esac
