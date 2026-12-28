#!/usr/bin/env python3
"""Build a default dual-CPU app, or run unchanged bytes from another host.

portable-smoke.py build[-https] COMPILER EXPECTED_ARCH NEW_DIRECTORY
portable-smoke.py run[-https] APP SHA256_FILE EXPECTED_ARCH

HTTPS mode downloads and verifies a pinned public module in fresh caches.
"""
import hashlib
import json
import os
from pathlib import Path
import platform
import shutil
import subprocess
import sys
import zipfile

INSPECTOR = Path(__file__).with_name("fat-ape.py")
DEPENDENCY = "github.com/dustin/go-humanize"
DEPENDENCY_VERSION = "v1.0.1"
DEPENDENCY_SUMS = {
    f"{DEPENDENCY} {DEPENDENCY_VERSION} h1:GzkhY7T5VNhEkwH0PVJgjz+fX1rhBrR7pRT3mDkpeCY=",
    f"{DEPENDENCY} {DEPENDENCY_VERSION}/go.mod h1:Mu1zIs6XwVuF/gI1OepvI0qD18qycQx+mFykh5fBlto=",
}
DEPENDENCY_LICENSE = """Copyright (c) 2005-2008  Dustin Sallings <dustin@spy.net>

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.

<http://www.opensource.org/licenses/mit-license.php>
"""


def verify_dependency_sums(directory):
    if set((directory / "go.sum").read_text().splitlines()) != DEPENDENCY_SUMS:
        raise ValueError("dependency checksums differ from the pinned release")
    print(f"SUMS PASS {DEPENDENCY} {DEPENDENCY_VERSION}", flush=True)


def source(https):
    if not https:
        return ('package main\nimport ("fmt"; "runtime")\n'
                'func main() { fmt.Println("PASS", runtime.GOARCH) }\n')
    return ('package main\nimport ("fmt"; "os"; "runtime"; '
            f'humanize "{DEPENDENCY}")\n'
            f'const dependencyLicense = {json.dumps(DEPENDENCY_LICENSE)}\n'
            'func main() {\n'
            'if len(os.Args) == 2 && os.Args[1] == "--dependency-license" { '
            'fmt.Print(dependencyLicense); return }\n'
            'value := humanize.Bytes(1536)\n'
            'parsed, err := humanize.ParseBytes(value)\n'
            'if value != "1.5 kB" || err != nil || parsed != 1500 { '
            'panic("unexpected humanize result") }\n'
            'fmt.Println("PASS", runtime.GOARCH)\n'
            'fmt.Println("HUMANIZE", value)\n}\n')


def digest(path):
    with path.open("rb") as source:
        return hashlib.file_digest(source, "sha256").hexdigest()


def recorded_digest(path):
    value = path.read_text().split()[0]
    if len(value) != 64 or any(c not in "0123456789abcdef" for c in value):
        raise ValueError(f"invalid SHA-256 in {path}")
    return value


def inspect(path, expected):
    if digest(path) != expected:
        raise ValueError(f"SHA-256 changed: {path}")
    result = subprocess.run(
        [sys.executable, str(INSPECTOR), str(path)],
        check=True, capture_output=True, text=True)
    report = json.loads(result.stdout)
    path.with_name(path.name + ".inspection.json").write_text(result.stdout)
    if not report["fat"] or report["sha256"] != expected:
        raise ValueError(f"not an unchanged dual-CPU Go executable: {path}")
    print(f"IMAGES PASS amd64 arm64 SHA256={expected}", flush=True)
    with zipfile.ZipFile(path) as archive:
        name = "licenses/THIRD_PARTY_NOTICES.txt"
        if archive.namelist().count(name) != 1:
            raise ValueError(f"missing or duplicate license collection: {path}")
        notices = archive.read(name)
        if not notices:
            raise ValueError(f"empty license collection: {path}")
    return notices


def command(path):
    if os.name == "nt":
        return [str(path)]
    path.chmod(path.stat().st_mode | 0o111)
    return ["sh", str(path)]


