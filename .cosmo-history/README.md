# Native Go port for Cosmopolitan

This repository carries an upstream-review patch series for a native
`GOOS=cosmo` port. The series is based on upstream Go commit
`e580d345730fd53d8e8a2c660a9b8b91a781632a` and is tested with Cosmopolitan
SDK 5.1.0.

## Reconstruct and build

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

The port supports `cosmo/amd64` and `cosmo/arm64`; select the latter with
`GOARCH=arm64`. Both targets build the standard library. With `CGO_ENABLED`
unset, the default is `1`. Explicit `CGO_ENABLED=1` enables `import "C"`;
explicit `CGO_ENABLED=0` selects pure-Go and non-cgo-tagged sources, while the
runtime still links Cosmopolitan libc to produce a native APE.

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

Current native proof uses one unchanged executable per architecture. The amd64
full smoke has passed on Linux, FreeBSD 14.4, OpenBSD 7.3, and NetBSD 10.1. The
arm64 full smoke has passed on Linux, with startup additionally proven on
FreeBSD 14.4. There is no actual macOS or Windows runtime proof yet. Wine
compatibility checks used a private Wine build with adjusted DLL placement, and
QEMU results are emulation evidence; neither is presented as native host proof.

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
