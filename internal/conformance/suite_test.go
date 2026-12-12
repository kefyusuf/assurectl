package conformance

import (
	"testing"

	"github.com/kefyusuf/assurectl/internal/attestation"
)

func TestReceiptVectors(t *testing.T) {
	t.Parallel()

	vectors := LoadVectors(t, conformanceDir+"/receipt")
	if len(vectors) == 0 {
		t.Fatal("no receipt vectors found")
	}
	for _, v := range vectors {
		v := v
		t.Run(v.Name, func(t *testing.T) {
			t.Parallel()

			err := ValidateReceipt(v.Vector.Document)
			assertVectorExpectation(t, v, err)
		})
	}
}

func TestTrustedRootVectors(t *testing.T) {
	t.Parallel()

	vectors := LoadVectors(t, conformanceDir+"/trusted-root")
	if len(vectors) == 0 {
		t.Fatal("no trusted-root vectors found")
	}
	for _, v := range vectors {
		v := v
		t.Run(v.Name, func(t *testing.T) {
			t.Parallel()

			err := ValidateTrustedRoot(v.Vector.Document)
			assertVectorExpectation(t, v, err)
		})
	}
}

// TestTrustedRootVectorsAgainstProductionParser cross-checks the
// trusted-root vectors against attestation.ParseTrustedRoot, the parser
// production receipt verification uses. Accept vectors must parse;
// the zero-version reject vector must be rejected by production too.
// (The missing-validity reject vector is rejected structurally by the
// harness and only fails at key-resolution time in production; see
// conformance/README.md coverage matrix.)
func TestTrustedRootVectorsAgainstProductionParser(t *testing.T) {
	t.Parallel()

	vectors := LoadVectors(t, conformanceDir+"/trusted-root")
	for _, v := range vectors {
		v := v
		t.Run(v.Name, func(t *testing.T) {
			t.Parallel()

			_, err := attestation.ParseTrustedRoot(v.Vector.Document)
			switch v.Vector.Expect {
			case "accept":
				if err != nil {
					t.Fatalf("production parser rejected accept vector: %v", err)
				}
			case "reject":
				if v.Name == "invalid-zero-version" && err == nil {
					t.Fatal("production parser accepted zero root_version")
				}
			}
		})
	}
}

func TestCheckPayloadVectors(t *testing.T) {
	t.Parallel()

	vectors := LoadVectors(t, conformanceDir+"/check-payload")
	if len(vectors) == 0 {
		t.Fatal("no check-payload vectors found")
	}
	for _, v := range vectors {
		v := v
		t.Run(v.Name, func(t *testing.T) {
			t.Parallel()

			err := ValidateCheckPayload(v.Vector.Document)
			assertVectorExpectation(t, v, err)
		})
	}
}

func assertVectorExpectation(t *testing.T, v NamedVector, err error) {
	t.Helper()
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
}
