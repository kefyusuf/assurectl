# App producer example

`ci.yml` is a minimal producer workflow for a repository gated by a
self-hosted AssureCTL App (see `docs/guides/self-hosting.md`). Copy it to
`.github/workflows/ci.yml` in the gated repository.

## Prerequisites

- The App installed on the repository, with the `assurectl` check
  required by branch protection (guide steps 2 and 4). The App needs
  repository permissions `checks: read & write`, `contents: read`,
  `actions: read`, and `pull_requests: read`, and must be subscribed to
  **Pull request** and **workflow_run** events.
- Repository variable `ASSURECTL_OIDC_AUDIENCE` set to the App's client
  ID. The producer mints a GitHub Actions OIDC token for that audience
  and relays it in the evidence bundle; the App only treats the
  producer as validated when the token's `repository` and `sha` claims
  match the resolved subject. Without a valid token the receipt is
  capped at `ADVISORY`.
- A `.assurectl/policy.json` whose requirements' `evidence_type` and
  `allowed_producer_types` match the emitted envelope
  (`test-result` / `github-actions` in the example) and a
  `.assurectl/contract.json` referencing those requirements — resolved
  from the pull request's base revision, so the candidate cannot
  weaken its own gate.

## Artifact shape

The App downloads exactly one artifact, by name, from the workflow run
for the head SHA:

```text
assurectl-evidence (artifact name, no suffix)
└── zip root
    ├── ci-tests.json          evidence envelope (subject = exact head SHA)
    ├── ci-token.txt           relayed OIDC token (single line)
    └── artifacts/
        └── test-output.txt    captured test output (digest-bound)
```

`actions/upload-artifact` with `path: .assurectl/evidence/` produces exactly
this layout. A matrix workflow must not suffix the artifact name
(e.g. `assurectl-evidence-1.27.x` is invisible to the App): use one
producer job, or upload from a single non-matrix job.

## Timing: when evidence becomes available

Evidence exists only after the producer job uploads the artifact near
the end of its run. The App therefore handles three cases:

1. **Pull request event arrives first** (usual case): the App posts a
   visible **failed** `assurectl` check (“evidence unavailable”) — it
   never silently passes and never leaves the check absent.
2. **Producer workflow run completes**: GitHub delivers a
   `workflow_run` event; the App resolves the associated pull request
   and re-evaluates automatically (bounded: one evaluation per
   completed-run delivery). The failed check is superseded by the real
   verdict.
3. **New push (`synchronize`)**: evaluated fresh against the new head.

If the producer workflow never runs for the head (e.g. path filtering
skips it), the failed check remains — that is the fail-closed posture,
not a missing integration. Do not “fix” it by making the check optional.

One binding pitfall (found by the #38 pilot): on `pull_request` runs,
`GITHUB_SHA` is the ephemeral **merge commit**, not the PR head. The
envelope's `subject.revision` must be
`${{ github.event.pull_request.head.sha }}` or the App classifies the
evidence as stale (`OTHER_REVISION`) and the verdict is INDETERMINATE.

## Trust note

Uploaded evidence is not believed on its own. The App resolves the gate
documents from the base revision, binds evidence to the exact head
revision, verifies artifact digests, and caps authority at `ADVISORY`
unless the relayed OIDC token validates against the repository and head
SHA (ADR-0010). The envelope's claimed producer identity alone earns
nothing.
