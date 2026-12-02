package policies_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skyshield/internal/policies"
)

func TestLoadPolicies_ActualData(t *testing.T) {
	policiesDir := filepath.Join("..", "..", "data", "policies")
	policyList, err := policies.LoadPolicies(policiesDir)
	if err != nil {
		t.Fatalf("LoadPolicies failed: %v", err)
	}

	if len(policyList) != 3 {
		t.Fatalf("expected 3 policies from actual data, got %d", len(policyList))
	}

	expectedVersions := map[string]bool{
		"v1.0": false,
		"v2.0": false,
		"v2.1": false,
	}

	for _, p := range policyList {
		if p.PolicyID != "POLICY-A" {
			t.Errorf("expected PolicyID 'POLICY-A', got %q", p.PolicyID)
		}

		if _, exists := expectedVersions[p.PolicyVersion]; exists {
			expectedVersions[p.PolicyVersion] = true
		} else {
			t.Errorf("unexpected policy version %q", p.PolicyVersion)
		}

		// Verify Markdown content preservation
		if !strings.Contains(p.Content, "# SkyShield Flight Protection Policy") {
			t.Errorf("expected Markdown title in content for version %s", p.PolicyVersion)
		}
		if !strings.Contains(p.Content, "## Flight delay") {
			t.Errorf("expected '## Flight delay' section in content for version %s", p.PolicyVersion)
		}
		if !strings.Contains(p.Content, "## Exclusions") {
			t.Errorf("expected '## Exclusions' section in content for version %s", p.PolicyVersion)
		}
	}

	for ver, found := range expectedVersions {
		if !found {
			t.Errorf("expected version %s was not found", ver)
		}
	}
}

func TestLoadPolicies_FilenameExtractionWithoutMetadata(t *testing.T) {
	tempDir := t.TempDir()

	doc1 := `# Test Flight Policy
## General conditions
Coverage rules.`
	doc2 := `# Partner Flight Policy
## General conditions
Partner coverage rules.`

	if err := os.WriteFile(filepath.Join(tempDir, "policy_v1.0.md"), []byte(doc1), 0644); err != nil {
		t.Fatalf("failed to write temp policy: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tempDir, "POL-CUSTOM_v3.5.md"), []byte(doc2), 0644); err != nil {
		t.Fatalf("failed to write temp policy: %v", err)
	}

	policyList, err := policies.LoadPolicies(tempDir)
	if err != nil {
		t.Fatalf("LoadPolicies failed: %v", err)
	}

	if len(policyList) != 2 {
		t.Fatalf("expected 2 policies, got %d", len(policyList))
	}

	byVersion := make(map[string]policies.Policy)
	for _, p := range policyList {
		byVersion[p.PolicyVersion] = p
	}

	p1, ok := byVersion["v1.0"]
	if !ok {
		t.Fatalf("expected version v1.0 not found")
	}
	if p1.PolicyID != "POLICY-A" {
		t.Errorf("expected default PolicyID 'POLICY-A', got %q", p1.PolicyID)
	}
	if p1.Content != doc1 {
		t.Errorf("content was not preserved exactly")
	}

	p2, ok := byVersion["v3.5"]
	if !ok {
		t.Fatalf("expected version v3.5 not found")
	}
	if p2.PolicyID != "POL-CUSTOM" {
		t.Errorf("expected PolicyID 'POL-CUSTOM', got %q", p2.PolicyID)
	}
	if p2.Content != doc2 {
		t.Errorf("content was not preserved exactly")
	}
}

func TestLoadPolicies_IgnoresNonMarkdownAndHiddenFiles(t *testing.T) {
	tempDir := t.TempDir()

	validDoc := `# Valid Policy Document`
	if err := os.WriteFile(filepath.Join(tempDir, "policy_v1.0.md"), []byte(validDoc), 0644); err != nil {
		t.Fatalf("failed to write policy: %v", err)
	}
	// Hidden files and non-markdown files
	if err := os.WriteFile(filepath.Join(tempDir, ".gitkeep"), []byte(""), 0644); err != nil {
		t.Fatalf("failed to write .gitkeep: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tempDir, ".DS_Store"), []byte("junk"), 0644); err != nil {
		t.Fatalf("failed to write .DS_Store: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tempDir, "notes.txt"), []byte("notes"), 0644); err != nil {
		t.Fatalf("failed to write notes.txt: %v", err)
	}

	policyList, err := policies.LoadPolicies(tempDir)
	if err != nil {
		t.Fatalf("LoadPolicies failed: %v", err)
	}

	if len(policyList) != 1 {
		t.Fatalf("expected 1 policy, got %d", len(policyList))
	}
	if policyList[0].PolicyVersion != "v1.0" {
		t.Errorf("expected version v1.0, got %q", policyList[0].PolicyVersion)
	}
}

func TestLoadPolicies_NonExistentDirectory(t *testing.T) {
	_, err := policies.LoadPolicies("non_existent_directory_12345")
	if err == nil {
		t.Errorf("expected error for non-existent directory, got nil")
	}
}
