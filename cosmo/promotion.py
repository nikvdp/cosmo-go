"""Promote a retained, validated compiler artifact without executing it."""

import hashlib
from datetime import datetime, timezone
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile
import zipfile

WORKFLOW_PATH = ".github/workflows/build-go-exe.yml"
NATIVE_JOBS = (
    "Native Windows amd64",
    "Native ubuntu-24.04 (amd64)",
    "Native ubuntu-24.04-arm (arm64)",
    "Native macos-15-intel (amd64)",
    "Native macos-15 (arm64)",
)
SMOKE_STEP = "Download dependencies and build and run with the portable compiler"
CROSSHOST_STEP = "Run the identical Windows-built executable"
ACQUISITION_ERROR = "job was not acquired by runner of type hosted"
PLAN_JOB = "Validate release plan (no publication)"


def fail(message):
    raise ValueError(message)


def validation_receipt(repo, commit, workflow_id, record, jobs, artifacts,
                       annotations, active=False):
    for key in ("repository", "head_repository"):
        if not isinstance(record.get(key, {}).get("id"), int):
            fail("validation repository identity is missing")
        if record.get(key, {}).get("full_name") != repo:
            fail("validation run belongs to a different repository")
    if (record.get("event") != "workflow_dispatch" or record.get("head_branch") != "master"
            or record.get("head_sha") != commit or record.get("workflow_id") != workflow_id
            or record.get("path") != WORKFLOW_PATH
            or record.get("status") not in (("in_progress", "completed") if active else ("completed",))):
        fail("validation must be a manual master run of this workflow at the exact tag commit")
    names = {}
    for job in jobs:
        names.setdefault(job["name"], []).append(job)
        attempt = job.get("run_attempt")
        if (not isinstance(attempt, int) or not 1 <= attempt <= record["run_attempt"]
                or job.get("run_id") != record["id"]):
            fail("validation job belongs to a different run or invalid attempt")
    required = ("context", "build", *NATIVE_JOBS)
    if any(len(names.get(name, [])) != 1 for name in required):
        fail("validation run does not contain each expected platform exactly once")
    unavailable, evidence = [], []
    for name in required:
        job = names[name][0]
        if job.get("status") != "completed":
            fail("validation jobs are still pending")
        if job.get("conclusion") == "success":
            if any(step.get("conclusion") not in ("success", "skipped")
                   for step in job.get("steps", [])):
                fail("validation contains an executed failing step")
            steps = []
            if name == "build":
                steps = ["Build the standalone compiler", "Record original compiler identity", "Upload go.exe"]
            elif name in NATIVE_JOBS:
                steps = ["Check original build digest", SMOKE_STEP]
                if name != NATIVE_JOBS[0]:
                    steps.append(CROSSHOST_STEP)
                else:
                    steps.append("Upload the Windows-built executable")
            for step in steps:
                matches = [item for item in job.get("steps", []) if item.get("name") == step]
                if len(matches) != 1 or matches[0].get("conclusion") != "success":
                    fail("validation is missing a successful provenance, digest, HTTPS or cross-host check")
        else:
            errors = [item for item in annotations.get(str(job["id"]), [])
                      if isinstance(item, dict) and item.get("annotation_level") == "failure"]
            capacity = [item["message"] for item in errors
                        if ACQUISITION_ERROR in item.get("message", "").lower()]
            if (name not in NATIVE_JOBS[1:]
                    or job.get("conclusion") not in ("failure", "cancelled", "timed_out")
                    or job.get("steps") or job.get("runner_id") != 0
                    or job.get("runner_name") != "" or not capacity
                    or len(capacity) != len(errors)):
                fail("a validation job failed or was not proven unavailable before executing")
            unavailable.append({"job": name, "job_id": job["id"], "evidence": capacity})
        evidence.append({"id": job["id"], "name": name, "conclusion": job["conclusion"]})
    if len(unavailable) > 1 and {item["job"] for item in unavailable} != set(NATIVE_JOBS[3:]):
        fail("only a single Unix outage or both Mac runners unavailable is permitted")
    plans = names.get(PLAN_JOB, [])
    if len(plans) != 1:
        fail("validation release-plan job is absent or ambiguous")
    plan = plans[0]
    if active and (record.get("status") != "in_progress"
                   or plan.get("status") != "in_progress"
                   or plan.get("run_attempt") != record["run_attempt"]):
        fail("readiness must inspect its current active release-plan job")
    if not active:
        if plan.get("status") != "completed":
            fail("validation release-plan job is pending")
        if plan.get("conclusion") != "success":
            failed = [step for step in plan.get("steps", []) if step.get("conclusion") == "failure"]
            legacy_gate = (plan.get("conclusion") == "failure" and len(failed) == 1
                           and failed[0].get("name") == "Require every platform gate"
                           and all(step.get("name") in ("Set up job", "Complete job")
                                   or step.get("conclusion") in ("failure", "skipped")
                                   for step in plan.get("steps", [])))
            if not unavailable or not (legacy_gate or (plan.get("conclusion") == "skipped"
                                                       and not plan.get("steps"))):
                fail("release-plan failure is not solely the unavailable platform gate")
        if record.get("conclusion") not in (("success", "failure", "cancelled", "timed_out") if unavailable else ("success",)):
            fail("validation run has an ineligible conclusion")
    for job in jobs:
        if job["name"] in required or (active and job["id"] == plan["id"]):
            continue
        if job.get("status") != "completed":
            fail("another validation job is still pending")
        if job.get("conclusion") not in ("success", "skipped"):
            if not (unavailable and job["id"] == plan["id"] and not active):
                fail("another validation job failed")
    compiler = [item for item in artifacts if item.get("name") == "go.exe"]
    if len(compiler) != 1:
        fail("validation run must have exactly one compiler artifact")
    artifact, built = compiler[0], names["build"][0]
    expires = artifact.get("expires_at", "")
    try:
        expiry = datetime.fromisoformat(expires.replace("Z", "+00:00"))
    except ValueError:
        fail("compiler artifact expiry is invalid")
    if expiry.tzinfo is None or expiry <= datetime.now(timezone.utc):
        fail("compiler artifact has expired")
    if (artifact.get("expired") or artifact.get("workflow_run", {}).get("id") != record["id"]
            or artifact.get("workflow_run", {}).get("head_sha") != commit
            or artifact.get("workflow_run", {}).get("head_branch") != "master"
            or artifact.get("workflow_run", {}).get("repository_id") != record["repository"].get("id")
            or artifact.get("workflow_run", {}).get("head_repository_id") != record["head_repository"].get("id")
            or not re.fullmatch(r"sha256:[0-9a-f]{64}", artifact.get("digest", ""))
            or not built.get("started_at") or not built.get("completed_at")
            or not built["started_at"] <= artifact.get("created_at", "") <= built["completed_at"]):
        fail("compiler artifact is expired or does not identify this successful build")
    return {"run_id": record["id"], "run_attempt": record["run_attempt"],
            "workflow_id": workflow_id, "repository": repo, "commit": commit,
            "artifact_id": artifact["id"], "artifact_digest": artifact["digest"],
            "jobs": evidence, "unavailable": unavailable}


