# macOS native fat `GOOS=cosmo` test kit

This is the v1 offline test harness for **one native Cosmopolitan fat APE per
program**. A plain `GOOS=cosmo go build` artifact must contain both amd64 and
arm64 payloads; the exact same file and SHA-256 run on Intel and Apple Silicon.

`run.sh` reads the single `manifest.tsv` and only `bin/fat/`. Historical thin
payloads and their manifest are preserved outside this directory in private
cache and never satisfy the v1 gate.

No macOS result is claimed until this kit is run on a Mac.

## Contents

Copy the whole `dist/macos-test` directory, including `bin/fat/`, with executable
permissions intact. The large binaries are local build products, not part of a
Git checkout. Use the same copy on both Macs, from a native terminal.

Each accepted row requires:

- one whole-file path, SHA-256, and byte count;
- clean source and unmodified dependency-graph provenance;
- canonical `acceptance/fat-ape.py` inventory for both payloads, recorded as
  `arch:e_machine:entry:loads_filesz:loads_sha256`;
- actual amd64 and arm64 receipts for that same whole-file SHA.

The final manifest requires one row for each pure-Go class: `smoke`, `runtime`,
`syscall`, `cli`, `web`, and `sqlite`.

The last two columns point into `bin/receipts/`. The suffix after `#` names
the `BEGIN` and `EXIT` lines in that Linux console log. Inspect the matching
class directory for the two payloads and the upstream build receipts. The
Go source revision in each row identifies the source used for that file;
`distribution.sha256` lists the installed compiler and SDK, not a claim that
every earlier probe was built by that compiler.

## Verify and run

```sh
cd dist/macos-test
./run.sh --verify-only
./run.sh
```

The runner detects Intel versus Apple Silicon, including Rosetta. Before and
after every execution it prints the artifact SHA-256. `ARCH PROOF` records
the selected CPU and host, not an observation from the executable. The
smoke probe, Hugo and SQLite independently print the architecture. SQLite
reports `linux` as the Go compatibility target, not the host kernel. Results
are timestamped below `results/`; set
`MACOS_TEST_RESULTS_DIR` to write elsewhere.

For a non-Mac harness check on Linux amd64:

```sh
./run.sh --allow-non-macos --arch amd64
```

## Checks retained

- Smoke: native `ARCH=<runtime.GOARCH>`, real PID bridge, host-function marker,
  file roundtrip, and `OK`.
- Runtime and syscall: focused native regression markers.
- gojq: exact deterministic JSON transform.
- Hugo: offline two-page render with two exact content markers.
- modernc SQLite: named parameters, rollback, commit contention, and defensive
  mode with ordinary file operations. Skips do not count.

The fixtures remain checksummed. Checks use numeric loopback or offline data;
they do not claim DNS compatibility. The runner performs no downloads,
privileged actions, Gatekeeper bypass, or user-cache mutation.

## Apple Silicon prerequisite

A compatible `ape` loader or Xcode Command Line Tools (`cc`) must be available
for normal first-run APE bootstrap. The runner supplies private writable
`HOME`, `TMPDIR`, and cache directories and does not alter user loader caches.

## Reporting

Return the newest `results/<timestamp>-*/report.txt`, `environment.txt`, and
any failing stdout/stderr files. Nonzero means verification, architecture,
hash stability, or a required functional check failed.
