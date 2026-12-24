# Native Go port for Cosmopolitan

This repository develops a native `GOOS=cosmo` port that builds unchanged
pure-Go programs into one Cosmopolitan APE with native amd64 and arm64 Go
images. The current implementation is in the separate `go/` checkout and uses
Cosmopolitan SDK 5.1.0. The tracked upstream-review series is historical; it
does not reconstruct the current dual-CPU implementation.

## Build an unmodified pure-Go program

Use the current Cosmo Go distribution and SDK 5.1.0 on `PATH`. From the main
package directory, with no `GOARCH` configured in the environment or `GOENV`:

```sh
GOOS=cosmo go build                # one APE with amd64 and arm64 Go images
GOOS=cosmo GOARCH=amd64 go build   # amd64 only
GOOS=cosmo GOARCH=arm64 go build   # arm64 only
```

`go env -w GOARCH=...` also selects one CPU, even if it matches the host.
`go env GOARCH` always prints a real CPU. `go run` and ordinary `go test` use
the runnable CPU; executable `go install`, `go test -c` and `go test -o` use
the same default as `go build`.

External packages select Linux and Unix sources. Public `runtime.GOOS` is
`linux`; the build target and build metadata are `cosmo`. Numeric Linux system
calls go through the portability layer and may return an unsupported error.
User cgo defaults off. The runtime still links Cosmopolitan libc and threads.

The archived review series below predates this behavior. It is not the
source of the dual-CPU results in `compatibility-matrix.jsonl`.

## Mission and release acceptance

The goal is a usable, reproducible toolchain, not a collection of successful
probes. Keep the application checkout and original dependency graph unchanged:
no application/dependency/cache patches, replacements, overlays, custom
workspaces, proxy tricks, special tags/flags or package-specific exceptions.
Fix shared Go or SDK compatibility defects instead. The output is one real
APE, not a bundle of OS executables, an extraction launcher or a host-specific
payload selector.

Completion requires one frozen coherent compiler/SDK and ten clean artifacts
from the eight requested projects: gojq, age/keygen, Hugo, Caddy, go-httpbin,
restic, ncruces SQLite tests, and modernc SQLite example/tests. Each accepted
file needs the same whole-file hash across the seven original targets (Linux
amd64/arm64, FreeBSD amd64/arm64, OpenBSD amd64, NetBSD amd64 and Wine amd64)
and the approved Apple Silicon Mac run, with real functional output and exit
receipts. Focused driver/runtime checks and accurate offline installation,
manifest and reproduction instructions are also required. A local fix or one
host's pass is not final acceptance.

Reconcile this contract before compiler freeze, before the full same-file
matrix and before final delivery. Preserve historical results and unrelated
source changes; never transfer passes between different hashes. General CGO,
shared libraries, split-debug, broad upstream sweeps and publication remain
deferred.

## Reconstruct the historical review series

Acquire the official Cosmopolitan 5.1.0 SDK archive, verify the checksum
published with that release, and unpack it to a dedicated prefix. Wine
production testing also requires the separate tracked dependency correction in
`ecosystem/patches/cosmopolitan/`. Apply it to a clean Cosmopolitan source
checkout at the base recorded in that directory's `SERIES`, build
`o//libc/calls/fstatat-nt.o` and `o//libc/calls/fstat-nt.o`, then replace those
members and run `ranlib` in a copied SDK's matching `libcosmo.a`. Never edit the
official SDK installation. Select the corrected parallel prefix only through
`PATH`. Cosmopolitan dependency changes are not part of the Go patches in
`review/`.

```sh
git clone https://go.googlesource.com/go go
git -C go checkout e580d345730fd53d8e8a2c660a9b8b91a781632a
git -C go am "$PWD"/review/*.patch

export COSMO_SDK=/path/to/cosmocc-5.1.0
export PATH="$COSMO_SDK/bin:$PATH"
cd go/src
GOROOT_BOOTSTRAP=/usr/local/go GOMAXPROCS=4 GO19CONCURRENTCOMPILATION=0 ./make.bash
cd ../..

unset GOROOT
export PATH="$PWD/go/bin:$COSMO_SDK/bin:$PATH"
GOOS=cosmo go build -o app.com .
```

That series supports `cosmo/amd64` and `cosmo/arm64` separately.

The SDK compiler, architecture driver, libc, APE loaders, and `apelink` must
come from one compatible SDK release. On Apple Silicon, an independently
installed or cached `ape` loader must be compatible with that same SDK; the Go
toolchain deliberately does not replace user loader caches.

## Run target tests

Build the host-native target runner for the architecture being tested:

```sh
go build -trimpath -o "$PWD/go/bin/go_cosmo_${GOARCH}_exec" ./go/misc/cosmo
PATH="$PWD/go/bin:$PATH" GOOS=cosmo GOARCH="$GOARCH" go test ./...
```

The Go test driver discovers `go_cosmo_${GOARCH}_exec` on `PATH`. It executes
the APE directly and retries through `sh` only after `ENOEXEC`. Leave
`GO_COSMO_EXEC` unset for native proof; set it only when deliberately choosing
an external runner. On an arm64 host, build an arm64 runner rather than reusing
an amd64 binary.

## Evidence and current limits

