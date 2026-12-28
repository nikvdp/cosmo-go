# Developing Cosmo Go

This is the Go source repository with the Cosmo port integrated. Build the
compiler here; use the resulting compiler from a separate application module.
The [README](../README.md) is the user quickstart. This guide covers the port's
build/test surface, current compatibility work and preserved project history.

## One-command build

From a clean, committed checkout on Linux amd64, run:

```sh
./cosmo/bootstrap
```

The build needs Bash, Git, Python 3.12+, native C and C++ compilers, Make,
GNU `patch`, `unzip`, tar, gzip and GNU coreutils (`sha256sum` and `timeout`).
Install a separate [Go 1.26 or newer](https://go.dev/dl/) first; Go 1.27.0 is
known to work. The bootstrap uses `/usr/local/go` when available, otherwise
the native Go installation on `PATH`. Set `GOROOT_BOOTSTRAP` to select another
bootstrap installation.

The script downloads and checksum-verifies the pinned SDK and source inputs,
prepares the private Cosmopolitan repairs, builds the native and portable Go
tools, rebuilds the two GNU linkers from source, and packages `dist/go.exe`.
It also writes `dist/go.exe.sha256`, `dist/go.exe.inspection.json` and
`dist/SOURCE_MANIFEST.json`. The inspection requires both amd64 and arm64 Go
images. Source building currently targets Linux amd64; the resulting compiler
is portable.

Downloaded inputs stay in `${XDG_CACHE_HOME:-$HOME/.cache}/cosmo-go/downloads`
for later builds. The bootstrap manages its own work directory at
`dist/.bootstrap`; it removes that directory on success and retains failed
work for diagnosis. Rerunning replaces only its own marked work directory.
The downloaded SDK is not modified. A fresh cache needs Internet access and
a full build takes considerably longer than compiling an application.
`COSMO_JOBS` controls build parallelism and defaults to two. An existing
`dist/go.exe` is replaced only after the new package passes its checks.

[`DEPENDENCIES.md`](../DEPENDENCIES.md) lists the exact upstream source URLs,
checksums, licenses and local patches used by the build. Those definitions
are shared with the downloader, not a separate set of instructions. Users of
the finished `go.exe` do not need these build tools or source downloads.

The remaining recipes describe the individual stages for compiler development
and debugging. Most developers can use `./cosmo/bootstrap` instead.

## Build the toolchain

The source recipes below use Linux amd64, where the native build and packaging
path was tested. Native Go tools also built a dual-CPU application in a Linux
arm64 VM. The [portable tools](#bootstrap-an-ape-toolchain) and
[single-file compiler](#build-a-single-file-go-command) have separate host tests.

Start with a clean committed checkout and the prerequisites from
[One-command build](#one-command-build). The native build needs the stock
Cosmopolitan SDK and its matching public source. Use the shared fetcher so
these inputs have the same versions and checksums as the bootstrap and CI:

```sh
bootstrap=$(env -u GOROOT GOENV=off GOTOOLCHAIN=local go env GOROOT)
work="$(dirname "$PWD")/cosmo-go-build"
mkdir "$work"
cache="${XDG_CACHE_HOME:-$HOME/.cache}/cosmo-go/downloads"
./cosmo/dependencies prepare "$work/dependencies" "$cache"
sdk="$work/dependencies/sdk"
source="$work/dependencies/source/cosmopolitan-3b5cef4ad7a0c6b5e7517491d97eaeae9565278c"
./cosmo/sdk-zipos "$sdk" "$source" "$work/private-sdk"
./cosmo/build "$bootstrap" "$work/private-sdk"
export PATH="$PWD/bin:$sdk/bin:$PATH"
unset GOROOT
go version
```

Keep `work` set for the later recipes, or set it again to that absolute path.
Output directories must be new and outside their input toolchains. The private
SDK recipe verifies the pinned stock SDK assets and source files before applying
[`zipos.patch`](zipos.patch); neither downloaded input is modified.

`cosmo/build` installs the scoped Windows native-call repair as
`pkg/include/cosmo_amd64_native.o`, runs the normal `src/make.bash` native
compiler build, then builds `bin/go_cosmo_<GOHOSTARCH>_exec` from `misc/cosmo`.
The resulting compiler is `bin/go` in this checkout, not a shell wrapper.
Directory-toolchain application builds still use the unchanged stock SDK on
`PATH`; the linker supplies the repair object before the SDK archive.
`GOROOT_BOOTSTRAP` can replace the positional bootstrap path. An underlying
`src/make.bash` build alone does not install the repair object or execution helper.

The helper lets `go run` and `go test` execute Cosmo programs locally. After
`ENOEXEC` it uses the APE shell bootstrap. Leave `GO_COSMO_EXEC` unset unless
intentionally using an external runner. An ARM64 host needs its own native
tools and runner; copying an amd64 helper is not an ARM-host proof.

To build an application with this directory toolchain, switch to its `main`
package and run:

```sh
GOOS=cosmo go build -o app.com .
./app.com
```

The `.com` suffix is optional; without `-o`, Go chooses the ordinary output
name. Leave `GOARCH` unset for both CPUs. An exported or persisted `GOARCH`
selects one CPU even when equal to the host; `go env GOARCH` always prints a
CPU and does not by itself indicate whether the build is dual-CPU. Inspect
the process environment and `go env -changed GOARCH` when checking this.
For regression tests, use a private `GOENV`/home rather than changing a
developer's saved configuration.

## Package a toolchain

This is an optional distribution you assemble yourself, not a public binary
download. Most users only need `go.exe`. A conventional archive keeps native
Go tools and the stock SDK together for a particular build host.

After the [native build](#build-the-toolchain), run from a clean committed
checkout, using a new output directory outside the checkout and SDK:

```sh
./cosmo/package "$sdk" "$work/package"
```

Packaging uses Git, Python 3.9+, `sha256sum` or `shasum`, tar and gzip. The
package name comes from the compiler's `GOHOSTOS` and `GOHOSTARCH`, not the
program's target. On Linux amd64 the output is a `cosmo-go-linux-amd64/`
directory, `cosmo-go-linux-amd64.tar.gz` and its `.sha256` file. For that
locally generated archive, verify and install into a fresh directory:

```sh
cd "$work/package"
sha256sum -c cosmo-go-linux-amd64.tar.gz.sha256
mkdir -p "$HOME/opt"
test ! -e "$HOME/opt/cosmo-go-linux-amd64"
tar -xzf cosmo-go-linux-amd64.tar.gz -C "$HOME/opt"
(cd "$HOME/opt/cosmo-go-linux-amd64" && sha256sum -c SHA256SUMS)
export PATH="$HOME/opt/cosmo-go-linux-amd64/bin:$PATH"
unset GOROOT
go version
```

Use the archive name matching your build host; `shasum -a 256` can replace
`sha256sum` for these verification commands. With the extracted `bin` on
`PATH`, no separate SDK path is required. Use `GOOS=cosmo go build` to produce
portable programs, just as with the source-built directory toolchain.
`README.cosmo-go.md` describes this fork; archive-root `README.md` belongs to
the SDK and is retained for its tools.

The package includes compiler binaries, matching source and notices, plus a
`LOCAL-DISTRIBUTION` warning. It is for local use: the full SDK contains extra
GNU and LLVM tools beyond those shipped in `go.exe`, and their redistribution
and corresponding-source obligations have not been completed by this recipe.
Packaging/relocation checks also do not transfer old cross-host application
results to newly built bytes.

## Bootstrap an APE toolchain

`cosmo/bootstrap-ape` starts with an existing native Cosmo Go installation,
builds dual-CPU APE versions of `go`, `compile`, `asm`, `link`, `export` and
`preprofile`, then uses those portable tools to rebuild themselves. Finally,
the regenerated tools build and run a dual-CPU example program. `preprofile`
is needed for the compiler's normal PGO build; the experiment does not turn
that optimization off.

Start from the repository root after [building the native toolchain](#build-the-toolchain).
Use the same `work` directory and stock SDK from that recipe. The output must
be new and outside both the native installation and SDK; a directory inside
this checkout is invalid when this checkout is the native seed.

```sh
./cosmo/bootstrap-ape "$PWD" "$sdk" "$work/ape-bootstrap"
```

The destination must be new. Every generation has a separate build cache.
`stage1` and `stage2` contain source, generated version/default files and
assembly includes, but no native Go tools. Identical fat tool files are
installed under both `pkg/tool/linux_amd64` and `pkg/tool/linux_arm64` because
the port reports a Linux-compatible runtime identity. Each executing CPU
selects its own code from the same files.

Move the **whole `stage2` directory**, not just `bin/go`. It has the Go source,
assembly includes and tools for ordinary builds and compiler regeneration.
It still needs the stock SDK on `PATH`. The version string comes from the seed;
`SOURCE_HEAD` and `SOURCE_TREE` identify the source used for the build.

The same `stage2` tools built and ran dual-CPU applications on Linux/amd64,
in a Linux/arm64 VM and in a FreeBSD 14.4 amd64 VM. FreeBSD also rebuilt all
six commands from source and used them to build another application. Both
FreeBSD-built files ran unchanged on both Linux CPUs.

## Build a single-file Go command

`go.exe` is a dual-CPU APE containing Go, its source tree and the parts of
Cosmopolitan 5.1.0 needed to link pure-Go programs. It reads the Go tree
and SDK inputs from a compressed ZIP. It doesn't install an SDK or invoke
a C compiler to link programs. It uses normal Go build and module caches
and writable temporary storage.

To create it, run the [one-command build](#one-command-build). For the
individual stages, follow [Build the toolchain](#build-the-toolchain),
[Bootstrap an APE toolchain](#bootstrap-an-ape-toolchain), then the
[single-file packaging recipe below](#create-the-single-file-compiler).

Without a system APE loader, the shell bootstrap uses `dd` and `gzip` to
start the bundled loader. On Apple Silicon the bootstrap instead needs `cc`
to compile the loader if one isn't installed. On FreeBSD, mount `fdescfs`
at `/dev/fd` so the loader can open the embedded tools.

The earlier single-file compiler, then named `go.com`, built and ran dual-CPU
programs with empty caches on
Linux amd64, a Linux arm64 VM, a FreeBSD 14.4 amd64 VM and macOS 26.7.5 on
Apple Silicon. None needed an external Go installation or Cosmopolitan SDK.
The FreeBSD-built program ran unchanged on both Linux CPUs. The ARM Linux
and Mac builds also ran on Linux amd64.

Windows cannot start `/zip` programs through Cosmopolitan's `vfork`-based
`posix_spawn`. On Windows only, the driver and linker copy each executable
they need into a private temporary directory once per process and remove
it on normal exit. Source and libraries stay in the archive.

Native Windows has an end-to-end application result: from `cmd.exe`, the
single-file compiler (then named `go.com`) downloaded dependencies, built the
unmodified `gogauth` application and ran it. The same dual-CPU application
also ran on Intel Linux and Apple Silicon macOS. This is a user-confirmed
application result, not a run of the full host test suite.

Separately, Wine 11 built and ran dual-CPU and explicit amd64 programs with
a modified Wine server that places DLLs at Windows-like addresses. Some cold
builds stalled waiting for a child; stock Wine also stalled during startup.
Wine is not native Windows evidence. To run the Windows smoke from `cmd.exe`,
use a new output directory and the compiler's actual location:

```bat
cosmo\tests\single-file.cmd C:\absolute\path\to\go.exe test-output
```

Certificate trust belongs to `crypto/x509`, so ordinary compiled applications
and the Go command use the same policy. Windows amd64 uses the native
certificate store and SSL policy. macOS arm64 uses Security.framework when
the APE loader provides framework loading. The current SDK cannot load native
macOS frameworks on Intel, so Intel macOS uses the embedded root fallback.
Unix hosts use their system CA files. The embedded Mozilla-derived root set
is selected only when the host trust mechanism is unavailable, never after a
native verifier rejects a certificate, hostname, usage or policy.

A non-empty `SSL_CERT_FILE` or `SSL_CERT_DIR` disables native/default trust and
the embedded fallback, even when the configured path is empty or missing.
Empty environment values retain Go's existing unset semantics.
An explicit `VerifyOptions.Roots` or TLS `RootCAs` remains application-owned.
`x509.SetFallbackRoots` remains available to applications; the embedded roots
do not preempt that API. Keep the pinned root data and its constraints current
when refreshing the toolchain.

Append `https` to the smoke command above to test a fresh download from
`proxy.golang.org`, checksum verification and rejection with a missing CA
file. The default smoke test stays offline.

`cosmo/tests/trust/main.go` is an ordinary HTTPS test application. Build it
with `go.exe build -o trust.com cosmo/tests/trust/main.go`, then run
`./trust.com self-test` for offline positive, expired, wrong-hostname and
untrusted-chain checks. `generate DIR` creates short-lived private fixtures;
`serve DIR 127.0.0.1:8443` serves those fixtures and `check URL SERVERNAME
system|file:PEM|fallback:PEM ok|unknown|expired|hostname` requires the specified
result. `cosmo/tests/trust/check` exercises overrides and fallback replacement.
`check.cmd` runs the same checks from Windows without changing its certificate
store. Native private-root verification uses a separately prepared disposable
Windows/Wine profile, not a shipped root installer. Acceptance of that private
CA with default roots proves native trust, since the CA is absent from the bundle.

On macOS, run the same unmodified test application and the focused x509 test
`TestCosmoMacOSNativeTrust`. The latter distinguishes native availability
from fallback without adding a production environment switch. A successful
public HTTPS request alone does not distinguish those paths. Do not modify
the host Keychain for this test.

The archive has one copy of each dual-CPU Go tool in `pkg/tool/ape` and
`gofmt` in `bin`. `cmd/link` calls the bundled GNU BFD linker for each target
with that target's startup objects, linker script and `libcosmo.a` without C
debug information. The Windows archive includes the scoped native-call SEH
repair; it lets handled CryptoAPI exceptions reach Windows while preserving
normal Go fault handling outside native calls. It then runs `fixupobj` and
`apelink`.
Go's own debug flags still apply to the program being built. An explicit
external compiler or `-extld` can still require an external SDK.

The private [`zipos.patch`](zipos.patch) SDK serves two purposes: its scoped
Windows exception repair is required by directory-toolchain distributions and
ordinary applications using native trust, while its ZIP descriptor and FreeBSD
launch repairs let the compiler run tools from its own archive. End users of
`go.exe` need neither an SDK nor these build steps.

- Stock Cosmopolitan 5.1.0 can clear a descriptor's bookkeeping after the
  kernel has reused its number. The patch retires the old entry first.
  `cosmo/tests/zipos` checks concurrent ZIP and ordinary file operations.
- On FreeBSD the SDK must translate the flags for opening shared memory.
  FreeBSD also rejects that type of object as input to `fexecve`. For an
  embedded APE the patch uses the SDK's existing loader via `/dev/fd`.
- On Windows, the patched signal and early-startup handlers let native calls
  handle their own exceptions. A scoped bridge restores thread and stack state
  afterward; the native-call repair is included in generated applications too.

### Create the single-file compiler

To **create `go.exe` from source**, first complete [Build the toolchain](#build-the-toolchain)
and [Bootstrap an APE toolchain](#bootstrap-an-ape-toolchain). These install the
prerequisites and produce `"$work/private-sdk"` and `"$work/ape-bootstrap/stage2"`.
Return to this repository's root, keep the checkout clean and committed, and run:

```sh
./cosmo/tests/zipos "$work/private-sdk" "$work/zipos-check"
./cosmo/dependencies build "$sdk" "$work/dependencies" 2 "$work/private-sdk/notices"
./cosmo/single-file "$work/ape-bootstrap/stage2" "$sdk" "$work/private-sdk" "$work/single-file" "$work/dependencies"
(cd "$work/single-file" && sha256sum -c go.exe.sha256)
```

The private SDK recipe replaces five objects in each default libc archive;
the single-file packager uses the ZIP repairs for compiler tools and includes
the Windows native-call repair in the amd64 application archive. Its output is
`go.exe`, `go.exe.sha256` and `go.exe.inspection.json`; the inspection requires
valid Go images for both CPUs.

`single-file` builds ten Go commands from a clean committed checkout,
keeping the compiler's default PGO profile. It distributes two GNU linkers
built by `cosmo/build-linkers` from the verified Binutils sources and port
patches identified in [`DEPENDENCIES.md`](../DEPENDENCIES.md), not the stock
SDK linker binaries. Each linker contains both host CPU images. Stock SDK
tools are still used while building the compiler; the installed SDK is not
modified.

The dependency script verifies every downloaded input and keeps it in the
shared cache. Its manifest records the project revision, upstream input hashes,
the build recipe and the two resulting linker hashes. Packaging checks those
exact linker bytes again inside `go.exe`. If project sources change after
the dependencies are built, regenerate the private SDK notices and rebuild
the dependency manifest before packaging. No source archive is assembled.

The compiler contains `licenses/THIRD_PARTY_NOTICES.txt`,
`licenses/NOTICE_MANIFEST.json` and `licenses/SOURCE_MANIFEST.json` in its
ZIP archive. Generated applications get the toolchain's runtime notice
collection automatically; they do not contain the separate GNU linker tools.
To **use** the resulting file:

```sh
compiler="$work/single-file/go.exe"
cd /absolute/path/to/your/main-package
unset GOROOT GOARCH COSMOPOLITAN_INIT_ZIPOS
"$compiler" build
"$compiler" run .
"$compiler" test ./...
```

There is no manually configured Go tree. Explicit `GOROOT`, including a saved
Go environment choice, retains precedence. Otherwise the driver discovers its
embedded `/zip/goroot`. It passes the parent archive only to build-tool children
and recursive driver invocations; user programs do not inherit that setting.
Assembler inputs/includes are absolute, allowing assembly from a real working
directory instead of attempting the unsupported `chdir` into `/zip`.

The archive's `go.env` sets `GOOS=cosmo` and `GOTOOLCHAIN=local`. Normal
environment and `go env -w` settings take precedence. Leave `GOARCH` unset
for both CPU images. The single-file package supplies those target defaults;
with a directory toolchain, select `GOOS=cosmo` yourself and keep its external
SDK on `PATH`. Both layouts honor the same explicit-architecture rule.

### Tagged builds and releases

Use **Actions → Build and release go.exe → Run workflow** on `master` to
build and test a revision. Leave the mode set to `validate`. This runs
`./cosmo/bootstrap` once, records the compiler's SHA-256, supplies those exact
bytes to every test job and prepares release notes without publishing.

The hosted checks run on Windows amd64, Linux amd64/arm64 and macOS
Intel/Apple Silicon. Each compiler downloads a pinned public Go dependency
over HTTPS, runs `mod tidy` and `mod verify`, and builds an ordinary program
with the default target. The checks inspect both CPU images, run the program,
check its output and read the embedded licenses. Unix hosts also run the
identical Windows-built program. Compiler and application hashes must stay
unchanged. The helper is
[`cosmo/tests/portable-smoke.py`](tests/portable-smoke.py).

To release those tested bytes, push a tag beginning with `v` at the **exact
commit that was tested**. Tags such as `v0.0.1` and `v1` are both fine; no
particular version format is required. The tag workflow retrieves the existing
compiler artifact and its GitHub test evidence instead of rebuilding or
rerunning the native tests. If no complete matching validation run or retained
artifact exists, run validation for that commit first.

Publication uses a separate job with permission to write repository contents.
It uploads the tested, raw `go.exe`, not a ZIP or a rebuilt executable. The
release body contains the download, Quickstart and known-limitations links,
plus the tagged `DEPENDENCIES.md` source-and-license inventory. The compiler's
SHA-256 and validation evidence remain in the Actions summary and retained
plan, not the reader-facing release body. The upload is checked while the
release is still a draft, then the release becomes public and its download is
checked again. Stable tags become the latest release; a tag with a hyphen
before any `+` metadata, such as `v0.0.2-rc.1`, is a prerelease and does not.

A Unix runner may be unavailable only when GitHub records a runner-acquisition
error before any job step executes. Two unavailable runners are allowed only
for the exact Intel-and-Apple-Silicon macOS pair. Windows and both Linux CPUs
must then pass, including execution of the identical Windows-built program;
no other pair or larger outage is accepted. Readiness warns explicitly which
platforms were not tested. An ordinary cancellation, generic queue notice,
missing check or actual test failure still blocks release. No maintainer
override is required or accepted.
The native check keeps its real outcome, so GitHub's overall check suite can
remain red even when this narrowly evidenced release-readiness gate succeeds.
Ordinary manual validation never publishes; `promote` explicitly selects an
existing tag and optionally a `validation_run` ID without rebuilding.

Artifacts expire according to the repository's Actions retention settings.
If a tested compiler artifact has expired or was deleted, validate the exact
tagged commit again before promotion; the release workflow cannot recreate
the old bytes from a checksum. Promotion refuses an artifact from another
repository, workflow or source commit, or outside the successful build's time
window. Reruns use GitHub's latest result for each job, retaining earlier
successful jobs while refusing to reuse an earlier acquisition failure in
place of the latest cancellation.

The run summary and compiler artifact's `SOURCE.txt` identify the executable's
SHA-256 and exact repository revision. Release notes link to the tagged
`DEPENDENCIES.md`; that inventory identifies third-party sources and licenses.
The compiler also embeds its source manifest, third-party notices and license
texts. Release notes do not include generated commit dumps or CI reports.

Users need only the executable. Developers can check out that revision and
run the bootstrap to collect the exact upstream sources and build it themselves.
No custom source tarball, second repository or submodule is required.

The first hosted validation run,
[`52299119527`](https://github.com/nikvdp/cosmo-go/actions/runs/52299119527),
passed on all five native configurations from revision
`05d640678e70adfa5843793dead013cb54aa0460`. The manually dispatched run took
31 minutes 16 seconds, including a 25 minute 34 second compiler build.
It verified the pinned HTTPS dependency and its checksums, default dual-CPU
builds, expected runtime output and embedded licenses. Every Unix runner also
executed the identical Windows-built program with its original SHA-256.

| Artifact | SHA-256 |
| --- | --- |
| `go.exe` | `02d3f91d2244352528b45e5ab64247c15e83689d49148da98c4b960b279b9d60` |
| Windows-built probe | `9e0357e58491d626a575f5515bca42d8d35858134acbfdbe2f1a5db96d6ccc68` |

Release preparation passed; publication was skipped as intended for a manual
run. This validates those compiler bytes and the smoke program, not the full
historical application suite or a tagged release publication. BSD VM results
remain separate; GitHub has no standard BSD runner, and the SDK does not
support native Windows on Arm. Intel macOS HTTPS passed using the bundled
certificate roots; this does not add native Keychain support.

### Redistribution

A successful local build is not a release sign-off. Check these items before
pushing a `v*` tag to a public repository: qualifying tags now publish a release
automatically after the workflow gates pass. Public Actions artifacts also
distribute the executable even when validation was started manually.

- **Linkers.** `go.exe` contains GNU `ld` for both targets. Provide clear
  directions to the [corresponding source](https://www.gnu.org/licenses/gpl-3.0.html#section6)
  for those exact builds, including patches and build scripts, beside every
  binary download. The immutable project revision and its pinned
  `DEPENDENCIES.md` identify those sources. Upstream hosting is acceptable,
  but we remain responsible for continued source availability: preserve the
  verified source cache and repair broken links or provide equivalent access
  if an upstream source disappears. A generic upstream homepage is not enough.
  This does not cover the extra GNU tools in a full SDK archive, which remains
  a local-only distribution.
- **Runtime and data.** `go.exe license` prints the complete attributed
  compiler collection. `go.exe license app.com` reads a generated program's
  runtime collection without executing it. Both are also standard ZIP entries
  at `licenses/THIRD_PARTY_NOTICES.txt`. `cosmo/notices.py` collects pinned
  legal inputs and emits application/compiler texts plus a hash manifest.
  When updating the runtime, regenerate the collection using the same public
  Cosmopolitan source and stock SDK as `cosmo/sdk-zipos`, and update
  `src/cmd/internal/cosmonotices/runtime.txt` before rebuilding the linker.
  The embedded certificate input is pinned separately in
  `src/crypto/x509/internal/cosmoroots/NOTICE`; its complete Mozilla terms and
  exact NSS input/transformation sources are identified there and in
  `DEPENDENCIES.md`.
- **Applications.** Running the linker doesn't by itself put your program
  under the GPL. The embedded runtime collection covers what the toolchain
  supplies, not arbitrary application dependencies or external link inputs.
  Account for those separately when distributing a program. No extra runtime
  license sidecar is needed for the automatically embedded collection.

### Rebuild the compiler from itself

Run this in an empty writable directory, with the absolute path to the
single-file compiler in `compiler`. Use a new output name; the command
doesn't overwrite an existing file.

```sh
unset GOOS GOARCH GOROOT CC GOFLAGS COSMOPOLITAN_INIT_ZIPOS
GOENV=off "$compiler" run /zip/cosmo/rebuild.go "$compiler" ./next.com
./next.com version
```

The included Go program rebuilds the driver and every packaged Go tool
from the embedded sources, then attaches an updated archive. It reuses the
bundled SDK components, including the compiler's ZIP repairs and the Windows
native-call repair for generated applications. It needs neither Python nor
`zipcopy`. This rebuilds the Go toolchain, not GNU binutils or Cosmopolitan.

On Linux amd64 this rebuilt all ten commands in an offline environment with
no other Go installation, SDK or C compiler. With an empty build cache,
the resulting `next.com` built a dual-CPU program that ran on amd64.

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
git log --first-parent --oneline e580d345730fd53d8e8a2c660a9b8b91a781632a..master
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

Archive branches are not guaranteed to be published. In a fresh clone, check
whether your remote advertises them with
`git ls-remote --heads <remote> 'archive/*'`. If available, fetch them with
`git fetch <remote> 'refs/heads/archive/*:refs/remotes/<remote>/archive/*'`
and substitute `<remote>/archive/original-go-port` and
`<remote>/archive/original-cosmo-go` for the local branch names above.
Historical tooling may assume the old directory layout; a retrievable
snapshot is not a claim that every old build was valid.

Keep future upstream changes separate from product-layout migration. The
existing upstream base and original histories are preserved so later work can
reduce shared-source edits and prove an efficient rebase/update workflow;
that compiler refactoring is deliberately not part of this consolidation.
