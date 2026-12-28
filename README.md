<p align="center">
  <img src="logo.svg" alt="Cosmo Go logo: a Go gopher riding a honey badger" width="500">
</p>

# Cosmo Go

Cosmo Go is a port of Go to [Cosmopolitan Libc](https://github.com/jart/cosmopolitan).
It lets you compile most any pure Go program into a single executable that
runs natively on Windows, Linux, macOS and BSD.

For example, you can build [Caddy](https://github.com/caddyserver/caddy) on
an amd64 Linux box, copy the **exact same executable** to an Apple Silicon
Mac and serve a website with it. That same Caddy executable will run on
FreeBSD, too.

As luck would have it, the Go compiler is itself written in Go. So what happens
if you use Cosmo Go to compile itself? You get a single-file, portable Go
compiler! In fact, the `go.exe` you can download below is itself a Go program
compiled with Cosmo Go.

**Just want to build portable Go executables? [Grab the magic single-file Go compiler.](https://github.com/nikvdp/cosmo-go/releases/latest)**

## Quickstart

Despite the `.exe` extension, the same `go.exe` binary runs on Windows, Linux and
macOS. It's a fully functional Go toolchain, complete with the Go standard
library and everything it needs to link pure-Go programs.

[Download `go.exe`](https://github.com/nikvdp/cosmo-go/releases/latest) and put it
in the directory containing your Go program's `main` package. Then run:

```sh
chmod +x go.exe
./go.exe build -o app.com .
./app.com
```

On Windows, using `cmd.exe`:

```bat
go.exe build -o app.com .
app.com
```

That's it. By default, `app.com` contains both amd64 and arm64 code, so you can
copy it to any machine on any of the supported platforms and run it directly.

## How well does it work?

Surprisingly well!

Quite a few substantial Go programs already compile and run unmodified,
including [Caddy](https://github.com/caddyserver/caddy), [Hugo](https://github.com/gohugoio/hugo),
[restic](https://github.com/restic/restic), [age](https://github.com/FiloSottile/age)
and [gojq](https://github.com/itchyny/gojq).

And they do more than just start up. Caddy served HTTP requests, Hugo
generated a site and restic backed up a directory and restored it byte for
byte. The same binaries ran in [eight test environments](#compatibility).

Cosmo Go is still experimental, but if you've got a pure-Go project lying
around, give it a shot!

## Everyday use

Use `go.exe` exactly as you'd use `go`. If you're on a Unix-like system, you can
also just rename it to `go` and put it on your `PATH` to get the standard Go
workflow you're used to. Here are a few examples with the compiler in the same
place as in the [Quickstart](#quickstart):

| Command | What it does |
| --- | --- |
| `./go.exe build .` | Build one executable for both CPUs, with the usual Go filename |
| `./go.exe build -o app.com .` | Give that executable a name of your choice |
| `./go.exe run .` | Build and run the program for the local CPU |
| `./go.exe test ./...` | Run the tests for the local CPU |
| `./go.exe install .` | Install a dual-CPU executable for a `main` package |

`./go.exe test -c` and `./go.exe test -o` also produce dual-CPU test executables
by default.

### Why did the build produce a single-CPU executable?

Setting `GOARCH` asks for just that CPU, even if it matches the machine
you're building on. That's useful if you only want, say, an arm64 binary:

```sh
GOARCH=arm64 ./go.exe build -o app.com .
```

If you expected both CPUs, run `./go.exe env -changed GOARCH`. Plain
`./go.exe env GOARCH` always prints a CPU name, even when you haven't set one.

To build for both CPUs again, run `unset GOARCH` in your shell or
`set GOARCH=` in `cmd.exe`. If you saved the setting with `./go.exe env -w`,
remove it with `./go.exe env -u GOARCH`.

## How it works

The trick is [Justine Tunney](https://justine.lol/)'s
[Actually Portable Executable](https://justine.lol/ape/) (APE) format.
Go already knows how to compile for amd64 and arm64. Cosmo Go builds your
program for both, then uses Cosmopolitan's `apelink` to put the two versions
in one file. At startup, the loader picks the version for your CPU.

That takes care of the CPU. What about the operating system?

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

## Compatibility

### Where does the compiler run?

We tried the same `go.exe` on Windows (amd64), Linux (amd64 and arm64)
and macOS (Intel and Apple Silicon). On all five machines it downloaded a
Go module over HTTPS, verified its checksums, and built and ran a program
that used it.

Then we took the executable built on Windows and ran it on the other four
machines. [Same file, same SHA-256, five native runners.](https://github.com/nikvdp/cosmo-go/actions/runs/52299119527)

We've also built programs on FreeBSD (amd64).

### Where have the programs run?

Caddy, Hugo, restic, age, `age-keygen`, gojq and
[go-httpbin](https://github.com/mccutchen/go-httpbin) all ran on the systems
below. Each program used the same executable in all eight environments.

| System | Architecture | Test environment |
| --- | --- | --- |
| Linux | amd64, arm64 | Native amd64, full-system arm64 VM |
| macOS | arm64 | Apple Silicon, without Rosetta |
| FreeBSD | amd64, arm64 | Full-system VMs |
| OpenBSD and NetBSD | amd64 | Full-system VMs |
| Wine 11 | amd64 | Wine on Linux, not Windows itself |

## Known limitations

- **Pure Go only for now.** General cgo support and shared libraries aren't
  ready yet. Some Linux system calls have no portable equivalent.
- **Launching an APE.** Some systems need an APE loader. On Apple Silicon,
  starting the loader can require a C compiler. See the
  [host requirements](cosmo/DEVELOPMENT.md#build-a-single-file-go-command).
- **Windows on Arm.** The current SDK supports native Windows on amd64 only.
- **Intel Macs.** HTTPS works, but the current SDK can't load the Keychain
  APIs there. Cosmo Go uses bundled certificate roots instead.
- **SQLite:** [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite)
  passed its tests in all eight environments listed above.
  [ncruces/go-sqlite3](https://github.com/ncruces/go-sqlite3) passed its tests
  on Linux and macOS but has file locking issues on BSD and Wine.

The [development guide](cosmo/DEVELOPMENT.md#known-compatibility-work)
covers the remaining compatibility issues in more detail.

## Build from source

On Linux amd64, install the [build prerequisites](cosmo/DEVELOPMENT.md#one-command-build),
then run this from the root of a clean checkout:

```sh
./cosmo/bootstrap
```

The script downloads and verifies the [dependencies](DEPENDENCIES.md) and
builds `dist/go.exe`.

See the [development guide](cosmo/DEVELOPMENT.md) for tests, packaging and
project history. To report a bug or send a patch, see [Contributing](CONTRIBUTING.md).
For vulnerabilities, please follow the [security policy](SECURITY.md).

## Credits and license

Cosmo Go is derived from [the Go project](https://go.dev/), the work of
thousands of contributors. Go's [BSD 3-Clause license](LICENSE) covers the
Go source unless a file says otherwise. See also [PATENTS](PATENTS). The
single-file compiler bundles third-party tools and libraries under their own
licenses.

`go.exe license` prints the compiler's license notices. To read the runtime
notices in a program you built, run `go.exe license app.com`. This reads the
file without running it. You can also open either executable as a ZIP archive
and look for `licenses/THIRD_PARTY_NOTICES.txt`.

These notices cover what the toolchain supplies, not your project's own
dependencies. See [redistribution](cosmo/DEVELOPMENT.md#redistribution)
before publishing a build.

The [official Go distribution](https://go.dev/dl/) doesn't include this port.

The Cosmo Go logo adapts the [Go gopher](https://go.dev/blog/gopher) by
Renée French, licensed under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).
The gopher was redrawn in a riding pose.
