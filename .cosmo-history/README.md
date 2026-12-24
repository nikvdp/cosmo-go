# Native Go port for Cosmopolitan

This repository carries an upstream-review patch series for a native
`GOOS=cosmo` port. The series is based on upstream Go commit
`e580d345730fd53d8e8a2c660a9b8b91a781632a` and is tested with Cosmopolitan
SDK 5.1.0.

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

Use the whole-file SHA-256 to match each build to its execution receipts.
The earlier per-architecture smoke results do not establish portability of a
new dual-CPU file. There is no actual macOS or Windows kernel proof yet. Wine
compatibility checks used a private Wine build with adjusted DLL placement, and
QEMU results are emulation evidence; neither is presented as native host proof.

The ten `v1-clean-application` rows named “selected dual-CPU artifact” in
`compatibility-matrix.jsonl` identify the tested builds, not a single compiler
revision. Match `artifact_sha256` to `v1-multiarch-portability` for the seven
host results per build. Nine artifacts passed everywhere tested. The selected
ncruces SQLite tests passed on both Linux CPUs only; modernc SQLite passed on
all seven targets.

The ncruces file and backup tests reported disk I/O errors on FreeBSD, NetBSD
and Wine. Those hosts rejected Linux open-file-description lock requests in
a separate probe. Ordinary process locks are not equivalent: a second open
in the same process could take a conflicting lock. OpenBSD reported a stack
pointer outside `MAP_STACK` while executing generated code. Wine also rejected
`AF_UNIX` socket creation in both Go and a stock SDK C program.

The macOS physical-host run is deferred to the offline kit in
`dist/macos-test/`. Broad conformance still has focused runtime stop-the-world,
process wait/exit, and FIPS classification work under the linked acceptance
gate. Ecosystem dependency fixes are maintained separately under `ecosystem/`
and do not change the Go review series.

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
