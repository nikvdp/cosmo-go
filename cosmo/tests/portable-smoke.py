#!/usr/bin/env python3
"""Build a default dual-CPU app, or run unchanged bytes from another host.

portable-smoke.py build COMPILER EXPECTED_ARCH NEW_DIRECTORY
portable-smoke.py run APP SHA256_FILE EXPECTED_ARCH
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


def run_app(path, expected, arch):
    inspect(path, expected)
    try:
        result = subprocess.run(command(path), capture_output=True,
                                text=True, timeout=60)
        print(result.stdout, end="", flush=True)
        print(result.stderr, end="", file=sys.stderr, flush=True)
        result.check_returncode()
        if result.stdout.strip() != f"PASS {arch}":
            raise ValueError(f"unexpected runtime architecture: {result.stdout!r}")
    finally:
        inspect(path, expected)
    print(f"SAME-FILE PASS {platform.system()} {arch}", flush=True)


def build(compiler, arch, directory):
    expected = recorded_digest(compiler.with_name(compiler.name + ".sha256"))
    compiler_notices = inspect(compiler, expected)
    directory.mkdir()
    main = directory / "cmd" / "probe"
    main.mkdir(parents=True)
    (directory / "go.mod").write_text("module example.org/probe\n\ngo 1.28\n")
    (main / "main.go").write_text(
        'package main\nimport ("fmt"; "runtime")\n'
        'func main() { fmt.Println("PASS", runtime.GOARCH) }\n')
    env = os.environ.copy()
    for key in ("GOARCH", "GOOS", "GOROOT", "GOFLAGS", "CGO_ENABLED",
                "GODEBUG", "COSMOPOLITAN_INIT_ZIPOS"):
        env.pop(key, None)
    env.update(GOENV="off", GOWORK="off", GOPROXY="off",
               GOTOOLCHAIN="local", GOTELEMETRY="off")
    try:
        for args in (["mod", "tidy"], ["build", "./cmd/probe/"]):
            print("go.exe " + " ".join(args), flush=True)
            subprocess.run(command(compiler) + args, cwd=directory, env=env,
                           check=True, timeout=1200)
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
    run_app(app, built_digest, arch)
    inspect(original, built_digest)


def main():
    if len(sys.argv) != 5 or sys.argv[1] not in ("build", "run"):
        sys.exit(__doc__)
    mode = sys.argv[1]
    arch = sys.argv[3] if mode == "build" else sys.argv[4]
    host_arch = {"x86_64": "amd64", "amd64": "amd64",
                 "aarch64": "arm64", "arm64": "arm64"}.get(platform.machine().lower())
    if arch not in ("amd64", "arm64") or arch != host_arch:
        raise ValueError(f"expected {arch}, actual host {platform.machine()}")
    if mode == "build":
        build(Path(sys.argv[2]).resolve(), arch, Path(sys.argv[4]).resolve())
    else:
        run_app(Path(sys.argv[2]).resolve(),
                recorded_digest(Path(sys.argv[3])), arch)


if __name__ == "__main__":
    main()
