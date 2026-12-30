# Current Assurance Status Baseline (post-M5)

**Status:** Approved baseline. When this document conflicts with older
milestone documents, milestone plans, or status summaries, this baseline
and the accepted ADRs govern. Historical documents are preserved for
traceability and are not rewritten.

**Basis revision:** `main` at `8b48beb` (merge of PR #47), verified by the
repository CI (Go 1.26.x / 1.27.x, race detector, and the dogfooding
`Verify with own evidence` job) on that revision. This baseline describes
capability and verification status only; it is not a production-readiness
claim.

**Decision owner:** the repository owner. Changes to the capability claims
in this document require owner approval and exact-revision verification
evidence (see "Evidence required before stronger claims").

## Post-baseline maintenance clarification

[ADR-0011](adr/0011-app-exact-head-provenance.md) (#69) rejects merge-SHA
promotion. The App's real producer signature/claim extraction is not
full workflow/run provenance qualification; the current PR example is
ADVISORY-only. No live AUTHORITATIVE producer is evidenced. The earlier
baseline's synthetic-token statements describe tests, not a qualified
provider integration. No protocol, production or managed-scope
capability is promoted by this correction.

## Bounded live integration observation (2026-12-30)

The [maintainer-led live test record](guides/live-pilot-evidence.md) documents
App build `bcf54e29eed33a342b24f9ac0a43158f43da5c0d`, one disposable public
synthetic repository, a source-pinned required check, and two real accepted
merges and four real refused merge attempts (failed, missing, stale and
wrong-source cases). This is exact-revision operational observation of the
ADVISORY profile; it does not promote any authority tier, qualify an ongoing
hosted or production deployment, or change the independent adoption verdict.
The basis revision and broader capability boundaries in this baseline remain.

## Authority tiers, distinguished

ADR-0007, ADR-0009, and ADR-0010 define four distinct things that
summaries often conflate:

| Mechanism | What it establishes | Merge-grade? |
|---|---|---|
| Local advisory evaluation (`assurectl verify`, no flags) | Workspace inputs evaluated deterministically; authority capped at `ADVISORY` | No |
| Local trusted-base evaluation (`verify --trusted-base`, ADR-0009) | Contract and project policy resolved from the subject's base revision, so the candidate cannot weaken its own gate; receipt authority `AUTHORITATIVE` **for that local evaluation** | Only together with an independent check poster and branch protection (below) |
| CI-asserted evaluation (`verify --ci`, reference GitHub Action) | The GitHub Actions runner asserts producer context; receipt authority `CI_ASSERTED`. The runner is inside the candidate repository's workflow machinery | Depends on workflow protection; never independent authority |
| App-posted check (`assurectl-app`, ADR-0010) | A self-hosted App outside the repository resolves the base gate, can extract CI OIDC claims, and posts the required check. A qualified independently trusted producer is required for AUTHORITATIVE | ADVISORY live pilot observed (bounded disposable fixture); no qualified live authoritative producer or hosted instance |
| Signed receipt verification (in-toto/DSSE + Ed25519, ADR-0006) | Cryptographic integrity and issuer identity of a receipt against a trusted root. Orthogonal to authority tier: a valid signature proves *who issued this receipt*, not that the evaluation tier was merge-grade | n/a (integrity property) |

Operational fact for *this* repository: branch protection requires the
GitHub Actions checks `Go 1.26.x`, `Go 1.27.x`, and
`Verify with own evidence` (reference action, trusted-base). No App-posted
check is required on this repository, and no continuing live App deployment
is qualified. The disposable pilot above is separate deployment evidence
for its exact revision and configuration only, not this repository.

## Foundation invariant mapping

Status vocabulary: **Implemented + tested** (code and automated tests at
the basis revision), **Implemented, operationally unverified** (code and
tests exist; no live deployment evidence), **Partial**, **Deferred**
(managed scope, by design), **Unsupported**.

| Invariant | ADR / source | Status | Evidence and boundaries |
|---|---|---|---|
| INV-001 Independent authority | ADR-0001, ADR-0010 | Partial | Evaluator never self-approves; App-posted independent check implemented and tested with synthetic GitHub data and observed in a bounded disposable ADVISORY live pilot; no authoritative live deployment is qualified. This repo's gate is CI-asserted reference-action verification under trusted-base resolution |
| INV-002 Immutable subject binding | ADR-0003 | Implemented + tested | Exact Git base/head object IDs, ambiguity rejection, dirty-worktree detection (`internal/gitsubject`); dogfooding verifies exact PR heads in CI |
| INV-003 Trusted intent | ADR-0004, ADR-0009 | Implemented + tested (project layer) | Contract resolved from trusted base; organization/protected-control-plane contract authority is Deferred (managed) |
| INV-004 Trusted policy | ADR-0004, ADR-0009 | Implemented + tested (project layer) | Candidate cannot select a weaker policy; mandatory protocol-baseline layer enforced. Organization policy layer is Deferred (managed) |
| INV-005 Evidence is not prose | ADR-0002 | Implemented + tested | Only typed evidence envelopes count; status files/prose are never inputs to the kernel |
| INV-006 Integrity is not provenance | ADR-0007 | Implemented + tested | Artifact digest plus externally resolved producer identity/context required for non-advisory tiers; digest alone never raises authority |
| INV-007 Freshness first-class | ADR-0002 | Partial | Subject-revision binding and validity windows enforced and tested; replay protection beyond timestamps is Deferred (managed) |
| INV-008 Waivers preserve truth | ADR-0002, ADR-0008 | Implemented + tested | Waiver changes decision to `ACCEPTED_WITH_RISK` only; verdict stays `FAILED`; expired/invalid waivers fail closed |
| INV-009 Protocol invariants non-waivable | ADR-0002 | Implemented + tested | Decision kernel precedence covered by `internal/decision` and `internal/evaluation` tests |
| INV-010 Deterministic evaluation | ADR-0005 | Implemented + tested | Determinism tests in evaluation/evidence/receipt packages; stdlib-only implementation |
| INV-011 Fail closed | ADR-0005 | Implemented + tested | Malformed, ambiguous, stale, untrusted, or unsupported inputs block or reject; never approve |
| INV-012 Claim discipline | ADR-0001 | Implemented + tested | Receipts and docs state evaluated-subject/contract/policy/evidence only; no correctness or production-readiness claim |

## M0 threat-model deferred items, current status

`docs/threat-model/v0.md` is the historical M0 text. Per-item status now:

- Canonical repository identity and exact Git subject resolution — **implemented + tested** (M1).
- Trusted-base policy resolution — **implemented + tested** (M3, ADR-0009); organization policy retrieval — **deferred** (managed).
- Trusted verification-contract authority — **implemented + tested** for trusted-base resolution; protected control plane — **deferred** (managed).
- Evidence path safety, digest validation, freshness — **implemented + tested**; replay rules beyond freshness windows — **partial/deferred**.
- Semantic receipt construction/ingestion incl. duplicate `requirement_id` rejection — **implemented + tested**.
- Authoritative receipt policy provenance (mandatory baseline, layer-compatible sources) — **implemented + tested**.
- Trusted-base marker resolves to the actual base object — **implemented + tested**.
- Cross-array matching (requirements ↔ evidence, failures ↔ waivers) — **implemented + tested**.
- CI/OIDC producer identity and protected workflow provenance — **implemented + tested** with synthetic tokens; live workflow protection is operator configuration.
- Source-pinned GitHub App required checks — **implemented; observed in the bounded ADVISORY live fixture** (no continuing hosted deployment, no App check required on this repository).
- in-toto/DSSE signing — **implemented + tested** (Ed25519, ADR-0006); Sigstore keyless (Fulcio/Rekor) — **deferred** (managed).
- Issuer rotation/revocation — **implemented + tested** (signed roots); retention and audit search — **deferred** (managed).
- TOCTOU protections — **partial**: exact-revision binding and digest verification at evaluation time; full TOCTOU hardening remains open.

## Protocol stability

Protocol and schemas remain **v0 / unstable** (`spec/README.md`). No
compatibility commitment exists for external consumers. Conformance
coverage is structural for four vector categories; see issue #35 for the
claim-reconciliation work. A stable protocol version requires conformance
fixtures exercised against production validators, migration notes, and an
explicit compatibility policy — none of which is claimed yet.

## Evidence required before stronger claims

The following stronger claims need separate, exact-revision evidence and
owner approval; the disposable live observation above does not generalize
to production or other deployments:

- **Production readiness** — supported-version policy, release signing and
  provenance for distributed binaries, operational runbooks exercised in
  anger, and a vulnerability-response track record.
- **Live App enforcement beyond the observed fixture** — a named deployment,
  its branch-protection configuration, and observed App-posted checks gating
  real merges; the disposable record satisfies this only for its own scope.
- **Protocol stability** — the conformance and compatibility work above.
- **Managed scope** (Sigstore keyless signing, organization policy control
  plane, durable retention/audit search, transparency log) — gated on the
  independent adoption pilot in issue #38 before infrastructure investment.

## Maintenance

Update this baseline in the same change that alters a mapped capability.
Do not silently rewrite accepted ADRs or historical milestone evidence;
supersede or annotate them instead.
