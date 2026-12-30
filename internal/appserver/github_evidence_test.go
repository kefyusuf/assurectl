package appserver

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kefyusuf/assurectl/internal/domain"
)

// fixtureEvidenceZip builds an in-memory zip archive with the given files.
func fixtureEvidenceZip(t *testing.T, files map[string]string) []byte {
	t.Helper()
	buffer := &bytes.Buffer{}
	writer := zip.NewWriter(buffer)
	for name, content := range files {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func TestCheckPosterPostsPayload(t *testing.T) {
	t.Parallel()

	pemBytes, _ := fixturePEM(t)
	var seenPath string
	var seenBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/app/installations/7/access_tokens" {
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"token": "ghs_fixture", "expires_at": time.Now().Add(time.Hour).Format(time.RFC3339)})
			return
		}
		if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ghs_") {
			t.Errorf("authorization = %q, want an installation token", r.Header.Get("Authorization"))
		}
		seenPath = r.URL.Path
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &seenBody)
		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()

	client, err := NewGitHubClient(GitHubConfig{APIBaseURL: server.URL, AppID: 42, PrivateKeyPEM: pemBytes})
	if err != nil {
		t.Fatal(err)
	}
	payload := CheckPayload{Name: "assurectl", Conclusion: "success", Title: "t", Summary: "s",
		ReceiptReference: ReceiptReference{ChangeSetDigest: strings.Repeat("a", 64), ReceiptSHA256: strings.Repeat("b", 64), Authority: "AUTHORITATIVE"}}

	if err := client.PostCheck(context.Background(), 7, "acme/checkout", 184, strings.Repeat("b", 40), payload); err != nil {
		t.Fatalf("PostCheck() error = %v", err)
	}
	if seenPath != "/repos/acme/checkout/check-runs" {
		t.Fatalf("path = %q", seenPath)
	}
	if seenBody["name"] != "assurectl" || seenBody["conclusion"] != "success" {
		t.Fatalf("body = %#v", seenBody)
	}
	output, ok := seenBody["output"].(map[string]any)
	if !ok {
		t.Fatalf("missing output: %#v", seenBody)
	}
	summary, _ := output["summary"].(string)
	if !strings.Contains(summary, payload.ReceiptReference.ReceiptSHA256) ||
		!strings.Contains(summary, payload.ReceiptReference.ChangeSetDigest) ||
		!strings.Contains(summary, payload.ReceiptReference.Authority) {
		t.Fatalf("check output omitted receipt reference: %q", summary)
	}
	// Evidence unavailable has no receipt. The check must not invent one.
	if err := client.PostCheck(context.Background(), 7, "acme/checkout", 184, strings.Repeat("b", 40), evidenceUnavailablePayload()); err != nil {
		t.Fatal(err)
	}
	unavailable := seenBody["output"].(map[string]any)["summary"].(string)
	if strings.Contains(unavailable, payload.ReceiptReference.ReceiptSHA256) || strings.Contains(unavailable, "Receipt SHA-256:") {
		t.Fatalf("fabricated receipt: %q", unavailable)
	}
}

