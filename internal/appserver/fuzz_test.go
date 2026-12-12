package appserver

import "testing"

// FuzzDecodePullRequestEvent exercises the GitHub pull_request transport
// decode against untrusted webhook bodies (signature-validated upstream,
// but the parser must still fail closed, never panic).
func FuzzDecodePullRequestEvent(f *testing.F) {
	f.Add(pullRequestPayload("opened"))
	f.Add(pullRequestPayload("synchronize"))
	f.Add([]byte(`{}`))
	f.Add([]byte(``))

	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = decodePullRequestEvent(data)
	})
}

// FuzzDecodeWorkflowRunEvent exercises the workflow_run transport decode.
func FuzzDecodeWorkflowRunEvent(f *testing.F) {
	f.Add(workflowRunPayload("completed"))
	f.Add([]byte(`{}`))
	f.Add([]byte(``))

	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = decodeWorkflowRunEvent(data)
	})
}
