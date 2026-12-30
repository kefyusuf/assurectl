package appserver

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/kefyusuf/assurectl/internal/contract"
	"github.com/kefyusuf/assurectl/internal/domain"
	"github.com/kefyusuf/assurectl/internal/evaluation"
	"github.com/kefyusuf/assurectl/internal/evidence"
	"github.com/kefyusuf/assurectl/internal/gitsubject"
	"github.com/kefyusuf/assurectl/internal/policy"
	"github.com/kefyusuf/assurectl/internal/receipt"
)

// EvaluatePullRequest composes the exact evaluator pipeline that the CLI
// uses - resolve, load the base gate, ingest evidence, evaluate, build the
// receipt - over the injected ports (ADR-0010: the App reuses the evaluator
// as a library). The producer context caps the authority tier: a validated
// CI token earns AUTHORITATIVE; anything else stays advisory (ADR-0010's
// failure posture).
func EvaluatePullRequest(ctx context.Context, event PullRequestEvent, deps Dependencies) (Outcome, error) {
	if deps.WorktreeSource == nil || deps.EvidenceSource == nil || deps.CheckPoster == nil {
		return Outcome{}, fmt.Errorf("app: ports are not wired (ADR-0010: real adapters arrive in a later slice)")
	}
	now := deps.Now
	if now == nil {
		now = func() time.Time { return time.Now().UTC().Truncate(time.Second) }
	}
	evaluatedAt := now()

	worktree, err := deps.WorktreeSource.Worktree(ctx, event.InstallationID, event.Repository, event.HeadSHA)
	if err != nil {
		return Outcome{}, fmt.Errorf("app: materialize worktree: %w", err)
	}
	// Ownership (#46): the worktree cache entry is shared and
	// reference-counted by gitsubject; this evaluation holds one
	// reference until it returns. ReleaseWorktree is a no-op for
	// sources that do not hand out cache entries (test fixtures).
	defer gitsubject.ReleaseWorktree(worktree)

	resolution, err := gitsubject.Resolve(ctx, worktree, gitsubject.Options{
		BaseRef: event.BaseSHA,
		HeadRef: event.HeadSHA,
	})
	if err != nil {
		return Outcome{}, fmt.Errorf("app: resolve subject: %w", err)
	}

	bundle, ciToken, err := deps.EvidenceSource.EvidenceBundle(ctx, event.InstallationID, event.Repository, event.PRNumber, event.HeadSHA)
	if err != nil && errors.Is(err, ErrEvidenceUnavailable) {
		// The producer workflow has not uploaded its evidence artifact
		// yet (the common race: the pull request event arrives before
		// CI finishes). Post a visible failed check instead of failing
		// the delivery silently; re-evaluation happens when the
		// workflow run completes (workflow_run event) or on the next
		// pull request synchronize. Transport/auth failures still
		// error out below — only genuine unavailability gets a check.
		payload := evidenceUnavailablePayload()
		if postErr := deps.CheckPoster.PostCheck(ctx, event.InstallationID, event.Repository, event.PRNumber, event.HeadSHA, payload); postErr != nil {
			return Outcome{}, fmt.Errorf("app: post check: %w", postErr)
		}
		return Outcome{Payload: payload}, nil
	}
	if err != nil {
		return Outcome{}, fmt.Errorf("app: materialize evidence: %w", err)
	}
	// Ownership (#46): the evidence bundle is transient per-evaluation
	// state created by the EvidenceSource for this evaluation only.
	// The pipeline deletes it on every exit path — success, failure,
	// and cancellation (deferred removal runs when ctx is cancelled
	// and the in-flight call returns). It never touches the shared
	// worktree cache or any other evaluation's bundle (each bundle
	// directory is uniquely created by the source).
	defer func() { _ = os.RemoveAll(bundle) }()
	evidenceLoaded, err := evidence.LoadLocal(bundle, resolution.Subject)
	if err != nil {
		return Outcome{}, fmt.Errorf("app: %w", err)
	}

	// A validated producer context is earned, never assumed: the token must
	// bind the exact repository and head revision (ADR-0010 section 4).
	authority := domain.AuthorityAdvisory
	if ciToken != "" && deps.TokenValidator != nil {
		claims, validateErr := deps.TokenValidator.Validate(ctx, ciToken, ExpectedClaims{
			Repository: resolution.Subject.RepositoryURI,
			SHA:        event.HeadSHA,
		})
		if validateErr == nil && claims.SHA == event.HeadSHA && claims.Repository == resolution.Subject.RepositoryURI {
			authority = domain.AuthorityAuthoritative
		}
	}

	contractLoaded, err := contract.LoadBase(ctx, worktree, resolution.Subject.BaseRevision)
	if err != nil {
		return Outcome{}, fmt.Errorf("app: %w", err)
	}
	policyLoaded, err := policy.LoadBase(ctx, worktree, resolution.Subject.BaseRevision)
	if err != nil {
		return Outcome{}, fmt.Errorf("app: %w", err)
	}

	evaluationResult, err := evaluation.Evaluate(evaluation.Input{
		Contract:    contractLoaded,
		Policy:      policyLoaded,
		Evidence:    evidenceLoaded,
		Subject:     resolution.Subject,
		EvaluatedAt: evaluatedAt,
	})
	if err != nil {
		return Outcome{}, fmt.Errorf("app: %w", err)
	}

	built, err := receipt.Build(receipt.BuildInput{
		Authority:   authority,
		Subject:     resolution.Subject,
		Contract:    contractLoaded,
		Policy:      policyLoaded,
		Evidence:    evidenceLoaded,
		Evaluation:  evaluationResult,
		EvaluatedAt: evaluatedAt,
	})
	if err != nil {
		return Outcome{}, fmt.Errorf("app: %w", err)
	}

	payload := buildCheckPayload(built)
	if err := deps.CheckPoster.PostCheck(ctx, event.InstallationID, event.Repository, event.PRNumber, event.HeadSHA, payload); err != nil {
		return Outcome{}, fmt.Errorf("app: post check: %w", err)
	}
	return Outcome{Payload: payload}, nil
}