Match builds and execution receipts by whole-file SHA-256 in
`compatibility-matrix.jsonl`. The ten historical `v1-clean-application` rows
named “selected dual-CPU artifact” span compiler revisions, not one frozen
release. Nine artifacts passed the original seven targets with identical
bytes; the selected ncruces artifact passed both Linux CPUs but failed on the
other five. The later installed gojq receipt records its replacement hash
separately. Together these are 65/70 historical artifact-host passes, not
qualification of every latest build.

The newer Go revision `490272e4f49994b068bd77fa91495ada6d9ff363` adds Darwin
OFD locking and ARM64 loader capability/auxv handling. Its unchanged upstream
Caddy, Hugo, restic and ncruces builds, plus the focused OFD test, passed the
same-file checks on native Linux amd64, full-system Linux arm64 (including
startup without `/proc`) and physical Apple Silicon macOS 15.7.7 without
Rosetta. Each host preserved all five hashes. See
`dist/macos-retest-490272e4f4/RELEASE`, `manifest.tsv` and the corresponding
matrix rows for exact commands, versions and receipts. The separate retest
ZIP is not a compiler/SDK distribution, and the original kit is preserved.

Those four new application hashes have not completed the full BSD/Wine
matrix. A current `490272e4f4` Wine 11 rerun of ncruces
`3b9e6cad7eb5…` passed `TestConn_Transaction_exec` but failed `TestDB_file`
and `TestBackup` with disk I/O errors; the same cohort's OFD test returned
`EOPNOTSUPP` through scheduled and raw paths. Both programs exited 1 with
unchanged hashes. The receipt is
`~/.cache/cosmo-go/sqlite-portable-20261225/early-wine.log`. This is a current
product failure, not just an untested cell. The other six application
artifacts still use older compiler revisions.
Mac coverage is limited to these four applications and focused locks, not the
whole application/runtime suite. Intel Mac and an actual Windows kernel
remain unverified. Wine is a compatibility layer, and full-system QEMU runs
are emulation evidence, not native hardware proof.

The older ncruces file/backup tests reported disk I/O errors on FreeBSD,
NetBSD and Wine. Those hosts rejected Linux open-file-description locks;
ordinary process locks do not preserve independent-open contention semantics.
OpenBSD's generated-stack crash is now repaired by runtime commit
`ad5bc24abb335c5525dece88312c1996bf7b25be`. Focused OpenBSD 7.3 amd64 guest
proof passed a real libc syscall from a Go heap stack, scheduler/stack/signal
checks, fresh mapping zeroing and adjacent-live-data preservation. The fix
explicitly makes ordinary heap memory stack-eligible there; it adds no execute
permission or process-wide protection bypass and does not remap live objects.

The repair's new pristine ncruces file (`cd49afc2bf95…`) passed all three
selected tests on native Linux amd64 and full-system Linux arm64 with unchanged
hashes. OpenBSD now passes the transaction test without the stack crash, but
file and backup still fail with OFD-related disk I/O errors: **not an
application pass**. Current 792-byte syscall stack-budget tests passed on both
CPUs without changing the limit. See
`~/.cache/cosmo-go/openbsd-runtime-20261225/receipt.json` and the associated
matrix rows. Proof used a private stage seeded from `490272e4f4` plus the
committed production runtime changes and focused tests, identified by
`runtime-source.sha256` and `toolchain.sha256`; it was not a full coherent
compiler rebuild or release freeze. No permission to reduce the unresolved
SQLite acceptance has been granted. The earlier Mac startup failures are
superseded only for the tested Mac hashes; the original Hugo failure's exact
cause remains unknown. Wine `AF_UNIX` creation also failed in both Go and a
stock SDK control.

Historical focused Linux amd64 `TestEntersyscallSTW` and `TestCheckFDs`
reruns passed unchanged in 34.05s and 1.63s (exit 0), respectively. Their
metadata records runtime artifact source `7edd219cb701`, with child-build
source heads `dff1ef3f45b0` and `03075c7608a2`; these close the old findings,
not qualification of revision `490272e4f4`. Receipts are under
`~/.cache/cosmo-go/production/runtime-regression-current/` in
`run-runtime-amd64-{stw-correct,checkfds}.{log,meta}`. Broad conformance is not
established by these focused or application successes. FIPS functional
capability checks passed in their recorded cohort, without any certification
claim. Numeric directory/sysinfo APIs still have explicit unsupported host
cases; Linux source compatibility is not blanket Linux syscall support. Release
preparation commit `5739f8a15c` adds pinned SDK/bootstrap/application inputs,
committed-source export and a private installer under `release/`. That
installer has not yet been proved end to end. One consolidated compiler
freeze, current same-hash full matrix, and reproducible distribution handoff
remain outstanding. Ecosystem diagnostic patches and the archived review
series do not satisfy the clean application contract.

## Upstream review series

`./review-series` turns committed net changes from a local `go/` development
checkout into the tracked, deterministic logical series and verifies that
applying it to the pinned upstream base reconstructs the exact source tree:

```sh
./review-series --source go --output review --replace
```

The generator requires a clean committed source ref, writes through a verified
temporary directory, and replaces `review/` only after the apply/tree check
passes. Refresh the tracked series only at an intentional source freeze.
