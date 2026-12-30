# Disposable AssureCTL pilot fixture

Synthetic Go module only; no services, external data or customer credentials.
Follow the parent repository's independent pilot guide. Copy the canonical
producer workflow from examples/app-producer/ci.yml to .github/workflows/ci.yml
in the disposable consumer. Keep the policy and contract on main unchanged
during the experiment. Do not use any existing production repository.

Run `go test ./...` locally. A passing change may return `b + a` instead
of `a + b`; a synthetic failing change may return `a - b`, which must fail
the test. These are only experiment controls, not real application changes.