def pages(api, repo, route, key):
    result = []
    for page in range(1, 101):
        data = api(repo, f"{route}{'&' if '?' in route else '?'}per_page=100&page={page}")
        batch = data[key] if key else data
        result.extend(batch)
        if len(batch) < 100:
            return result
    fail("GitHub result is too large to select unambiguously")


def fetch_receipt(api, repo, commit, run_id, active=False):
    if not str(run_id).isdigit():
        fail("validation run ID must be numeric")
    workflow = api(repo, "actions/workflows/build-go-exe.yml")
    if workflow.get("path") != WORKFLOW_PATH or workflow.get("state") != "active":
        fail("trusted build workflow is unavailable")
    record = api(repo, f"actions/runs/{run_id}")
    jobs = pages(api, repo, f"actions/runs/{run_id}/jobs?filter=latest", "jobs")
    artifacts = pages(api, repo, f"actions/runs/{run_id}/artifacts", "artifacts")
    annotations = {}
    for job in jobs:
        if job.get("conclusion") not in ("success", "skipped") and job.get("check_run_url"):
            check_id = job["check_run_url"].rsplit("/", 1)[-1]
            if not check_id.isdigit():
                fail("unexpected job check-run identity")
            annotations[str(job["id"])] = pages(api, repo, f"check-runs/{check_id}/annotations", None)
    return validation_receipt(repo, commit, workflow["id"], record, jobs, artifacts,
                              annotations, active=active)


