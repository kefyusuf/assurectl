#!/usr/bin/env python3
"""Write synthetic evidence into the checked-out workspace for the
action-smoke workflow.

The smoke scenarios must run inside the real runner environment: the
verifier's --ci cross-checks bind the receipt to GITHUB_REPOSITORY and
GITHUB_SHA, which GitHub does not allow workflows to override. So the
fixture lives in the workspace checkout itself (HEAD == github.sha),
uses this repository's own tracked contract/policy (requirement
"ci-tests", producer type "github-actions"), and only (re)writes the
gitignored-excluded .assurectl/evidence/ directory:

  approved      -> PASSED test-result evidence bound to HEAD
  rejected      -> FAILED test-result evidence bound to HEAD
  indeterminate -> no evidence at all (requirement MISSING -> BLOCKED)

Prints the workspace HEAD SHA.

The no-receipt scenario needs no fixture: the workflow passes a bogus
base ref against the checked-out repository instead.
"""

import hashlib
import json
import os
import shutil
import subprocess
import sys
from pathlib import Path


def main() -> int:
    scenario = sys.argv[1]
    root = Path.cwd()

    head = subprocess.run(
        ["git", "rev-parse", "HEAD"], check=True, capture_output=True, text=True
    ).stdout.strip()
    repository = os.environ.get("GITHUB_REPOSITORY", "kefyusuf/assurectl")
    ref = os.environ.get("GITHUB_REF", "refs/heads/main")

    # Keep the worktree clean: evidence written below must not dirty the
    # subject. .git/info/exclude is local runner state, never committed.
    exclude = root / ".git" / "info" / "exclude"
    exclude.parent.mkdir(parents=True, exist_ok=True)
    existing = exclude.read_text(encoding="utf-8") if exclude.exists() else ""
    with exclude.open("a", encoding="utf-8") as fh:
        for line in (".assurectl/evidence/", "assurectl-receipt.json"):
            if line not in existing:
                fh.write(line + "\n")

    evidence = root / ".assurectl" / "evidence"
    shutil.rmtree(evidence, ignore_errors=True)

    if scenario != "indeterminate":
        artifacts = evidence / "artifacts"
        artifacts.mkdir(parents=True)
        artifact = b"action-smoke artifact bytes\n"
        (artifacts / "test-output.txt").write_bytes(artifact)
        status = "FAILED" if scenario == "rejected" else "PASSED"
        envelope = {
            "schema_version": "assurectl/evidence-envelope/v0",
            "id": "ev-ci-tests",
            "type": "test-result",
            "subject": {
                "repository_uri": f"github.com/{repository}",
                "revision": head,
            },
            "producer": {
                "type": "github-actions",
                "identity": f"repo:{repository}:ref:{ref}",
                "workflow": ".github/workflows/action-smoke.yml",
                "workflow_revision": head,
            },
            "invocation": {
                "command_id": "go.test.ci",
                "started_at": "2026-11-01T09:00:00Z",
                "finished_at": "2026-11-01T09:01:00Z",
            },
            "outcome": {
                "status": status,
                "exit_code": 0 if status == "PASSED" else 1,
            },
            "artifact": {
                "uri": "artifacts/test-output.txt",
                "digest": {
                    "algorithm": "sha256",
                    "value": hashlib.sha256(artifact).hexdigest(),
                },
                "media_type": "text/plain",
            },
        }
        (evidence / "ci-tests.json").write_text(json.dumps(envelope), encoding="utf-8")

    print(head)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
