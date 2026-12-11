# Agent Instructions

These rules apply to coding agents and other automated contributors working in this repository.

## Required reading

Before editing, read:

1. `docs/superpowers/specs/2026-09-02-assurectl-foundation-design.md`;
2. the implementation plan for the active milestone;
3. relevant files in `docs/adr/`;
4. `docs/threat-model/v0.md`;
5. `CONTRIBUTING.md`.

Accepted ADRs and the consolidated foundation design take precedence over conflicting examples in older plans or historical amendments. Verification commands in `CONTRIBUTING.md` supersede older plan snippets.

## Non-negotiable rules

- Do not claim completion without fresh command output from the full relevant verification set.
- Write a failing test before production code for behavior changes and confirm it fails for the intended reason.
- Do not weaken, delete, skip, or relabel tests, policy, evidence requirements, or security checks merely to obtain a passing result.
- Keep LLM analysis advisory. Authoritative domain decisions must remain deterministic.
- Preserve the separation between evidence state, observed outcome, finding, verification verdict, waiver, and completion decision.
- A waiver is risk acceptance; it never turns failed or indeterminate verification into passing verification.
- Do not allow a candidate change to select a weaker policy for evaluating itself.
- Do not add secrets, credentials, private evidence contents, customer data, or production keys.
- Do not fetch arbitrary network resources from the core evaluator.
- Do not add custom cryptography or a self-rooted trust model.
- Stop and surface ambiguity instead of inventing a security-sensitive assumption.

## Scope control

M0–M5 are complete. The active work boundary is post-M5 maintenance: bug fixes, verification coverage, documentation/status reconciliation, and security/quality hardening within the implemented system. Current capability claims are governed by `docs/current-assurance-status.md` (owner-approved baseline); older milestone documents are historical and do not override it or the ADRs.

Managed-scope work — Sigstore keyless signing, organization policy control planes, durable evidence retention/audit search, transparency logs, hosted App service, billing — is **not** in scope until the independent adoption pilot gate (issue #38) is approved by the repository owner (decision owner for scope and for capability-claim changes). Do not add SaaS features, an LLM judge, arbitrary command execution, or new cryptographic primitives under maintenance work.

Before claiming production readiness, live App enforcement, or protocol stability, produce the separate exact-revision evidence listed in `docs/current-assurance-status.md`.

## Required handoff

Report:

- files changed;
- decisions affected;
- commands run with exit status;
- known limitations;
- any unverified claim or unavailable environment.
