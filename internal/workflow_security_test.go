package internal_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestMetarangCoreWorkflowSecurityAndQueueInvariants(t *testing.T) {
	wfPath := filepath.Join("..", ".github", "workflows", "metarang-core.yml")
	raw, err := os.ReadFile(wfPath)
	if err != nil {
		t.Fatalf("failed to read %s: %v", wfPath, err)
	}
	content := string(raw)

	if strings.Contains(content, "\r\n") {
		t.Fatalf("CRLF line ending detected in %s; strict LF required", wfPath)
	}
	if !strings.Contains(content, "permissions: {}") {
		t.Fatalf("expected least-privilege top-level `permissions: {}` in %s", wfPath)
	}
	if !strings.Contains(content, "needs: [governance, security-gate]") {
		t.Fatalf("expected sequential AI queue `needs: [governance, security-gate]` in %s", wfPath)
	}
	if !strings.Contains(content, "reusable-arbitration-gate.yml@v2") {
		t.Fatalf("expected reusable-arbitration-gate.yml@v2 in %s", wfPath)
	}
	if !strings.Contains(content, "reusable-semantic-release.yml@v2") {
		t.Fatalf("expected reusable-semantic-release.yml@v2 in %s", wfPath)
	}
	badSecretRe := regexp.MustCompile(`[^\{]\$\{\s*secrets\.`)
	if badSecretRe.MatchString(content) {
		t.Fatalf("found malformed single-brace secret expression in %s", wfPath)
	}
	if strings.Count(content, "${{ secrets.GEMINI_API_KEY }}") != 2 {
		t.Fatalf("expected 2 double-brace GEMINI_API_KEY secret expressions in %s", wfPath)
	}
}
