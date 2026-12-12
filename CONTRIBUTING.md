# Contributing to AssureCTL

AssureCTL is trust-sensitive infrastructure. Small semantic changes can alter merge and release decisions, so contributions must preserve explicit boundaries and leave reviewable evidence.

## Before changing code

1. Read the foundation design, relevant ADRs, and `docs/threat-model/v0.md`.
2. Confirm the change belongs to the current milestone.
3. For behavior changes, write a failing test and observe the expected failure before implementation.
4. Use a topic branch and submit a pull request.

## Required local checks

Run all of the following before requesting review:

```bash
mapfile -d '' files < <(find . -name '*.go' -type f -not -path './vendor/*' -print0)
test -z "$(gofmt -l "${files[@]}")"
go vet ./...
go test -race ./...
go build -trimpath -o /tmp/assurectl ./cmd/assurectl
```

## Architectural changes

Add or supersede an ADR when a change affects:

- protocol semantics or stable terminology;
- trust boundaries or authority tiers;
- subject, policy, contract, evidence, waiver, verdict, decision, or receipt models;
- schema compatibility;
- public package or CLI behavior;
- signing or attestation direction.

Accepted ADRs are not silently rewritten. Mark the previous ADR as superseded and link the replacement.

## Fuzzing

Byte-level fuzz targets cover the untrusted-input parsers:

| Target | Package | Input |
|---|---|---|
| `FuzzDecode` | `internal/strictjson` | raw bytes into the strict decoder |
| `FuzzDecodeEnvelope` | `internal/evidence` | evidence envelope documents |
| `FuzzParseEnvelope` / `FuzzParseTrustedRoot` / `FuzzParseSignedRoot` | `internal/attestation` | DSSE envelope, trusted-root and signed-root documents |
| `FuzzDecodePullRequestEvent` / `FuzzDecodeWorkflowRunEvent` | `internal/appserver` | webhook transport bodies |

PR CI runs each target for 10s (Security scan job). A weekly
scheduled campaign (`.github/workflows/fuzz-nightly.yml`) runs each
for 5 minutes. OSS-Fuzz enrollment is deferred until the first
tagged release (#61); the scheduled campaign is the interim
continuous coverage (#63).

Run one locally:

```bash
go test -run '^$' -fuzz '^FuzzDecode$' -fuzztime=30s ./internal/strictjson/
```

Triage a finding: the fuzzer writes the failing input under
`testdata/fuzz/<TargetName>/` in the package directory (the nightly
workflow also uploads it as an artifact). Reproduce with
`go test -run '^Fuzz<Target>$' ./internal/<pkg>/` (seed corpus runs as
unit tests), fix the parser, and keep the corpus file as the
regression seed in the same change. Never weaken a parser's
fail-closed behavior to make a corpus input pass.

## Dependency policy

M0 uses only the Go standard library. A new dependency requires written justification covering necessity, maintenance, license, supply-chain risk, and why a small internal implementation is not appropriate.

## Review discipline

A passing test suite is necessary but not sufficient. Reviewers also check scope, claims, decision-table semantics, failure behavior, policy weakening, and trust-boundary changes.
