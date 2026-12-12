# Security Policy

## Supported versions

AssureCTL is pre-1.0 software (`docs/releasing.md`).

| Version | Supported |
|---|---|
| Latest `v0.x.y` tag | Yes (security fixes) |
| `main` | Yes (fixes land here first) |
| Older `v0.x.y` tags | No — upgrade to the latest release |

No release is designated production-ready. Tagged releases are signed
keylessly (Sigstore) with SLSA provenance; verify before trusting a
binary (`docs/releasing.md`).

## Reporting a vulnerability

Do not publish undisclosed vulnerabilities, exploit details, credentials, private evidence, or sensitive repository data in a public issue.

Use GitHub private vulnerability reporting for this repository:
<https://github.com/kefyusuf/assurectl/security/advisories/new>
("Report a vulnerability" on the Security tab). Private reporting is
enabled for this repository (verified via
`GET /repos/kefyusuf/assurectl/private-vulnerability-reporting` →
`{"enabled":true}`); reports there are visible only to the maintainer
and authorized collaborators until published as advisories.

A useful private report includes:

- the affected commit or version;
- the relevant trust boundary or protocol component;
- reproduction steps with synthetic data;
- the impact on subject binding, policy integrity, producer identity, evidence integrity, waiver authorization, decision integrity, or receipt integrity;
- any known mitigations.

## Scope notes

The project does not treat an agent summary, status file, self-generated key, or self-authored evidence assertion as authoritative. Reports showing a path from an untrusted worker to an authoritative completion decision are especially important.
