#!/bin/sh
set -u

SELF=$0
ROOT=$(CDPATH= cd -- "$(dirname -- "$SELF")" && pwd -P) || exit 2
MANIFEST=$ROOT/manifest.tsv
VERIFY_ONLY=0
ALLOW_NON_MACOS=0
ARCH_OVERRIDE=

usage() {
  cat <<'EOF'
usage: ./run.sh [--verify-only] [--allow-non-macos] [--arch amd64|arm64]

Runs the required tests for the detected Mac hardware architecture. Results
are written below results/ unless MACOS_TEST_RESULTS_DIR is set.
EOF
}

while [ "$#" -gt 0 ]; do
  case "$1" in
    --verify-only) VERIFY_ONLY=1 ;;
    --allow-non-macos) ALLOW_NON_MACOS=1 ;;
    --arch)
      shift
      [ "$#" -gt 0 ] || { echo "--arch requires a value" >&2; exit 2; }
      ARCH_OVERRIDE=$1
      ;;
    -h|--help) usage; exit 0 ;;
    *) echo "unknown argument: $1" >&2; usage >&2; exit 2 ;;
  esac
  shift
done

[ -r "$MANIFEST" ] || { echo "missing manifest: $MANIFEST" >&2; exit 2; }

OS=$(uname -s 2>/dev/null || echo unknown)
MACHINE=$(uname -m 2>/dev/null || echo unknown)
TRANSLATED=0
HW_ARM64=0
if [ "$OS" = Darwin ]; then
  TRANSLATED=$(sysctl -in sysctl.proc_translated 2>/dev/null || echo 0)
  HW_ARM64=$(sysctl -in hw.optional.arm64 2>/dev/null || echo 0)
fi

if [ -n "$ARCH_OVERRIDE" ]; then
  ARCH=$ARCH_OVERRIDE
elif [ "$OS" = Darwin ] && [ "$HW_ARM64" = 1 ]; then
  ARCH=arm64
else
  case "$MACHINE" in
    x86_64|amd64) ARCH=amd64 ;;
    arm64|aarch64) ARCH=arm64 ;;
    *) echo "unsupported architecture: $MACHINE" >&2; exit 2 ;;
  esac
fi
case "$ARCH" in amd64|arm64) ;; *) echo "unsupported --arch: $ARCH" >&2; exit 2 ;; esac

if [ "$OS" != Darwin ] && [ "$VERIFY_ONLY" -ne 1 ] && [ "$ALLOW_NON_MACOS" -ne 1 ]; then
  echo "runtime checks are intended for macOS; use --allow-non-macos for kit self-test" >&2
  exit 2
fi

STAMP=$(date -u +%Y%m%dT%H%M%SZ 2>/dev/null || date +%Y%m%dT%H%M%S)
RESULT_ROOT=${MACOS_TEST_RESULTS_DIR:-$ROOT/results}
RUN_DIR=$RESULT_ROOT/$STAMP-$$-$ARCH
mkdir -p "$RUN_DIR" "$RUN_DIR/home" "$RUN_DIR/tmp" "$RUN_DIR/cache" || exit 2
REPORT=$RUN_DIR/report.txt
ENVFILE=$RUN_DIR/environment.txt
: > "$REPORT"

{
  echo "timestamp_utc=$STAMP"
  echo "os=$OS"
  echo "uname_machine=$MACHINE"
  echo "selected_arch=$ARCH"
  echo "rosetta_translated=$TRANSLATED"
  echo "hardware_arm64=$HW_ARM64"
  uname -a 2>/dev/null || true
  sw_vers 2>/dev/null || true
  command -v cc >/dev/null 2>&1 && cc --version 2>&1 | sed -n '1,3p'
} > "$ENVFILE"

sha256_file() {
  if command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$1" | awk '{print $1}'
  elif command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | awk '{print $1}'
  elif command -v openssl >/dev/null 2>&1; then
    openssl dgst -sha256 "$1" | awk '{print $NF}'
  else
    echo "no SHA-256 tool (shasum, sha256sum, or openssl)" >&2
    return 127
  fi
}

FAILURES=0
VERIFIED=0
TAB=$(printf '\t')
manifest_fail() {
  echo "VERIFY FAIL manifest: $1" | tee -a "$REPORT" >&2
  FAILURES=$((FAILURES + 1))
}

