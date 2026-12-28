#!/usr/bin/env python3
"""Local release decisions and staging checks; never contacts a forge."""
import contextlib
import copy
import hashlib
import importlib.util
import io
import json
import os
from pathlib import Path
import subprocess
import tempfile
from types import SimpleNamespace
import unittest
from unittest.mock import patch

SPEC = importlib.util.spec_from_file_location("release", Path(__file__).parents[1] / "release.py")
release = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(release)


class ReleaseTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.root = Path(self.tmp.name)
        self.file = self.root / "go.exe"
        self.file.write_bytes(b"verified compiler bytes\n")
        self.sha = hashlib.sha256(self.file.read_bytes()).hexdigest()
        self.commit = "a" * 40

    def arguments(self, tag="v0.0.1", event="push"):
        return SimpleNamespace(event=event, ref=f"refs/tags/{tag}",
                               repo="example/cosmo-go", commit=self.commit,
                               sha256=self.sha, file=str(self.file),
                               output=str(self.root / "prepared"),
                               plan=str(self.root / "plan.json"),
                               build_result="success", windows_result="success",
                               unix_result="success")

    def plan_data(self, args):
        return dict(release.context(args.event, args.ref), schema=1,
                    repository=args.repo, commit=args.commit,
                    sha256=args.sha256, asset="go.exe", notes="Release notes\n",
                    gates={name: "success" for name in ("build", "windows", "unix")})

    def test_version_tags_and_manual_dispatch(self):
        for tag in ("v1", "v2", "v10", "v0.0.1", "v0.0.2-rc.1", "vnightly", "vbuild/next+meta", "v1.2", "v01.2.3"):
            with self.subTest(tag=tag):
                self.assertTrue(release.context("push", "refs/tags/" + tag)["publish"])
                self.assertFalse(release.context("workflow_dispatch", "refs/tags/" + tag)["publish"])
        for tag in ("", "1.2.3", "release-1"):
            with self.subTest(tag=tag), self.assertRaises(ValueError):
                release.context("push", "refs/tags/" + tag)
        self.assertFalse(release.context("workflow_dispatch", "refs/heads/master")["publish"])
        self.assertTrue(release.context("push", "refs/tags/v0.0.2-rc.1")["prerelease"])
        self.assertFalse(release.context("push", "refs/tags/v0.0.1")["prerelease"])
        self.assertFalse(release.context("push", "refs/tags/vbuild+meta-1")["prerelease"])
        self.assertFalse(release.context("workflow_dispatch", "refs/heads/v1")["publish"])
        with self.assertRaises(ValueError):
            release.context("push", "refs/heads/v1")
        with self.assertRaises(ValueError):
            release.context("pull_request", "refs/heads/master")

    def test_failed_gate_or_digest_never_prepares(self):
        for gate in ("build", "windows", "unix"):
            for status in ("failure", "cancelled", "skipped", ""):
                args = self.arguments()
                setattr(args, gate + "_result", status)
                with self.subTest(gate=gate, status=status), patch.object(release, "run") as run, self.assertRaises(ValueError):
                    release.plan(args)
                run.assert_not_called()
                self.assertFalse(Path(args.output).exists())
        args = self.arguments()
        args.sha256 = "0" * 64
        with patch.object(release, "run") as run, self.assertRaises(ValueError):
            release.plan(args)
        run.assert_not_called()

    def test_exact_release_body_and_nonpublishing_plan(self):
        for repo in ("nikvdp/cosmo-go", "example/fork"):
            for tag in ("v0.0.1", "v2", "vbuild/(next)#%"):
                root = f"https://github.com/{repo}"
                encoded = release.quote(tag, safe="")
                expected = (
                    f"**[Download go.exe]({root}/releases/download/{encoded}/go.exe)**\n\n"
                    "The same compiler runs on Windows, Linux and macOS. No installation required.\n\n"
                    "From your Go project's directory:\n\n"
                    "```sh\n./go.exe build -o app.com .\n```\n\n"
                    "That's it. Copy `app.com` to another machine and run it.\n\n"
                    "This is an experimental release. Bug reports and feedback are very welcome!\n\n"
                    f"[Quickstart]({root}#quickstart) · "
                    f"[Known limitations]({root}#known-limitations) · "
                    f"[Source and dependencies]({root}/blob/{encoded}/DEPENDENCIES.md)\n")
                with self.subTest(repo=repo, tag=tag), patch.object(release, "run") as run:
                    self.assertEqual(release.notes(repo, self.commit, tag, self.sha), expected)
                run.assert_not_called()
        args = self.arguments(event="workflow_dispatch")
        args.ref = "refs/heads/master"
        with patch.object(release, "run", return_value=self.commit), contextlib.redirect_stdout(io.StringIO()):
            release.plan(args)
        data = json.loads((Path(args.output) / "plan.json").read_text())
        self.assertFalse(data["publish"])
        self.assertEqual((data["commit"], data["sha256"]), (self.commit, self.sha))
        self.assertEqual((Path(args.output) / "notes.md").read_text(), data["notes"])

    def publisher(self, tag="v0.0.1", corrupt=False, moved=False):
        args = self.arguments(tag)
        Path(args.plan).write_text(json.dumps(self.plan_data(args)))
        state = {"created": False, "draft": True, "calls": [], "tag_checks": 0,
                 "prerelease": "-" in tag.split("+", 1)[0]}
        def api(repo, route, allow_missing=False):
            self.assertEqual(repo, args.repo)
            if route.startswith("git/ref/tags/"):
                self.assertEqual(route, "git/ref/tags/" + release.quote(tag, safe=""))
                state["tag_checks"] += 1
                commit = "b" * 40 if moved and state["tag_checks"] > 1 else self.commit
                return {"object": {"type": "commit", "sha": commit}}
            if route == "releases/latest":
                return None if state["prerelease"] else {"id": 1}
            if route.startswith("releases/tags/"):
                self.assertEqual(route, "releases/tags/" + release.quote(tag, safe=""))
                if not state["created"]:
                    self.assertTrue(allow_missing)
                    return None
                return {"id": 1, "draft": state["draft"], "tag_name": tag,
                        "prerelease": state["prerelease"], "html_url": "https://example.invalid/release"}
            raise AssertionError(route)
        def run(*command, **kwargs):
            self.assertEqual(command[0], "gh")
            state["calls"].append(command)
            action = command[2]
            self.assertEqual(command[3], tag)
            if action == "create":
                self.assertIn("--draft", command)
                self.assertEqual(command[command.index("--title") + 1], f"Cosmo Go {tag}")
                self.assertNotIn("--generate-notes", command)
                self.assertIn("--latest=false", command)
                state["created"] = True
            elif action == "download":
                destination = Path(command[command.index("--dir") + 1])
                (destination / "go.exe").write_bytes(b"wrong" if corrupt else self.file.read_bytes())
            elif action == "edit":
                self.assertIn("--draft=false", command)
                self.assertIn("--latest=false" if state["prerelease"] else "--latest=true", command)
                state["draft"] = False
            elif action != "upload":
                raise AssertionError(command)
            return ""
        return args, state, api, run

    def test_stable_and_prerelease_staged_before_publication(self):
        for tag in ("v1", "v2", "v10", "vnightly", "vbuild/next+meta", "vbuild/(next)#%", "v0.0.1", "v0.0.2-rc.1"):
            args, state, api, run = self.publisher(tag)
            with patch.object(release, "api", side_effect=api), patch.object(release, "run", side_effect=run), contextlib.redirect_stdout(io.StringIO()):
                release.publish(args)
            actions = [cmd[2] for cmd in state["calls"]]
            self.assertLess(actions.index("download"), actions.index("edit"))
            self.assertFalse(state["draft"])

    def test_corrupt_upload_or_moved_tag_leaves_draft(self):
        for options in ({"corrupt": True}, {"moved": True}):
            args, state, api, run = self.publisher(**options)
            with self.subTest(options=options), patch.object(release, "api", side_effect=api), patch.object(release, "run", side_effect=run), self.assertRaises(ValueError):
                release.publish(args)
            self.assertTrue(state["draft"])
            self.assertNotIn("edit", [cmd[2] for cmd in state["calls"]])

    def test_dispatch_mismatch_failed_gate_never_contacts_forge(self):
        for change in ("dispatch", "digest", "gate", "context"):
            args = self.arguments()
            data = self.plan_data(args)
            if change == "dispatch":
                args.event = "workflow_dispatch"
            elif change == "digest":
                self.file.write_bytes(b"tampered")
            elif change == "gate":
                data["gates"]["unix"] = "skipped"
            else:
                data["ref"] = "refs/tags/v9.9.9"
            Path(args.plan).write_text(json.dumps(data))
            with self.subTest(change=change), patch.object(release, "run") as run, patch.object(release, "api") as api, self.assertRaises(ValueError):
                release.publish(args)
            run.assert_not_called()
            api.assert_not_called()
            self.file.write_bytes(b"verified compiler bytes\n")


