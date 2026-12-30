# Post-M5 OSS Adoption Pilot — Validation Plan

**Status:** Executed 2026-12-12 — gate outcome **Pivot** (see Pilot log
below). No managed infrastructure is authorized by this document.
**Decision owner:** repository owner.
**Related:** `docs/superpowers/specs/2026-11-11-managed-scope-design.md`
(draft proposal, remains a proposal), `docs/current-assurance-status.md`.

**Maintenance clarification:** [ADR-0011](adr/0011-app-exact-head-provenance.md)
now requires separate exact-head and independently trusted producer/run/artifact
qualification; the current example is ADVISORY, not AUTHORITATIVE merely
because an OIDC relay validates. It retains test evidence and posts a receipt
reference, not a durable receipt. The [2026-12-30 maintainer-led live test](guides/live-pilot-evidence.md)
verified actual GitHub merge behavior without meeting the independent-adoption
criterion. The original measurement and Proceed/Pivot/Stop criteria below
are unchanged. Use the current [self-hosting guide](guides/self-hosting.md)
for the repeat, including the documented synthetic-only relay fallback.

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
- [x] Owner steps completed: GitHub App registered (permissions incl.
  `pull_requests: read`, Pull request + workflow_run subscriptions), installed
  on the pilot repository, `ASSURECTL_OIDC_AUDIENCE` variable set, branch
  protection requiring `assurectl` applied after the first check posted,
  `assurectl-app` run locally wired behind a quick tunnel
- [x] Pilot executed (2026-12-12): case 1 passing PR
  [merged](https://github.com/kefyusuf/assurectl-pilot-consumer/pull/1)
  (`assurectl` success — PASSED/APPROVED, ADVISORY tier); case 2 failing PR
  [closed unmerged](https://github.com/kefyusuf/assurectl-pilot-consumer/pull/2)
  (FAILED verdict; merge attempt refused, `mergeStateStatus=BLOCKED`);
  case 3 timing race observed live (initial "evidence unavailable" failed
  check → automatic re-evaluation to success on `workflow_run` completion
  and on branch update)
- [x] Friction metrics recorded (below):
- [x] Gate outcome: **Pivot** (rationale below)
- [x] Cleanup completed: pilot repository archived (read-only evidence retained)

## Pilot log (executed 2026-12-12)

Technical feasibility is proven end-to-end with real GitHub: a
self-hosted App gated real pull requests — passing merged, failing
blocked by required check, timing race self-healed. Adoption friction
was high: first successful check took ~90 minutes of wall-clock with
remote guidance (several pauses), exceeding the ≤60-minute unaided
threshold, and multiple steps were not discoverable from the docs
alone. Gate criteria therefore land on **Pivot**: fix the friction
below, re-pilot, and only then reconsider managed investment. No
managed infrastructure is approved by this pilot.

| # | Friction / defect | Severity | Disposition |
|---|---|---|---|
| F1 | Run command placeholders (`<APP_ID>`) fail verbatim in PowerShell (`<` is reserved); backtick continuations are fragile to paste | Medium | Guide: single-line form + explicit replace-values warning |
| F2 | Secret/key *file creation* was not a numbered guide step; first run died on missing `webhook-secret.txt` | Medium | Guide: prepare-files step, exact filenames, no-trailing-newline warning |
| F3 | Quick-tunnel hostname rotates per restart; registered webhook URL silently went stale (root cause of the first failed deliveries) | High | Guide: tunnel-restart warning + update-URL step |
| F4 | App ID / private-key mismatch → `installation token exchange failed with status 401` on every delivery | Medium | Guide troubleshooting entry; resolved by regenerating the key |
| F5 | **Producer example bug**: envelope bound to `GITHUB_SHA` (ephemeral merge commit on PR runs) → evidence STALE → INDETERMINATE verdict on first real evaluation | **High** | Fixed: bind `pull_request.head.sha` in `examples/app-producer/ci.yml` + README pitfall note |
| F6 | **Design gap**: GitHub OIDC `sha` claim for `pull_request` workflows is the merge SHA, so `AUTHORITATIVE` is unreachable for PR producers (App caps at ADVISORY — fail-closed and safe, but the top tier needs a merge-commit-aware validation design) | Medium | [ADR-0011](adr/0011-app-exact-head-provenance.md) rejects merge-SHA promotion; stronger producer path is unqualified |
| F7 | App prints nothing on startup — silence looks like a hang; second instance fails with bind error (the only signal) | Low | Guide readiness note |

Costs: negligible GitHub Actions minutes (disposable repo), free-tier
tunnel, ~2 operator-hours including guided troubleshooting. Comprehension
check passed by pilot end (operator diagnosed the 401 delivery error from
Recent Deliveries unprompted).

## Repeat pilot (#71) - not executed

The gate remains **Pivot**. The updated [operator protocol](guides/independent-pilot.md)
provides a disposable starter and blank recording form. Repository maintenance,
synthetic local tests and CI do not substitute for an unaided operator. Record
which revision and producer profile are used; the head-bound ADVISORY example
no longer uploads an OIDC bearer (ADR-0011). Do not recategorize the original
90-minute guided run or claim a new outcome before the actual experiment.
