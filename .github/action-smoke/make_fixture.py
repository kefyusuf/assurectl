#!/usr/bin/env python3
"""Build a synthetic fixture repository for the action-smoke workflow.

Mirrors the Go CLI test fixture (cmd/assurectl/verify_test.go): an empty
repo with a gitignored .assurectl/ directory holding contract, policy,
and (scenario-dependent) evidence bound to the fixture HEAD.

Usage: make_fixture.py <scenario> <directory>
Scenarios: approved (PASSED evidence), rejected (FAILED evidence),
indeterminate (no evidence file). Prints the fixture HEAD SHA.
The no-receipt scenario needs no fixture: the workflow passes a bogus
base ref against the checked-out repository instead.
"""

import hashlib
import json
import subprocess
import sys
from pathlib import Path

CONTRACT = {
    "schema_version": "assurectl/verification-contract/v0",
    "work_unit": {"id": "wu-001", "type": "commit", "objective": "fixture"},
    "acceptance_criteria": [
        {"id": "crit-a", "statement": "passes", "requirements": ["req-a"]}
    ],
}

POLICY = {
    "schema_version": "assurectl/policy/v0",
    "requirements": [
        {
            "id": "req-a",
            "evidence_type": "test-result",
            "waivable": False,
            "allowed_producer_types": ["local-user"],
        }
    ],
}


def git(root: Path, *args: str) -> str:
    out = subprocess.run(
        ["git", *args], cwd=root, check=True, capture_output=True, text=True
    )
    return out.stdout.strip()


def main() -> int:
    scenario = sys.argv[1]
    root = Path(sys.argv[2])
    root.mkdir(parents=True, exist_ok=True)

    git(root, "init", "--initial-branch=main", "-q")
    # The subject's canonical identity comes from the origin remote;
    # without it the CI repository cross-check cannot match.
    git(root, "remote", "add", "origin", "https://github.com/acme/checkout.git")
    git(root, "config", "user.name", "AssureCTL Smoke")
    git(root, "config", "user.email", "assurectl-smoke@example.invalid")
    git(root, "commit", "--allow-empty", "-m", "fixture", "-q")

    (root / ".gitignore").write_text(".assurectl/\n", encoding="utf-8")
    git(root, "add", ".gitignore")
    git(root, "commit", "-m", "fixture: gitignore", "-q")
    head = git(root, "rev-parse", "HEAD")

    assurectl = root / ".assurectl"
    evidence_dir = assurectl / "evidence" / "artifacts"
    evidence_dir.mkdir(parents=True)
    (assurectl / "contract.json").write_text(json.dumps(CONTRACT), encoding="utf-8")
    (assurectl / "policy.json").write_text(json.dumps(POLICY), encoding="utf-8")

    if scenario != "indeterminate":
        artifact = b"artifact-bytes"
        (evidence_dir / "unit.json").write_bytes(artifact)
        status = "FAILED" if scenario == "rejected" else "PASSED"
        envelope = {
            "schema_version": "assurectl/evidence-envelope/v0",
            "id": "ev-unit",
            "type": "test-result",
            "subject": {
                "repository_uri": "https://github.com/acme/checkout.git",
                "revision": head,
            },
            "producer": {"type": "local-user", "identity": "fixture"},
            "invocation": {
                "command_id": "test.unit",
                "started_at": "2026-11-01T09:00:00Z",
                "finished_at": "2026-11-01T09:01:00Z",
            },
            "outcome": {"status": status, "exit_code": 0 if status == "PASSED" else 1},
            "artifact": {
                "uri": "artifacts/unit.json",
                "digest": {
                    "algorithm": "sha256",
                    "value": hashlib.sha256(artifact).hexdigest(),
                },
                "media_type": "application/json",
            },
        }
        (assurectl / "evidence" / "unit-tests.json").write_text(
            json.dumps(envelope), encoding="utf-8"
        )

    print(head)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