class PromotionTests(unittest.TestCase):
    def setUp(self):
        self.repo = "example/cosmo-go"
        self.commit = "a" * 40
        self.record = dict(id=123, run_attempt=1, workflow_id=7,
                           repository=dict(full_name=self.repo, id=9),
                           head_repository=dict(full_name=self.repo, id=9),
                           event="workflow_dispatch", head_branch="master",
                           head_sha=self.commit, path=release.promotion.WORKFLOW_PATH,
                           status="completed", conclusion="success")
        names = ("context", "build", *release.promotion.NATIVE_JOBS,
                 "Validate release plan (no publication)")
        self.jobs = []
        for index, name in enumerate(names):
            steps = [dict(name=step, conclusion="success") for step in
                     ("Check original build digest", release.promotion.SMOKE_STEP,
                      release.promotion.CROSSHOST_STEP, "Build the standalone compiler",
                      "Record original compiler identity", "Upload go.exe",
                      "Upload the Windows-built executable")]
            self.jobs.append(dict(id=index + 1, name=name, run_id=123, run_attempt=1,
                                  status="completed", conclusion="success", steps=steps,
                                  runner_id=42, runner_name="hosted",
                                  started_at="2026-12-28T10:00:00Z",
                                  completed_at="2026-12-28T11:00:00Z"))
        self.artifacts = [dict(id=45, name="go.exe", expired=False,
                               digest="sha256:" + "b" * 64,
                               created_at="2026-12-28T10:30:00Z",
                               expires_at="2099-01-01T00:00:00Z",
                               workflow_run=dict(id=123, head_sha=self.commit,
                                                 repository_id=9, head_repository_id=9,
                                                 head_branch="master"))]
        self.annotations = {}

    def receipt(self, active=False):
        return release.validation_receipt(self.repo, self.commit, 7, self.record,
                                          self.jobs, self.artifacts, self.annotations, active=active)

    def unavailable(self):
        job = self.jobs[-2]
        job.update(conclusion="cancelled", runner_id=0, runner_name="", steps=[])
        self.annotations[str(job["id"])] = [dict(annotation_level="failure", message=
            "The job was not acquired by Runner of type hosted even after multiple attempts")]
        self.record["conclusion"] = "failure"
        self.jobs[-1].update(conclusion="failure", steps=[
            dict(name="Set up job", conclusion="success"),
            dict(name="Require every platform gate", conclusion="failure")])
        return job

    def test_exact_successful_validation_and_prior_dispatch(self):
        receipt = self.receipt()
        self.assertEqual((receipt["run_id"], receipt["run_attempt"], receipt["artifact_id"]),
                         (123, 1, 45))
        self.assertEqual(receipt["unavailable"], [])
        self.jobs.append(dict(name="Publish verified raw go.exe", status="completed",
                              conclusion="skipped", id=20, run_id=123, run_attempt=1, steps=[]))
        self.assertEqual(self.receipt(), receipt)

    def test_other_source_workflow_or_event_is_rejected(self):
        for key, value in (("head_sha", "c" * 40), ("workflow_id", 8),
                           ("path", "other.yml"), ("event", "push"),
                           ("head_branch", "feature"), ("status", "in_progress"),
                           ("repository", dict(full_name="attacker/cosmo-go")),
                           ("head_repository", dict(full_name="attacker/cosmo-go"))):
            with self.subTest(key=key), patch.dict(self.record, {key: value}):
                with self.assertRaises(ValueError):
                    self.receipt()

    def test_missing_duplicate_failed_or_incomplete_checks_are_rejected(self):
        baseline = copy.deepcopy(self.jobs)
        for change in ("missing", "duplicate", "failed", "cancelled", "https", "crosshost", "plan"):
            self.jobs = copy.deepcopy(baseline)
            if change == "missing":
                self.jobs.pop(3)
            elif change == "duplicate":
                self.jobs.append(copy.deepcopy(self.jobs[3]))
            elif change in ("failed", "cancelled"):
                self.jobs[3]["conclusion"] = "failure" if change == "failed" else change
            elif change in ("https", "crosshost"):
                step = release.promotion.SMOKE_STEP if change == "https" else release.promotion.CROSSHOST_STEP
                self.jobs[3]["steps"] = [s for s in self.jobs[3]["steps"] if s["name"] != step]
            else:
                self.jobs[-1]["conclusion"] = "failure"
            with self.subTest(change=change), self.assertRaises(ValueError):
                self.receipt()

    def test_wrong_stale_or_ambiguous_artifact_is_rejected(self):
        baseline = copy.deepcopy(self.artifacts)
        for change in ("expired", "missing", "duplicate", "sha", "run", "digest", "old_attempt"):
            self.artifacts = copy.deepcopy(baseline)
            if change == "expired":
                self.artifacts[0]["expired"] = True
            elif change == "missing":
                self.artifacts.clear()
            elif change == "duplicate":
                self.artifacts.append(copy.deepcopy(self.artifacts[0]))
            elif change in ("sha", "run"):
                self.artifacts[0]["workflow_run"]["head_sha" if change == "sha" else "id"] = "wrong"
            elif change == "digest":
                self.artifacts[0]["digest"] = "sha256:invalid"
            else:
                self.artifacts[0]["created_at"] = "2026-12-27T10:30:00Z"
            with self.subTest(change=change), self.assertRaises(ValueError):
                self.receipt()

    def test_confirmed_single_zero_step_capacity_is_automatic(self):
        job = self.unavailable()
        self.assertEqual(self.receipt()["unavailable"][0]["job_id"], job["id"])
        baseline = copy.deepcopy((self.record, self.jobs, self.annotations))
        for conclusion in ("success", "skipped"):
            self.record, self.jobs, self.annotations = copy.deepcopy(baseline)
            self.jobs[-1].update(conclusion=conclusion, steps=[])
            self.assertEqual(len(self.receipt()["unavailable"]), 1)
        self.record, self.jobs, self.annotations = copy.deepcopy(baseline)
        self.record.update(status="in_progress", conclusion=None)
        self.jobs[-1].update(status="in_progress", conclusion=None, steps=[])
        self.assertEqual(len(self.receipt(active=True)["unavailable"]), 1)
        with self.assertRaises(ValueError):
            self.receipt()

    def test_capacity_never_hides_failure_or_unexplained_cancellation(self):
        self.unavailable()
        baseline = copy.deepcopy((self.record, self.jobs, self.annotations))
        for change in ("steps", "runner", "null_runner", "unexplained", "notice", "real_failure",
                       "other_failure", "plan", "windows_upload", "crosshost", "cancelled_run"):
            self.record, self.jobs, self.annotations = copy.deepcopy(baseline)
            job = self.jobs[-2]
            if change == "steps":
                job["steps"] = [dict(name="actual test", conclusion="failure")]
            elif change in ("runner", "null_runner"):
                job["runner_id"] = 42 if change == "runner" else None
            elif change == "unexplained":
                self.annotations.clear()
            elif change == "notice":
                self.annotations[str(job["id"])][0]["annotation_level"] = "notice"
            elif change == "real_failure":
                self.annotations[str(job["id"])].append(dict(annotation_level="failure", message="Test assertion failed"))
            elif change == "other_failure":
                self.jobs[3]["conclusion"] = "failure"
            elif change == "plan":
                self.jobs[-1]["steps"].append(dict(name="Prepare exact release", conclusion="failure"))
            elif change == "cancelled_run":
                self.annotations.clear()
                self.record["conclusion"] = "cancelled"
            else:
                index = 2 if change == "windows_upload" else 3
                step = "Upload the Windows-built executable" if index == 2 else release.promotion.CROSSHOST_STEP
                self.jobs[index]["steps"] = [s for s in self.jobs[index]["steps"] if s["name"] != step]
            with self.subTest(change=change), self.assertRaises(ValueError):
                self.receipt()

    def test_capacity_cannot_skip_windows_or_a_mac_linux_pair(self):
        self.unavailable()
        for index in (2, 3):
            original = copy.deepcopy(self.jobs[index])
            job = self.jobs[index]
            job.update(conclusion="cancelled", runner_id=0, runner_name="", steps=[])
            self.annotations[str(job["id"])] = [dict(annotation_level="failure",
                message="The job was not acquired by Runner of type hosted")]
            with self.subTest(index=index), self.assertRaises(ValueError):
                self.receipt()
            self.jobs[index] = original

    def test_two_confirmed_mac_outages_require_windows_and_both_linux_gates(self):
        baseline = copy.deepcopy((self.record, self.jobs, self.annotations))
        for indices, accepted in (((5, 6), True), ((3, 6), False), ((3, 4), False),
                                  ((2, 6), False), ((3, 5, 6), False)):
            self.record, self.jobs, self.annotations = copy.deepcopy(baseline)
            self.unavailable()
            if 6 not in indices:
                self.jobs[6] = copy.deepcopy(baseline[1][6])
                self.annotations.clear()
            for index in indices:
                job = self.jobs[index]
                job.update(conclusion="cancelled", runner_id=0, runner_name="", steps=[])
                self.annotations[str(job["id"])] = [dict(annotation_level="failure",
                    message="The job was not acquired by Runner of type hosted even after multiple attempts")]
            with self.subTest(indices=indices):
                if accepted:
                    self.assertEqual([item["job"] for item in self.receipt()["unavailable"]],
                                     list(release.promotion.NATIVE_JOBS[-2:]))
                else:
                    with self.assertRaises(ValueError):
                        self.receipt()

    def test_dual_mac_outages_never_hide_unproven_jobs_or_failed_linux_steps(self):
        self.unavailable()
        job = self.jobs[5]
        job.update(conclusion="cancelled", runner_id=0, runner_name="", steps=[])
        self.annotations[str(job["id"])] = [dict(annotation_level="failure",
            message="The job was not acquired by Runner of type hosted even after multiple attempts")]
        baseline = copy.deepcopy((self.record, self.jobs, self.annotations))
        for change in ("notice", "unexplained", "steps", "linux_failure", "linux_crosshost", "windows_upload"):
            self.record, self.jobs, self.annotations = copy.deepcopy(baseline)
            if change == "notice":
                self.annotations[str(self.jobs[5]["id"])][0]["annotation_level"] = "notice"
            elif change == "unexplained":
                self.annotations.pop(str(self.jobs[5]["id"]))
            elif change == "steps":
                self.jobs[5]["steps"] = [dict(name="actual test", conclusion="failure")]
            elif change == "linux_failure":
                self.jobs[4]["steps"].append(dict(name="actual test", conclusion="failure"))
            else:
                index = 4 if change == "linux_crosshost" else 2
                step = release.promotion.CROSSHOST_STEP if index == 4 else "Upload the Windows-built executable"
                self.jobs[index]["steps"] = [s for s in self.jobs[index]["steps"] if s["name"] != step]
            with self.subTest(change=change), self.assertRaises(ValueError):
                self.receipt()

    def test_rerun_preserves_successes_but_not_a_previous_failure(self):
        self.record["run_attempt"] = 2
        self.jobs[-2]["run_attempt"] = 2
        self.assertEqual(self.receipt()["run_attempt"], 2)
        for attempt in (0, 3):
            self.jobs[-2]["run_attempt"] = attempt
            with self.subTest(attempt=attempt), self.assertRaises(ValueError):
                self.receipt()


if __name__ == "__main__":
    unittest.main()