func TestEvidenceSourceMaterializesBundle(t *testing.T) {
	t.Parallel()

	pemBytes, _ := fixturePEM(t)
	zipBytes := fixtureEvidenceZip(t, map[string]string{
		"unit-tests.json":  `{"schema_version":"assurectl/evidence-envelope/v0"}`,
		"artifacts/ci.log": "log",
		"ci-token.txt":     "oidc-token-value",
	})
	paths := map[string]string{
		"/repos/acme/checkout/actions/runs":                `{"workflow_runs":[{"id":9001}]}`,
		"/repos/acme/checkout/actions/runs/9001/artifacts": `{"artifacts":[{"id":55,"name":"assurectl-evidence"}]}`,
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/app/installations/7/access_tokens" {
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"token": "ghs_fixture", "expires_at": time.Now().Add(time.Hour).Format(time.RFC3339)})
			return
		}
		if strings.HasSuffix(r.URL.Path, "/zip") {
			_, _ = w.Write(zipBytes)
			return
		}
		if body, ok := paths[r.URL.Path]; ok {
			_, _ = w.Write([]byte(body))
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()

	client, err := NewGitHubClient(GitHubConfig{APIBaseURL: server.URL, AppID: 42, PrivateKeyPEM: pemBytes})
	if err != nil {
		t.Fatal(err)
	}

	bundle, ciToken, err := client.EvidenceBundle(context.Background(), 7, "acme/checkout", 184, strings.Repeat("b", 40))
	if err != nil {
		t.Fatalf("EvidenceBundle() error = %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(bundle, ".assurectl", "evidence", "unit-tests.json")); statErr != nil {
		t.Fatalf("bundle layout wrong: %v", statErr)
	}
	if ciToken != "oidc-token-value" {
		t.Fatalf("ciToken = %q", ciToken)
	}
}

// TestEvidenceUnavailableWrapsSentinel proves the not-yet-available
// producer stages (no workflow run for the head, or no artifact in the
// run) are distinguishable from transport/auth failures.
func TestEvidenceUnavailableWrapsSentinel(t *testing.T) {
	t.Parallel()

	pemBytes, _ := fixturePEM(t)
	for name, runsBody := range map[string]string{
		"no workflow run":      `{"workflow_runs":[]}`,
		"run without artifact": `{"workflow_runs":[{"id":9001}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/app/installations/7/access_tokens" {
					w.WriteHeader(http.StatusCreated)
					_ = json.NewEncoder(w).Encode(map[string]any{"token": "ghs_fixture", "expires_at": time.Now().Add(time.Hour).Format(time.RFC3339)})
					return
				}
				if strings.HasSuffix(r.URL.Path, "/artifacts") {
					_, _ = w.Write([]byte(`{"artifacts":[{"id":55,"name":"some-other-artifact"}]}`))
					return
				}
				_, _ = w.Write([]byte(runsBody))
			}))
			defer server.Close()

			client, err := NewGitHubClient(GitHubConfig{APIBaseURL: server.URL, AppID: 42, PrivateKeyPEM: pemBytes})
			if err != nil {
				t.Fatal(err)
			}
			_, _, err = client.EvidenceBundle(context.Background(), 7, "acme/checkout", 184, strings.Repeat("b", 40))
			if !errors.Is(err, ErrEvidenceUnavailable) {
				t.Fatalf("EvidenceBundle() error = %v, want ErrEvidenceUnavailable", err)
			}
		})
	}
}

// TestPullRequestForCommitMapsAssociatedPR proves the workflow_run
// re-evaluation lookup maps the commits/pulls API response onto the
// internal event (including the base SHA the pipeline resolves from).
func TestPullRequestForCommitMapsAssociatedPR(t *testing.T) {
	t.Parallel()

	pemBytes, _ := fixturePEM(t)
	headSHA := strings.Repeat("b", 40)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/app/installations/7/access_tokens" {
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"token": "ghs_fixture", "expires_at": time.Now().Add(time.Hour).Format(time.RFC3339)})
			return
		}
		if r.URL.Path == "/repos/acme/checkout/commits/"+headSHA+"/pulls" {
			_, _ = w.Write([]byte(`[{"number":184,"base":{"sha":"` + strings.Repeat("a", 40) + `"},"head":{"sha":"` + headSHA + `"}}]`))
			return
		}
		if strings.HasSuffix(r.URL.Path, "/pulls") {
			_, _ = w.Write([]byte(`[]`))
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()

	client, err := NewGitHubClient(GitHubConfig{APIBaseURL: server.URL, AppID: 42, PrivateKeyPEM: pemBytes})
	if err != nil {
		t.Fatal(err)
	}

	event, found, err := client.PullRequestForCommit(context.Background(), 7, "acme/checkout", headSHA)
	if err != nil || !found {
		t.Fatalf("PullRequestForCommit() = %+v, found=%v, err=%v", event, found, err)
	}
	if event.PRNumber != 184 || event.BaseSHA != strings.Repeat("a", 40) || event.HeadSHA != headSHA || event.InstallationID != 7 {
		t.Fatalf("event = %+v", event)
	}

	_, found, err = client.PullRequestForCommit(context.Background(), 7, "acme/checkout", strings.Repeat("c", 40))
	if err != nil || found {
		t.Fatalf("unknown commit: found=%v err=%v, want not-found", found, err)
	}
}

// TestProducerExampleArtifactMatchesAppContract proves the published
// producer example (examples/app-producer/ci.yml) uploads the exact
// artifact name and zip layout the real App adapters consume, end to
// end through EvidenceBundle -> pipeline -> PostCheck against a fake
// GitHub API (transport only; all AssureCTL adapters are real).
func TestProducerExampleArtifactMatchesAppContract(t *testing.T) {
	t.Parallel()

	example, err := os.ReadFile(filepath.Join("..", "..", "examples", "app-producer", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(example), "name: "+evidenceArtifactName) {
		t.Fatalf("producer example must upload artifact %q:\n%s", evidenceArtifactName, example)
	}
	if strings.Contains(string(example), evidenceArtifactName+"-") {
		t.Fatalf("producer example must not suffix artifact name %q", evidenceArtifactName)
	}
	if !strings.Contains(string(example), "ref: ${{ github.event.pull_request.head.sha }}") {
		t.Fatal("the producer must check out the exact head it identifies in the envelope")
	}
	if strings.Contains(string(example), "id-token: write") || strings.Contains(string(example), "ACTIONS_ID_TOKEN_REQUEST_TOKEN") {
		t.Fatal("the ADVISORY producer example must not mint or upload an unnecessary bearer token")
	}

	root, base, head, _ := skeletonFixture(t, domain.OutcomePassed)
	envelopeBytes, err := os.ReadFile(filepath.Join(root, ".assurectl", "evidence", "unit-tests.json"))
	if err != nil {
		t.Fatal(err)
	}
	artifactBytes, err := os.ReadFile(filepath.Join(root, ".assurectl", "evidence", "artifacts", "unit.json"))
	if err != nil {
		t.Fatal(err)
	}
	zipBytes := fixtureEvidenceZip(t, map[string]string{
		"unit-tests.json":     string(envelopeBytes),
		"artifacts/unit.json": string(artifactBytes),
		"ci-token.txt":        "",
	})

	pemBytes, _ := fixturePEM(t)
	var postedConclusion string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/app/installations/7/access_tokens":
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"token": "ghs_fixture", "expires_at": time.Now().Add(time.Hour).Format(time.RFC3339)})
		case r.URL.Path == "/repos/acme/checkout/actions/runs":
			_, _ = w.Write([]byte(`{"workflow_runs":[{"id":9001}]}`))
		case r.URL.Path == "/repos/acme/checkout/actions/runs/9001/artifacts":
			_, _ = w.Write([]byte(`{"artifacts":[{"id":55,"name":"` + evidenceArtifactName + `"}]}`))
		case strings.HasSuffix(r.URL.Path, "/zip"):
			_, _ = w.Write(zipBytes)
		case r.URL.Path == "/repos/acme/checkout/check-runs":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			postedConclusion, _ = body["conclusion"].(string)
			w.WriteHeader(http.StatusCreated)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client, err := NewGitHubClient(GitHubConfig{APIBaseURL: server.URL, AppID: 42, PrivateKeyPEM: pemBytes})
	if err != nil {
		t.Fatal(err)
	}
	deps := Dependencies{
		WorktreeSource: skeletonWorktreeSource{root: root},
		EvidenceSource: client,
		CheckPoster:    client,
		Now:            func() time.Time { return skeletonInstant },
	}
	outcome, err := EvaluatePullRequest(context.Background(), PullRequestEvent{
		InstallationID: 7,
		Repository:     "acme/checkout",
		Action:         "opened",
		PRNumber:       184,
		BaseSHA:        base,
		HeadSHA:        head,
	}, deps)
	if err != nil {
		t.Fatalf("EvaluatePullRequest() error = %v", err)
	}
	if outcome.Payload.Conclusion != "success" || postedConclusion != "success" {
		t.Fatalf("conclusions: outcome=%q posted=%q, want success", outcome.Payload.Conclusion, postedConclusion)
	}
}

func TestEvidenceSourceRejectsZipTraversal(t *testing.T) {
	t.Parallel()

	pemBytes, _ := fixturePEM(t)
	zipBytes := fixtureEvidenceZip(t, map[string]string{
		"../../../../etc/escaped": "boom",
	})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/app/installations/7/access_tokens" {
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"token": "ghs_fixture", "expires_at": time.Now().Add(time.Hour).Format(time.RFC3339)})
			return
		}
		if strings.HasSuffix(r.URL.Path, "/zip") {
			_, _ = w.Write(zipBytes)
			return
		}
		_, _ = w.Write([]byte(`{"workflow_runs":[{"id":9001}]}`))
	}))
	defer server.Close()

	client, err := NewGitHubClient(GitHubConfig{APIBaseURL: server.URL, AppID: 42, PrivateKeyPEM: pemBytes})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := client.EvidenceBundle(context.Background(), 7, "acme/checkout", 184, strings.Repeat("b", 40)); err == nil {
		t.Fatalf("EvidenceBundle() accepted a zip-slip archive")
	}
}
