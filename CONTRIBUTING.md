# Contributing to Cosmo Go

Cosmo Go is a fork of the Go toolchain that targets Cosmopolitan APE
executables. Report Cosmo Go bugs and propose changes in this repository.

## Reporting issues

For vulnerabilities, follow [SECURITY.md](SECURITY.md) instead of opening a
public issue.

For other issues, include:

1. The Cosmo Go version (`go.exe version`, or `go version` for a directory installation).
2. The host operating system, CPU architecture and shell used to build.
3. The exact build command and relevant environment settings (`go.exe env -changed`).
4. The operating system and CPU architecture where the executable runs or fails.
5. A small reproducer, expected behavior and actual output.

Remove credentials, private paths and other sensitive information from reports.
If available, include the compiler checksum or source commit. For portability
issues, include the executable checksum and say whether it is the same file on
each host.

Do not use `go bug` to file Cosmo Go issues: it targets the upstream Go tracker.
If an issue also reproduces with an unmodified upstream Go toolchain on a
supported target, follow the [upstream Go contribution guidance](https://go.dev/doc/contribute)
and link the reports when appropriate. If unsure, start here.

## Contributing code

Open a pull request against `master` in this repository. Explain the problem,
keep the change focused and include relevant tests or reproduction steps.
State what you tested and on which hosts and CPU architectures. Cosmo Go pull
requests are not automatically imported into Go's Gerrit review system.

See the [development guide](cosmo/DEVELOPMENT.md) for source builds, tests,
packaging and known compatibility work.

Changes intended for upstream Go should follow its contribution process
separately. This fork retains the Go project's copyright notices and, unless
otherwise noted, the BSD-style license in [LICENSE](LICENSE).
