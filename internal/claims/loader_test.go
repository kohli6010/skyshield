package claims_test

import (
	"os"
	"path/filepath"
	"testing"

	"skyshield/internal/claims"
)

func TestLoadClaims(t *testing.T) {
	csvPath := filepath.Join("..", "..", "data", "claims.csv")
	claimsList, err := claims.LoadClaims(csvPath)
	if err != nil {
		t.Fatalf("LoadClaims failed: %v", err)
	}

	if len(claimsList) != 15 {
		t.Fatalf("expected 15 claims, got %d", len(claimsList))
	}

	first := claimsList[0]
	if first.ClaimID != "SS-1001" {
		t.Errorf("expected SS-1001, got %s", first.ClaimID)
	}
	if first.ClaimedAmountUSD != 450 {
		t.Errorf("expected 450, got %f", first.ClaimedAmountUSD)
	}
	if len(first.EvidenceIDs) != 2 || first.EvidenceIDs[0] != "EV-1001-A" || first.EvidenceIDs[1] != "EV-1001-B" {
		t.Errorf("unexpected evidence IDs: %v", first.EvidenceIDs)
	}
}

func TestLoadClaims_TrimWhitespaces(t *testing.T) {
	csvContent := `claim_id,customer_id,policy_id,policy_version,policy_purchase_date,incident_date,claim_type,claim_description,claimed_amount_usd,evidence_ids,historical_status,historical_reviewer_notes
  SS-2001 , CUS-601 , POL-601 , v1.0 , 2025-01-12 , 2025-02-03 , FLIGHT_DELAY , Delayed flight , 500.50 , EV-1 ; EV-2 , APPROVED , All good `

	tmpFile := filepath.Join(t.TempDir(), "claims_trimmed.csv")
	if err := os.WriteFile(tmpFile, []byte(csvContent), 0644); err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}

	claimsList, err := claims.LoadClaims(tmpFile)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(claimsList) != 1 {
		t.Fatalf("expected 1 claim, got %d", len(claimsList))
	}

	c := claimsList[0]
	if c.ClaimID != "SS-2001" {
		t.Errorf("expected 'SS-2001', got %q", c.ClaimID)
	}
	if c.CustomerID != "CUS-601" {
		t.Errorf("expected 'CUS-601', got %q", c.CustomerID)
	}
	if c.ClaimedAmountUSD != 500.50 {
		t.Errorf("expected 500.50, got %f", c.ClaimedAmountUSD)
	}
	if len(c.EvidenceIDs) != 2 || c.EvidenceIDs[0] != "EV-1" || c.EvidenceIDs[1] != "EV-2" {
		t.Errorf("expected ['EV-1', 'EV-2'], got %v", c.EvidenceIDs)
	}
	if c.HistoricalStatus != "APPROVED" {
		t.Errorf("expected 'APPROVED', got %q", c.HistoricalStatus)
	}
}
