# Changelog

All notable changes to AssureCTL are documented here. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project
adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html) for the
CLI/App binaries. The protocol and schemas remain **v0 / unstable**
(`spec/README.md`) independent of CLI versions.

## [Unreleased]

### Changed

- ADR-0011 retains exact-head App provenance, clarifies the ADVISORY
  producer profile, and aligns required checks with completion decisions.
- The self-hosting guide and disposable starter support the independent
  repeat pilot; no new adoption verdict or release is claimed.
- Documented the live GitHub pilot, clarified App-source-pinned required
  checks, and expanded the webhook onboarding, secret handling, transport
  alternatives, troubleshooting and cleanup steps. Independent adoption and
  authoritative producer provenance remain unqualified.
- Check summaries include the receipt reference where one was built;
  producer evidence records the actual tested head and invocation timing.


## [0.1.0] - 2026-12-12

First tagged release. Pre-1.0: APIs and protocol artifacts may still
change; pin consumers to the exact tag or commit. See
`docs/releasing.md` for verification (checksums, Sigstore signature,
SLSA provenance, SBOM).

### Added

- Deterministic, revision-bound evaluator producing signed receipts
  (in-toto statements over DSSE with Ed25519, trusted-root rotation
  and revocation) from contract, policy, and machine-verifiable
  evidence (M0–M4).
- `assurectl verify` for local advisory, CI-asserted, and
  trusted-base authoritative evaluation; `sign-receipt`,
  `verify-receipt`, `sign-root`, and `init` commands, plus the
  `assurectl-app` self-hostable GitHub App posting merge-gating
  checks from outside the repository (ADR-0010) (M1–M3).
- Migration producer scaffolding via `assurectl init` and examples (M5).
- Reference GitHub Action (`action.yml`) retaining receipts even when
  verification blocks a change, with a CI smoke matrix.
- Self-hosted App producer contract: exact `assurectl-evidence`
  artifact, visible failed check while evidence is unavailable, and
  bounded re-evaluation on `workflow_run` completion
  (`examples/app-producer/`).
- CI security scanning (govulncheck, staticcheck, gosec), fuzz
  targets for all untrusted parsers, Windows test job, and a weekly
  bounded fuzz campaign.
- Signed releases: binaries for linux/darwin/windows × amd64/arm64
  (CLI and App), SHA-256 `checksums.txt` signed keylessly via
  Sigstore (GitHub OIDC) with SLSA provenance attestation and an
  SPDX SBOM attached to each GitHub release.

[Unreleased]: https://github.com/kefyusuf/assurectl/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/kefyusuf/assurectl/releases/tag/v0.1.0
