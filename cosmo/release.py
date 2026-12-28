#!/usr/bin/env python3
"""Prepare a release locally, or publish already-tested bytes through gh."""

import argparse
import hashlib
import json
import os
import sys
from pathlib import Path
import re
import subprocess
from types import SimpleNamespace
import tempfile
from urllib.parse import quote
import zipfile

sys.path.insert(0, str(Path(__file__).parent))
import promotion

validation_receipt = promotion.validation_receipt


def fail(message):
    raise ValueError(message)


def run(*args, allow_missing=False):
    result = subprocess.run(args, text=True, capture_output=True)
    if result.returncode:
        if allow_missing and "HTTP 404" in result.stderr:
            return None
        fail(f"{args[0]} failed: {result.stderr.strip()}")
    return result.stdout.strip()


def context(event, ref):
    if event not in ("push", "workflow_dispatch"):
        fail("unsupported workflow event")
    tag = ref.removeprefix("refs/tags/") if ref.startswith("refs/tags/") else ""
    is_release_tag = bool(tag and tag.startswith("v"))
    if event == "push" and not is_release_tag:
        fail("push release requires a v-prefixed tag")
    return {"event": event, "ref": ref, "tag": tag if is_release_tag else "",
            "prerelease": is_release_tag and "-" in tag.split("+", 1)[0],
            "publish": event == "push" and is_release_tag}


def check(path, expected):
    if not re.fullmatch(r"[0-9a-f]{64}", expected):
        fail("invalid original build SHA-256")
    with open(path, "rb") as source:
        actual = hashlib.file_digest(source, "sha256").hexdigest()
    if actual != expected:
        fail("go.exe differs from the original build digest")


def identity(repo, commit):
    if not re.fullmatch(r"[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+", repo):
        fail("invalid repository")
    if not re.fullmatch(r"[0-9a-f]{40}", commit):
        fail("invalid source commit")


def notes(repo, commit, tag, digest):
    root = f"https://github.com/{repo}"
    source = f"{root}/tree/{commit}"
    lines = [f"# Cosmo Go {tag or 'validation build'}", "",
             "Download **go.exe** below. The same compiler runs on Windows, Linux and macOS.",
             "No installation or separate SDK is required.", "",
             f"SHA-256: `{digest}`", "",
             f"[Exact source]({source}) · "
             f"[Build instructions]({root}/blob/{commit}/cosmo/DEVELOPMENT.md#one-command-build) · "
             f"[Third-party sources and licenses]({root}/blob/{commit}/DEPENDENCIES.md)"]
    if tag:
        lines += ["", f"[Download go.exe]({root}/releases/download/{quote(tag, safe='')}/go.exe)"]
    previous = None
    for candidate in run("git", "tag", "--merged", commit, "--sort=-creatordate").splitlines():
        if candidate == tag or not candidate.startswith("v"):
            continue
        old = run("git", "rev-parse", "--verify", f"refs/tags/{candidate}^{{commit}}")
        if old != commit:
            previous = candidate
            break
    lines += ["", "## Changes", ""]
    if previous:
        changes = run("git", "log", "--first-parent", "--no-merges", "-30",
                      "--format=- %s (%h)", f"refs/tags/{previous}..{commit}")
        lines += [changes or "No additional commits since the previous version tag.", "",
                  f"[Compare with {previous}]({root}/compare/{quote(previous, safe='')}...{commit})"]
    else:
        lines += ["First Cosmo Go release. See the project documentation for the portable compiler, supported platforms and known limitations."]
    return "\n".join(lines) + "\n"


def plan(args):
    release = context(args.event, args.ref)
    identity(args.repo, args.commit)
    check(args.file, args.sha256)
    gates = {name: getattr(args, name + "_result") for name in ("build", "windows", "unix")}
    if any(result != "success" for result in gates.values()):
        fail("release preparation requires every native and online gate to succeed")
    if run("git", "rev-parse", "HEAD") != args.commit:
        fail("release plan checkout differs from the tested commit")
    if release["tag"]:
        tagged = run("git", "rev-parse", "--verify", f"refs/tags/{release['tag']}^{{commit}}")
        if tagged != args.commit:
            fail("local tag differs from the tested commit")
    release.update({"schema": 1, "repository": args.repo, "commit": args.commit,
                    "sha256": args.sha256, "asset": "go.exe"})
    release["gates"] = gates
    release["notes"] = notes(args.repo, args.commit, release["tag"], args.sha256)
    output = Path(args.output)
    output.mkdir(parents=True, exist_ok=False)
    (output / "plan.json").write_text(json.dumps(release, indent=2) + "\n")
    (output / "notes.md").write_text(release["notes"])
    print(json.dumps({key: release[key] for key in ("tag", "publish", "prerelease", "sha256")}))


def api(repo, route, allow_missing=False):
    value = run("gh", "api", f"repos/{repo}/{route}", allow_missing=allow_missing)
    return json.loads(value) if value is not None else None


def tag_commit(repo, tag):
    obj = api(repo, f"git/ref/tags/{quote(tag, safe='')}")["object"]
    for _ in range(8):
        if obj["type"] == "commit":
            return obj["sha"]
        if obj["type"] != "tag":
            fail("remote tag does not identify a commit")
        obj = api(repo, f"git/tags/{obj['sha']}")["object"]
    fail("remote annotated tag nesting is too deep")


