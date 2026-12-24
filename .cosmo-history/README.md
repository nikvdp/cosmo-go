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

### Current coherent candidate: full matrix attempted, not accepted release

Exact Go source `ad5bc24abb335c5525dece88312c1996bf7b25be` and stock
Cosmopolitan SDK 5.1.0 now have a coherent candidate compiler and ten freshly
built upstream application artifacts. The committed private installer ran end
to end from the exact source export (exit 0, 9m38s); clean application graphs,
verified modules, ordinary commands and dual-CPU inspection are retained.
Current candidate driver checks passed for run/test, fat install/test-c/test-o,
explicit/persisted thin modes, stable bytes/build IDs, invalidation, tuning,
temporary paths, failed-output preservation and the normal 792-byte syscall
stack budget on both CPUs. The actual ARM-host driver proof also passed:
native Linux/arm64 `cmd/go`, assembler, compiler and linker from this exact
revision ran literal `GOOS=cosmo go build` inside a full-system ARM64 guest
(`BUILD-RC=0`, 18m53s wrapper). Its result
`e30c2f52d83daac89b5d4b268bb9f9e156acee76b0ef0895db6085f39f36d927`
ran the arm64 image there (`ARM-RESULT-RC=0`), then the same extracted bytes
passed dual-CPU inspection and native Linux amd64 execution (`HOST-RC=0`).
All hashes matched. Receipts are under
`~/.cache/cosmo-go/release-v1-20261225/matrix-ad5bc24abb/arm-host/`;
this is full-system ARM64 guest proof, not physical ARM hardware proof.

The exact same ten candidate application files were exercised across all
eight targets: native Linux amd64; full-system Linux arm64, FreeBSD
amd64/arm64, OpenBSD amd64 and NetBSD amd64 guests; Wine 11 amd64; and physical
Apple Silicon macOS 15.7.7 without Rosetta. **75/80 artifact-host cells passed;
five failed.** Nine artifacts passed all eight targets. The ncruces SQLite
file/backup tests failed on all four BSD targets and Wine; its transaction test
passed there, and all three selected tests passed on both Linux CPUs and the
physical Mac. These are product failures, not approved exceptions or expected
passes. Wine also failed the selected numeric `AF_UNIX` syscall coverage;
unsupported OFD checks and host-specific skips remain explicit.

See matrix commit `9ab320aadde8cfc77f5e20c0271a487b4f4768b2`,
`dist/candidate-ad5bc24abb/RELEASE`, its application/support manifests and
`SHA256SUMS` for exact hashes, commands, outputs, exits and proof classes.
The unchanged tested companion is `cosmo-go-candidate-ad5bc24abb-r2.zip`,
SHA-256 `17d23e82911d7fe2726ed2f5423a0caa63512a56240da2c3eaff2a9415ac07ff`.
Its physical Mac run passed all 14 checks with `REMOTE-RC=0`. Native Windows
and Intel Mac remain unverified; Wine is not a Windows kernel, and full-system
QEMU runs are emulation evidence, not native hardware proof.

Candidate source/toolchain delivery metadata is recorded in `release/DELIVERY`
and commit `afb67f756b`, including the recoverable source archive, installed
Linux/amd64 compiler, checksums, pinned prerequisites and exercised installer.
The compiler/source directory and immutable offline test ZIP are separate
artifacts. The SDK/bootstrap prerequisites and every application's source/module
mirror are not all bundled; follow the explicit offline prerequisites rather
than assuming the test ZIP is a compiler distribution. The fresh official
bootstrap archive extraction has not been compared with the observed host
tools. See `release/BUILD` for reproduction inputs and boundaries.

**Original release acceptance remains open.** The full matrix has been
attempted, but the five ncruces file/backup failures still violate the original
contract. No permission to document them as a v1 scope exception has been
granted. Candidate qualification, available packages, an executed installer
and completed ARM-host proof are not an accepted release freeze or final
mission completion. Final acceptance/checkpoints remain open pending the
unresolved scope decision. Numeric directory/sysinfo APIs retain explicit
unsupported host cases; Linux source compatibility is not blanket Linux
syscall support.

### Preserved earlier evidence

Match every historical build/execution receipt by whole-file SHA-256 in
`compatibility-matrix.jsonl`; never transfer passes to new candidate bytes.
The earlier ten “selected dual-CPU artifact” builds spanned compiler revisions
and recorded 65/70 original seven-target passes. The intermediate `490272e4f4`
Mac retest covered four applications plus focused locks on Linux amd64/arm64
and physical Apple Silicon; `dist/macos-retest-490272e4f4/RELEASE` retains
that separate kit and its exact receipts.

Runtime repair `ad5bc24abb` removed the OpenBSD generated-stack crash.
Focused private-stage proof passed real libc calls from heap stacks,
scheduler/stack/signal checks, fresh mapping zeroing and adjacent-live-data
preservation, without execute permission, process-wide protection bypass or
remapping live objects. Its separate ncruces artifact `cd49afc2bf95…` reached
the remaining OFD file/backup errors instead of crashing on OpenBSD. Those
private-stage results under
`~/.cache/cosmo-go/openbsd-runtime-20261225/receipt.json` are distinct from
the later coherent candidate build and matrix. Ordinary process locks do not
preserve independent-open OFD semantics; an errno change does not activate a
runtime fallback in ncruces.

Historical unchanged Linux amd64 `TestEntersyscallSTW` and `TestCheckFDs`
reruns passed in 34.05s and 1.63s (exit 0): runtime artifact source
`7edd219cb701`, child-build sources `dff1ef3f45b0` and `03075c7608a2`.
Receipts are under
`~/.cache/cosmo-go/production/runtime-regression-current/` in
`run-runtime-amd64-{stw-correct,checkfds}.{log,meta}`. They close those old
findings, not current-revision broad conformance. Historical FIPS functional
checks passed without any certification claim. The original Hugo Mac failure's
exact cause remains unknown; later hashes pass actual rendering. Ecosystem
diagnostic patches and the archived review series do not satisfy clean-source
acceptance, and broad suites/general CGO/shared libraries/publication remain
deferred.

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
