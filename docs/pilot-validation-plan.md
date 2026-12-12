# Post-M5 OSS Adoption Pilot — Validation Plan

**Status:** Proposed — awaiting owner approval (issue #38). No managed
infrastructure is authorized by this document.
**Decision owner:** repository owner.
**Related:** `docs/superpowers/specs/2026-11-11-managed-scope-design.md`
(draft proposal, remains a proposal), `docs/current-assurance-status.md`.

## Purpose

Managed-scope investment (hosted App, organization policy control
plane, Sigstore keyless signing, durable retention) must be gated on
evidence that an independent consumer can adopt the OSS self-hosted
path and get a working merge gate. This plan defines that experiment
before any infrastructure spending.

## Pilot shape (bounded)

- **Consumer:** one independent, disposable GitHub repository created
  solely for this pilot (synthetic code only — e.g. a tiny Go module
  with one test package), under the owner's account, clearly named as
  a pilot fixture and deleted or archived when the pilot ends. No
  customer data, no production repository, no external outreach.
- **Workflow under test:** one representative change-producing loop —
  open a pull request; CI runs tests and uploads the
  `assurectl-evidence` artifact per `examples/app-producer/`; the
  self-hosted App (run locally by the operator from this repository,
  following `docs/guides/self-hosting.md` unaided) must post the
  `assurectl` required check.
- **Owner-only prerequisite:** registering the GitHub App (webhook URL
  reachable from GitHub, private key, permissions and subscriptions per
  the guide) requires the owner's GitHub account actions; tunneling a
  local App (e.g. `ngrok`/`cloudflared`) is acceptable for the pilot
  and is itself a friction datapoint.

## Synthetic cases (all must be exercised)

1. **Passing tests** → evidence PASSED → check conclusion `success`,
   receipt decision `APPROVED` (authority `AUTHORITATIVE` only if the
   OIDC relay validates; otherwise `ADVISORY` and the pilot records
   why).
2. **Failing tests** → evidence FAILED → check conclusion `failure`
   (receipt retained by the producer workflow; gate blocks merge).
3. **Evidence timing** → pull request opened before CI uploads
   evidence → visible failed “evidence unavailable” check, then
   automatic re-evaluation to the real verdict when the workflow run
   completes (no manual webhook replay).

Each case: merge must be *impossible* in case 2/3-unresolved with the
check required by branch protection (verify by attempting merge in the
disposable repo and recording the refusal).

## Measurements (record verbatim in the pilot log)

- Time from starting the guide to first useful receipt (target below).
- Every point where the guide/example was wrong, ambiguous, or needed
  tribal knowledge (step, what happened, workaround, severity).
- Operator comprehension check: after setup, the operator can state
  unaided what each authority tier claims and what the check does not
  prove (guide §5), including the unavailable-evidence behavior.
- Operational behavior of the three synthetic cases above, with check
  run links/IDs and receipt digests recorded.
- Direct costs: runner minutes, tunnel/App resources, operator hours.
- Anything that smeared the OSS/managed boundary (e.g. steps that
  clearly demand hosted operation) — these are the *demand* signals
  for managed scope, distinct from technical feasibility.

## Gate criteria

**Proceed** (approve managed phase-1 design work, starting with the
hosted App): all three cases behave as above; first useful receipt
≤ 60 minutes from guide start; no undocumented step was *required*
(minor doc fixes are fine and expected — file them); merge-gating
verified by attempted blocked merges.

**Pivot** (remain OSS-only for now; fix docs/example and re-pilot
later): gate works but setup friction exceeds the threshold above, or
hosting-shaped pain (tunnel, secret handling, always-on process) is
the dominant cost. Managed design stays a proposal; no infrastructure
build.

**Stop** (do not pursue managed scope on this evidence): the App
cannot gate merges without weakening a trust gate, or the producer
contract cannot be satisfied by a realistic CI workflow. Record why;
the OSS path remains the product.

Technical feasibility alone (tests pass in `internal/appserver`) is
not a “proceed” signal — demand is measured by the friction/cost log.

## Non-goals and guardrails

- No hosted infrastructure, billing, customer data, or external
  outreach is authorized by this pilot.
- No weakening of evidence, OIDC, or branch-protection requirements to
  make cases pass; a case that cannot pass is a finding, not a failure
  to hide.
- The managed-scope design document remains a draft until the gate
  decision is recorded here.
- Pilot artifacts (disposable repo, tunnel URLs, App registration used
  only for the pilot) are removed after the decision, except the
  written pilot log linked from this file.

## Decision record

- [x] Owner approval of this plan (2026-12-12 — execution approved; disposable consumer path chosen over local-only)
- [x] Consumer repository created: [kefyusuf/assurectl-pilot-consumer](https://github.com/kefyusuf/assurectl-pilot-consumer) (public, synthetic code only, initial commit `8077929`)
- [ ] Owner steps pending: register GitHub App (guide §2, incl. `pull_requests: read` + workflow_run subscription), install on the pilot repository, set `ASSURECTL_OIDC_AUDIENCE` repository variable, branch protection requiring `assurectl`, run `assurectl-app` locally wired with tunnel up
- [ ] Pilot executed; log linked:
- [ ] Pilot executed; log linked:
- [ ] Friction metrics recorded (time-to-first-receipt, doc defects):
- [ ] Gate outcome: **Proceed / Pivot / Stop** (with rationale):
- [ ] Cleanup completed (disposable repo removed/archived):