def publish(args):
    data = json.loads(Path(args.plan).read_text())
    expected = context(args.event, args.ref)
    identity(args.repo, args.commit)
    if not expected["publish"]:
        fail("publication is permitted only for a valid tag push, never manual dispatch")
    for key, value in expected.items():
        if data.get(key) != value:
            fail(f"release plan {key} differs from the trusted workflow context")
    for key, value in {"schema": 1, "repository": args.repo, "commit": args.commit,
                       "sha256": args.sha256, "asset": "go.exe"}.items():
        if data.get(key) != value:
            fail(f"release plan {key} differs from the tested build")
    if not isinstance(data.get("notes"), str) or not data["notes"]:
        fail("release notes missing")
    if data.get("gates") != {name: "success" for name in ("build", "windows", "unix")}:
        fail("release plan does not contain all successful gates")
    publish_asset(args, data, expected)


def publish_asset(args, data, expected):
    if not isinstance(data.get("notes"), str) or not data["notes"]:
        fail("release notes missing")
    check(args.file, args.sha256)
    if Path(args.file).name != "go.exe":
        fail("release asset must be named go.exe")
    tag = expected["tag"]
    if tag_commit(args.repo, tag) != args.commit:
        fail("remote tag moved away from the tested commit")
    route = f"releases/tags/{quote(tag, safe='')}"
    if api(args.repo, route, allow_missing=True) is not None:
        fail("release already exists; refusing overwrite")
    with tempfile.TemporaryDirectory(prefix="cosmo-release-") as tmp:
        tmp = Path(tmp)
        note_file = tmp / "notes.md"
        note_file.write_text(data["notes"])
        run("gh", "release", "create", tag, "--repo", args.repo,
            "--verify-tag", "--target", args.commit, "--draft", "--latest=false",
            "--title", f"Cosmo Go {tag}", "--notes-file", str(note_file),
            f"--prerelease={'true' if expected['prerelease'] else 'false'}")
        run("gh", "release", "upload", tag, str(Path(args.file).resolve()), "--repo", args.repo)
        draft = api(args.repo, route)
        if not draft["draft"] or draft["tag_name"] != tag:
            fail("release was not staged as the expected draft")
        for phase in ("staged", "published"):
            destination = tmp / phase
            destination.mkdir()
            run("gh", "release", "download", tag, "--repo", args.repo,
                "--pattern", "go.exe", "--dir", str(destination))
            check(destination / "go.exe", args.sha256)
            if phase == "staged":
                if tag_commit(args.repo, tag) != args.commit:
                    fail("remote tag changed during staging; draft left unpublished")
                run("gh", "release", "edit", tag, "--repo", args.repo,
                    "--draft=false", f"--prerelease={'true' if expected['prerelease'] else 'false'}",
                    f"--latest={'false' if expected['prerelease'] else 'true'}")
        published = api(args.repo, route)
        if (published["draft"] or published["tag_name"] != tag
                or published["prerelease"] != expected["prerelease"]):
            fail("published release state does not match the release plan")
        if tag_commit(args.repo, tag) != args.commit:
            fail("remote tag changed after publication")
        latest = api(args.repo, "releases/latest", allow_missing=True)
        if expected["prerelease"]:
            if latest and latest["id"] == published["id"]:
                fail("prerelease was incorrectly marked latest")
        elif not latest or latest["id"] != published["id"]:
            fail("stable release is not latest")
        print(published["html_url"])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    sub = parser.add_subparsers(dest="command", required=True)
    ctx = sub.add_parser("context")
    ctx.add_argument("--event", required=True)
    ctx.add_argument("--ref", required=True)
    chk = sub.add_parser("check")
    chk.add_argument("file")
    chk.add_argument("sha256")
    resolve = sub.add_parser("resolve")
    for name in ("event", "ref", "repo", "output"):
        resolve.add_argument(f"--{name}", required=True)
    resolve.add_argument("--tag", default="")
    resolve.add_argument("--run-id", default="")
    resolve.add_argument("--allow-unavailable", action="store_true")
    for mode in ("plan", "publish", "publish-promotion"):
        command = sub.add_parser(mode)
        for name in ("event", "ref", "repo", "commit", "sha256", "file"):
            command.add_argument(f"--{name}", required=True)
        command.add_argument("--output" if mode == "plan" else "--plan", required=True)
        if mode == "plan":
            for gate in ("build", "windows", "unix"):
                command.add_argument(f"--{gate}-result", required=True)
        elif mode == "publish-promotion":
            command.add_argument("--run-id", default="")
            command.add_argument("--allow-unavailable", action="store_true")
    args = parser.parse_args()
    try:
        if args.command == "context":
            result = context(args.event, args.ref)
            if os.environ.get("GITHUB_OUTPUT"):
                with open(os.environ["GITHUB_OUTPUT"], "a") as output:
                    output.write(f"publish={'true' if result['publish'] else 'false'}\n")
            print(json.dumps(result))
        elif args.command == "check":
            check(args.file, args.sha256)
        elif args.command == "plan":
            plan(args)
        elif args.command == "resolve":
            promotion.resolve(SimpleNamespace(**globals()), args)
        elif args.command == "publish-promotion":
            promotion.publish(SimpleNamespace(**globals()), args)
        else:
            publish(args)
    except (ValueError, OSError, KeyError, json.JSONDecodeError, zipfile.BadZipFile) as error:
        parser.exit(1, f"release: {error}\n")


if __name__ == "__main__":
    main()
