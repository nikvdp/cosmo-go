# Ecosystem dependency trials

Native `GOOS=cosmo` ecosystem fixes are maintained as standalone patches against exact public module revisions. Original application source trees and module caches remain unchanged.

## Layout

- `patches/<module>/SERIES` records the public base commit, final tree, ordered patches, and SHA-256 checksums.
- `patches/<module>/*.patch` are reviewable module-owned changes only.
- Test logs, module checkouts, probes, and generated binaries stay outside the repository under `~/.cache/cosmo-go/production/ecosystem/`.

## Trial workflow

1. Preserve an unmodified application/dependency build log first, including the application's own locked module version.
2. Apply a patch series to a clean external checkout at its exact base commit.
3. Create an external temporary `go.work` under `~/.cache/cosmo-go/production/ecosystem/workspaces/<trial>/go.work` containing the unmodified application checkout and explicit `replace` directives to patched module checkouts.
4. Run the trial with a command-scoped `GOWORK=/absolute/path/to/go.work`. Never run `go env -w GOWORK`, never modify an application's `go.mod`/`go.sum`, and never edit the module download cache.
5. Report the original application module version, patch base/final commit, exact `GOWORK` path, command, log, executable SHA, and behavior separately from the unmodified baseline.

## Reproduce the Hugo and Caddy application proofs

The proof binaries are not built from cache-only dependency edits. Reconstruct each replacement from the tracked patch series first. For every module below, clone its public repository, check out the `base` commit in `patches/<name>/SERIES`, apply the listed patch with `git am`, and verify both the resulting `final` commit and patch SHA-256 from that file.

Hugo v0.173.0 uses the unmodified application commit `25edd77351ed79b7d1d576d192f449f2f7d6bd59` and these tracked replacements:

- `github.com/bep/mclib`: `patches/mclib/`
- `github.com/mattn/go-isatty`: `patches/go-isatty/`
- `github.com/rogpeppe/go-internal`: `patches/go-internal/`
- `golang.org/x/sys`: `patches/xsys/`

Caddy v2.11.9 uses the unmodified application commit `0d98caea58f794f88e709b1bef2880996a471bca` and these tracked replacements:

- `golang.org/x/sys`: `patches/xsys/`
- `github.com/chzyer/readline`: `patches/readline/`
- `github.com/sirupsen/logrus`: `patches/logrus/`
- `github.com/google/certificate-transparency-go`: `patches/certificate-transparency-go/`

Create command-scoped workspaces and build with the patched Go toolchain and Cosmopolitan SDK on `PATH`:

```sh
./ecosystem/new-workspace "$HOME/.cache/cosmo-go/production/ecosystem/workspaces/hugo/go.work" /path/to/hugo \
  github.com/bep/mclib=/path/to/mclib \
  github.com/mattn/go-isatty=/path/to/go-isatty \
  github.com/rogpeppe/go-internal=/path/to/go-internal \
  golang.org/x/sys=/path/to/x-sys
cd /path/to/hugo
GOWORK="$HOME/.cache/cosmo-go/production/ecosystem/workspaces/hugo/go.work" \
  GOOS=cosmo GOARCH=amd64 /absolute/path/to/repository/ecosystem/with-build-lock go build -trimpath -o hugo-amd64.com .

./ecosystem/new-workspace "$HOME/.cache/cosmo-go/production/ecosystem/workspaces/caddy/go.work" /path/to/caddy \
  golang.org/x/sys=/path/to/x-sys \
  github.com/chzyer/readline=/path/to/readline \
  github.com/sirupsen/logrus=/path/to/logrus \
  github.com/google/certificate-transparency-go=/path/to/certificate-transparency-go
cd /path/to/caddy/cmd/caddy
GOWORK="$HOME/.cache/cosmo-go/production/ecosystem/workspaces/caddy/go.work" \
  GOOS=cosmo GOARCH=amd64 /absolute/path/to/repository/ecosystem/with-build-lock go build -trimpath -o caddy-amd64.com .
```

Use the application's own `go` directive in each generated workspace; `new-workspace` reads it from `APP_DIR/go.mod`. Keep application checkouts and module caches unmodified. The successful local receipts are `~/.cache/cosmo-go/production/webapps/hugo/logs/build-amd64-patched5.log`, `build-arm64-patched6.log`, and `~/.cache/cosmo-go/production/webapps/caddy/logs/build-amd64-canonical3.log`; runtime receipts are stored beside those applications under `fixture/` and `proof3/`.

## Heavy build serialization

Run resource-intensive ecosystem builds through `ecosystem/with-build-lock`. It takes the shared `~/.cache/cosmo-go/production/app-v2.lock` with a command-scoped `flock --close`, forces `GOMAXPROCS=1`, and adds `-p=1` to `GOFLAGS`; it never leaves a persistent lock descriptor in a shell.

`go test -exec=true` is compilation-only diagnostics. It does not run or pass tests. Runtime evidence must execute the built Cosmopolitan artifact with the designated runner.

This workflow is for explicit dependency-fix trials. It does not turn a patched dependency into an unmodified-application result.
