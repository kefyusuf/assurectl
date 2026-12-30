# Live GitHub integration evidence (2026-12-30)

**Maintainer-led technical test, not the independent operator trial.**
The test built `assurectl-app` from exact source revision
[`bcf54e29eed33a342b24f9ac0a43158f43da5c0d`](https://github.com/kefyusuf/assurectl/commit/bcf54e29eed33a342b24f9ac0a43158f43da5c0d)
and ran it on Windows with Go 1.27.1 against the fresh, synthetic, public
[consumer repository](https://github.com/kefyusuf/assurectl-live-pilot-20261230).
GitHub Actions ran the actual producer. The test App ID was `6464948`, installed
only on that repository. `main` required `assurectl` from that App ID,
up-to-date branches (`strict: true`), admin enforcement and a PR (zero
approvals); the producer job was not an additional required check. Each
ordinary merge attempt supplied the exact head SHA; no override was used.

| Case | Actual GitHub observation | Evidence |
| --- | --- | --- |
| Passing | APPROVED/ADVISORY; merge accepted | [PR 1](https://github.com/kefyusuf/assurectl-live-pilot-20261230/pull/1), merge `b2b6b2eb1f4ae2164d24d7372c375bb636b72efe` |
| Failing | FAILED/REJECTED/ADVISORY; HTTP 405, unmerged | [PR 2](https://github.com/kefyusuf/assurectl-live-pilot-20261230/pull/2), [App check](https://github.com/kefyusuf/assurectl-live-pilot-20261230/runs/163230460403) |
| Missing evidence | Failure, no receipt; HTTP 405 | [PR 3](https://github.com/kefyusuf/assurectl-live-pilot-20261230/pull/3), [initial check](https://github.com/kefyusuf/assurectl-live-pilot-20261230/runs/163230322941) |
| Delayed evidence | After deliberate 90-second upload delay, automatic reevaluation produced APPROVED/ADVISORY; merge accepted | [later check](https://github.com/kefyusuf/assurectl-live-pilot-20261230/runs/163231355853), merge `eb1bf13db599ce801deef75f765a1956d8e41406` |
| Prior bundle on distinct head | Original bundle file hashes matched; INDETERMINATE/BLOCKED/ADVISORY; HTTP 405, unmerged | [PR 4](https://github.com/kefyusuf/assurectl-live-pilot-20261230/pull/4), [App check](https://github.com/kefyusuf/assurectl-live-pilot-20261230/runs/163230819382) |
| Wrong source | Same-name successful status from non-App source, no App check; HTTP 405, expected App mismatch, unmerged | [PR 5](https://github.com/kefyusuf/assurectl-live-pilot-20261230/pull/5) |

Overall: six observed scenarios, two real accepted merges and four refused
attempts across five PRs. [Issue #71 evidence comment](https://github.com/kefyusuf/assurectl/issues/71#issuecomment-8219407234)
records the observed results, scope and cleanup. App check summaries retain
receipt SHA-256 and change-set digest references when a receipt existed.
They are references, not signed or durably retained App-issued attestations.

## Observed onboarding friction

Two Cloudflare Quick Tunnels registered but their temporary hostnames failed
DNS/connection, and initial GitHub deliveries were rejected with 502. The
receiver itself correctly returned 401 to an unsigned local request. A
[GitHub-documented Smee development relay](https://docs.github.com/en/apps/creating-github-apps/registering-a-github-app/using-webhooks-with-github-apps)
(`smee-client` 5.0.0) restored delivery for this synthetic public repository,
with TLS verification and App HMAC validation preserved. One initial failed
completed-workflow event was redelivered after endpoint recovery; later
failure/delayed cases were independently processed by automatic workflow-run
events (no manual replay). The relay was intentionally stopped before the
wrong-source case to isolate the required check source. The unnecessary
wrong-source producer run was canceled. No paid service was purchased.

## Cleanup and limits

The dedicated App installation was removed, zero installations verified,
webhook disabled and local App, tunnels and relay stopped. The local private
key and webhook secret copies were removed. GitHub does not permit deletion
of its sole key without replacement; the inactive private registration was
retained for check provenance, with no repository installation. The disposable
repository was archived with zero open PRs. No existing repository protection
or source code changed during the pilot.

This evidence is scoped to the exact build, fixture and configuration above.
The example uses ADVISORY evidence, not a qualified AUTHORITATIVE producer.
No hosted deployment, production readiness or independent operator adoption
was established. The previous Pivot decision remains; [#71](https://github.com/kefyusuf/assurectl/issues/71)
stays open for a separate unaided operator using the
[repeat pilot protocol](independent-pilot.md) and its unchanged 60-minute target.
