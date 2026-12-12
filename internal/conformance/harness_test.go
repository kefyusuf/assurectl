package conformance

import (
	"encoding/json"
	"testing"
)

const conformanceDir = "../../conformance"

func TestEvidenceEnvelopeVectors(t *testing.T) {
	t.Parallel()

	vectors := LoadVectors(t, conformanceDir+"/evidence-envelope")
	if len(vectors) == 0 {
		t.Fatal("no evidence-envelope vectors found")
	}
	for _, v := range vectors {
		v := v
		t.Run(v.Name, func(t *testing.T) {
			t.Parallel()

			err := ValidateEvidenceEnvelope(v.Vector.Document)
			switch v.Vector.Expect {
			case "accept":
				if err != nil {
					t.Fatalf("expected accept, got reject: %v", err)
				}
			case "reject":
				if err == nil {
					t.Fatalf("expected reject, got accept")
				}
			default:
				t.Fatalf("unknown expectation %q", v.Vector.Expect)
			}
		})
	}
}

// mutateDocument decodes a vector document, applies one deliberate
// corruption, and re-encodes it.
func mutateDocument(t *testing.T, document json.RawMessage, mutate func(map[string]any)) []byte {
	t.Helper()
	var decoded map[string]any
	if err := json.Unmarshal(document, &decoded); err != nil {
		t.Fatal(err)
	}
	mutate(decoded)
	encoded, err := json.Marshal(decoded)
	if err != nil {
		t.Fatal(err)
	}
	return encoded
}

func nestedMap(t *testing.T, document map[string]any, keys ...string) map[string]any {
	t.Helper()
	current := document
	for _, key := range keys {
		next, ok := current[key].(map[string]any)
		if !ok {
			t.Fatalf("field %q is not an object", key)
		}
		current = next
	}
	return current
}

func documentHasIssuers(t *testing.T, document json.RawMessage) bool {
	t.Helper()
	var decoded map[string]any
	if err := json.Unmarshal(document, &decoded); err != nil {
		t.Fatal(err)
	}
	issuers, ok := decoded["issuers"].([]any)
	return ok && len(issuers) > 0
}

// TestHarnessValidatorsRejectDeliberateMutations proves the harness
// validators are not vacuous: corrupting an accepted vector in one
// field at a time must flip the verdict to reject for every surface.
// A passing suite therefore cannot rest on a validator that accepts
// everything (issue #35).
func TestHarnessValidatorsRejectDeliberateMutations(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		directory string
		validate  func(json.RawMessage) error
		mutations map[string]func(t *testing.T, document map[string]any)
	}{
		{
			name:      "evidence-envelope",
			directory: "evidence-envelope",
			validate:  ValidateEvidenceEnvelope,
			mutations: map[string]func(t *testing.T, document map[string]any){
				"missing subject revision": func(t *testing.T, d map[string]any) {
					delete(nestedMap(t, d, "subject"), "revision")
				},
				"non-hex revision": func(t *testing.T, d map[string]any) {
					nestedMap(t, d, "subject")["revision"] = "not-a-revision"
				},
				"unsupported outcome": func(t *testing.T, d map[string]any) {
					nestedMap(t, d, "outcome")["status"] = "MAYBE"
				},
				"empty artifact digest": func(t *testing.T, d map[string]any) {
					nestedMap(t, d, "artifact", "digest")["value"] = ""
				},
				"unsupported schema": func(t *testing.T, d map[string]any) {
					d["schema_version"] = "assurectl/evidence-envelope/v9"
				},
			},
		},
		{
			name:      "receipt",
			directory: "receipt",
			validate:  ValidateReceipt,
			mutations: map[string]func(t *testing.T, document map[string]any){
				"missing verifier": func(t *testing.T, d map[string]any) {
					delete(d, "verifier")
				},
				"wrong verifier": func(t *testing.T, d map[string]any) {
					nestedMap(t, d, "verifier")["name"] = "someone-else"
				},
				"missing evaluated_at": func(t *testing.T, d map[string]any) {
					delete(d, "evaluated_at")
				},
				"unsupported schema": func(t *testing.T, d map[string]any) {
					d["schema_version"] = "assurectl/receipt/v9"
				},
			},
		},
		{
			name:      "check-payload",
			directory: "check-payload",
			validate:  ValidateCheckPayload,
			mutations: map[string]func(t *testing.T, document map[string]any){
				"unsupported conclusion": func(t *testing.T, d map[string]any) {
					d["conclusion"] = "passed"
				},
				"wrong name": func(t *testing.T, d map[string]any) {
					d["name"] = "someone-else"
				},
				"missing receipt digest": func(t *testing.T, d map[string]any) {
					delete(nestedMap(t, d, "receipt_reference"), "receipt_sha256")
				},
			},
		},
		{
			name:      "trusted-root",
			directory: "trusted-root",
			validate:  ValidateTrustedRoot,
			mutations: map[string]func(t *testing.T, document map[string]any){
				"zero root version": func(t *testing.T, d map[string]any) {
					d["root_version"] = 0
				},
				"empty issuer id": func(t *testing.T, d map[string]any) {
					issuers, ok := d["issuers"].([]any)
					if !ok || len(issuers) == 0 {
						t.Fatal("valid trusted-root vector must carry an issuer")
					}
					issuers[0].(map[string]any)["id"] = ""
				},
				"missing validity until": func(t *testing.T, d map[string]any) {
					issuers, ok := d["issuers"].([]any)
					if !ok || len(issuers) == 0 {
						t.Fatal("valid trusted-root vector must carry an issuer")
					}
					issuer := issuers[0].(map[string]any)
					delete(nestedMap(t, issuer, "valid"), "until")
				},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			vectors := LoadVectors(t, conformanceDir+"/"+tc.directory)
			var accepted []NamedVector
			for _, v := range vectors {
				if v.Vector.Expect == "accept" {
					accepted = append(accepted, v)
				}
			}
			if len(accepted) == 0 {
				t.Fatalf("no accept vectors in %s to mutate", tc.directory)
			}
			// Baseline: every accepted vector validates unmutated.
			for _, v := range accepted {
				if err := tc.validate(v.Vector.Document); err != nil {
					t.Fatalf("baseline %s rejected: %v", v.Name, err)
				}
			}
			for mutationName, mutate := range tc.mutations {
				t.Run(mutationName, func(t *testing.T) {
					t.Parallel()
					for _, v := range accepted {
						// Issuer-dependent mutations cannot apply to the
						// revocation vector, whose issuers list is empty.
						if (mutationName == "empty issuer id" || mutationName == "missing validity until") && !documentHasIssuers(t, v.Vector.Document) {
							continue
						}
						mutated := mutateDocument(t, v.Vector.Document, func(d map[string]any) {
							mutate(t, d)
						})
						if err := tc.validate(mutated); err == nil {
							t.Fatalf("mutation %q on %s was accepted (validator is vacuous for this field)", mutationName, v.Name)
						}
					}
				})
			}
		})
	}
}

func TestUnknownExpectationIsRejected(t *testing.T) {
	t.Parallel()

	vectors := LoadVectors(t, conformanceDir+"/evidence-envelope")
	for _, v := range vectors {
		if v.Vector.Expect != "accept" && v.Vector.Expect != "reject" {
			t.Errorf("vector %s has unknown expectation %q", v.Name, v.Vector.Expect)
		}
	}
}
