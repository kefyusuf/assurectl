package attestation

import (
	"os"
	"testing"
)

// FuzzParseEnvelope exercises DSSE envelope parsing (strict structure,
// base64 payload/signature decoding) against untrusted documents. The
// envelope is the trust boundary for signed receipts: verification
// must fail closed, never panic.
func FuzzParseEnvelope(f *testing.F) {
	if data, err := os.ReadFile("../../examples/signed/attestation.json"); err == nil {
		f.Add(data)
	}
	f.Add([]byte(`{"payloadType":"https://assurectl.dev/attestations/receipt/v0","payload":"","signatures":[]}`))
	f.Add([]byte(`{}`))

	f.Fuzz(func(t *testing.T, data []byte) {
		envelope, err := ParseEnvelope(data)
		if err != nil {
			return
		}
		// Decoding the payload must also fail closed, not panic.
		_, _ = envelope.DecodePayload()
	})
}

// FuzzParseTrustedRoot exercises trusted-root payload parsing.
func FuzzParseTrustedRoot(f *testing.F) {
	if data, err := os.ReadFile("../../examples/signed/root.json"); err == nil {
		f.Add(data)
	}
	f.Add([]byte(`{"root_version":1,"issuers":[]}`))
	f.Add([]byte(`{}`))

	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = ParseTrustedRoot(data)
	})
}

// FuzzParseSignedRoot exercises signed-root document parsing.
func FuzzParseSignedRoot(f *testing.F) {
	f.Add([]byte(`{"payloadType":"https://assurectl.dev/trusted-root/v1","payload":"","signatures":[]}`))
	f.Add([]byte(`{}`))

	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = ParseSignedRoot(data)
	})
}
