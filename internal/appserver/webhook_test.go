package appserver

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const fixtureSecret = "whsec-fixture"

func signBody(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func pullRequestPayload(action string) []byte {
	return []byte(`{"action":"` + action + `","installation":{"id":7},"repository":{"full_name":"acme/checkout"},"number":184,` +
		`"pull_request":{"base":{"sha":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},"head":{"sha":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"}}}`)
}

// TestDecodePullRequestEventMapsGitHubPayload pins the transport decode:
// GitHub sends repository, installation, and pull_request as nested
// objects, and every field the pipeline consumes must map explicitly.
func TestDecodePullRequestEventMapsGitHubPayload(t *testing.T) {
	t.Parallel()

	event, err := decodePullRequestEvent(pullRequestPayload("opened"))
	if err != nil {
		t.Fatalf("decodePullRequestEvent() error = %v", err)
	}
	want := PullRequestEvent{
		InstallationID: 7,
		Repository:     "acme/checkout",
		Action:         "opened",
		PRNumber:       184,
		BaseSHA:        "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		HeadSHA:        "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
	}
	if event != want {
		t.Fatalf("decodePullRequestEvent() = %+v, want %+v", event, want)
	}
}

func TestDecodePullRequestEventRejectsMissingRequiredFields(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
	}{
		{name: "missing repository", body: `{"action":"opened","installation":{"id":7},"number":184,"pull_request":{"base":{"sha":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},"head":{"sha":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"}}}`},
		{name: "missing installation", body: `{"action":"opened","repository":{"full_name":"acme/checkout"},"number":184,"pull_request":{"base":{"sha":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},"head":{"sha":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"}}}`},
		{name: "missing number", body: `{"action":"opened","installation":{"id":7},"repository":{"full_name":"acme/checkout"},"pull_request":{"base":{"sha":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},"head":{"sha":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"}}}`},
		{name: "missing base sha", body: `{"action":"opened","installation":{"id":7},"repository":{"full_name":"acme/checkout"},"number":184,"pull_request":{"head":{"sha":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"}}}`},
		{name: "missing head sha", body: `{"action":"opened","installation":{"id":7},"repository":{"full_name":"acme/checkout"},"number":184,"pull_request":{"base":{"sha":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}}}`},
		{name: "missing action", body: `{"installation":{"id":7},"repository":{"full_name":"acme/checkout"},"number":184,"pull_request":{"base":{"sha":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},"head":{"sha":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"}}}`},
		{name: "malformed json", body: `{"action":`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if _, err := decodePullRequestEvent([]byte(tt.body)); err == nil {
				t.Fatalf("decodePullRequestEvent() accepted %s", tt.name)
			}
		})
	}
}

// TestWebhookInternalFailureReturns500 proves a correctly signed,
// well-formed pull_request event reaches evaluation and that an internal
// failure surfaces as 500, not an implicit 200 from writing the body
// before the status.
func TestWebhookInternalFailureReturns500(t *testing.T) {
	t.Parallel()

	// Skeleton dependencies: every port is nil, so evaluation fails with
	// "ports are not wired" — a deterministic internal failure.
	handler := NewHandler(Dependencies{WebhookSecret: []byte(fixtureSecret)})
	body := pullRequestPayload("opened")

	request := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader(string(body)))
	request.Header.Set("X-GitHub-Event", "pull_request")
	request.Header.Set("X-Hub-Signature-256", signBody(fixtureSecret, body))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500 (body: %q)", recorder.Code, recorder.Body.String())
	}
	if !strings.Contains(recorder.Body.String(), "ports are not wired") {
		t.Fatalf("body = %q, want the sanitized evaluation diagnostic", recorder.Body.String())
	}
}

// TestWebhookIgnoresNonEvaluationActions proves actions other than
// opened/synchronize are acknowledged without evaluation, even in
// skeleton mode.
func TestWebhookIgnoresNonEvaluationActions(t *testing.T) {
	t.Parallel()

	handler := NewHandler(Dependencies{WebhookSecret: []byte(fixtureSecret)})
	body := pullRequestPayload("closed")

	request := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader(string(body)))
	request.Header.Set("X-GitHub-Event", "pull_request")
	request.Header.Set("X-Hub-Signature-256", signBody(fixtureSecret, body))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 for ignored action", recorder.Code)
	}
}

func workflowRunPayload(action string) []byte {
	return []byte(`{"action":"` + action + `","installation":{"id":7},"repository":{"full_name":"acme/checkout"},` +
		`"workflow_run":{"id":9001,"head_sha":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","conclusion":"success"}}`)
}

// TestDecodeWorkflowRunEventMapsGitHubPayload pins the workflow_run
// transport decode used for bounded re-evaluation (#43).
func TestDecodeWorkflowRunEventMapsGitHubPayload(t *testing.T) {
	t.Parallel()

	event, err := decodeWorkflowRunEvent(workflowRunPayload("completed"))
	if err != nil {
		t.Fatalf("decodeWorkflowRunEvent() error = %v", err)
	}
	want := WorkflowRunEvent{
		InstallationID: 7,
		Repository:     "acme/checkout",
		Action:         "completed",
		HeadSHA:        "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
	}
	if event != want {
		t.Fatalf("decodeWorkflowRunEvent() = %+v, want %+v", event, want)
	}
}

// TestWebhookWorkflowRunCompletedReachesEvaluation proves a completed
// workflow_run delivery is routed to re-evaluation (which fails closed
// with 500 in skeleton mode instead of being silently ignored).
func TestWebhookWorkflowRunCompletedReachesEvaluation(t *testing.T) {
	t.Parallel()

	handler := NewHandler(Dependencies{WebhookSecret: []byte(fixtureSecret)})
	body := workflowRunPayload("completed")

	request := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader(string(body)))
	request.Header.Set("X-GitHub-Event", "workflow_run")
	request.Header.Set("X-Hub-Signature-256", signBody(fixtureSecret, body))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500 from unwired evaluation (body: %q)", recorder.Code, recorder.Body.String())
	}
}

// TestWebhookWorkflowRunNonCompletedIgnored proves non-completed
// workflow_run actions are acknowledged without evaluation.
func TestWebhookWorkflowRunNonCompletedIgnored(t *testing.T) {
	t.Parallel()

	handler := NewHandler(Dependencies{WebhookSecret: []byte(fixtureSecret)})
	body := workflowRunPayload("requested")

	request := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader(string(body)))
	request.Header.Set("X-GitHub-Event", "workflow_run")
	request.Header.Set("X-Hub-Signature-256", signBody(fixtureSecret, body))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 for ignored action", recorder.Code)
	}
}

func TestWebhookRejectsBadSignatures(t *testing.T) {
	t.Parallel()

	handler := NewHandler(Dependencies{WebhookSecret: []byte(fixtureSecret)})
	body := pullRequestPayload("opened")

	tests := []struct {
		name    string
		headers map[string]string
	}{
		{name: "missing signature", headers: map[string]string{}},
		{name: "malformed signature", headers: map[string]string{"X-Hub-Signature-256": "not-hex"}},
		{name: "wrong secret", headers: map[string]string{"X-Hub-Signature-256": signBody("other-secret", body)}},
		{name: "signature for a different body", headers: map[string]string{"X-Hub-Signature-256": signBody(fixtureSecret, []byte(`{"action":"closed"}`))}},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			request := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader(string(body)))
			for name, value := range tt.headers {
				request.Header.Set(name, value)
			}
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, request)
			if recorder.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401", recorder.Code)
			}
		})
	}
}
