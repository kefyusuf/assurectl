package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixturePrivateKeyPEM(t *testing.T) []byte {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
}

func TestBuildDependenciesKeepsSkeletonWhenUnconfigured(t *testing.T) {
	t.Parallel()

	deps, err := buildDependencies(appConfig{AppID: 1})
	if err != nil {
		t.Fatalf("buildDependencies() error = %v", err)
	}
	if deps.WorktreeSource != nil || deps.EvidenceSource != nil || deps.CheckPoster != nil || deps.TokenValidator != nil {
		t.Fatalf("unconfigured mode must keep the fail-closed skeleton (nil ports)")
	}
}

func TestBuildDependenciesWiresRealAdapters(t *testing.T) {
	t.Parallel()

	deps, err := buildDependencies(appConfig{
		AppID:          42,
		PrivateKeyPEM:  fixturePrivateKeyPEM(t),
		APIBaseURL:     "https://api.example.invalid",
		RemoteTemplate: "https://github.com/%s.git",
		OIDCAudience:   "assurectl-app",
	})
	if err != nil {
		t.Fatalf("buildDependencies() error = %v", err)
	}
	if deps.WorktreeSource == nil || deps.EvidenceSource == nil || deps.CheckPoster == nil || deps.TokenValidator == nil || deps.PullRequestResolver == nil {
		t.Fatalf("configured mode left ports unwired: %#v", deps)
	}
}

func TestBuildDependenciesRequiresRemoteTemplate(t *testing.T) {
	t.Parallel()

	if _, err := buildDependencies(appConfig{
		AppID:         42,
		PrivateKeyPEM: fixturePrivateKeyPEM(t),
		APIBaseURL:    "https://api.example.invalid",
	}); err == nil {
		t.Fatalf("buildDependencies() accepted real mode without a remote template")
	}
}

// TestSelfHostingGuideDocumentsExecutableWiredCommand pins the contract
// between docs/guides/self-hosting.md and this binary: the documented
// launch command must pass --api-base-url explicitly (the flag default is
// empty, which keeps the fail-closed skeleton mode), the guide must not
// claim a default the CLI does not have, and the documented configuration
// values must actually wire every adapter port. This is a local wiring
// smoke test with a synthetic key; it is not GitHub installation
// acceptance.
func TestSelfHostingGuideDocumentsExecutableWiredCommand(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile(filepath.Join("..", "..", "docs", "guides", "self-hosting.md"))
	if err != nil {
		t.Fatal(err)
	}
	guide := string(data)

	for _, required := range []string{
		"--api-base-url https://api.github.com",
		"go build -trimpath -o assurectl ./cmd/assurectl",
		"go build -trimpath -o assurectl-app ./cmd/assurectl-app",
		"Skeleton mode",
		"Wired mode",
	} {
		if !strings.Contains(guide, required) {
			t.Fatalf("self-hosting guide is missing %q", required)
		}
	}
	if strings.Contains(guide, "(default `https://api.github.com`)") {
		t.Fatal("self-hosting guide claims https://api.github.com is the --api-base-url default; the CLI default is empty (skeleton mode)")
	}

	deps, err := buildDependencies(appConfig{
		AppID:          123456,
		PrivateKeyPEM:  fixturePrivateKeyPEM(t),
		APIBaseURL:     "https://api.github.com",
		RemoteTemplate: "https://github.com/%s.git",
		OIDCAudience:   "123456",
	})
	if err != nil {
		t.Fatalf("documented configuration failed to wire: %v", err)
	}
	if deps.WorktreeSource == nil || deps.EvidenceSource == nil || deps.CheckPoster == nil || deps.TokenValidator == nil || deps.PullRequestResolver == nil {
		t.Fatalf("documented configuration left ports unwired (skeleton mode): %#v", deps)
	}
}

func TestBuildDependenciesRejectsBadKey(t *testing.T) {
	t.Parallel()

	if _, err := buildDependencies(appConfig{
		AppID:          42,
		PrivateKeyPEM:  []byte("not a pem"),
		APIBaseURL:     "https://api.example.invalid",
		RemoteTemplate: "https://github.com/%s.git",
	}); err == nil {
		t.Fatalf("buildDependencies() accepted an unusable private key")
	}
}
