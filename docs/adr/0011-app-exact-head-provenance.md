# ADR-0011: Preserve exact-head producer authority and fail-closed merge checks

**Status:** Accepted (maintenance decision for #69; clarifies ADR-0010 without
changing its independent-App or open-source boundary)
**Date:** 2026-12-30

## Context

The first disposable onboarding pilot (#38) observed an ADVISORY passing
receipt even when the producer relayed a GitHub Actions OIDC token.
The App resolves a PR subject as repository, base, and head (ADR-0003),
not the synthetic test merge commit. GitHub uses the merge revision for
ordinary pull_request runs; explicitly checking out the head changes
what is tested, not the provider-issued OIDC run context. See
[GitHub event semantics](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#pull_request)
and [OIDC claims](https://docs.github.com/en/actions/reference/security/oidc).

The earlier example labeled test output with the head revision while
default checkout tested the merge ref. The sample now checks out the
head explicitly and stays ADVISORY. The pilot measures onboarding, not
cryptographic provenance. The local trusted-base CLI is a different
authority mechanism (ADR-0009).

## Decision

Reject treating the PR merge SHA as interchangeable with its head SHA,
including when the merge object has the head as a parent. Do not add
merge_commit_sha transport plumbing or widen the existing exact SHA
comparison. A commit's parentage is not an execution attestation:
its tree can differ, the base can move, and neither parentage nor a
signed context proves which bytes were tested or the artifact's origin.
The deterministic subject and digests remain unchanged.

Ordinary pull_request producers remain ADVISORY. A future App
AUTHORITATIVE workflow requires a non-pull_request producer with the
actual evaluated head as its run revision, independently trusted
workflow definition, and externally verified run-to-artifact and
invocation binding. A same-repository push-based producer is a possible
candidate, not a qualified implementation. The branch, reusable workflow
identity and immutable definition must be trusted outside candidate
control; the evaluated head must match; artifact identity, repository
identity, workflow identity and run attempt must be verified together.
Forks, protected workflow configuration, replay/expiry, subject/base
updates and concurrent webhook delivery require explicit qualification.

Do not switch to pull_request_target to get an authoritative tier. It
identifies a base/default-branch context rather than the candidate
execution; checking out and executing an untrusted head in that
privileged context risks credentials, write access and caches. See
[GitHub secure use](https://docs.github.com/en/actions/reference/security/secure-use).

## Current executable boundary

The adapter verifies a token's signature, issuer, audience and expiry
and extracts its claims; the pipeline requires exact repository and
head equality for authority. Tests with an in-process signed fixture
show that standard GitHub owner/name repository claims do not currently
match the resolver's canonical github.com/owner/name form, even for
a push whose SHA equals the head. Workflow claims are extracted,
not independently qualified against a trusted workflow/run policy.
Do not normalize the repository claim alone to unlock promotion:
that would leave missing workflow/artifact provenance checks. Existing
synthetic canonical-claim or injected-validator positives do not prove
a live provider token can safely produce AUTHORITATIVE.

The reference ADVISORY producer does not request id-token: write or
upload a bearer token. Legacy relay parsing is retained for compatibility
and test fixtures. Storing a short-lived audience-bound token alongside
an artifact is not cryptographic binding to that artifact or proof of
execution, and replay within its lifetime remains possible. No new
trust grant is introduced.

Check posting is separate from receipt authority. Only APPROVED and
ACCEPTED_WITH_RISK produce a successful required check. REJECTED,
BLOCKED and unknown decisions produce failure; missing evidence is a
visible failed check without a receipt. GitHub accepts neutral and
skipped required checks ([official branch protection guidance](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-protected-branches/about-protected-branches#require-status-checks-before-merging)),
so non-affirmative decisions may not be mapped to them. Receipt verdicts,
waivers and authority remain unchanged. The check summary exposes only
the already-built receipt reference (digest, change set, authority);
no new retained receipt store is introduced.

## Evidence and consequences

Regression tests use a real synthetic Git merge object, signed
in-process RSA fixtures, real evaluator and fake GitHub API check
poster. They verify the authority cap even with matching parentage,
wrong repository/revision, realistic push claims and an absent validator.
They also exercise the BLOCKED receipt/check mapping and reference
visibility. No live identity or protected workflow is qualified.

A separate producer design and authorization would be needed to make
the stronger tier operational, including evidence TOCTOU and replay
controls; do not widen the current self-hosted pilot or managed scope
to meet an authority metric. Until then, treat a passing ADVISORY check
as the observed pilot behavior only, not a merge-grade provenance claim.
