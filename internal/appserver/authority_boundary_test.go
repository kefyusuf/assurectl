package appserver

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kefyusuf/assurectl/internal/domain"
)

func TestPipelineBlockedEvidencePostsFailure(t *testing.T) {
	root, base, head, _ := skeletonFixture(t, domain.OutcomePassed)
	path := filepath.Join(root, ".assurectl", "evidence", "unit-tests.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(raw), head, base, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	deps := skeletonDeps(t, root, "", skeletonTokenValidator{}, skeletonInstant)
	poster := &skeletonCheckPoster{}
	deps.CheckPoster = poster
	outcome, err := EvaluatePullRequest(context.Background(), PullRequestEvent{
		InstallationID: 7, Repository: "acme/checkout", PRNumber: 184, HeadSHA: head, BaseSHA: base,
	}, deps)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(outcome.Payload.Summary, "decision BLOCKED") {
		t.Fatalf("need a BLOCKED receipt: %+v", outcome.Payload)
	}
	if outcome.Payload.Conclusion != "failure" || len(poster.payloads) != 1 || poster.payloads[0].Conclusion != "failure" {
		t.Fatalf("BLOCKED must post failure, not pass-equivalent neutral: %+v", outcome.Payload)
	}
}

func TestPipelineMissingValidatorCapsAuthority(t *testing.T) {
	root, base, head, _ := skeletonFixture(t, domain.OutcomePassed)
	deps := skeletonDeps(t, root, "fixture-token", nil, skeletonInstant)
	outcome, err := EvaluatePullRequest(context.Background(), PullRequestEvent{
		InstallationID: 7, Repository: "acme/checkout", PRNumber: 184, HeadSHA: head, BaseSHA: base,
	}, deps)
	if err != nil {
		t.Fatal(err)
	}
	if outcome.Payload.ReceiptReference.Authority != string(domain.AuthorityAdvisory) {
		t.Fatalf("missing validator promoted tier: %+v", outcome.Payload)
	}
}

func TestPipelineOIDCExactSubjectBoundary(t *testing.T) {
	root, base, head, oldIdentity := skeletonFixture(t, domain.OutcomePassed)
	skeletonRunGit(t, root, "remote", "add", "origin", "https://github.com/acme/checkout.git")
	path := filepath.Join(root, ".assurectl", "evidence", "unit-tests.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	const canonical = "github.com/acme/checkout"
	if err := os.WriteFile(path, []byte(strings.Replace(string(raw), oldIdentity, canonical, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	// Even an actual Git object whose parents include the evaluated head
	// and base is a different revision. This is not a live GitHub token.
	tree := skeletonRunGit(t, root, "rev-parse", "HEAD^{tree}")
	merge := skeletonRunGit(t, root, "commit-tree", tree, "-p", base, "-p", head, "-m", "synthetic test merge")
	if merge == head {
		t.Fatal("merge fixture is not distinct")
	}
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	validator := OIDCValidator{Issuer: "https://token.actions.githubusercontent.com", Audience: "assurectl-fixture", Keys: fixtureKeySource{key: &key.PublicKey}}
	event := PullRequestEvent{InstallationID: 7, Repository: "acme/checkout", PRNumber: 184, HeadSHA: head, BaseSHA: base}
	tests := []struct{ name, repo, sha, workflow string }{
		{"realistic_pull_request_claims", "acme/checkout", merge, "acme/checkout/.github/workflows/ci.yml@refs/pull/184/merge"},
		{"merge_sha_with_canonical_repo_fixture", canonical, merge, "acme/checkout/.github/workflows/ci.yml@refs/pull/184/merge"},
		{"realistic_push_head_not_yet_qualified", "acme/checkout", head, "acme/checkout/.github/workflows/ci.yml@refs/heads/candidate"},
		{"wrong_repository", "other/checkout", head, "other/checkout/.github/workflows/ci.yml@refs/heads/candidate"},
		{"base_sha", canonical, base, "acme/checkout/.github/workflows/ci.yml@refs/heads/main"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token := signFixtureToken(t, key, map[string]any{
				"iss": validator.Issuer, "aud": validator.Audience, "repository": tt.repo,
				"sha": tt.sha, "workflow_ref": tt.workflow, "workflow_sha": tt.sha, "exp": time.Now().Add(time.Hour).Unix(),
			})
			// Distinguish successful signature verification from authority.
			if _, err := validator.Validate(context.Background(), token, ExpectedClaims{Repository: canonical, SHA: head}); err != nil {
				t.Fatalf("fixture signature invalid: %v", err)
			}
			deps := skeletonDeps(t, root, token, validator, skeletonInstant)
			result, err := EvaluatePullRequest(context.Background(), event, deps)
			if err != nil {
				t.Fatal(err)
			}
			if result.Payload.ReceiptReference.Authority != string(domain.AuthorityAdvisory) {
				t.Fatalf("unqualified token promoted authority: %+v", result.Payload)
			}
			if result.Payload.Conclusion != "success" || !strings.Contains(result.Payload.Summary, "decision APPROVED") {
				t.Fatalf("authority must remain separate from outcome: %+v", result.Payload)
			}
		})
	}
}
