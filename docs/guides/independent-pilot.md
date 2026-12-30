# Independent self-hosted adoption pilot (#71)

**Status: independent repeat prepared, not executed.** The first pilot's decision remains Pivot. The [maintainer-led live GitHub integration result](live-pilot-evidence.md) confirms technical feasibility, not unaided adoption.
This guide and [blank record](independent-pilot-record.md) support a repeat
with a person who did not execute the first pilot. Do not use a guided
maintenance run as independent adoption evidence. Use the existing
[pilot validation plan](../pilot-validation-plan.md) as the decision contract.

## Start the clock

Record UTC guide start **before** setup, operator identifier (a pseudonym
is sufficient), the AssureCTL source SHA and environment. Use a fresh
clone at the nominated candidate revision, and record `git rev-parse HEAD`.
Time continues during owner-only work, installation, waiting and blockers.
Record owner-only start/end and elapsed separately; never subtract them from
the primary wall-clock metric. Record any assistance requested verbatim
in redacted form. An undocumented required workaround is a pilot finding.

## 1. Disposable consumer

Choose a new uniquely named **public, synthetic-only** repository under the
owner's account. Do not reuse the prior archived fixture, a real client
repository or a personal repository with secrets. No paid services.

From the fresh AssureCTL clone, create a separate directory using the
template. Linux/macOS/Git Bash:

```bash
mkdir ../assurectl-pilot-consumer-repeat
cp -R examples/app-producer/pilot-fixture/. ../assurectl-pilot-consumer-repeat/
mkdir -p ../assurectl-pilot-consumer-repeat/.github/workflows
cp examples/app-producer/ci.yml ../assurectl-pilot-consumer-repeat/.github/workflows/ci.yml
cd ../assurectl-pilot-consumer-repeat
go test ./...
git init -b main
git add .
git commit -m "chore: initialize synthetic pilot"
git rev-parse HEAD
```

Windows PowerShell, from the fresh AssureCTL clone:

```powershell
$consumer = Join-Path (Split-Path (Get-Location) -Parent) 'assurectl-pilot-consumer-repeat'
New-Item -ItemType Directory -Path $consumer -ErrorAction Stop
Get-ChildItem -LiteralPath 'examples/app-producer/pilot-fixture' -Force | Copy-Item -Destination $consumer -Recurse
New-Item -ItemType Directory -Path (Join-Path $consumer '.github/workflows')
Copy-Item -LiteralPath 'examples/app-producer/ci.yml' -Destination (Join-Path $consumer '.github/workflows/ci.yml')
Set-Location $consumer
go test ./...
git init -b main
git add .
git commit -m "chore: initialize synthetic pilot"
git rev-parse HEAD
```

Use GitHub to create an empty public repository (no initial README) with a
unique pilot name; push the initial main commit using the repository URL shown
by GitHub. Alternatively, from the consumer directory, with the authenticated
[GitHub CLI](https://cli.github.com/), run the following after confirming the
account and a new, unique name (`OWNER/PILOT_REPO` is a placeholder):

```bash
gh auth status
gh repo view OWNER/PILOT_REPO
gh repo create OWNER/PILOT_REPO --public --source . --remote origin --push
gh repo view OWNER/PILOT_REPO --json url,visibility
git rev-parse HEAD
```

Only run `gh repo create` after confirming the name is available (the view
should report the repository does not exist, not an authentication or network
error). Verify public visibility. If using the web UI, add the exact returned
HTTPS URL as `origin`, then `git push -u origin main`. Set your own Git author
identity if Git asks (use GitHub's privacy-preserving noreply address if
preferred). Record that SHA and consumer link. These instructions create
only the synthetic fixture. If directory/repository already exists, stop
rather than overwriting. No credentials, token or real customer content
should be committed. The template's producer tests the exact head and
uploads no OIDC bearer; no audience variable is required for this
ADVISORY profile.

## 2. Owner-only work and startup

Return to the AssureCTL source checkout (not the separate consumer directory).
Follow the [self-hosting and webhook guide](self-hosting.md) in order: build
from the nominated SHA, prepare the private secret directory, select a webhook
connection, register the test-only App, start it in wired mode, install it
**only** on the disposable repository, and verify the signed delivery.
The guide contains separate PowerShell and Bash commands, permission/event
settings, and a troubleshooting table. If a temporary tunnel fails DNS or
returns 502, use the documented Smee alternative only for the public
synthetic fixture or a controlled endpoint. Record any workaround and time.
Record owner-only time for registration, key/secret files, tunnel and installation separately.
Keep credentials outside the repository; record no private tunnel URLs or
secrets. A tunnel may be needed for GitHub delivery, but use no paid service.
Do not ask the operator to grant broader permissions than the guide.

Confirm both local readiness and actual signed delivery as described in the
guide. Owner may perform account-only steps; the operator must follow only the published docs, not live coaching.
Any extra instruction/help is recorded as assistance. If setup is blocked,
record the first blocker and stop rather than relaxing the gate.

## 3. Evidence cases

Open a passing PR from a new branch with a harmless equivalent change
(e.g. `return b + a` in sum.go). Wait for the App's check and record the
**first useful receipt reference** (receipt SHA-256, change-set digest,
decision and authority) and its time; record first successful check
separately. A failure due to unavailable evidence has no receipt and
does not count. The App does not retain the complete receipt JSON; this
pilot observes the reference and check, not a signed stored attestation.

Once the check has appeared, the owner selects **assurectl** as a required
status check with the specific expected App source on main, require branches
up to date, and disable bypass on this disposable fixture. Do not require
the producer CI job as an extra gate in this experiment: refusal must be
attributable to the App. Record actual rule configuration, then merge the
passing PR without bypass. If it cannot merge, record the outcome.

From updated main, create a failing PR (for example return a - b).
Do not change the contract/policy. Wait for the App check to conclude
failure with FAILED/REJECTED, then attempt an ordinary merge without
admin override (GitHub UI or `gh pr merge --merge`). Record the exact
refusal and check URL. If merge unexpectedly succeeds, record Stop,
do not claim protection was proven. Close the synthetic failing PR
unmerged only if it was blocked.

For the timing case create a new branch from updated main with a passing
change plus an explicit 90-second sleep immediately before the workflow's
artifact upload in the **disposable consumer**. Record this experimental
delay; it changes timing, not the contract or policy. Immediately after
opening the PR, observe a failed evidence-unavailable check and attempt
an ordinary merge while evidence is unavailable (record refusal).
Wait for workflow completion. Confirm automatic re-evaluation (no replay);
record the later passing check/reference. If the intended timing window
is missed, record that case as not observed and repeat on a fresh branch,
not as passed. The producer's independent test job is not a merge gate.

## 4. Report and cleanup

Complete the blank record, including costs, elapsed time, assistance,
first blocker, exact revision, expected-source check rule and all three
observations. Record the operator's unaided explanation of authority.
A green check at ADVISORY is not verified independent producer identity.
Apply the predeclared Proceed/Pivot/Stop criteria without changing them.
Stop the local App and tunnel; the owner revokes/removes disposable App
keys and registration and archives the consumer after saving a redacted
record. Only the operator/owner may publish the pilot verdict. Do not
launch managed infrastructure based on a prepared fixture or local test.