verify_manifest_shape() {
  awk -F "$TAB" '
    NR == 1 { if (NF != 8) bad=1; next }
    NF != 8 { bad=1 }
    $1 !~ /^(smoke|runtime|syscall|cgocore|cli|web|sqlite)$/ { bad=1 }
    $2 !~ /^(amd64|arm64)$/ { bad=1 }
    $3 !~ /^bin\/(amd64|arm64)\/[A-Za-z0-9._-]+$/ { bad=1 }
    $4 !~ /^[0-9a-f]{64}$/ { bad=1 }
    $5 !~ /^[1-9][0-9]*$/ { bad=1 }
    $3 in path { bad=1 } { path[$3]=1 }
    ($1 SUBSEP $2) in class { bad=1 } { class[$1 SUBSEP $2]=1 }
    END { exit bad }
  ' "$MANIFEST" || manifest_fail "invalid fields or duplicate class/path"
}
verify_manifest() {
  wanted=$1
  while IFS="$TAB" read -r id arch rel expected bytes source provenance executed_on; do
    case "$id" in ''|'#'*) continue ;; esac
    [ "$wanted" = all ] || [ "$arch" = "$wanted" ] || continue
    file=$ROOT/$rel
    if [ ! -f "$file" ]; then
      echo "VERIFY FAIL $id/$arch: missing $rel" | tee -a "$REPORT" >&2
      FAILURES=$((FAILURES + 1))
      continue
    fi
    actual_bytes=$(wc -c < "$file" | tr -d ' ')
    if [ "$actual_bytes" != "$bytes" ]; then
      echo "VERIFY FAIL $id/$arch: expected $bytes bytes got $actual_bytes" | tee -a "$REPORT" >&2
      FAILURES=$((FAILURES + 1))
      continue
    fi
    actual=$(sha256_file "$file") || {
      echo "VERIFY FAIL $id/$arch: SHA-256 unavailable" | tee -a "$REPORT" >&2
      FAILURES=$((FAILURES + 1))
      continue
    }
    if [ "$actual" != "$expected" ]; then
      echo "VERIFY FAIL $id/$arch: expected $expected got $actual" | tee -a "$REPORT" >&2
      FAILURES=$((FAILURES + 1))
      continue
    fi
    echo "VERIFY PASS $id/$arch $actual" >> "$REPORT"
    VERIFIED=$((VERIFIED + 1))
  done < "$MANIFEST"
}
verify_required_classes() {
  wanted=$1
  for required in smoke runtime syscall cgocore cli web sqlite; do
    if ! awk -F "$TAB" -v id="$required" -v arch="$wanted" 'NR > 1 && $1 == id && $2 == arch { found=1 } END { exit !found }' "$MANIFEST"; then
      echo "VERIFY FAIL required class $required/$wanted: no eligible artifact" | tee -a "$REPORT" >&2
      FAILURES=$((FAILURES + 1))
    fi
  done
}
verify_fixtures() {
  for spec in \
    "5a4e1196c7a0073edc73a09a2056d66458fdf6b08e402bbaa6c90dc882ab0b7f fixtures/smoke.stdin" \
    "92d19487e79a850ff7ac1bcc8ec66f24d49abeecc754137230d48ee9f16d485c fixtures/hugo/content/posts/hello.md" \
    "7bc04e1e36c25d9c92d12e0dce9121303f4beeb7532e354e2052e2e8e044b31d fixtures/hugo/hugo.toml" \
    "fa978a9251e031b2c7209168c428cf57a1216bc9495d7f9682db9b7a47611b39 fixtures/hugo/layouts/home.html" \
    "21668d52374b08f75d1d70ab13842cbba463480a1030899f9141a0bd11860466 fixtures/hugo/layouts/single.html"
  do
    expected=${spec%% *}
    rel=${spec#* }
    file=$ROOT/$rel
    if [ ! -f "$file" ]; then manifest_fail "missing fixture $rel"; continue; fi
    actual=$(sha256_file "$file") || { manifest_fail "SHA-256 unavailable for fixture $rel"; continue; }
    [ "$actual" = "$expected" ] || manifest_fail "fixture $rel expected $expected got $actual"
  done
}

verify_manifest_shape
verify_fixtures
if [ "$VERIFY_ONLY" -eq 1 ]; then
  verify_manifest all
  verify_required_classes amd64
  verify_required_classes arm64
  echo "verified=$VERIFIED failures=$FAILURES" >> "$REPORT"
  echo "report=$REPORT"
  [ "$FAILURES" -eq 0 ]
  exit $?
fi

verify_manifest "$ARCH"
verify_required_classes "$ARCH"
if [ "$FAILURES" -ne 0 ]; then
  echo "pre-execution verification failed; no binaries were launched" >> "$REPORT"
  echo "report=$REPORT"
  exit 1
fi

if [ "$OS" = Darwin ] && [ "$ARCH" = arm64 ] && ! command -v ape >/dev/null 2>&1 && ! command -v cc >/dev/null 2>&1; then
  echo "PREREQUISITE FAIL arm64: install a Cosmopolitan 5.1-compatible ape loader or Xcode Command Line Tools" | tee -a "$REPORT" >&2
  exit 1
fi

run_program() {
  binary=$1
  shift
  if [ "$OS" = Darwin ] && [ "$ARCH" = arm64 ] && [ "$TRANSLATED" = 1 ]; then
    arch -arm64 "$binary" "$@"
  elif [ "$OS" = Darwin ] && [ "$ARCH" = amd64 ] && [ "$HW_ARM64" = 1 ]; then
    arch -x86_64 "$binary" "$@"
  else
    "$binary" "$@"
  fi
}

check_markers() {
  file=$1
  shift
  for marker in "$@"; do
    if ! grep -F -e "$marker" "$file" >/dev/null 2>&1; then
      echo "missing marker: $marker" >&2
      return 1
    fi
  done
}

run_check() {
  id=$1
  kind=$2
  binary=$3
  shift 3
  out=$RUN_DIR/$id.stdout
  err=$RUN_DIR/$id.stderr
  status_file=$RUN_DIR/$id.status
  started=$(date -u +%Y-%m-%dT%H:%M:%SZ 2>/dev/null || date)
  rc=0
  (
    export HOME=$RUN_DIR/home
    export TMPDIR=$RUN_DIR/tmp
    export XDG_CACHE_HOME=$RUN_DIR/cache
    export LC_ALL=C LANG=C TZ=UTC COSMO_SMOKE_ENV=env-ok
    case "$kind" in
      smoke) run_program "$binary" "$@" < "$ROOT/fixtures/smoke.stdin" ;;
      plain) run_program "$binary" "$@" ;;
      cli) printf '%s\n' '[{"name":"gamma","n":3},{"name":"alpha","n":1},{"name":"beta","n":2}]' | run_program "$binary" -c '{sum: map(.n)|add, names: map(.name)|sort}' ;;
      web) run_program "$binary" --source "$ROOT/fixtures/hugo" --destination "$RUN_DIR/hugo-public" --cleanDestinationDir --noBuildLock ;;
      sqlite) run_program "$binary" "$RUN_DIR/sqlite.db" ;;
      *) echo "unknown check kind: $kind" >&2; exit 125 ;;
    esac
  ) >"$out" 2>"$err" || rc=$?
  printf '%s\n' "$rc" > "$status_file"

  ok=1
  [ "$rc" -eq 0 ] || ok=0
  case "$id" in
    smoke-default)
      check_markers "$out" "runtime cosmo/$ARCH" "ok args" "ok env" "ok stdin" "ok goroutines" "ok gc" "ok runtime" "ok timer" "ok file" "ok interfaces" "ok tcp" "ok udp" "ok panic" "SMOKE PASS" || ok=0
      check_markers "$err" "stderr-ok" || ok=0
      ;;
    smoke-rights)
      check_markers "$out" "ok rights" "SMOKE PASS" || ok=0
      check_markers "$err" "stderr-ok" || ok=0
      ;;
    smoke-selfexec)
      check_markers "$out" "ok selfexec" "SMOKE PASS" || ok=0
      check_markers "$err" "stderr-ok" || ok=0
      ;;
    cgocore)
      if [ "$ARCH" = arm64 ]; then
        check_markers "$out" "--- PASS: Test3775" "--- PASS: TestCthread" "--- PASS: TestCallback" "--- PASS: TestCallbackPanicLocked" "--- PASS: TestCallbackStack" "--- PASS: TestSigprocmask" "PASS" || ok=0
      else
        expected="CGO CORE PASS cosmo/$ARCH"
        actual=$(tr -d '\r' < "$out" | sed -e '/^$/d')
        [ "$actual" = "$expected" ] || ok=0
      fi
      [ ! -s "$err" ] || ok=0
      ;;
    runtime)
      check_markers "$out" "=== RUN   TestCosmoPlatform" "--- PASS: TestCosmoPlatform" "PASS" || ok=0
      ;;
    syscall)
      if [ "$ARCH" = arm64 ]; then
        check_markers "$out" "--- PASS: TestCosmoForkExec" "--- PASS: TestEnv" "--- PASS: TestGettimeofday" "--- PASS: TestByteSliceFromStringAlloc" "PASS" || ok=0
      else
        check_markers "$out" "--- PASS: TestDirent" "--- PASS: TestDirentRepeat" "--- PASS: TestClearenv" "--- PASS: TestCosmoForkExec" "--- PASS: TestMmap" "--- PASS: TestFcntlFlock" "--- PASS: TestUnixRightsRoundtrip" "--- PASS: TestCosmoStructLayouts" "PASS" || ok=0
      fi
      ;;
    cli)
      [ "$(tr -d '\r' < "$out")" = '{"names":["alpha","beta","gamma"],"sum":6}' ] || ok=0
      [ ! -s "$err" ] || ok=0
      ;;
    web)
      html=$RUN_DIR/hugo-public/index.html
      [ -f "$html" ] || ok=0
      check_markers "$html" "Cosmo Hugo Proof|1|Portable Hugo:" "Rendered by a native GOOS=cosmo executable." || ok=0
      ;;
    sqlite)
      actual=$(tr -d '\r' < "$out")
      printf '%s\n' "$actual" | grep -E "^SQLITE (CGO )?PASS cosmo/$ARCH rows=3 sum=60 bytes=[1-9][0-9]*$" >/dev/null 2>&1 || ok=0
      [ "$(printf '%s\n' "$actual" | sed -e '/^$/d' | wc -l | tr -d ' ')" = 1 ] || ok=0
      [ ! -s "$err" ] || ok=0
      [ -s "$RUN_DIR/sqlite.db" ] || ok=0
      ;;
  esac

  if [ "$ok" -eq 1 ]; then
    echo "CHECK PASS $id exit=$rc started=$started" >> "$REPORT"
  else
    echo "CHECK FAIL $id exit=$rc started=$started stdout=$(basename "$out") stderr=$(basename "$err")" >> "$REPORT"
    FAILURES=$((FAILURES + 1))
  fi
}

