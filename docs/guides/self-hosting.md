# Self-Hosting the AssureCTL App

This runbook walks through running your own instance of the reference GitHub App (`assurectl-app`) so that merge-gating checks are posted from outside your repositories (ADR-0010). It claims nothing the code does not implement: the App resolves the gate documents from the base revision, ingests CI-produced evidence, and posts a check whose conclusion derives from the receipt — nothing more.

## 1. Prerequisites

- Go 1.26.x or 1.27.x (the `go.mod` floor and the CI matrix) and `git` in `PATH` (worktree fetching shells out to `git`);
- a GitHub App registration (step 2);
- repositories whose CI produces an artifact named exactly `assurectl-evidence` containing the evidence bundle contents at the zip root (no bearer token in the ADVISORY example). Use the runnable [producer example](../../examples/app-producer/README.md); the reference action uploads a receipt, and this repository's matrix workflow uses suffixed names.

## 2. Register the App

1. GitHub → Settings → Developer settings → GitHub Apps → **New GitHub App**;
2. set the webhook URL to your `assurectl-app` endpoint (`https://your-host/webhook`) and a webhook secret. For a disposable local App, a free quick tunnel to `http://127.0.0.1:18080` is sufficient. If you expose the App through a quick tunnel (cloudflared/ngrok free), the hostname **changes on every tunnel restart** — update this URL after each restart or deliveries go to a dead address (pilot finding, #38);
3. grant **Repository permissions**: `checks: read & write`, `contents: read`, `actions: read`, `pull_requests: read` (the last resolves the pull request behind a completed workflow run);
4. subscribe to **Pull request** and **workflow_run** events (workflow_run drives bounded re-evaluation when evidence was not yet available);
5. note the **App ID** and download the **private key** (PEM);
6. the optional OIDC audience is irrelevant to the ADVISORY example; no token is requested.

## 3. Build and run the App

Build both binaries from the revision you are qualifying. For an independent
pilot record the exact checked-out SHA before building; do not silently
checkout an older revision from a historical example.
`TestSelfHostingGuideDocumentsExecutableWiredCommand` pins the documented
flag wiring to the binary (local test, not live GitHub acceptance).

```bash
git clone https://github.com/kefyusuf/assurectl.git
cd assurectl
git rev-parse HEAD
go build -trimpath -o assurectl ./cmd/assurectl
go build -trimpath -o assurectl-app ./cmd/assurectl-app
```

Windows PowerShell: use the same commands with output names
`assurectl.exe` and `assurectl-app.exe`. Launch with `.\assurectl-app.exe`
and absolute paths to private key and webhook secret files stored outside
the clone. For the disposable ADVISORY pilot omit `--oidc-audience` (the
default is the numeric App ID); no token-relay setup is needed.

Prepare the secret files first (the App exits immediately if either is missing):

1. Save the downloaded private key as `/secure/app.private-key.pem` (the download's filename differs; rename it or adjust `--private-key-path` to match `dir` output);
2. write the webhook secret from step 2 to `/secure/webhook-secret.txt` containing **only** the secret — no trailing newline (e.g. PowerShell `Set-Content -NoNewline`, or `printf %s "$SECRET" > file`). A trailing newline makes every GitHub delivery fail signature verification.

Replace every `<...>` placeholder below with your real values before running — do not paste them literally (pilot finding: PowerShell rejects `<` outright). A single-line form avoids continuation-line mistakes:

```bash
./assurectl-app --app-id 123456 --private-key-path /secure/app.private-key.pem --webhook-secret-path /secure/webhook-secret.txt --api-base-url https://api.github.com --remote-template 'https://github.com/%s.git' --listen '127.0.0.1:18080'
```

Run the App in wired mode (the mode that posts merge-gating checks):

```bash
./assurectl-app \
  --app-id 123456 \
  --private-key-path /secure/app.private-key.pem \
  --webhook-secret-path /secure/webhook-secret.txt \
  --api-base-url https://api.github.com \
  --remote-template 'https://github.com/%s.git' \
  --listen '127.0.0.1:18080'
```

The two modes are explicit, and the flag default decides which one you get:

- **Skeleton mode** — `--api-base-url` omitted or empty. The CLI default for `--api-base-url` is **empty**, not `https://api.github.com`. No adapters are wired: webhooks are signature-verified, but `pull_request` evaluation fails closed (`app: ports are not wired`). Use this mode only to verify that the webhook secret and endpoint are reachable.
- **Wired mode** — `--api-base-url` set (for github.com, pass `https://api.github.com` explicitly; there is no default) and `--remote-template` set. The process exits at startup if the private key is unreadable or the remote template is missing. Wired mode is not decided by the private key alone: without `--api-base-url` the key file is not even read.

Other notes:

- Secrets are read from files and never logged; worktree fetches use the configured `--remote-template` only — webhook payloads never name a remote.
- The private key never leaves the process; the App JWT lives for ten minutes and installation tokens are cached until near expiry.

### Readiness and acceptance

Local wiring acceptance (no GitHub installation involved):

1. Run `curl -i -X POST http://127.0.0.1:18080/webhook` (Windows: `curl.exe`). An unsigned or incorrectly signed `POST` returns `401 invalid signature` — the listener is up and the webhook secret was loaded.
2. A correctly HMAC-signed `ping` event (`X-GitHub-Event: ping`) returns `200` — the signature-verification path works.

The App prints nothing on successful startup (pilot finding: silence is indistinguishable from a hang) — the probes above are how you confirm it is up; starting a second instance fails with `bind: address already in use`, which proves the first is running.

Neither probe distinguishes skeleton from wired mode; the mode is determined by the flags you passed and successful startup. Troubleshooting the pilot's actual failure (Recent Deliveries → `500 evaluate: ... installation token exchange failed with status 401`): the App ID / private key pair does not match the registered App — generate a replacement private key in the App settings, revoke the old key if it is no longer needed, save the new key to the path above, and restart the App. Actual GitHub installation acceptance is separate: install the App (steps 2 and 4), open a pull request in a repository whose CI produces the evidence bundle, and confirm an `assurectl` check run posted by the App installation appears. Passing the local probes does not prove installation permissions.

## 4. Install and gate

1. Install the App on the target repositories;
2. In the disposable repository's branch protection, make `assurectl` required and select the expected GitHub App source. Require branches to be up to date and disable bypass. Verify an ordinary merge attempt is refused on a failed check; the name alone does not identify the source.
3. keep the repository's own workflow verification (the reference action) as developer feedback; the App's check is the merge authority.

## 5. What the check claims

Timing: evidence exists only after the producer workflow uploads it. If a
pull request event arrives first, the App posts a visible **failed** check
(“evidence unavailable”) — never a silent pass, never an absent check.
When the producer workflow run completes, the App receives a
`workflow_run` event, resolves the associated pull request, and
re-evaluates automatically; a later `synchronize` also re-evaluates. See
[`examples/app-producer/README.md`](../../examples/app-producer/README.md)
for the producer contract and timing in detail.

- `ADVISORY`: the bundled pull-request producer does not establish independently
  trusted workflow provenance. The App check can enforce the evaluated receipt's
  decision in a disposable pilot, but that is not authoritative provenance.
- `AUTHORITATIVE`: would require a qualified independently controlled producer
  with exact repository/head and workflow/run/artifact bindings. A normal PR OIDC
  token identifies the merge commit rather than the head; a push event alone is
  not sufficient. [ADR-0011](../adr/0011-app-exact-head-provenance.md) preserves
  the fail-closed boundary. No live authoritative producer is qualified.
- Only APPROVED or explicit ACCEPTED_WITH_RISK maps to a successful merge
  check. REJECTED or BLOCKED maps to failure; an unavailable-evidence check
  has no receipt. GitHub treats neutral as passing for required checks, so
  the App does not emit neutral for non-affirmative decisions.
- The check summary includes the receipt SHA-256, change-set digest and
  authority when a receipt exists. This is a reference, not retained receipt
  contents or cryptographic attestation.

## 6. Known limits

- Temporary files: each evaluation's evidence bundle is deleted when the evaluation finishes (success, failure, or cancellation); nothing is retained. The worktree cache retains at most 32 revision checkouts, evicting least-recently published entries that no evaluation is using; entries in use by a running evaluation are never evicted. The cache lives in a per-process temporary directory — operating-system temp cleanup reclaims it after exit;
- Freshness windows and revision checks are implemented by the evaluator; end-to-end token/run/artifact replay and durable receipt/evidence retention remain unqualified/deferred. CLI receipt signing exists (M4, ADR-0006), but the App does not sign its check runs; the check payload carries a receipt digest reference only;
- the App trusts the machine it runs on: host hardening and secret management are your operational responsibility;
- one App installation per organization is the tested shape; cross-org trust is untested.

For the bounded repeat experiment follow [the independent pilot protocol](independent-pilot.md).
