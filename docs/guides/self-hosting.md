# Self-host the AssureCTL GitHub App

Start here to run the reference App against one disposable public repository.
The App receives GitHub webhooks, evaluates head-bound CI evidence against the
base revision's policy and contract, then posts the `assurectl` check. GitHub
branch protection decides whether a merge can proceed.

**Scope:** the example is ADVISORY. The [live GitHub pilot](live-pilot-evidence.md)
verified source-pinned merge enforcement, not independently trusted producer
provenance, unattended production hosting or unaided adoption. Do not install
this evaluation profile on production repositories as an authoritative gate.

## 1. Prerequisites and setup order

- Go 1.26.x or 1.27.x, Git, and access to a GitHub account that can register
  an App and administer a dedicated public repository.
- A fresh AssureCTL checkout at the revision you intend to evaluate: the
  historical `v0.1.0` release does not contain the latest pilot changes.
- One disposable repository containing only synthetic data. Follow
  [create the consumer](independent-pilot.md#1-disposable-consumer) for the
  runnable Go fixture, contract, policy and workflow. Do not use customer code,
  private repositories or the AssureCTL source repository for this exercise.
- For local setup, use a free temporary connection (step 2), or a controlled
  HTTPS endpoint you already operate. GitHub cannot reach your `localhost`.

```text
GitHub webhook (HTTPS) -> endpoint or test relay -> 127.0.0.1:18080/webhook
    | GitHub signs request with webhook secret        | App verifies HMAC
    |                                                  v
    |                                    fetch exact base/head + evidence
    |                                                  |
    +-- GitHub Checks API <-----------------------------+
            |
            v
    main branch protection (expected App source)
```

Order: build -> prepare secrets -> choose endpoint -> register App -> start
App -> install on one synthetic repo -> verify deliveries -> open test PR ->
require its check on `main` -> attempt passing and blocked merges.

From the checkout, build and record the source SHA:

```bash
git rev-parse HEAD
go build -trimpath -o assurectl ./cmd/assurectl
go build -trimpath -o assurectl-app ./cmd/assurectl-app
```

Windows PowerShell:

```powershell
git rev-parse HEAD
go build -trimpath -o assurectl.exe ./cmd/assurectl
go build -trimpath -o assurectl-app.exe ./cmd/assurectl-app
```

Prepare a private directory **outside the clone**, not in a shared/synced
folder; the PEM is the App's API authentication credential, not the webhook
secret. Generate 32 random bytes as a hex webhook secret, written without a
trailing newline. Keep it local and paste the exact value into GitHub only.
Do not put it in CLI arguments, a Git file, an artifact, chat or screenshots.

Linux/macOS/Git Bash (requires OpenSSL):

```bash
umask 077
secret_dir=$(mktemp -d "$HOME/.assurectl-pilot.XXXXXX")
openssl rand -hex 32 | tr -d '\r\n' > "$secret_dir/webhook-secret.txt"
```

Windows PowerShell 7+ (no OpenSSL dependency):

```powershell
$secretDir = Join-Path $HOME ('.assurectl-pilot-' + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $secretDir -ErrorAction Stop | Out-Null
$bytes = [byte[]]::new(32)
[System.Security.Cryptography.RandomNumberGenerator]::Fill($bytes)
$secret = [Convert]::ToHexString($bytes).ToLowerInvariant()
[IO.File]::WriteAllText((Join-Path $secretDir 'webhook-secret.txt'), $secret, [Text.Encoding]::ASCII)
Remove-Variable secret,bytes
```

On Windows, verify that only your account and trusted system administrators
can access the directory (Properties > Security). Open the secret file in a
local editor when entering it into GitHub; never include it in a recording or
shared console. Move the downloaded PEM into this same directory in step 3.

## 2. Choose the webhook connection

| Connection | Webhook URL in GitHub | When to use |
| --- | --- | --- |
| Smee development relay | `https://smee.io/YOUR_CHANNEL` (no `/webhook` suffix) | Documented working fallback in the live pilot; **public synthetic data only** |
| Cloudflare Quick Tunnel | `https://YOUR_HOST.trycloudflare.com/webhook` | Temporary local testing; public HTTPS, no uptime guarantee, hostname changes on restart |
| Your controlled HTTPS reverse proxy | `https://your-controlled-host.example/webhook` | Stable endpoint under your control; requires separately operated host/TLS, not a production qualification |

The local receiver always stays `127.0.0.1:18080/webhook`. If using a different
port, change the App launch, relay/tunnel target and local probes together.
Never open the entire workstation to the internet or disable TLS/HMAC checks.
GitHub requests must reach the endpoint without an interactive sign-in page.

### Option A: Smee (synthetic public pilot only)

[GitHub's own webhook documentation](https://docs.github.com/en/apps/creating-github-apps/registering-a-github-app/using-webhooks-with-github-apps)
explains this development relay. Smee channels are not authenticated; anyone
with the channel URL can view the delivered payloads. Use a new channel only
for the synthetic public fixture. Do not send credentials, private data or
real repository webhooks through it; do not share the channel URL.

1. Open [smee.io](https://smee.io/) and choose **Start a new channel**.
2. Copy the assigned channel URL. In a second terminal with Node.js/npm,
   run the forwarding client. Version `5.0.0` was used in the live pilot;
   this invocation installs it on demand without a global npm install.

Bash:

```bash
read -r -p 'Smee channel URL: ' channel
npm exec --yes --package=smee-client@5.0.0 -- smee --url "$channel" --target http://127.0.0.1:18080/webhook
```

PowerShell:

```powershell
$channel = Read-Host 'Smee channel URL'
npm exec --yes --package=smee-client@5.0.0 -- smee --url $channel --target http://127.0.0.1:18080/webhook
```

Wait for `Connected` and `Forwarding`; leave this terminal running. The
channel URL itself (without `/webhook`) goes into GitHub. The client forwards
original webhook signatures to the App, which still validates them. After the
App starts, expect forwarded `POST .../webhook - 200` for successful events.
An HTTP 200 from Smee alone is not proof that the local App processed it.

### Option B: Cloudflare Quick Tunnel

Install `cloudflared` using the [official instructions](https://developers.cloudflare.com/tunnel/get-started/quick-tunnels/).
In a separate terminal, run and keep it running:

```bash
cloudflared tunnel --url http://127.0.0.1:18080 --no-autoupdate
```

Copy the assigned HTTPS hostname and append `/webhook`. Store it only in the
App settings. Restarting the tunnel changes the hostname: update GitHub's
webhook URL each time. The initial ping may fail before the App starts; verify
and redeliver in step 4. A connected tunnel does **not** guarantee DNS works or
that GitHub can reach the receiver. If DNS or deliveries fail, see step 6.

### Option C: controlled HTTPS endpoint

For real repository data, operate a dedicated endpoint in your own trust
boundary. Terminate TLS with a valid certificate, forward only the intended
`POST /webhook` to the dedicated App listener, preserve the exact body and
`X-Hub-Signature-256`/`X-GitHub-Event` headers, and keep credential files and
other workstation services inaccessible. Configure appropriate network,
logging/redaction, timeout, resource and operator controls. This document
qualifies only the synthetic pilot, not a production reverse-proxy recipe.

## 3. Register the App and start it

Use [GitHub App registration](https://github.com/settings/apps/new) (or GitHub
profile > Settings > Developer settings > GitHub Apps > New GitHub App).
See the [official registration guide](https://docs.github.com/en/apps/creating-github-apps/registering-a-github-app/registering-a-github-app).
For an organization, use its own developer settings and authorized owner.

| Registration field | Value |
| --- | --- |
| App name | Unique name, e.g. `AssureCTL pilot YOUR-NAME` |
| Homepage URL | The synthetic consumer repository URL |
| Callback / setup URLs | Leave empty |
| Request user authorization (OAuth) | Off; no user tokens or Client Secret needed |
| Webhook Active | On |
| Webhook URL | Exact URL from step 2; NOT localhost |
| Webhook secret | Exact generated string from step 1; never the PEM |
| SSL verification | Enabled |
| Where can the App be installed? | Only on this account (private App) |

Under **Repository permissions**, configure only:

| Permission | Access | Why |
| --- | --- | --- |
| Checks | Read and write | Post decision checks |
| Contents | Read | Repository context; public Git checkout is also required |
| Actions | Read | Locate/download CI evidence artifact |
| Pull requests | Read | Resolve PR for completed workflow run |
| Metadata | Read (automatic) | Repository identity |

All other repository, organization and account permissions stay at no access.
Under **Subscribe to events**, select **Pull request** and **Workflow run**.
The latter drives automatic reevaluation after the evidence upload. Create
App. On its settings page copy the **numeric App ID** (not Client ID or
installation ID). Open **Credentials > Key pairs > New key**, or **Generate
a private key** in the older layout, download the PEM and move it to
`app.private-key.pem` inside the private directory from step 1. Restrict it
(e.g. `chmod 600 "$secret_dir/app.private-key.pem"` on Unix). Do not create a
personal access token or use an account-wide App installation for this pilot.

Start the **wired mode** using the same terminal as the secret setup and the
actual App ID. Use the exact local path to the PEM; never paste the PEM value.

Bash:

```bash
read -r -p 'Numeric GitHub App ID: ' app_id
./assurectl-app --app-id "$app_id" --private-key-path "$secret_dir/app.private-key.pem" --webhook-secret-path "$secret_dir/webhook-secret.txt" --api-base-url https://api.github.com --remote-template 'https://github.com/%s.git' --listen '127.0.0.1:18080'
```

Windows PowerShell:

```powershell
$appId = Read-Host 'Numeric GitHub App ID'
.\assurectl-app.exe --app-id $appId --private-key-path (Join-Path $secretDir 'app.private-key.pem') --webhook-secret-path (Join-Path $secretDir 'webhook-secret.txt') --api-base-url https://api.github.com --remote-template 'https://github.com/%s.git' --listen '127.0.0.1:18080'
```

If restarting in a new terminal, restore the actual private directory path
(variable `secret_dir`/`$secretDir`) first. Do not use literal placeholders.
The App normally prints nothing when it starts; keep the terminal running.
`TestSelfHostingGuideDocumentsExecutableWiredCommand` pins the wiring flags.

- **Skeleton mode**: omitting `--api-base-url` leaves the ports unwired and
  PR evaluation fails closed. It is not a GitHub integration test.
- **Wired mode**: explicit API URL, remote template and readable PEM wire
  GitHub adapters. The API URL default is empty, not github.com. The
  ADVISORY producer does not need `--oidc-audience` or a token relay.
- The private key stays on the App host; short-lived App JWTs and installation
  tokens are used for GitHub API requests. Keep the App host trusted.

## 4. Install and verify each layer before enabling protection

**Local receiver:** in another terminal, run:

```bash
curl -i -X POST http://127.0.0.1:18080/webhook
```

PowerShell: use `curl.exe` instead of the `curl` alias. Expected `401 invalid
signature` means the listener is reachable and rejects unsigned requests.
A connection refusal indicates that the process/port is wrong. This probe
alone does not prove GitHub delivery or successful API authentication.
For the direct HTTPS tunnel, make the same unsigned POST to its `/webhook`
URL and expect 401 there too (do not use this probe on the Smee channel).

**Install:** App settings > **Install App** > Install on your account >
**Only select repositories** > choose your one disposable repository >
Install. Reopen the installation settings and verify exactly one selected
repository. A default **All repositories** selection is out of scope.

**Signed delivery:** App settings > **Advanced > Recent Deliveries**. Inspect
the `ping` or installation event and its response. Redeliver a failed *ping*
if the receiver was not running; the App should accept the GitHub-signed
request (`200`). For Smee, also check the client shows local POST 200.
[View deliveries](https://docs.github.com/en/webhooks/testing-and-troubleshooting-webhooks/viewing-webhook-deliveries)
and [redeliver failed events](https://docs.github.com/en/webhooks/testing-and-troubleshooting-webhooks/redelivering-webhooks)
without changing the secret or disabling verification. Do not publish payloads
or signed headers. A successful ping does not establish installation token
exchange or check posting.

**First PR:** ensure the consumer has `.assurectl/contract.json`,
`.assurectl/policy.json` and `.github/workflows/ci.yml` from the fixture on
`main`. The producer tests the PR's exact head and uploads one artifact named
`assurectl-evidence`. Open the passing PR described in
[the pilot protocol](independent-pilot.md#3-evidence-cases). GitHub Actions
should run; the App may initially post a failed evidence-unavailable check.
After the workflow completes, expect `assurectl` success with `APPROVED` and
`ADVISORY`, a change-set digest and receipt SHA-256 in the check summary.
Record the head SHA, check link, receipt reference and time. A GitHub Actions
job being green does not establish a successful App check.

**Branch protection:** once that App check appears, open the synthetic
repository's Settings > Branches > Add branch protection rule (or equivalent
ruleset). Configure:

- Target `main`, require a pull request before merging (zero approvals for
  this single-operator synthetic experiment).
- Require status checks to pass. Add `assurectl` and select the **specific
  App** as expected source, not `Any source` or GitHub Actions.
- Require branches up to date before merging. Disable bypass, including for
  administrators. Do not require the producer CI job as a second gate in this
  experiment: the point is to attribute rejection to the App check itself.
- Keep deletion/force-push protection enabled. Save and verify the actual rule.

See [GitHub protected branch rules](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-protected-branches/about-protected-branches).
Optionally inspect saved configuration with the authenticated GitHub CLI (read
only; replace the example with your test repo):

```bash
gh api repos/OWNER/PILOT_REPO/branches/main/protection --jq '{required_status_checks,enforce_admins,required_pull_request_reviews}'
```

For classic protection, confirm `required_status_checks.checks` contains
`context: assurectl` and the numeric App ID, `strict: true`, and
`enforce_admins.enabled: true`. Never use an admin override. Now exercise the
passing, failing and delayed-evidence cases in the independent pilot protocol.
The expected outcomes are real accepted/rejected merges, not screenshots of
check badges. The [live pilot record](live-pilot-evidence.md) gives concrete
examples and the additional stale-bundle and wrong-source checks.

## 5. What the check claims

The example producer is **ADVISORY**: it does not establish independently
trusted workflow/run/artifact provenance. The candidate can edit its own
workflow or tests. GitHub can enforce the decision posted by the expected App
without proving that the producer is independent. See
[ADR-0011](../adr/0011-app-exact-head-provenance.md); no live AUTHORITATIVE
producer is qualified. A valid OIDC token or push event alone does not qualify
one. Do not request or upload bearer tokens for this example.

When a PR event arrives before evidence, the App posts a failing check with
no receipt. The completed `workflow_run` normally triggers automatic
reevaluation; a later synchronize also reevaluates. Only APPROVED or explicit
ACCEPTED_WITH_RISK maps to success; REJECTED and BLOCKED fail. GitHub treats
neutral/skipped required checks as passing, so never substitute them for a
non-affirmative decision. A receipt digest reference is not retained receipt
JSON or a cryptographically signed App attestation. See the
[producer contract](../../examples/app-producer/README.md).

## 6. Troubleshooting: follow the layers, not guesswork

| Symptom | Diagnose / correct | Confirm |
| --- | --- | --- |
| Local connection refused | App process exited, port differs, or port in use. Inspect startup error; use one process, check file paths and matching port. | Unsigned local POST returns 401. |
| Quick tunnel says connected, public curl DNS error or GitHub 502 | Verify the exact current hostname with `nslookup` and direct HTTPS unsigned POST. Check tunnel still running and target port. Restart once if needed, update GitHub URL. If it still fails, use Option A only for synthetic public data, or Option C. | Latest GitHub signed delivery reaches local App; Smee client confirms POST 200. |
| GitHub 404 | Direct URL must end `/webhook`; Smee channel URL must not. Check local target path and reverse proxy route. | Local 401, then signed 200. |
| GitHub 401 invalid signature | Webhook secret mismatch, BOM/newline, or relay altered body/header. Check exact bytes, configured secret, and unchanged raw payload; restart App after correcting file. Never bypass HMAC. | Redeliver signed ping, local 200. |
| GitHub 500, installation token exchange 401/403 | Check numeric App ID, matching PEM, installation scope, and permissions. Replace/revoke the key via GitHub if needed; restart with correct paths. Do not elevate permissions indiscriminately. | New PR delivery succeeds and correct App posts check. |
| Delivery succeeds but `assurectl` absent | Confirm actual App delivery, wired mode, installation and subscribed Pull request event. On relay, inspect both hop responses. | PR has `assurectl` check from the App. |
| Check says evidence unavailable | CI still running or wrong/missing artifact. Check Actions run for exact head, upload name `assurectl-evidence`, envelope/artifact files at ZIP root. Verify completed Workflow run event is delivered; it should reevaluate automatically. | After CI completion check has a receipt or a real rejection. Keep merge blocked until then. |
| Receipt BLOCKED/INDETERMINATE or stale | Inspect reported revision and contract/policy against base and PR head. The merge SHA is not the head SHA; never recycle a passing artifact from an older revision. | Correct exact-head producer; new assessment, no bypass. |
| Merge reports expected-source mismatch | Verify specific App selected in required-check rule, correct installation, and check on latest head; same-name status from another source cannot satisfy it. | Correct source and ordinary merge result. |

During the live pilot, two quick tunnels registered but DNS/connection failed
and GitHub reported 502. Switching to Smee restored delivery for the synthetic
fixture; a previously failed event was redelivered once for setup recovery.
Later delayed-evidence reevaluation was automatic with no manual replay.
Record such workarounds and time for the independent pilot; never call them
unaided results if extra guidance was required.

## 7. Cleanup and operating limits

After recording redacted evidence, stop the App and temporary relay/tunnel;
uninstall the dedicated App from the synthetic repo and verify zero remaining
installations, disable webhook Active, revoke the temporary credentials or
delete the **test-only** registration if no longer needed. GitHub may forbid
removing the last key; an uninstalled inactive registration has no repository
installation access. Delete local copies of the PEM/secret and remove any
clipboard copies. Archive the synthetic repository after closing test PRs and
saving evidence; do not change the protection of existing repos. Never reuse
or publish the relay URL, secret, raw proof tokens or private evidence.

The App deletes each downloaded evidence bundle after evaluation. Its
worktree cache retains at most 32 revision checkouts in a temporary process
cache directory; active checkouts are not evicted. It does not persist signed
receipts; local CLI signing is separate. Host hardening, durable evidence
retention, service availability and end-to-end trusted workflow provenance
are outside this tested pilot profile. Cross-organization deployment is
untested. See the [current assurance status](../current-assurance-status.md)
and [independent adoption protocol](independent-pilot.md).
