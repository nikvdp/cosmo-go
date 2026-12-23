# macOS native `GOOS=cosmo` test kit

This directory is an offline, relocatable test kit for later execution on a
physical Intel Mac or Apple Silicon Mac. It contains exact native
Cosmopolitan executables with checksummed provenance and prior proof recorded
per artifact in `manifest.tsv`. The current arm64 smoke passed Linux and
FreeBSD; some other arm64 regressions remain compile/link-only until their
queued execution completes. These are not macOS-specific rebuilds and do not
contain host-specific Go payloads.

No macOS result is claimed until this kit is run on a Mac.

## Run

```sh
cd dist/macos-test
./run.sh
```

The runner detects Intel versus Apple Silicon, including a shell running under
Rosetta. It verifies every selected executable against `manifest.tsv` before
launching anything. It then writes timestamped per-check stdout, stderr, exit
status, environment data, and `report.txt` under `results/`.

To verify all bundled artifacts without executing them:

```sh
./run.sh --verify-only
```

For a relocated copy, run the script from anywhere; it resolves all paths from
its own directory. `MACOS_TEST_RESULTS_DIR=/writable/path` changes only the
results location.

The final kit requires `smoke`, `runtime`, `syscall`, `cgocore`, `cli`, `web`,
and `sqlite` entries for both amd64 and arm64. A missing class is a verification
failure; the runner never reports a partial architecture as passing.

## Apple Silicon APE prerequisite

The ARM64 artifact carries the official Cosmopolitan 5.1.0 Apple loader source.
A compatible `ape` loader or Xcode Command Line Tools (`cc`) must be available
for the normal first-run APE bootstrap. Use a fresh writable `TMPDIR` if an old
`.ape-1.10` cache exists. The runner creates a private writable `HOME`,
`TMPDIR`, and cache for each run; it never changes the user loader cache.

On Intel, the embedded x86 loader is used normally. The script does not remove
quarantine metadata, disable Gatekeeper, invoke `sudo`, download software, or
modify the host.

## Current contents

- Native Go full smoke for amd64 and arm64.
- Native Go syscall regression for amd64.
- CGO callback/thread/memory/static-library regression for amd64.

The signal-only amd64 runtime test, stale failing arm64 runtime test, and
compile-only arm64 syscall/CGO files are excluded until fresh same-SHA full
regressions pass on their target Linux architecture.
The provisional soak artifact was excluded after its owner retracted it. The
pre-Getwd-fix SQLite artifact is retained only as historical evidence outside
this kit and is not executed. Real CLI, web, and corrected SQLite applications
are added only as owner-certified amd64/arm64 pairs after functional
acceptance. `manifest.tsv` records exact hashes, provenance, and prior
execution environments.

## Reporting

Send back the newest `results/<timestamp>-*/report.txt` plus that directory's
`environment.txt` and failing check logs. A nonzero runner exit means one or
more required checks failed or an artifact did not match its checksum.