def run_app(path, expected, arch, https=False):
    inspect(path, expected)
    try:
        result = subprocess.run(command(path), capture_output=True,
                                text=True, timeout=60)
        print(result.stdout, end="", flush=True)
        print(result.stderr, end="", file=sys.stderr, flush=True)
        result.check_returncode()
        output = f"PASS {arch}"
        if https:
            output += "\nHUMANIZE 1.5 kB"
        if result.stdout.strip() != output:
            raise ValueError(f"unexpected runtime output: {result.stdout!r}")
        if https:
            result = subprocess.run(command(path) + ["--dependency-license"],
                                    check=True, capture_output=True, timeout=60)
            if result.stdout != DEPENDENCY_LICENSE.encode():
                raise ValueError("dependency license differs from embedded grant")
    finally:
        inspect(path, expected)
    print(f"SAME-FILE PASS {platform.system()} {arch}", flush=True)


def build(compiler, arch, directory, https=False):
    expected = recorded_digest(compiler.with_name(compiler.name + ".sha256"))
    compiler_notices = inspect(compiler, expected)
    directory.mkdir()
    main = directory / "cmd" / "probe"
    main.mkdir(parents=True)
    module = "module example.org/probe\n\ngo 1.28\n"
    if https:
        module += f"\nrequire {DEPENDENCY} {DEPENDENCY_VERSION}\n"
    (directory / "go.mod").write_text(module)
    (main / "main.go").write_text(source(https))
    env = os.environ.copy()
    for key in ("GOARCH", "GOOS", "GOROOT", "GOFLAGS", "CGO_ENABLED",
                "GO111MODULE", "GODEBUG", "COSMOPOLITAN_INIT_ZIPOS"):
        env.pop(key, None)
    env.update(GOENV="off", GOWORK="off", GOPROXY="off",
               GOTOOLCHAIN="local", GOTELEMETRY="off")
    if https:
        for key in ("GOPRIVATE", "GONOPROXY", "GONOSUMDB", "GOINSECURE",
                    "SSL_CERT_FILE", "SSL_CERT_DIR"):
            env.pop(key, None)
        env.update(GOPROXY="https://proxy.golang.org", GOSUMDB="sum.golang.org",
                   GOMODCACHE=str(directory / "module-cache"),
                   GOCACHE=str(directory / "build-cache"))
    try:
        steps = [["mod", "tidy"]]
        if https:
            steps.append(["mod", "verify"])
        steps.append(["build", "./cmd/probe/"])
        for args in steps:
            print("go.exe " + " ".join(args), flush=True)
            subprocess.run(command(compiler) + args, cwd=directory, env=env,
                           check=True, timeout=1200)
            if https:
                verify_dependency_sums(directory)
        result = subprocess.run(command(compiler) + ["license"], cwd=directory,
                                env=env, check=True, capture_output=True, timeout=60)
        if result.stdout != compiler_notices:
            raise ValueError("compiler license output differs from embedded notices")
    finally:
        inspect(compiler, expected)
    original = directory / "probe"
    built_digest = digest(original)
    app_notices = inspect(original, built_digest)
    baseline = Path(__file__).resolve().parents[2] / "src/cmd/internal/cosmonotices/runtime.txt"
    if app_notices != baseline.read_bytes():
        raise ValueError("application notices differ from the toolchain runtime collection")
    result = subprocess.run(command(compiler) + ["license", str(original)],
                            cwd=directory, env=env, check=True,
                            capture_output=True, timeout=60)
    if result.stdout != app_notices:
        raise ValueError("application license output differs from embedded notices")
    app = directory / "probe.exe"
    shutil.copyfile(original, app)
    (directory / "probe.exe.sha256").write_text(f"{built_digest}  probe.exe\n")
    run_app(app, built_digest, arch, https)
    inspect(original, built_digest)


def main():
    modes = ("build", "run", "build-https", "run-https")
    if len(sys.argv) != 5 or sys.argv[1] not in modes:
        sys.exit(__doc__)
    mode = sys.argv[1]
    building = mode.startswith("build")
    https = mode.endswith("-https")
    arch = sys.argv[3] if building else sys.argv[4]
    host_arch = {"x86_64": "amd64", "amd64": "amd64",
                 "aarch64": "arm64", "arm64": "arm64"}.get(platform.machine().lower())
    if arch not in ("amd64", "arm64") or arch != host_arch:
        raise ValueError(f"expected {arch}, actual host {platform.machine()}")
    if building:
        build(Path(sys.argv[2]).resolve(), arch, Path(sys.argv[4]).resolve(), https)
    else:
        run_app(Path(sys.argv[2]).resolve(),
                recorded_digest(Path(sys.argv[3])), arch, https)


if __name__ == "__main__":
    main()
