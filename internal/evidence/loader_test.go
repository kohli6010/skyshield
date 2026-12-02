package evidence_test

import (
	"path/filepath"
	"testing"

	"skyshield/internal/evidence"
)

func TestLoadEvidence(t *testing.T) {
	dir := filepath.Join("..", "..", "data", "evidence")
	records, err := evidence.LoadEvidence(dir)
	if err != nil {
		t.Fatalf("LoadEvidence failed: %v", err)
	}

	if len(records) != 29 {
		t.Fatalf("expected 29 evidence records, got %d", len(records))
	}

	first := records[0]
	if first.EvidenceID != "EV-1001-A" {
		t.Errorf("expected EV-1001-A, got %s", first.EvidenceID)
	}
	if first.ClaimID != "SS-1001" {
		t.Errorf("expected SS-1001, got %s", first.ClaimID)
	}
	if first.Content == "" {
		t.Errorf("expected non-empty content")
	}
}
