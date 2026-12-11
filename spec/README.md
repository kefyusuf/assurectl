# AssureCTL Protocol Artifacts

The files in `schemas/` and `examples/` are **unstable v0 drafts**. They make domain discussions concrete but are not yet a compatibility commitment.

## Versioning rules

- CLI versions and protocol/schema versions evolve independently.
- Schema identifiers are repository-controlled until a project domain is formally acquired and governed.
- A stable protocol version requires conformance fixtures, migration notes, canonicalization rules, and an explicit compatibility policy.
- Breaking changes after external consumers exist require a new schema identifier.
- Receipts can be signed as in-toto statements over DSSE with Ed25519 and verified against a trusted root (M4, ADR-0006; `examples/signed/`). A valid signature proves receipt integrity and issuer identity only; it does not raise the evaluation's authority tier, and v0 examples carry no authoritative claim by themselves.
- Sigstore keyless signing and transparency logs are deferred (managed scope).

## Current artifacts

- `schemas/policy.v0.schema.json`
- `schemas/verification-contract.v0.schema.json`
- `schemas/evidence-envelope.v0.schema.json`
- `schemas/receipt.v0.schema.json`
- `schemas/waiver-record.v0.schema.json`
- `schemas/check-payload.v0.schema.json`
- `examples/basic/`, `examples/ci/`, `examples/migration/`, `examples/signed/`
- `conformance/` — structural test vectors for four categories (evidence envelope, receipt, trusted root, check payload); see issue #35 for the conformance claim boundary

Current capability status is governed by [`docs/current-assurance-status.md`](../docs/current-assurance-status.md).

The syntax tests confirm valid JSON and required root metadata. They are not a complete JSON Schema implementation and must not be described as full schema validation.
