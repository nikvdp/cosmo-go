Cosmo Go release inputs and Linux/amd64 bootstrap

Preparation, not a completed release
-----------------------------------
This directory does not declare a frozen Go revision or accepted cohort.
The release owner must accept the outstanding compatibility work, choose the
full committed Go revision, and export it. Never substitute the historical
review/*.patch series, a dirty worktree, an old installed compiler, or files
from a build cache for that source.

The stock Cosmopolitan 5.1.0 SDK is pinned in inputs.tsv and sdk.sha256.
The separate Wine-lstat SDK correction belongs to deferred general CGO work
and is not an input to this pure-Go release. The canonical SDK release and
asset digest are published at:
https://github.com/jart/cosmopolitan/releases/tag/5.1.0

The bootstrap host for this recipe is Linux/amd64. Required tools are Bash,
Git, GNU tar/coreutils, unzip, and a working Go 1.27.0 bootstrap tree. Upstream
requires Go >=1.26.0, but the recorded build uses 1.27.0. inputs.tsv pins the
official bootstrap archive and metadata; bootstrap.sha256 records the four
observed tools from the accepted build host. Their equality with a fresh
upstream archive extraction has not yet been checked. Do not weaken these
checks to accept a different installation silently.

Acquire and verify inputs
-------------------------
Download archives from the URLs in inputs.tsv (or use byte-identical local
copies), then verify their SHA-256 before extracting into NEW directories:

  printf '%s  %s\n' \
    5b315854a1700760dbb9bd4b0278e924b55cbc368d233cce429c7e6d0ea2ca69 \
    cosmocc-5.1.0.zip | sha256sum -c -
  mkdir cosmocc-5.1.0
  unzip -q cosmocc-5.1.0.zip -d cosmocc-5.1.0

  printf '%s  %s\n' \
    675c26c449cbb18fc24b74650de1eabbae6e16f64326fd85a283fb3b58280685 \
    go1.27.0.linux-amd64.tar.gz | sha256sum -c -
  mkdir bootstrap
  tar -xf go1.27.0.linux-amd64.tar.gz -C bootstrap

The installer checks the SDK and bootstrap binaries against tracked manifests.
No downloads, SDK mutations, user Go environment changes, or application graph
changes are performed by the scripts below.

Export the accepted committed Go source
---------------------------------------
The separate go/ checkout contains the current implementation and its local
commits. It is ignored by the outer repository; cloning the outer repository
alone is not enough. Before handing off, the release owner must retain the
export, its source.tsv and SHA256SUMS with the release. Set GO_RELEASE_COMMIT
to the full accepted committed revision, then run from the outer repository:

  release/export-source go "$GO_RELEASE_COMMIT" /absolute/new/source-export

The export reads only that commit, never the index or worktree. It records the
exact Git commit/tree and a SHA-256 of the archive, so unrelated dirty files
remain preserved and excluded. The runtime owner may still be editing source;
no in-progress edits become release inputs until accepted and committed.

Build and install without existing caches
----------------------------------------
Run one externally bounded/monitored heavy job at a time. Supply absolute paths
to the verified export, extracted stock SDK, bootstrap tree, a new scratch
location, and a separate new install prefix:

  release/install /absolute/new/source-export \
    /absolute/cosmocc-5.1.0 /absolute/bootstrap/go \
    /absolute/new/build /absolute/new/go-cosmo

The installer uses env -i, private empty HOME/GOCACHE/TMPDIR, make.bash and the
tracked misc/cosmo target runner; it never writes the working checkout or old
prefixes. It emits build/distribution.sha256, installed.tsv, source.tsv and
pinned-input copies. An interrupted/failed build leaves its scratch for
inspection and is not an accepted installation. On success:

  export PATH=/absolute/new/go-cosmo/bin:/absolute/cosmocc-5.1.0/bin:$PATH

Leave GOARCH/GOROOT/GOFLAGS/GOWORK/CGO_ENABLED unset and inspect any persisted
GOENV choices without mutating the user's configuration. From an unchanged
pure-Go main package:

  GOOS=cosmo go build

That is the user-facing build: no release script, extra flags or application
patch is required. Explicit GOARCH selects only one CPU.

Rebuild the application cohort
------------------------------
applications.tsv records all ten artifact inputs: origin, full commit, build
location, ordinary build/test-c mode and module path. Check out each upstream
commit in a clean Git checkout without overlays, workspaces, replacements,
ignored build output, dependency edits or custom flags/tags. Use a NEW receipt
per artifact and the existing acceptance tool, with the exact pinned values:

  env -i PATH="$PATH" acceptance/clean-input MODE SOURCE ORIGIN COMMIT \
    WORKDIR NEW_RECEIPT MODULE

That tool creates private empty application/module caches, verifies the graph
and sources before/after, retains the literal command, module inventory and
whole-file SHA-256, and inspects both Go CPU images. Downloads use the normal
Go proxy/checksum defaults. Existing cache state is not a release prerequisite.
Do not count compilation as execution: the frozen exact files still need the
full same-hash host matrix, focused driver/runtime/syscall proof and final
checksum-enforcing offline kit. Keep the original mission and acceptance open
until those results exist. No Mac, guest or publication operation is performed
by these preparation scripts.

The pinned wrapper avoids retyping the same row values:

  release/build-artifact ARTIFACT CLEAN_UPSTREAM_CHECKOUT NEW_RECEIPT \
    /absolute/new/go-cosmo /absolute/cosmocc-5.1.0

ARTIFACT is one of the ten names in applications.tsv. It verifies stock SDK
assets and invokes acceptance/clean-input in an empty environment. Build
sequentially under the external resource monitor; do not reuse a receipt.

For native Linux functional checks, collect immutable copies as
COHORT/bin/ARTIFACT.com and generate COHORT/SHA256SUMS relative to that folder.
Then run each named check in its own private, externally bounded job:

  release/check-native ARTIFACT COHORT NEW_RESULT_DIRECTORY

The age check uses both age and age-keygen; no separate keygen-only check is
needed. Caddy/httpbin use loopback and require the owned server to exit zero.
SQLite checks require each selected test's PASS marker. These checks do not
constitute guest, Wine or Mac qualification. The unchanged HTTP helper sources
for those harnesses are retained in release/fixtures/ and must be compiled by
the same candidate Go/SDK as the applications; do not reuse old helper bytes.

Candidate preparation proof
---------------------------
The tracked installer completed on Linux/amd64 from candidate source commit
ad5bc24abb335c5525dece88312c1996bf7b25be with the stock pinned SDK and observed
bootstrap. A fresh unchanged smoke build passed dual-CPU inspection and native
execution. All ten pinned artifact builds and their native functional checks
also passed with that one compiler; current host-matrix and acceptance scope
are separate gates. This does not declare that candidate an accepted freeze.
Workstation receipts are retained under:
  ~/.cache/cosmo-go/release-v1-20261225/
The source export archive SHA-256 is:
  263af7b35304a7324b5ecfa74fddb6721869335f2e92f2fbe5a96ad99148e0fb
The installed candidate is go-ad5bc24abb/ under that receipt directory; the
cohort manifest and build/native receipts are in cohort-ad5bc24abb/. These
paths document observed proof, not prerequisites for the clean recipe above.
