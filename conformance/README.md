# AssureCTL Conformance Vectors v0

**Claim boundary (read first).** Passing this suite demonstrates
*structural* agreement for four protocol surfaces: documents carry the
required fields, schema identifiers, and enum values, and deliberately
corrupted documents are rejected by the harness validators. It does
**not** demonstrate full protocol conformance. Semantic acceptance
(subject binding, digest verification, freshness, decision-kernel
derivation, authority resolution) is defined by the production loaders
and kernel and is covered by their package tests; a downstream
implementer must implement those semantics from `docs/protocol/v0.md`
and the ADRs — JSON Schema shape alone is never AssureCTL acceptance.

This narrows the M4 design's downstream-conformance claim (issue #35)
without rewriting its historical record. Where
`docs/superpowers/specs/2026-11-11-m4-conformance-design.md` and this
file conflict, this file governs the current claim.

## Vector format (v0)

One JSON file per case, in a directory per surface. Wrapper:

```json
{
  "description": "human-readable case summary",
  "expect": "accept | reject",
  "document": { ... the protocol document under test ... }
}
```

`expect: accept` means the harness validator for that surface must
accept the document; `expect: reject` means it must reject it
(fail-closed). Directories and their schema counterparts:

| Directory | Surface | Schema |
|---|---|---|
| `evidence-envelope/` | Evidence envelope | `schemas/evidence-envelope.v0.schema.json` |
| `receipt/` | Receipt | `schemas/receipt.v0.schema.json` |
| `trusted-root/` | Trusted-root payload | (attestation payload; no standalone schema file) |
| `check-payload/` | App check payload | `schemas/check-payload.v0.schema.json` |

Breaking changes to this format or corpus require a new versioned
directory; v0 remains tied to the v0 schema identifiers.

## Coverage matrix

Validation classes: **structural** (single-document shape via the
harness in `internal/conformance`), **semantic** (production loaders /
kernel against context), **cryptographic** (signature verification),
**context-dependent** (meaningful only with subject, artifact bytes,
base revision, or evaluation instant supplied).

| Surface | Vectors | Class in this suite | Production semantic path (tested elsewhere) | Known gaps |
|---|---|---|---|---|
| Evidence envelope | 5 (1 accept, 4 reject) | Structural | `internal/evidence` (`LoadLocal`: subject binding, artifact digest, path safety); freshness in `internal/evaluation` against policy `max_age_seconds` | Semantic cases (digest mismatch, stale revision) are context-dependent and cannot be expressed as a bare document; covered by loader/evaluation tests, not vectors |
| Receipt | 3 (1 accept, 2 reject) | Structural | `internal/receipt` build validation + `internal/decision` kernel derivation; semantic constraints also exercised in `schemas/*_test.go` | No exported raw-document receipt parser exists, so vectors cannot run a production ingestion path; cross-array referential checks are builder/kernel semantics |
| Trusted root | 4 (2 accept, 2 reject) | Structural + production-parser cross-check | `attestation.ParseTrustedRoot` (accept vectors and the zero-version reject vector are cross-checked in `suite_test.go`); key resolution/time validity at `ResolveIssuerKey` use time | The missing-validity reject vector fails only structurally; production accepts the shape and fails later at resolution. Signature/rotation verification is cryptographic (below) |
| Check payload | 4 (2 accept, 2 reject) | Structural | `internal/appserver` pipeline `buildCheckPayload` derives conclusions from receipts (tested end-to-end in pipeline tests) | No standalone payload parser exists in production; the App only marshals payloads it built itself |
| Policy | 0 | — none — | `internal/policy` loaders (workspace / trusted-base), strict JSON | **Gap recorded (#35):** no vectors. Loader tests cover semantic cases in Go only |
| Verification contract | 0 | — none — | `internal/contract` loaders (workspace / trusted-base) | **Gap recorded (#35):** no vectors |
| Waiver record | 0 | — none — | `internal/waiver` loading + `internal/evaluation` waiver semantics | **Gap recorded (#35):** no vectors |
| Signing / rotation protocol | deterministic fixtures in `examples/signed/` | Cryptographic | `attestation.SignEnvelope`/`VerifyEnvelope`/`AcceptSignedRoot`; fixed-key committed attestation, root, and rotation chain verified in `examples/signed/*_test.go` | Sigstore keyless signing is deferred (managed scope) and has no vectors |

## Non-vacuity

`TestHarnessValidatorsRejectDeliberateMutations` mutates every accepted
vector field-by-field (missing fields, wrong enums, wrong schema
versions, empty digests) and requires rejection per surface, so a green
suite cannot rest on validators that accept everything.

## Related documents

- Historical design: `docs/superpowers/specs/2026-11-11-m4-conformance-design.md`
- Protocol semantics: `docs/protocol/v0.md`
- Current capability status: `docs/current-assurance-status.md`
