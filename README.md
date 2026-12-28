<p align="center">
  <img src="logo.svg" alt="Cosmo Go logo: a Go gopher riding a skunk" width="500">
</p>

# Cosmo Go

**Just want to build portable Go executables? [Grab the magic single-file Go compiler.](https://github.com/nikvdp/cosmo-go/releases/latest/download/go.exe)**

## Quickstart

The trick is that the compiler itself is an Actually Portable Executable.
Despite the `.exe` extension, the same `go.exe` runs on Windows, Linux and
macOS. It's the whole Go toolchain in one file. You don't need to install
Go, a C compiler or the Cosmopolitan SDK.

The download link will go live with the first release. Until then, you can
[build `go.exe` from source](cosmo/DEVELOPMENT.md#build-a-single-file-go-command).

Put `go.exe` one directory above your pure-Go program's `main` package. From the
package directory, run:

```sh
chmod +x ../go.exe
../go.exe build -o app.com .
./app.com
```

On Windows, use Command Prompt:

```bat
..\go.exe build -o app.com .
app.com
```

Now copy **just `app.com`** to another machine and run it. By default it
contains both amd64 and arm64 code. Build it on an Intel PC and run that
same file on an Apple Silicon Mac. No need to recompile.

Leave `GOARCH` unset. If your shell or `go env -w` sets it, you'll get only
that CPU. Unset `GOROOT` if it points to another Go installation. Go still
needs access to your project's dependencies, just as it does with `go build`.
See the [host requirements](cosmo/DEVELOPMENT.md#build-a-single-file-go-command)
if your system needs an APE loader.

## How it works

Cosmo Go is a port of Go to [Cosmopolitan Libc](https://github.com/jart/cosmopolitan).
With the [directory toolchain](#use-the-prebuilt-toolchain), you can also
build a portable executable with:

```sh
GOOS=cosmo go build
```

For example, you can build [Caddy](https://github.com/caddyserver/caddy) on
an amd64 Linux box, copy the **exact same executable** to an Apple Silicon
Mac and serve a website with it. That file runs on FreeBSD, too.

This is possible thanks to [Justine Tunney](https://justine.lol/)'s brilliant
work on [Cosmopolitan](https://github.com/jart/cosmopolitan) and the
[Actually Portable Executable](https://justine.lol/ape/) (APE) format.
Cosmo Go teaches Go's compiler, linker, runtime and standard library how to
take advantage of both.

## How well does it work?

Surprisingly well!

Quite a few substantial Go programs already compile and run unmodified,
including Caddy, [Hugo](https://github.com/gohugoio/hugo),
[restic](https://github.com/restic/restic), [age](https://github.com/FiloSottile/age)
and [gojq](https://github.com/itchyny/gojq).

And by *run*, I mean serving HTTP requests with Caddy, generating a site
with Hugo and backing up a directory with restic, then restoring it byte
for byte. The same binaries did all that in [eight different test
environments](#compatibility).

Cosmo Go is still experimental, but if you've got a pure-Go project lying
around, give it a shot!

## Other ways to install Cosmo Go

### Use the prebuilt toolchain

`cosmo-go-linux-amd64.tar.gz` includes both Go and the Cosmopolitan SDK.
Run these commands from the directory containing the archive and its
`.sha256` file. Start with a fresh install directory.

```sh
sha256sum -c cosmo-go-linux-amd64.tar.gz.sha256
mkdir -p "$HOME/opt"
tar -xzf cosmo-go-linux-amd64.tar.gz -C "$HOME/opt"
export PATH="$HOME/opt/cosmo-go-linux-amd64/bin:$PATH"
go version
```

Your compiler is now at `$HOME/opt/cosmo-go-linux-amd64/bin/go`.
Skip ahead to [building your application](#build-your-own-application).

### Build from source

You'll need Bash, Git, Python 3, a native C compiler, the usual build tools,
`patch`, `unzip` and either `sha256sum` or `shasum`. Then grab:

1. [Go 1.26 or newer](https://go.dev/dl/) to compile Cosmo Go itself.
   Go 1.27.0 is known to work. If you've already [installed Go](https://go.dev/doc/install),
   `go env GOROOT` tells you where it lives.
2. The [Cosmopolitan SDK 5.1.0 ZIP](https://github.com/jart/cosmopolitan/releases/download/5.1.0/cosmocc-5.1.0.zip)
   to link your programs. From your download directory, check the ZIP and
   unpack it:
3. The matching [Cosmopolitan source](https://github.com/jart/cosmopolitan/tree/b498f8cae7e22a6532206f180765602d59eabf72)
   to generate the toolchain's scoped Windows native-call repair. Keep this
   separate from the SDK; the installed SDK remains unchanged.

On macOS, use `shasum -a 256` in place of `sha256sum` below.

```sh
printf '%s  %s\n' 5b315854a1700760dbb9bd4b0278e924b55cbc368d233cce429c7e6d0ea2ca69 cosmocc-5.1.0.zip | sha256sum -c -
mkdir -p "$HOME/opt"
mkdir "$HOME/opt/cosmocc-5.1.0"
unzip -q cosmocc-5.1.0.zip -d "$HOME/opt/cosmocc-5.1.0"
```

Back at the root of this repository, create a private repaired SDK and use
your existing Go installation to build Cosmo Go:

```sh
./cosmo/sdk-zipos "$HOME/opt/cosmocc-5.1.0" /absolute/path/to/cosmopolitan-source /absolute/new/private-sdk
./cosmo/build "$(go env GOROOT)" /absolute/new/private-sdk
export PATH="$PWD/bin:$HOME/opt/cosmocc-5.1.0/bin:$PATH"
go version
```

The new compiler is **`bin/go` in this checkout**. The build also installs
the helper that `go run` and `go test` use to run Cosmo programs locally.
It includes a small native-call repair object for Windows certificate APIs.
Your ordinary application builds still use the stock SDK on `PATH`.
If you've set `GOROOT` to point at another Go installation, unset it before
using Cosmo Go.

### Build your own application

Switch to the directory containing your program's `main` package:

```sh
cd /absolute/path/to/your/main-package
GOOS=cosmo go build -o app.com .
./app.com
```

The `.com` extension is entirely optional. Leave off `-o app.com` and Go
picks the name as usual.

**Leave `GOARCH` unset to get both CPUs.** If you export it in your shell
or save it with `go env -w GOARCH=...`, you'll get just that CPU, even if
it's the one you're building on. `go env GOARCH` always prints a CPU name,
so you can't tell from that alone whether you've set it yourself.

## Everyday use

| Command | Behavior |
| --- | --- |
| `GOOS=cosmo go build` | One APE with amd64 and arm64 images by default |
| `GOOS=cosmo GOARCH=amd64 go build` | amd64 only |
| `GOOS=cosmo GOARCH=arm64 go build` | arm64 only |
| `GOOS=cosmo go run .` | Build and run the local CPU image |
| `GOOS=cosmo go test ./...` | Build and run tests for the local CPU |
| `GOOS=cosmo go install` | Install an executable using the build default |

`go test -c` and `go test -o` build test executables for both CPUs by default,
just like `go build`.

To share a program, copy the executable. The other machine doesn't need Go
or the SDK. You can usually run it straight from a shell. Some minimal systems
need the [official APE loader](https://github.com/jart/cosmopolitan).

## How it works

On Linux, a pure-Go program can open a file without ever calling the C
library. Go knows how to ask the Linux kernel directly. That's handy until
you copy the program to a Mac. Even if both machines have the same CPU,
the two kernels don't speak the same language.

Cosmo Go routes operations like opening a file through Cosmopolitan Libc.
That meant changing Go's runtime and standard library, but there's a wrinkle:
Go packages can make system calls themselves. Some even do it in assembly.
That's why the port reaches all the way into Go's assembler. When it sees
a Linux `SYSCALL` instruction on amd64, for instance, it redirects the call
to the Go runtime so it can be translated for the host OS.

As for the two CPUs, Go already knows how to compile for both. By default,
`go build` compiles your program twice, once for amd64 and once for arm64.
The linker uses Cosmopolitan's `apelink` to put both versions in one file.
Linux and FreeBSD on amd64 run the same amd64 code. An Apple Silicon Mac
and an arm64 Linux machine run the same arm64 code.

## Compatibility

Here's where those programs have actually run. Each one, including
`age-keygen` and [go-httpbin](https://github.com/mccutchen/go-httpbin),
used the same executable on every system in the table.

| System | Architecture | Test environment |
| --- | --- | --- |
| Linux | amd64, arm64 | Native amd64, full-system arm64 VM |
| macOS | arm64 | Apple Silicon, without Rosetta |
| FreeBSD | amd64, arm64 | Full-system VMs |
| OpenBSD and NetBSD | amd64 | Full-system VMs |
| Wine 11 | amd64 | Wine on Linux, not Windows itself |

Intel Macs and native Windows are still untested.

**SQLite depends on the driver.** The [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite)
example and four tests passed everywhere above. With
[`github.com/ncruces/go-sqlite3`](https://github.com/ncruces/go-sqlite3) v0.32.0,
the file and backup tests fail on BSD and Wine. The driver relies on Linux-style
open file description locks, which Cosmo Go doesn't support there yet. The
transaction test passes there, and all three tests pass on Linux and macOS.

Cosmo Go targets pure Go for now. General cgo support and shared libraries
aren't ready yet. A few Linux system calls have no portable equivalent,
and Wine lacks one of the Unix-domain socket operations. The
[development guide](cosmo/DEVELOPMENT.md#known-compatibility-work) has the details.

## Development and upstream Go

See [cosmo/DEVELOPMENT.md](cosmo/DEVELOPMENT.md) for source builds, regression
tests, packaging, architecture and retrieving earlier project history.

Cosmo Go is derived from [the Go project](https://go.dev/), whose canonical
repository is [go.googlesource.com/go](https://go.googlesource.com/go).
Go is the work of thousands of contributors. Unless otherwise noted, source
files use the BSD-style [LICENSE](LICENSE); upstream [PATENTS](PATENTS) and
[contribution guidance](CONTRIBUTING.md) are retained. Official upstream Go
distributions at [go.dev/dl](https://go.dev/dl/) do not contain this Cosmo port.
