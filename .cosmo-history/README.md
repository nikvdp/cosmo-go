# Native Go port for Cosmopolitan

This repository develops a native `GOOS=cosmo` port against upstream Go commit
`e580d345730fd53d8e8a2c660a9b8b91a781632a`. The Go source checkout lives in
`go/` locally and is intentionally not stored as a nested Git repository in the
parent history.

The port is tested with Cosmopolitan SDK 5.1.0. Put the SDK's `bin` directory on
`PATH`, bootstrap Go with `GOROOT_BOOTSTRAP=/usr/local/go ./src/make.bash`, then
build normally:

```sh
unset GOROOT
export PATH="$HOME/.cache/cosmo-go/cosmocc-5.1.0/bin:$PATH"
GOOS=cosmo ./go/bin/go build -o app.com .
```

## Upstream review series

`./review-series` turns the committed net changes in `go/` into a deterministic,
logical patch series and verifies that applying it to the pinned upstream base
reconstructs the exact source tree:

```sh
./review-series --source go --output review
```

The output directory must not already exist. Generated patches are intentionally
not checked in while native source fixes are still landing; generate the final
series only from a clean, frozen `go/` commit.
