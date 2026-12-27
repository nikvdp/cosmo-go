# Developing Cosmo Go

This is the Go source repository with the Cosmo port integrated. Build the
compiler here; use the resulting compiler from a separate application module.
The [README](../README.md) is the user quickstart. This guide covers the port's
build/test surface, current compatibility work and preserved project history.

## Build the toolchain

The full build and packaging recipe has been tested on Linux/amd64. An arm64
Linux VM also built a dual-CPU program with native Go tools. Other compiler
hosts are untested. For example, the macOS results below cover running Go
programs, not building them.

Install Bash, Git, a native C build environment and a separate Go installation
to bootstrap the compiler (Go 1.26 minimum; 1.27.0 is known to work). Use the
stock [Cosmopolitan SDK 5.1.0](https://github.com/jart/cosmopolitan/releases/tag/5.1.0)
to link applications. Keep the compiler drivers, libc, loaders and `apelink`
from the same release.

From this repository's root:

```sh
./cosmo/build /absolute/path/to/bootstrap-go
export PATH="$PWD/bin:/absolute/path/to/cosmocc-5.1.0/bin:$PATH"
go version
go env GOROOT GOARCH GOENV GOFLAGS GOWORK
```

`cosmo/build` runs the normal `src/make.bash` native compiler build, then builds
`bin/go_cosmo_<GOHOSTARCH>_exec` from `misc/cosmo`. It produces the genuine Go binary,
not a shell wrapper. `GOROOT_BOOTSTRAP` can be used instead of the positional
bootstrap path. The SDK is needed when linking Cosmo programs, not for the
native compiler build itself. Do not point `GOROOT` at another Go installation.

For the underlying upstream build directly:

```sh
(cd src && GOROOT_BOOTSTRAP=/absolute/path/to/bootstrap-go ./make.bash)
arch=$(./bin/go env GOHOSTARCH)
./bin/go build -o "bin/go_cosmo_${arch}_exec" ./misc/cosmo/go_cosmo_exec.go
```

The last command installs the helper `cmd/go` discovers for local Cosmo
`go run` and `go test`. Its normal APE execution uses the shell bootstrap after
`ENOEXEC`; leave `GO_COSMO_EXEC` unset unless intentionally using an external
runner. An ARM64 host needs its own native tools and runner; copying an amd64
helper is not an ARM-host proof.

Before testing defaults, inspect exported variables and the `GOENV` file.
An explicit or persisted `GOARCH` selects one CPU, including when equal to the
host. Do not change a developer's persisted configuration just to run a test;
use a private `GOENV`/home when exercising saved settings.

## Package a toolchain

Packaging uses Git, Python 3.9+, `sha256sum` or `shasum`, tar and gzip. Review
the bundled SDK's license and corresponding-source obligations before redistribution.
After building from this checkout:

```sh
./cosmo/package /absolute/path/to/cosmocc-5.1.0 /absolute/new/output
```

The destination must not already exist. The package name comes from the compiler's
`GOHOSTOS` and `GOHOSTARCH`, not the program's target. For example, on Linux
amd64 it contains Go and the stock SDK under `cosmo-go-linux-amd64/`,
plus a `.tar.gz` archive and its checksum. With that directory's `bin` on `PATH`,
no separate SDK path is required. `README.cosmo-go.md` describes this fork;
the archive-root `README.md` belongs to the SDK and is retained for its tools.

Package compiler binaries, matching source, notices and reproducible inputs.
Do not confuse this toolchain archive with a functional test kit containing
only already-built applications. Packaging/relocation proof is distinct from
cross-host execution: old same-source application results are not a claim that
newly packaged bytes were rerun on every host.

## Bootstrap an APE toolchain

`cosmo/bootstrap-ape` starts with an existing native Cosmo Go installation,
builds dual-CPU APE versions of `go`, `compile`, `asm`, `link`, `export` and
`preprofile`, then uses those portable tools to rebuild themselves. Finally,
the regenerated tools build and run a dual-CPU example program. `preprofile`
is needed for the compiler's normal PGO build; the experiment does not turn
that optimization off.

From a clean checkout, with a matching stock SDK and a native Cosmo Go root:

```sh
./cosmo/bootstrap-ape /absolute/native-cosmo-go /absolute/cosmocc-5.1.0 "$PWD/dist/ape-bootstrap"
export PATH="$PWD/dist/ape-bootstrap/stage2/bin:/absolute/cosmocc-5.1.0/bin:$PATH"
```

The destination must be new. Every generation has a separate build cache.
`stage1` and `stage2` contain source, generated version/default files and
assembly includes, but no native Go tools. Identical fat tool files are
installed under both `pkg/tool/linux_amd64` and `pkg/tool/linux_arm64` because
the port reports a Linux-compatible runtime identity. Each executing CPU
selects its own code from the same files.

This is a portable **toolchain**, not yet one self-contained `go` file. The
driver still executes the other tools, reads GOROOT source/includes and uses
the external Cosmopolitan SDK to link. Only the tools needed for ordinary
builds and compiler regeneration are included; commands such as `go test`
may need additional tools. The seed compiler's version string is retained
alongside the exact current source commit and tree, not relabeled as a new
native compiler build.

## Build a single-file Go command

The `cosmo/single-file` recipe packages the driver, five real portable backend
tools, Go source, version/default inputs and assembly includes in one APE.
It uses stock Cosmopolitan ZIP APIs rather than extracting a Go installation.
The external Cosmopolitan SDK is **not** embedded. Ordinary application links
continue to use the unchanged stock SDK from `PATH`.

Creating the ZIP-reading driver currently requires a private libc correction.
Stock Cosmopolitan 5.1.0 can reuse a closed kernel descriptor before clearing
its bookkeeping, corrupting a concurrently duplicated ZIP descriptor. The
pure-C regression mixes ordinary files with ZIP directory duplication in
serial and parallel runs. The two-file Unix lifecycle correction in
`zipos-close.patch` retires bookkeeping before releasing the kernel number;
Windows/Metal behavior is unchanged.
This is not a requirement of the six-file bootstrap above.

Prepare a separate SDK from the stock release and Cosmopolitan source commit
`b498f8cae7e22a6532206f180765602d59eabf72`. The recipe checks the exact source
file hashes and stock SDK assets before copying; it never modifies either input.
Only the default amd64/arm64 libc archives in the private copy are rebuilt.

```sh
./cosmo/sdk-zipos /absolute/cosmocc-5.1.0 /absolute/cosmopolitan-source "$PWD/dist/sdk-zipos"
./cosmo/tests/zipos "$PWD/dist/sdk-zipos" "$PWD/dist/zipos-check"
./cosmo/single-file /absolute/ape-bootstrap/stage2 "$PWD/dist/sdk-zipos" "$PWD/dist/single-file"
```

`single-file` requires a clean committed checkout, uses only the portable APE
seed driver/backends (no native Go), keeps normal compiler PGO, and records the
source commit/tree and executable hash. Run from an unchanged pure-Go main module:

```sh
unset GOROOT GOARCH COSMOPOLITAN_INIT_ZIPOS
export PATH="/absolute/cosmocc-5.1.0/bin:$PATH"
GOOS=cosmo /absolute/single-file/go.com build
```

There is no manually configured Go tree. Explicit `GOROOT`, including a saved
Go environment choice, retains precedence. Otherwise the driver discovers its
embedded `/zip/goroot`. It passes the parent archive only to build-tool children
and recursive driver invocations; user programs do not inherit that setting.
Assembler inputs/includes are absolute, allowing assembly from a real working
directory instead of attempting the unsupported `chdir` into `/zip`.

The first isolated Linux/amd64 proof used an empty cache and a private root
containing only the one APE, stock SDK and shell utilities: it produced an
inspected dual-CPU application and executed its amd64 half. The same proof
checked builtin tool identity and that archive environment settings did not leak
to the application. This is not an ARM or other-host execution claim. Only the
tools needed for ordinary builds and compiler regeneration are embedded;
additional commands such as testing/vetting may require more tools. The stored
archive favors a simple first proof over size (about 360 MiB); it contains two
directory entries for each identical fat backend, not OS-specific payloads.


## Source map and contracts

| Area | Main locations |
| --- | --- |
| Cosmo target, source selection and dual-CPU build orchestration | `src/cmd/go/`, `src/go/build/`, `src/internal/goos/` |
| APE link/inspection support | `src/cmd/link/`, `src/cmd/internal/objfile/` |
| libc/thread boundary, scheduler, signals, memory and ABI trampolines | `src/runtime/*cosmo*` |
| Linux-facing numeric calls, host structure/constant conversion, sockets and locks | `src/syscall/*cosmo*`, `src/internal/syscall/unix/*cosmo*` |
| Go assembly kernel-call mediation | `src/cmd/asm/`, runtime Cosmo assembly |
| Local `go run` / `go test` execution helper | `misc/cosmo/` |
| Unchanged upstream application pins, build gates and functional fixtures | `cosmo/tests/` |

Third-party packages select Linux/Unix sources. Public `runtime.GOOS` is
`linux`; internal target identity and build metadata stay `cosmo`. This is a
source-compatibility contract, not permission to execute arbitrary Linux
syscalls on other kernels. Numeric calls and assembly kernel boundaries must
be mediated; an unsupported operation must not silently succeed.

With no architecture configured, executable builds produce one real APE with
amd64 and arm64 images. Explicit/persisted architecture settings produce only
that image. `go run` and ordinary `go test` use the runnable local slice;
executable `go install`, `go test -c` and `go test -o` use the build default.
Internal libc/thread linkage is mandatory and separate from user cgo support.

## Focused regression testing

Use one coherent built Go plus matching SDK on `PATH`. Run focused checks for
the changed boundary before expanding the matrix. Compiler tests often build
children: an offline test-binary skip is not a successful execution proof.

```sh
# Real local runtime behavior and portable syscall/locking boundaries.
GOOS=cosmo go test runtime -run '^TestCosmoPlatform$' -count=1
GOOS=cosmo go test syscall -run '^TestCosmo(OFD|DarwinOFDLayout|ForkExec|Flock|TruncatedDatagram|PortableSocket|Sysinfo|Fdatasync)$' -count=1

# Normal nosplit budget through the ABI0 numeric-syscall wrapper, both CPUs.
./bin/go test cmd/link/internal/ld -run '^TestStackCheckCosmoSyscall$' -count=1
```

`TestCosmoPlatform` covers target identity, scheduler/stack growth, signals,
filesystem, loopback TCP and child processes. Its ARM mediation subtest is
ARM-only and invokes `runtime/testdata/testprog`; a runnable compiler is needed
for that harness. For an offline ARM target, prebuild `testprog` using the same
compiler and invoke `CosmoArm64MediatedSyscall` directly; require exit zero and
`OK`, not merely the parent harness's skip. Other focused guards include
`TestCosmoHeapMapping` / `TestCosmoHeapStack` (amd64 heap-stack memory
transitions) and `TestCosmoAuxv` (ARM64 capability publication, including absent
procfs). The linker guard must retain the normal 792-byte budget.

### Unchanged upstream applications

`cosmo/tests/applications.tsv` pins the original repositories, commits and main
package/test directories. The build/check commands retain graph/module/source
verification and real functional assertions. They do not fetch an implicit
host farm or patch the application's source or dependencies.

For example, from this repository's root, with a **clean gojq checkout** at
commit `d12562d5df5ce08fad7b6389861dd3fd9d50d5db`:

```sh
cosmo/tests/build gojq /absolute/path/to/gojq /absolute/new/check/build/gojq
cosmo/tests/check gojq /absolute/new/check/build /absolute/new/check/run/gojq
```

Each build directory is new and contains `artifact`, hashes, dual-image
inspection, source/module metadata and logs. The check reads
`BUILD_ROOT/APP/artifact`; the age check also needs its sibling `age-keygen`
build. Functional assertions include exact gojq JSON, age roundtrip byte
comparison, Hugo rendered content, Caddy/httpbin loopback response and clean
shutdown, restic backup/check/restore comparison, the three ncruces tests and
four modernc tests plus its example. Keep each selected test's PASS/FAIL/SKIP
visible. Host-specific unsupported errors and known failures are not passes.

For cross-host checks, retain the immutable executable's hash before and after,
command, inner exit status, output and host/CPU/proof class. Use writable private
scratch and loopback-only services. Native execution, full-system guests and
Wine are different kinds of evidence. Existing application coverage used the
same files across eight targets; compiler-source equivalence does not transfer
those passes to a rebuilt executable with a new hash.

## Known compatibility work

### ncruces SQLite and open-file-description locks

The selected `github.com/ncruces/go-sqlite3` **v0.32.0** tests are
`TestDB_file`, `TestConn_Transaction_exec` and `TestBackup`. On the verified
baseline, all three passed on Linux amd64/arm64 and physical Apple Silicon.
The transaction test passed on FreeBSD amd64/arm64, OpenBSD amd64, NetBSD amd64
and Wine 11, while file/backup returned SQLite disk-I/O errors there.
`modernc.org/sqlite` v1.64.0's selected example and tests passed all eight targets.
The measured application matrix remains **75/80 artifact-host passes and five
ncruces failures**, not 80 passes. This is an open compatibility bug documented
for follow-up, not something repository consolidation fixes.

The relevant path is:

- Linux source selection chooses ncruces' `vfs/os_linux.go`, `os_ofd.go` and
  `shm_ofd.go`. It directly uses `F_OFD_SETLK` / `F_OFD_SETLKW`.
- Its error mapping has **no runtime unsupported-operation fallback**:
  `EINVAL`, `ENOSYS` and `EOPNOTSUPP` all yield I/O errors. Changing errno cannot
  activate a fallback that does not exist. Alternative upstream VFS strategies
  require different build constraints/tags and are not transparent fixes.
- `src/syscall/ofd_cosmo.go` supports native Linux and translates Darwin's OFD
  commands and `flock` layout. Other hosts currently return `EOPNOTSUPP`.
- `src/syscall/ofd_cosmo_test.go` checks scheduled and raw calls: independent
  opens, conflicting/disjoint ranges, upgrades/downgrades, preservation after
  failed conversion, `GETLK`, dup aliases/last close and split unlock.

FreeBSD/NetBSD public APIs examined offer process-owned byte-range locks and
open-description-owned **whole-file** locks, not the required combination.
Windows `LockFileEx` provides handle-owned ranges but differs in exact unlock,
upgrade/split and advisory-I/O semantics. A shared-over-exclusive downgrade can
be possible there; that does not supply generic atomic conversion/splitting.

Do **not** substitute process-owned locks or whole-file `flock` and call it OFD:
unrelated closes, independent opens and concurrent access then behave
incorrectly. The SDK's unlock/recreate conversion can lose previous lock state
on a failed upgrade. Returning fake success is worse than an explicit error.
A general repair needs a real design for cross-process coordination,
inheritance, duplication, last-close and native-client interoperability;
helper-process/shared-registry policies are not an approved shortcut.

Reproduce with the unchanged ncruces checkout and build/check commands above;
use `ncruces-sqlite` as the artifact ID and retain all three selected outcomes.
Also run the focused OFD regression on the actual host. Do not skip or narrow
its ownership/range assertions to obtain a green status.

### Other host boundaries

- Wine's selected numeric Unix-domain-socket address operation returns
  `EAFNOSUPPORT`. Wine is not native Windows evidence. Descriptor-rights tests
  and unsupported numeric directory operations can visibly skip there.
- Numeric `getdents64` is implemented for Linux/OpenBSD but remains unsupported
  on other examined hosts where correct seek-cookie behavior is not supplied.
  Ordinary Go directory operations use their portable libc path.
- `Sysinfo` has explicit unsupported hosts outside its Linux/Windows mapping.
- OpenBSD's earlier foreign-stack crash is fixed: fresh heap mappings become
  stack-eligible without executable permissions or remapping live objects.
  Keep mapping zeroing/adjacent-data and actual libc-on-heap-stack tests.
- General user cgo, shared libraries, split debug and broad Go conformance are
  not claimed by the selected pure-Go application matrix.

When reporting a bug, include `go version`, `go env` target/build settings,
SDK version, unchanged upstream revision, exact command, host/CPU and actual
error/exit. Distinguish runner/loader failures from code that genuinely ran.

## Browse the preserved history

The current tree is a product, not a copy of the old development ledger. Git
retains that material. The integrated first-parent chain contains chronological
snapshots from both original repositories on the preserved upstream Go base:

```sh
git log --first-parent --oneline e580d345730fd53d8e8a2c660a9b8b91a781632a..main
git show f10ba4c7^:.cosmo-history/README.md
git log --first-parent -- .cosmo-history/compatibility-matrix.jsonl
```

The 354 integrated snapshots contain then-current Go source at root and the
then-current outer repository under `.cosmo-history/`. Cleanup commit
`f10ba4c7` removes that directory from the product tip, not from history.
Its compiler tree is identical to original Go-port commit `ad5bc24abb`.

For an earlier snapshot, use a separate worktree rather than detaching your
active development checkout:

```sh
git worktree add --detach ../cosmo-go-old <snapshot-commit>
```

Both original histories and commit IDs are also retained:

```sh
git log archive/original-go-port
git show ad5bc24abb:src/runtime/os_cosmo.go
git log archive/original-cosmo-go
git show archive/original-cosmo-go:release/BUILD
```

In a fresh clone, archive branches may initially be remote-tracking refs;
substitute `gitea/archive/original-go-port` and
`gitea/archive/original-cosmo-go` after fetching that remote (or your clone's
remote name). Historical tooling may assume the old directory layout; a
retrievable snapshot is not a claim that every old build was valid.

Keep future upstream changes separate from product-layout migration. The
existing upstream base and original histories are preserved so later work can
reduce shared-source edits and prove an efficient rebase/update workflow;
that compiler refactoring is deliberately not part of this consolidation.
