# macOS native fat `GOOS=cosmo` test kit

This is the v1 offline test harness for **one native Cosmopolitan fat APE per
program**. A plain `GOOS=cosmo go build` artifact must contain both amd64 and
arm64 payloads; the exact same file and SHA-256 run on Intel and Apple Silicon.

`run.sh` reads only `manifest-fat.tsv` and `bin/fat/`. The old `manifest.tsv`
and `bin/amd64` / `bin/arm64` payloads are retained as historical diagnostics
and never satisfy the v1 gate.

No macOS result is claimed until this kit is run on a Mac.

## Current state

The fat manifest is intentionally empty until owners supply certified files.
The runner therefore fails closed today. Do not copy old thin artifacts into
`bin/fat/` or create manifest rows from build inference.

Each accepted row requires:

- one whole-file path, SHA-256, and byte count;
- clean source and unmodified dependency-graph provenance;
- canonical `acceptance/fat-ape.py` inventory for both payloads, recorded as
  `arch:e_machine:entry:loads_filesz:loads_sha256`;
- actual amd64 and arm64 receipts for that same whole-file SHA.

The final manifest requires one row for each class: `smoke`, `runtime`,
`syscall`, `cgocore`, `cli`, `web`, and `sqlite`.

## Verify and run

```sh
cd dist/macos-test
./run.sh --verify-only
./run.sh
```

The runner detects Intel versus Apple Silicon, including Rosetta. Before and
after every execution it prints the artifact SHA-256, and it prints an
`ARCH PROOF` line containing the selected architecture and host machine. The
program output must independently identify the native architecture through its
class-specific marker. Results are timestamped below `results/`; set
`MACOS_TEST_RESULTS_DIR` to write elsewhere.

For a non-Mac harness check after real fat inputs arrive:

```sh
./run.sh --allow-non-macos --arch amd64
```

## Checks retained

- Smoke: native `ARCH=<runtime.GOARCH>`, real PID bridge, host-function marker,
  file roundtrip, and `OK`.
- Runtime and syscall: focused native regression markers.
- CGO: native architecture and functional pass marker.
- gojq: exact deterministic JSON transform.
- Hugo: offline two-page render with two exact content markers.
- SQLite: transaction/reopen/integrity workload and nonempty database.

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