def artifact_download(release, repo, receipt, output):
    archive = output / "compiler-artifact.zip"
    with archive.open("xb") as target:
        result = subprocess.run(["gh", "api", f"repos/{repo}/actions/artifacts/{receipt['artifact_id']}/zip"],
                                stdout=target, stderr=subprocess.PIPE)
    if result.returncode:
        fail("could not download the verified compiler artifact")
    release.check(archive, receipt["artifact_digest"].removeprefix("sha256:"))
    with zipfile.ZipFile(archive) as bundle:
        if bundle.namelist().count("go.exe") != 1 or bundle.namelist().count("go.exe.sha256") != 1:
            fail("compiler artifact is missing its unique executable or checksum")
        checksum = bundle.read("go.exe.sha256").decode("ascii").strip()
        match = re.fullmatch(r"([0-9a-f]{64})  go\.exe", checksum)
        if not match:
            fail("compiler artifact checksum is invalid")
        destination = output / "go.exe"
        with bundle.open("go.exe") as source, destination.open("xb") as target:
            shutil.copyfileobj(source, target)
    release.check(destination, match[1])
    with zipfile.ZipFile(destination) as compiler:
        for name in ("licenses/SOURCE_MANIFEST.json", "licenses/THIRD_PARTY_NOTICES.txt"):
            if compiler.namelist().count(name) != 1:
                fail("compiler is missing its unique source manifest or licenses")
        manifest = json.loads(compiler.read("licenses/SOURCE_MANIFEST.json"))
        if manifest.get("project_commit") != receipt["commit"] or not compiler.read("licenses/THIRD_PARTY_NOTICES.txt"):
            fail("compiler source manifest does not match the tested commit")
        for name in ("cosmo/amd64-ld.bfd", "cosmo/arm64-ld.bfd"):
            if (compiler.namelist().count(name) != 1
                    or hashlib.sha256(compiler.read(name)).hexdigest() != manifest["linkers"][name]["sha256"]):
                fail("compiler linker content differs from its source manifest")
    report = json.loads(release.run("python3", str(Path(__file__).parent / "tests/fat-ape.py"), str(destination)))
    if report.get("fat") is not True or report.get("sha256") != match[1]:
        fail("compiler does not contain the expected two CPU images")
    archive.unlink()
    return match[1]


def readiness_summary(receipt):
    unavailable = receipt["unavailable"]
    if unavailable:
        missing = "\n".join(f"- **{item['job']} did not execute.**\n"
                            + "\n".join(f"  > {text}" for text in item["evidence"])
                            for item in unavailable)
        passed = len(NATIVE_JOBS) - len(unavailable)
        message = ("### Release readiness: capacity-limited\n\n"
                   f"{missing}\n\nGitHub never allocated these runners. "
                   f"The remaining {passed} native gates, including the Windows-built same-file checks, passed. "
                   "This is not a pass for any unavailable platform.\n")
    else:
        message = "### Release readiness: complete\n\nAll five native platform gates passed.\n"
    if os.environ.get("GITHUB_STEP_SUMMARY"):
        with open(os.environ["GITHUB_STEP_SUMMARY"], "a") as stream:
            stream.write(message)
    return message


def readiness(release, args):
    selected = release.context(args.event, args.ref)
    if args.event != "workflow_dispatch" or args.ref != "refs/heads/master":
        fail("readiness requires nonpublishing manual master validation")
    release.identity(args.repo, args.commit)
    release.check(args.file, args.sha256)
    if release.run("git", "rev-parse", "HEAD") != args.commit:
        fail("readiness checkout differs from the tested commit")
    receipt = fetch_receipt(release.api, args.repo, args.commit, args.run_id, active=True)
    with tempfile.TemporaryDirectory(prefix="cosmo-readiness-") as directory:
        if artifact_download(release, args.repo, receipt, Path(directory)) != args.sha256:
            fail("readiness bytes differ from the original validation artifact")
    selected.update(schema=1, repository=args.repo, commit=args.commit, sha256=args.sha256,
                    asset="go.exe", validation=receipt)
    selected["notes"] = release.notes(args.repo, args.commit, "", args.sha256)
    output = Path(args.output)
    output.mkdir(parents=True, exist_ok=False)
    (output / "plan.json").write_text(json.dumps(selected, indent=2) + "\n")
    (output / "notes.md").write_text(selected["notes"])
    (output / "readiness.md").write_text(readiness_summary(receipt))
    values = {"ready": "true", "complete": str(not receipt["unavailable"]).lower(),
              "unavailable": ", ".join(item["job"] for item in receipt["unavailable"])}
    if os.environ.get("GITHUB_OUTPUT"):
        with open(os.environ["GITHUB_OUTPUT"], "a") as stream:
            for key, value in values.items():
                stream.write(f"{key}={value}\n")
    print(json.dumps(values))


