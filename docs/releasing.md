# Releasing AssureCTL

## Versioning

- CLI/App binaries follow [Semantic Versioning](https://semver.org/)
  (tags `vX.Y.Z`). The project is pre-1.0: minor bumps may break
  interfaces; every break is called out in `CHANGELOG.md`.
- Protocol schemas are **v0 and unstable** (`spec/README.md`) and evolve
  independently of CLI versions. After external consumers exist,
  breaking schema changes require a new schema identifier.
- v0.x releases are published as GitHub **pre-releases** until a 1.0
  decision is recorded.

## Creating a release

1. Update `CHANGELOG.md`: move the `[Unreleased]` content into a new
   `[X.Y.Z] - YYYY-MM-DD` section (Keep a Changelog format).
2. Merge to `main`; confirm CI is green (including Security scan and
   the dogfooding verify job).
3. Tag and push: `git tag vX.Y.Z && git push origin vX.Y.Z`.
   Pushing the tag runs `.github/workflows/release.yml`, which:
   - builds `assurectl` and `assurectl-app` for linux/darwin/windows ×
     amd64/arm64 via GoReleaser (`.goreleaser.yaml`), raw binaries
     named e.g. `assurectl_linux_arm64`;
   - publishes a GitHub release with all binaries plus
     `checksums.txt` (SHA-256, one line per binary);
   - generates `sbom.spdx.json` (anchore/sbom-action) and attaches it;
   - attests `checksums.txt` with SLSA provenance
     (`actions/attest-build-provenance`);
   - signs `checksums.txt` **keylessly** with Sigstore cosign via
     GitHub OIDC (no long-lived signing keys exist) and attaches
     `checksums.txt.bundle`.
4. Verify the published release (next section) before announcing it.

## Verifying a release (consumers)

Download the binary for your platform, `checksums.txt`, and
`checksums.txt.bundle` from the GitHub release, then:

```bash
# 1. Signature + transparency log (keyless, GitHub Actions identity)
cosign verify-blob \
  --bundle checksums.txt.bundle \
  --certificate-identity-regexp 'https://github.com/kefyusuf/assurectl/.github/workflows/release.yml@refs/tags/v.*' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  checksums.txt

# 2. Binary integrity against the signed checksums
sha256sum --check --ignore-missing checksums.txt   # or: grep <binary> checksums.txt | sha256sum -c -

# 3. Build provenance. The attestation subject is checksums.txt (which
#    lists your binary's digest), so verify that file; the binary is
#    covered via its digest line. Also shown in the GitHub UI's
#    attestation panel on the release.
gh attestation verify checksums.txt --repo kefyusuf/assurectl \
  --signer-workflow kefyusuf/assurectl/.github/workflows/release.yml
```

The chain of trust is: provenance attests the *checksums file* as built
by the tagged workflow run; the keyless signature covers the same file;
your binary's digest must match its line in that file. `sbom.spdx.json`
lists the (stdlib-only) build inputs for audit.

## Reference Action pinning

`action.yml` installs the CLI with `go install ...@vX.Y.Z` (module
version tag). Bump it deliberately in the release commit that cuts the
tag, or in the immediately following change; CI fails if the pin stops
being an ancestor of HEAD (`Security scan` job ancestry step).