SMOKE=$ROOT/bin/$ARCH/smoke.com
CGO=$ROOT/bin/$ARCH/cgocore.com
RUNTIME_TEST=$ROOT/bin/$ARCH/runtime.test
SYSCALL_TEST=$ROOT/bin/$ARCH/syscall.test
CLI=$ROOT/bin/$ARCH/cli.com
WEB=$ROOT/bin/$ARCH/web.com
SQLITE=$ROOT/bin/$ARCH/sqlite.com

run_check smoke-default smoke "$SMOKE" alpha beta
run_check smoke-rights smoke "$SMOKE" alpha beta --rights
run_check smoke-selfexec smoke "$SMOKE" alpha beta --selfexec
if [ "$ARCH" = arm64 ]; then
  run_check cgocore plain "$CGO" -test.v -test.run '^(Test3775|TestCthread|TestCallback|TestCallbackPanicLocked|TestCallbackStack|TestSigprocmask)$'
else
  run_check cgocore plain "$CGO"
fi
run_check runtime plain "$RUNTIME_TEST" -test.run '^TestCosmoPlatform$' -test.v
if [ "$ARCH" = arm64 ]; then
  run_check syscall plain "$SYSCALL_TEST" -test.v -test.run '^(TestCosmoForkExec|TestEnv|TestGettimeofday|TestByteSliceFromStringAlloc)$' -test.timeout=4m
else
  run_check syscall plain "$SYSCALL_TEST" -test.v -test.run '^(TestDirent|TestDirentRepeat|TestClearenv|TestCosmoForkExec|TestMmap|TestFcntlFlock|TestUnixRightsRoundtrip|TestCosmoStructLayouts)$' -test.timeout=4m
fi
run_check cli cli "$CLI"
run_check web web "$WEB"
run_check sqlite sqlite "$SQLITE"

{
  echo "selected_arch=$ARCH"
  echo "verified=$VERIFIED"
  echo "failures=$FAILURES"
  if [ "$FAILURES" -eq 0 ]; then echo "OVERALL PASS"; else echo "OVERALL FAIL"; fi
} >> "$REPORT"

echo "report=$REPORT"
[ "$FAILURES" -eq 0 ]
