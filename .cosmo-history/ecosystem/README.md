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

## Heavy build serialization

Run resource-intensive ecosystem builds through `ecosystem/with-build-lock`. It takes the shared `~/.cache/cosmo-go/production/app-v2.lock` with a command-scoped `flock --close`, forces `GOMAXPROCS=1`, and adds `-p=1` to `GOFLAGS`; it never leaves a persistent lock descriptor in a shell.

`go test -exec=true` is compilation-only diagnostics. It does not run or pass tests. Runtime evidence must execute the built Cosmopolitan artifact with the designated runner.

This workflow is for explicit dependency-fix trials. It does not turn a patched dependency into an unmodified-application result.
