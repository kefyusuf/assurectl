package evidence

import (
	"os"
	"testing"
)

// FuzzDecodeEnvelope exercises the production evidence-envelope decode +
// normalize + validate chain (the same path LoadLocal runs per file)
// against untrusted bytes. Evidence envelopes are producer-controlled
// input; parser panics or unbounded allocations here are security bugs.
func FuzzDecodeEnvelope(f *testing.F) {
	if data, err := os.ReadFile("../../examples/basic/evidence/unit-tests.json"); err == nil {
		f.Add(data)
	}
	f.Add([]byte(`{"schema_version":"assurectl/evidence-envelope/v0","id":"ev-1","type":"test-result","subject":{"repository_uri":"github.com/acme/checkout","revision":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},"producer":{"type":"local-user","identity":"dev"},"invocation":{"command_id":"test.unit","started_at":"2026-11-01T09:00:00Z","finished_at":"2026-11-01T09:01:00Z"},"outcome":{"status":"PASSED","exit_code":0},"artifact":{"uri":"artifacts/unit.json","digest":{"algorithm":"sha256","value":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},"media_type":"application/json"}}`))
	f.Add([]byte(`{}`))
	f.Add([]byte(``))

	f.Fuzz(func(t *testing.T, data []byte) {
		// decodeEnvelope is the exact per-file chain LoadLocal runs
		// (strict decode -> normalize -> validate -> timestamps ->
		// canonical digest); subject binding and artifact verification
		// need filesystem context and are covered by loader tests.
		_, _ = decodeEnvelope(data)
	})
}
