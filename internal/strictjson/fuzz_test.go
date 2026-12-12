package strictjson

import "testing"

type fuzzDocument struct {
	SchemaVersion string `json:"schema_version"`
	Items         []struct {
		ID    string `json:"id"`
		Value *int   `json:"value"`
	} `json:"items"`
	Meta map[string]any `json:"meta"`
}

// FuzzDecode exercises the strict decoder (structure scan, exact field
// names, unknown-field rejection) against untrusted bytes. The decoder
// sits under every loader in the evaluator, so panics here are
// fail-open risks in disguise.
func FuzzDecode(f *testing.F) {
	f.Add([]byte(`{"schema_version":"x","items":[{"id":"a","value":1}],"meta":{"k":true}}`))
	f.Add([]byte(`{"schema_version":"assurectl/policy/v0","requirements":[]}`))
	f.Add([]byte(`{"schema_version":"assurectl/evidence-envelope/v0","id":"ev-1"}`))
	f.Add([]byte(`null`))
	f.Add([]byte(``))

	f.Fuzz(func(t *testing.T, data []byte) {
		var doc fuzzDocument
		_ = Decode(data, &doc)
		var raw map[string]any
		_ = Decode(data, &raw)
	})
}
