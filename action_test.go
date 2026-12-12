package assurectl

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// TestReferenceActionShape pins the reference GitHub Action's structural
// guarantees: composite, pinned third-party steps, the documented inputs,
// the CI-asserted invocation, and no failure masking.
func TestReferenceActionShape(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile("action.yml")
	if err != nil {
		t.Fatalf("read action.yml: %v", err)
	}
	document := string(data)

	if !strings.Contains(document, "using: \"composite\"") {
		t.Fatalf("action is not composite:\n%s", document)
	}

	pinned := regexp.MustCompile(`uses: "?actions/[a-z-]+@([0-9a-f]{40})"?`)
	matches := pinned.FindAllStringSubmatch(document, -1)
	if len(matches) < 2 {
		t.Fatalf("third-party steps are not pinned to immutable SHAs:\n%s", document)
	}

	for _, required := range []string{
		"base-ref:", "head-ref:", "repository:", "waivers-path:", "trusted-base:", "go-version:", "working-directory:",
	} {
		if !strings.Contains(document, required) {
			t.Fatalf("input %q missing from action.yml", required)
		}
	}

	if !strings.Contains(document, "verify --ci") {
		t.Fatalf("action does not run verify --ci:\n%s", document)
	}
	// The embedded binary pin must be an immutable reference: a semver
	// tag or a full commit SHA, never a floating ref like main/latest.
	pinPattern := regexp.MustCompile(`assurectl/cmd/assurectl@(v[0-9]+\.[0-9]+\.[0-9]+|[0-9a-f]{40})`)
	if !pinPattern.MatchString(document) {
		t.Fatalf("action.yml binary pin is missing or not an immutable tag/SHA:\n%s", document)
	}

	if strings.Contains(document, "continue-on-error: true") {
		t.Fatalf("action masks failures with continue-on-error:\n%s", document)
	}

	// Receipt retention (issue #42): a blocking verdict still emits a
	// receipt, and it must be uploaded even though the verify step
	// failed. The upload step therefore runs under always() guarded by
	// the receipt file actually existing, the verify step copies output
	// to the receipt path only when non-empty (a crash before emission
	// must not manufacture an empty receipt), and the verify step's exit
	// code is preserved exactly so retention never turns the job green.
	for _, required := range []string{
		"if: always() && hashFiles('assurectl-receipt.json') != ''",
		`[ -s "$receipt_tmp" ]`,
		`exit "$exit_code"`,
		"overwrite: true",
	} {
		if !strings.Contains(document, required) {
			t.Fatalf("receipt-retention guarantee %q missing from action.yml:\n%s", required, document)
		}
	}
	if strings.Contains(document, `tee "$GITHUB_WORKSPACE/assurectl-receipt.json"`) {
		t.Fatalf("verify step tees directly to the receipt path, manufacturing an empty receipt on early failure:\n%s", document)
	}
}
