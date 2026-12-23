# Native Go port for Cosmopolitan

This repository carries an upstream-review patch series for a native
`GOOS=cosmo` port. The series is based on upstream Go commit
`e580d345730fd53d8e8a2c660a9b8b91a781632a` and is tested with Cosmopolitan
SDK 5.1.0.

To reconstruct and build the toolchain from a clean checkout:

```sh
git clone https://go.googlesource.com/go go
git -C go checkout e580d345730fd53d8e8a2c660a9b8b91a781632a
git -C go am "$PWD"/review/*.patch
export PATH="/path/to/cosmocc-5.1.0/bin:$PATH"
cd go/src
GOROOT_BOOTSTRAP=/usr/local/go ./make.bash
cd ../..
unset GOROOT
GOOS=cosmo ./go/bin/go build -o app.com .
```

The clean module path was verified with no `GOARCH`, `CC`, or `CGO_ENABLED`
override. `GOARCH` defaults to the host architecture; the port supports
`cosmo/amd64` and `cosmo/arm64`. Both targets build the standard library.

The SDK compiler, architecture driver, libc, APE loaders, and `apelink` must
come from one compatible SDK release. On Apple Silicon, an independently
installed or cached `ape` loader must be compatible with that same SDK; the Go
toolchain deliberately does not replace user loader caches.

Current native proof uses one unchanged executable per architecture. The amd64
full smoke has passed on Linux, FreeBSD 14.4, OpenBSD 7.3, and NetBSD 10.1. The
arm64 full smoke has passed on Linux, with startup additionally proven on
FreeBSD 14.4. There is no actual macOS or Windows runtime proof yet. Wine
compatibility checks used a private Wine build with adjusted DLL placement, and
QEMU results are emulation evidence; neither is presented as native host proof.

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
