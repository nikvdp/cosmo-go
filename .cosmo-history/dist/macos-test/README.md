# macOS native `GOOS=cosmo` test kit

This directory is an offline, relocatable test kit for later execution on a
physical Intel Mac or Apple Silicon Mac. It contains exact native
Cosmopolitan executables with checksummed provenance and prior proof recorded
per artifact in `manifest.tsv`. The current arm64 smoke passed Linux and
FreeBSD; some other arm64 regressions remain compile/link-only until their
queued execution completes. These are not macOS-specific rebuilds and do not
contain host-specific Go payloads.

No macOS result is claimed until this kit is run on a Mac.

## Run

```sh
cd dist/macos-test
./run.sh
```

The runner detects Intel versus Apple Silicon, including a shell running under
Rosetta. It verifies every selected executable against `manifest.tsv` before
launching anything. It then writes timestamped per-check stdout, stderr, exit
status, environment data, and `report.txt` under `results/`.

To verify all bundled artifacts without executing them:

```sh
./run.sh --verify-only
```

For a relocated copy, run the script from anywhere; it resolves all paths from
its own directory. `MACOS_TEST_RESULTS_DIR=/writable/path` changes only the
results location.

The final kit requires `smoke`, `runtime`, `syscall`, `cgocore`, `cli`, `web`,
and `sqlite` entries for both amd64 and arm64. A missing class is a verification
failure; the runner never reports a partial architecture as passing.

## Optional `go test` workflow

This kit directly launches prebuilt `.com` and `.test` files, so it does not
need `go_cosmo_exec`. Developers running `GOOS=cosmo go test` from a Mac-hosted
toolchain can build the Go tree's BSD-licensed helper from source commit
`caf8ac8d1d` (`misc/cosmo/go_cosmo_exec.go`, SHA-256
`297a1ca4f2e704792a76ef7a18fc20e0357ea92d9fb36c70fc5bf702bbff15f3`):

```sh
GOOS=darwin GOARCH=amd64 go build -trimpath -o bin/go_cosmo_amd64_exec ./misc/cosmo
GOOS=darwin GOARCH=arm64 go build -trimpath -o bin/go_cosmo_arm64_exec ./misc/cosmo
```

Build it with a host Go toolchain and place the resulting Mach-O beside `go`
or on `PATH`. Leave `GO_COSMO_EXEC` unset for native Mac proof. The helper is a
launcher, not an emulator, and is not used by `run.sh`.

## Apple Silicon APE prerequisite

The ARM64 artifact carries the official Cosmopolitan 5.1.0 Apple loader source.
A compatible `ape` loader or Xcode Command Line Tools (`cc`) must be available
for the normal first-run APE bootstrap. Use a fresh writable `TMPDIR` if an old
`.ape-1.10` cache exists. The runner creates a private writable `HOME`,
`TMPDIR`, and cache for each run; it never changes the user loader cache.

On Intel, the embedded x86 loader is used normally. The script does not remove
quarantine metadata, disable Gatekeeper, invoke `sudo`, download software, or
modify the host.

The bundled checks use numeric loopback addresses or offline fixtures. They do
not exercise DNS, `getaddrinfo`, hostname lookup, or resolver fix `cfef644ce6`,
and no resolver compatibility claim should be inferred from their results.

## Current contents

- Native Go full smoke for amd64 and arm64.
- Native Go runtime and syscall regressions for amd64.
- CGO callback/thread/memory/static-library regression for amd64, and six
  targeted upstream cmd/cgo callback/thread/ABI/signal tests for arm64.

- Unmodified gojq v0.12.21 CLI for amd64 and arm64, functionally exercised on
  Linux native and full-system arm64 Linux respectively.
- Offline Hugo render fixture with checksums; accepted both-ISA Hugo binaries
  will render into the result directory and must emit the exact proof marker.
- Unmodified `mattn/go-sqlite3` v1.14.33 database proof for amd64 and arm64,
  functionally exercised on Linux native and full-system arm64 Linux.

The signal-only amd64 runtime test, stale failing arm64 runtime test, and
compile-only arm64 syscall/CGO files are excluded until fresh same-SHA full
regressions pass on their target Linux architecture.
The provisional soak artifact was excluded after its owner retracted it. The
pre-Getwd-fix SQLite artifact is retained only as historical evidence outside
this kit and is not executed. Real CLI, web, and corrected SQLite applications
are added only as owner-certified amd64/arm64 pairs after functional
acceptance. `manifest.tsv` records exact hashes, provenance, and prior
execution environments.

## Reporting

Send back the newest `results/<timestamp>-*/report.txt` plus that directory's
`environment.txt` and failing check logs. A nonzero runner exit means one or
more required checks failed or an artifact did not match its checksum.
