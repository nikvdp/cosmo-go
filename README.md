# Cosmo Go

**Build an existing Go application into one executable for multiple operating
systems and both amd64 and arm64.** Cosmo Go is a Go toolchain fork targeting
[Cosmopolitan](https://github.com/jart/cosmopolitan)'s Actually Portable
Executable (APE) format. Your application stays unchanged:

```sh
GOOS=cosmo go build
```

Experimental, with real application testing including Caddy, Hugo, restic,
age and gojq. This repository contains the compiler, runtime and standard
library source—not a set of patches to apply to a separate Go checkout.

## Quickstart

Choose **one** installation path below, then build your own application.
Both recipes run on **Linux amd64**; that is the compiler host, not the set of
platforms your application can target.

### Option A: use a supplied toolchain archive

If you have `cosmo-go-linux-amd64.tar.gz` and its checksum file, the archive
already includes Go **and** its matching SDK. From their download directory:

```sh
sha256sum -c cosmo-go-linux-amd64.tar.gz.sha256
mkdir -p "$HOME/opt"
tar -xzf cosmo-go-linux-amd64.tar.gz -C "$HOME/opt"
export PATH="$HOME/opt/cosmo-go-linux-amd64/bin:$PATH"
go version
```

Extract into a new location, not over an existing installation. The Go binary
is `$HOME/opt/cosmo-go-linux-amd64/bin/go`. There is no public binary download
URL announced here yet. An offline **application test kit is not this compiler
distribution**. If you do not have a supplied toolchain archive, use Option B.

### Option B: build from this source checkout

Install Bash, a native C compiler and build tools (for example GCC and Make),
Git, GNU coreutils and `unzip`. You also need:

- A separate Go 1.26-or-newer bootstrap installation from
  [go.dev/dl](https://go.dev/dl/); the tested bootstrap is Go 1.27.0. Follow the
  [Go installation instructions](https://go.dev/doc/install) and note its root
  directory, such as `/usr/local/go`.
- The stock [Cosmopolitan SDK 5.1.0 ZIP](https://github.com/jart/cosmopolitan/releases/download/5.1.0/cosmocc-5.1.0.zip).
  Download it, then verify and extract it into a new directory:

```sh
printf '%s  %s\n' 5b315854a1700760dbb9bd4b0278e924b55cbc368d233cce429c7e6d0ea2ca69 cosmocc-5.1.0.zip | sha256sum -c -
mkdir -p "$HOME/opt"
mkdir "$HOME/opt/cosmocc-5.1.0"
unzip -q cosmocc-5.1.0.zip -d "$HOME/opt/cosmocc-5.1.0"
```

The extracted SDK supplies `bin/cosmocc`, both CPU compilers, libc and the APE
loaders. From the root of **this repository**, build and select Cosmo Go:

```sh
./cosmo/build /absolute/path/to/bootstrap-go
export PATH="$PWD/bin:$HOME/opt/cosmocc-5.1.0/bin:$PATH"
go version
```

The Go binary is now **`bin/go` in this checkout**. The build also installs the
local execution helper used by `go run` and `go test`. Do not set `GOROOT` to
another Go installation. See the [development guide](cosmo/DEVELOPMENT.md#build-the-toolchain)
for the underlying build commands.

### Build your own application

After **either** installation, change to your existing pure-Go **main package**,
not the Cosmo Go source tree:

```sh
cd /absolute/path/to/your/main-package
GOOS=cosmo go build -o app.com .
./app.com
```

`app.com` is one file containing native amd64 and arm64 Go code. The `.com`
extension is optional; `-o` just makes the output name explicit. Without it,
`go build` uses the normal package-derived filename.

**Leave `GOARCH` unconfigured for both CPUs.** An exported `GOARCH` or a value
saved with `go env -w GOARCH=...` deliberately selects one CPU. `go env GOARCH`
always reports a real CPU; it does not indicate whether the output is dual-CPU.

## Usage

Run these commands in your own application module:

| Command | Behavior |
| --- | --- |
| `GOOS=cosmo go build` | One APE with amd64 and arm64 images by default |
| `GOOS=cosmo GOARCH=amd64 go build` | amd64 only |
| `GOOS=cosmo GOARCH=arm64 go build` | arm64 only |
| `GOOS=cosmo go run .` | Build and run the local CPU image |
| `GOOS=cosmo go test ./...` | Build and run tests for the local CPU |
| `GOOS=cosmo go install` | Install an executable using the build default |

Executable-producing `go test -c` and `go test -o` also use the dual-CPU build
default. No special application tags, dependency replacements or source edits
are required. User cgo is disabled by default; internal libc/thread linkage
is part of the port, not general cgo support.

Distribute the resulting APE file rather than separate operating-system
builds. Launch it normally from a shell on a supported host. Some minimal
environments need the matching [official APE loader](https://github.com/jart/cosmopolitan);
the compiler itself is not required on the destination machine.

## Compatibility

**The toolchain's host is not the application's target.** The supplied compiler
distribution runs on Linux amd64; its executables have been exercised on Linux
amd64/arm64, FreeBSD amd64/arm64, OpenBSD amd64, NetBSD amd64, Wine 11 amd64
and physical Apple Silicon macOS. Linux arm64 and the BSD results include
full-system guest testing. Wine is **not** a native Windows kernel. Intel Mac
and native Windows execution are not yet verified.

Caddy, Hugo, restic, age/keygen, gojq, go-httpbin and the selected
`modernc.org/sqlite` example/tests passed across those targets. This is selected
application coverage, not a guarantee that every Linux API or Go package works.

**Known SQLite limitation:** `github.com/ncruces/go-sqlite3` v0.32.0 file and
backup tests fail on BSD and Wine because Linux-style open-file-description
locking is unavailable there. Its selected transaction test passes; all three
selected tests pass on Linux and Apple Silicon macOS. This remains an open
compatibility bug, not a general SQLite limitation. We do not substitute weaker
locks that could break concurrent access.

Wine also lacks the tested Unix-domain-socket operation. Some numeric directory
and system-information APIs return explicit unsupported errors on other hosts.
General cgo, shared libraries and complete upstream test-suite conformance are
not claimed. See [known compatibility work](cosmo/DEVELOPMENT.md#known-compatibility-work)
for developer details.

## Development and upstream Go

See [cosmo/DEVELOPMENT.md](cosmo/DEVELOPMENT.md) for source builds, regression
tests, packaging, architecture and retrieving earlier project history.

Cosmo Go is derived from [the Go project](https://go.dev/), whose canonical
repository is [go.googlesource.com/go](https://go.googlesource.com/go).
Go is the work of thousands of contributors. Unless otherwise noted, source
files use the BSD-style [LICENSE](LICENSE); upstream [PATENTS](PATENTS) and
[contribution guidance](CONTRIBUTING.md) are retained. Official upstream Go
distributions at [go.dev/dl](https://go.dev/dl/) do not contain this Cosmo port.
