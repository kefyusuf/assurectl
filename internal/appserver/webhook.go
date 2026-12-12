package appserver

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Dependencies wires the App's ports to the offline-testable core. The real
// adapters arrive in a later slice; fixtures implement every port in tests.
type Dependencies struct {
	WorktreeSource      WorktreeSource
	EvidenceSource      EvidenceSource
	TokenValidator      TokenValidator
	CheckPoster         CheckPoster
	PullRequestResolver PullRequestResolver
	WebhookSecret       []byte
	Now                 func() time.Time
}

// NewHandler builds the webhook surface. Signature verification happens
// before anything else; unsigned or mismatched requests are rejected.
func NewHandler(deps Dependencies) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(io.LimitReader(r.Body, maxWebhookBodyBytes))
		if err != nil {
			http.Error(w, "read body", http.StatusBadRequest)
			return
		}
		if !verifySignature(deps.WebhookSecret, body, r.Header.Get("X-Hub-Signature-256")) {
			http.Error(w, "invalid signature", http.StatusUnauthorized)
			return
		}

		eventType := r.Header.Get("X-GitHub-Event")
		switch eventType {
		case "pull_request":
			handlePullRequest(w, r, body, deps)
		case "workflow_run":
			handleWorkflowRun(w, r, body, deps)
		default:
			// Other events are ignored, never evaluated.
			w.WriteHeader(http.StatusOK)
		}
	})
}

// handlePullRequest evaluates opened/synchronize pull request deliveries
// and acknowledges every other action without evaluation.
func handlePullRequest(w http.ResponseWriter, r *http.Request, body []byte, deps Dependencies) {
	event, err := decodePullRequestEvent(body)
	if err != nil {
		http.Error(w, "parse event", http.StatusBadRequest)
		return
	}
	if event.Action != "opened" && event.Action != "synchronize" {
		w.WriteHeader(http.StatusOK)
		return
	}
	outcome, err := EvaluatePullRequest(r.Context(), event, deps)
	writeEvaluationOutcome(w, outcome, err)
}

// handleWorkflowRun re-evaluates the pull request associated with a
// completed workflow run's head commit — the bounded re-evaluation path
// for evidence that was not yet available when the pull request event
// first arrived (#43). Non-completed actions and commits with no
// associated pull request are acknowledged without evaluation.
func handleWorkflowRun(w http.ResponseWriter, r *http.Request, body []byte, deps Dependencies) {
	event, err := decodeWorkflowRunEvent(body)
	if err != nil {
		http.Error(w, "parse event", http.StatusBadRequest)
		return
	}
	if event.Action != "completed" {
		w.WriteHeader(http.StatusOK)
		return
	}
	outcome, handled, err := EvaluateWorkflowRun(r.Context(), event, deps)
	if err != nil {
		writeEvaluationOutcome(w, Outcome{}, err)
		return
	}
	if !handled {
		w.WriteHeader(http.StatusOK)
		return
	}
	writeEvaluationOutcome(w, outcome, nil)
}

// writeEvaluationOutcome reports an evaluation result. The status is set
// before any body write: in Go the first Write commits an implicit 200,
// so writing the diagnostic first would report a failed evaluation as a
// successful delivery. Diagnostics name the stage, never secret material.
func writeEvaluationOutcome(w http.ResponseWriter, outcome Outcome, err error) {
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintf(w, "evaluate: %v", err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(outcome.Payload)
}

const maxWebhookBodyBytes = 1 << 20

// workflowRunTransport is the GitHub-shaped wire format of a
// workflow_run delivery body.
type workflowRunTransport struct {
	Action      string `json:"action"`
	WorkflowRun struct {
		HeadSHA string `json:"head_sha"`
	} `json:"workflow_run"`
	Installation struct {
		ID int64 `json:"id"`
	} `json:"installation"`
	Repository struct {
		FullName string `json:"full_name"`
	} `json:"repository"`
}

// decodeWorkflowRunEvent parses a workflow_run delivery body into the
// closed internal event, rejecting payloads that lack any field the
// re-evaluation path consumes.
func decodeWorkflowRunEvent(body []byte) (WorkflowRunEvent, error) {
	var transport workflowRunTransport
	if err := json.Unmarshal(body, &transport); err != nil {
		return WorkflowRunEvent{}, err
	}
	missing := ""
	switch {
	case transport.Action == "":
		missing = "action"
	case transport.Installation.ID == 0:
		missing = "installation.id"
	case transport.Repository.FullName == "":
		missing = "repository.full_name"
	case transport.WorkflowRun.HeadSHA == "":
		missing = "workflow_run.head_sha"
	}
	if missing != "" {
		return WorkflowRunEvent{}, fmt.Errorf("missing required field: %s", missing)
	}
	return WorkflowRunEvent{
		InstallationID: transport.Installation.ID,
		Repository:     transport.Repository.FullName,
		Action:         transport.Action,
		HeadSHA:        transport.WorkflowRun.HeadSHA,
	}, nil
}

// pullRequestTransport is the GitHub-shaped wire format of a
// pull_request webhook delivery: repository, installation, and
// pull_request are nested objects. Unknown fields are ignored; the
// payload carries far more than the App consumes.
type pullRequestTransport struct {
	Action       string `json:"action"`
	Number       int64  `json:"number"`
	Installation struct {
		ID int64 `json:"id"`
	} `json:"installation"`
	Repository struct {
		FullName string `json:"full_name"`
	} `json:"repository"`
	PullRequest struct {
		Base struct {
			SHA string `json:"sha"`
		} `json:"base"`
		Head struct {
			SHA string `json:"sha"`
		} `json:"head"`
	} `json:"pull_request"`
}

// decodePullRequestEvent parses a GitHub pull_request delivery body into
// the closed internal event, rejecting payloads that lack any field the
// pipeline consumes.
func decodePullRequestEvent(body []byte) (PullRequestEvent, error) {
	var transport pullRequestTransport
	if err := json.Unmarshal(body, &transport); err != nil {
		return PullRequestEvent{}, err
	}
	missing := ""
	switch {
	case transport.Action == "":
		missing = "action"
	case transport.Installation.ID == 0:
		missing = "installation.id"
	case transport.Repository.FullName == "":
		missing = "repository.full_name"
	case transport.Number == 0:
		missing = "number"
	case transport.PullRequest.Base.SHA == "":
		missing = "pull_request.base.sha"
	case transport.PullRequest.Head.SHA == "":
		missing = "pull_request.head.sha"
	}
	if missing != "" {
		return PullRequestEvent{}, fmt.Errorf("missing required field: %s", missing)
	}
	return PullRequestEvent{
		InstallationID: transport.Installation.ID,
		Repository:     transport.Repository.FullName,
		Action:         transport.Action,
		PRNumber:       transport.Number,
		BaseSHA:        transport.PullRequest.Base.SHA,
		HeadSHA:        transport.PullRequest.Head.SHA,
	}, nil
}

func verifySignature(secret, body []byte, header string) bool {
	if !strings.HasPrefix(header, "sha256=") {
		return false
	}
	mac := hmac.New(sha256.New, secret)
	mac.Write(body)
	expected := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(header))
}
