# Native Go port for Cosmopolitan

This repository carries an upstream-review patch series for a native
`GOOS=cosmo` port. The series is based on upstream Go commit
`e580d345730fd53d8e8a2c660a9b8b91a781632a` and is tested with Cosmopolitan
SDK 5.1.0.

To reconstruct and build the toolchain from a clean checkout:

```sh
git clone https://go.googlesource.com/go go
git -C go checkout e580d345730fd53d8e8a2c660a9b8b91a781632a
git -C go am "$PWD"/review/*.patch
export PATH="$HOME/.cache/cosmo-go/cosmocc-5.1.0/bin:$PATH"
cd go/src
GOROOT_BOOTSTRAP=/usr/local/go ./make.bash
cd ../..
unset GOROOT
GOOS=cosmo ./go/bin/go build -o app.com .
```

## Upstream review series

`./review-series` turns committed net changes from a local `go/` development
checkout into the tracked, deterministic logical series and verifies that
applying it to the pinned upstream base reconstructs the exact source tree:

```sh
./review-series --source go --output review --replace
```

The generator requires a clean committed source ref, writes through a verified
temporary directory, and replaces `review/` only after the apply/tree check
passes. Refresh the tracked series only at an intentional source freeze.
