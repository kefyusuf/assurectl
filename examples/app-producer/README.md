# App producer example

`ci.yml` is a minimal producer workflow for a repository gated by a
self-hosted AssureCTL App (see the [webhook setup guide](../../docs/guides/self-hosting.md)). Copy it to
`.github/workflows/ci.yml` in the gated repository.

## Prerequisites

- The App installed on the repository, with the `assurectl` check
  required by branch protection after its first check appears (guide steps 3 and 4). The App needs
  repository permissions `checks: read & write`, `contents: read`,
  `actions: read`, and `pull_requests: read`, and must be subscribed to
  **Pull request** and **workflow_run** events.
- This is the **ADVISORY** producer profile (ADR-0011). No OIDC
  audience variable, token permission or bearer-token upload is needed.
  A successful check here is not independent producer provenance.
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
The sample checks out that exact head before testing. Tests do not qualify
a simulated merged tree; require branches up to date and test the actual
merge/release candidate separately.

## Trust note

The App resolves the base gate, binds evidence to the exact PR head and
checks digests. The public example deliberately stays ADVISORY; a candidate
can change its own workflow or tests. A valid provider-signed identity
token by itself does not establish an independently trusted workflow or
bind its bytes to a test invocation. The optional token parser/relay
adapter is retained as a development interface, not a qualified
authoritative GitHub integration. See [ADR-0011](../../docs/adr/0011-app-exact-head-provenance.md)
before evaluating an alternative producer. Do not upload bearer credentials
in publicly downloadable artifacts.

For the repeat adoption experiment, use the
[disposable pilot fixture](pilot-fixture/) and the
[operator protocol](../../docs/guides/independent-pilot.md).