def resolve(release, args):
    selected = release.context(args.event, args.ref)
    manual = args.event == "workflow_dispatch"
    if manual:
        if args.ref != "refs/heads/master" or not args.tag or not args.tag.startswith("v"):
            fail("manual promotion requires master and an explicit v-prefixed tag")
        selected.update(tag=args.tag, publish=True, prerelease="-" in args.tag.split("+", 1)[0])
    # Validate repository before constructing any gh API route.
    release.identity(args.repo, "0" * 40)
    commit = release.tag_commit(args.repo, selected["tag"])
    release.identity(args.repo, commit)
    if args.run_id:
        if not str(args.run_id).isdigit():
            fail("validation run ID must be numeric")
        candidates = [int(args.run_id)]
    else:
        workflow = release.api(args.repo, "actions/workflows/build-go-exe.yml")
        candidates = [item["id"] for item in pages(release.api, args.repo,
                      f"actions/workflows/{workflow['id']}/runs?event=workflow_dispatch&head_sha={commit}",
                      "workflow_runs") if item.get("head_branch") == "master"]
    receipt = None
    failures = []
    for run_id in candidates:
        try:
            receipt = fetch_receipt(release.api, args.repo, commit, run_id)
            break
        except ValueError as error:
            failures.append(str(error))
    if receipt is None:
        fail("no eligible exact-commit validation run: " + (failures[0] if failures else "run full manual validation first"))
    output = Path(args.output)
    output.mkdir(parents=True, exist_ok=False)
    digest = artifact_download(release, args.repo, receipt, output)
    selected.update(schema=2, repository=args.repo, commit=commit, sha256=digest,
                    asset="go.exe", promotion=receipt)
    selected["notes"] = release.notes(args.repo, commit, selected["tag"], digest)
    (output / "plan.json").write_text(json.dumps(selected, indent=2) + "\n")
    (output / "notes.md").write_text(selected["notes"])
    readiness_summary(receipt)
    values = {"commit": commit, "sha256": digest, "tag": selected["tag"],
              "run_id": receipt["run_id"], "artifact_id": receipt["artifact_id"]}
    if os.environ.get("GITHUB_OUTPUT"):
        with open(os.environ["GITHUB_OUTPUT"], "a") as stream:
            for name, value in values.items():
                if "\n" in str(value) or "\r" in str(value):
                    fail("invalid multiline promotion output")
                stream.write(f"{name}={value}\n")
    print(json.dumps(values))


def publish(release, args):
    data = json.loads(Path(args.plan).read_text())
    expected = release.context(args.event, args.ref)
    manual = args.event == "workflow_dispatch"
    if manual:
        if args.ref != "refs/heads/master":
            fail("manual promotion must use trusted master")
        tag = data.get("tag", "")
        if not tag.startswith("v"):
            fail("promotion tag missing")
        expected.update(tag=tag, publish=True, prerelease="-" in tag.split("+", 1)[0])
    for name, value in expected.items():
        if data.get(name) != value:
            fail("promotion differs from the workflow event")
    release.identity(args.repo, args.commit)
    for name, value in {"schema": 2, "repository": args.repo, "commit": args.commit,
                        "sha256": args.sha256, "asset": "go.exe"}.items():
        if data.get(name) != value:
            fail("promotion differs from the selected compiler")
    receipt = data["promotion"]
    current = fetch_receipt(release.api, args.repo, args.commit, receipt["run_id"])
    if current != receipt:
        fail("validation run or source artifact changed after promotion preparation")
    with tempfile.TemporaryDirectory(prefix="cosmo-promotion-") as directory:
        digest = artifact_download(release, args.repo, current, Path(directory))
        if digest != args.sha256:
            fail("promotion bytes do not match the original validation artifact")
    readiness_summary(current)
    release.publish_asset(args, data, expected)