// EvaluateWorkflowRun performs the bounded re-evaluation for a completed
// workflow run: it resolves the pull request associated with the run's
// head commit and evaluates it through the same pipeline. The boolean
// result reports whether a pull request was associated (false means the
// completed run does not concern any pull request, e.g. a push to main).
// Exactly one evaluation happens per completed-run delivery; GitHub
// redelivery after failure is GitHub's own bounded retry.
func EvaluateWorkflowRun(ctx context.Context, event WorkflowRunEvent, deps Dependencies) (Outcome, bool, error) {
	if deps.PullRequestResolver == nil || deps.WorktreeSource == nil || deps.EvidenceSource == nil || deps.CheckPoster == nil {
		return Outcome{}, false, fmt.Errorf("app: ports are not wired (ADR-0010: real adapters arrive in a later slice)")
	}
	prEvent, found, err := deps.PullRequestResolver.PullRequestForCommit(ctx, event.InstallationID, event.Repository, event.HeadSHA)
	if err != nil {
		return Outcome{}, false, fmt.Errorf("app: resolve pull request for workflow run: %w", err)
	}
	if !found {
		return Outcome{}, false, nil
	}
	outcome, err := EvaluatePullRequest(ctx, prEvent, deps)
	return outcome, err == nil, err
}

// evidenceUnavailablePayload is the visible failed check posted while the
// producer workflow has not uploaded its evidence artifact yet. It
// deliberately carries no receipt reference: no receipt was built.
func evidenceUnavailablePayload() CheckPayload {
	return CheckPayload{
		Name:       "assurectl",
		Conclusion: "failure",
		Title:      "AssureCTL: evidence unavailable",
		Summary: fmt.Sprintf(
			"No %q artifact from a workflow run for this head revision yet. "+
				"The check re-evaluates automatically when the producer workflow run completes, or on the next pull request synchronize.",
			evidenceArtifactName,
		),
	}
}

// buildCheckPayload maps the receipt onto the check-payload.v0 protocol:
// only affirmative completion decisions may post success. GitHub treats
// neutral as successful for required checks, so BLOCKED and unknown decisions
// must post failure without changing the underlying receipt.
func buildCheckPayload(built receipt.Receipt) CheckPayload {
	conclusion := "failure"
	switch built.CompletionDecision {
	case domain.DecisionApproved, domain.DecisionAcceptedWithRisk:
		conclusion = "success"
	}
	digest, err := built.Digest()
	receiptDigest := ""
	if err == nil {
		receiptDigest = digest.Value
	}
	return CheckPayload{
		Name:       "assurectl",
		Conclusion: conclusion,
		Title:      fmt.Sprintf("AssureCTL %s (%s)", built.VerificationVerdict, built.Authority),
		Summary: fmt.Sprintf(
			"%d requirement(s) evaluated; %d finding(s); verdict %s, decision %s.",
			len(built.RequirementResults), len(built.Findings), built.VerificationVerdict, built.CompletionDecision,
		),
		ReceiptReference: ReceiptReference{
			ChangeSetDigest: built.Subject.ChangeSetHash,
			ReceiptSHA256:   receiptDigest,
			Authority:       string(built.Authority),
		},
	}
}
