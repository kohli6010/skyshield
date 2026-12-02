package assessment_test

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"skyshield/internal/assessment"
	"skyshield/internal/claims"
	"skyshield/internal/evidence"
	"skyshield/internal/policies"
)

func TestBuildAssessmentInput_Success(t *testing.T) {
	claim := claims.Claim{
		ClaimDetails: claims.ClaimDetails{
			ClaimID:            "SS-1001",
			CustomerID:         "CUS-501",
			PolicyID:           "POL-501",
			PolicyVersion:      "v1.0",
			PolicyPurchaseDate: time.Date(2025, 1, 12, 0, 0, 0, 0, time.UTC),
			IncidentDate:       time.Date(2025, 2, 3, 0, 0, 0, 0, time.UTC),
			ClaimType:          "FLIGHT_DELAY",
			ClaimDescription:   "Flight delayed by 4 hours",
			ClaimedAmountUSD:   450.00,
			EvidenceIDs:        []string{"EV-1001-A", "EV-1001-B"},
		},
		HistoricalStatus: "APPROVED",
		HistoricalNotes:  "Sensitive historical note that must not be in assessment input",
	}

	policyList := []policies.Policy{
		{
			PolicyID:      "POL-501",
			PolicyVersion: "v1.0",
			Content:       "# Policy v1.0 terms",
		},
		{
			PolicyID:      "POL-501",
			PolicyVersion: "v2.0",
			Content:       "# Policy v2.0 terms",
		},
	}

	evidenceList := []evidence.Evidence{
		{
			EvidenceID: "EV-1001-A",
			ClaimID:    "SS-1001",
			Content:    "Delay notification for SS-1001",
		},
		{
			EvidenceID: "EV-1001-B",
			ClaimID:    "SS-1001",
			Content:    "Boarding pass for SS-1001",
		},
	}

	input, err := assessment.BuildAssessmentInput(claim, policyList, evidenceList)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	// 1. Verify Claim Details
	if input.Claim.ClaimID != "SS-1001" {
		t.Errorf("expected ClaimID SS-1001, got %s", input.Claim.ClaimID)
	}
	if input.Claim.ClaimedAmountUSD != 450.00 {
		t.Errorf("expected amount 450, got %f", input.Claim.ClaimedAmountUSD)
	}

	// 2. Verify Policy resolution
	if input.Policy.PolicyID != "POL-501" || input.Policy.PolicyVersion != "v1.0" {
		t.Errorf("expected resolved policy POL-501 v1.0, got %s %s", input.Policy.PolicyID, input.Policy.PolicyVersion)
	}

	// 3. Verify Evidence resolution
	if len(input.Evidence) != 2 {
		t.Fatalf("expected 2 evidence items, got %d", len(input.Evidence))
	}
	if input.Evidence[0].EvidenceID != "EV-1001-A" || input.Evidence[1].EvidenceID != "EV-1001-B" {
		t.Errorf("unexpected evidence items: %v", input.Evidence)
	}
	if len(input.MissingEvidenceIDs) != 0 {
		t.Errorf("expected 0 missing evidence IDs, got %v", input.MissingEvidenceIDs)
	}
}

func TestBuildAssessmentInput_MissingPolicyReference(t *testing.T) {
	claim := claims.Claim{
		ClaimDetails: claims.ClaimDetails{
			ClaimID:       "SS-9999",
			PolicyID:      "POL-UNKNOWN",
			PolicyVersion: "v9.9",
			EvidenceIDs:   []string{"EV-1001-A"},
		},
	}

	policyList := []policies.Policy{
		{
			PolicyID:      "POL-501",
			PolicyVersion: "v1.0",
			Content:       "# Policy content",
		},
	}

	evidenceList := []evidence.Evidence{
		{
			EvidenceID: "EV-1001-A",
			Content:    "Evidence text",
		},
	}

	input, err := assessment.BuildAssessmentInput(claim, policyList, evidenceList)
	if err == nil {
		t.Fatalf("expected error for missing policy, got nil")
	}

	if !errors.Is(err, assessment.ErrMissingPolicy) {
		t.Errorf("expected error to wrap ErrMissingPolicy, got: %v", err)
	}

	// Policy should be zero-value when unresolved
	if input.Policy.PolicyVersion != "" {
		t.Errorf("expected empty policy version on failure, got %s", input.Policy.PolicyVersion)
	}
}

func TestBuildAssessmentInput_MissingEvidenceReference(t *testing.T) {
	claim := claims.Claim{
		ClaimDetails: claims.ClaimDetails{
			ClaimID:       "SS-1001",
			PolicyID:      "POL-501",
			PolicyVersion: "v1.0",
			EvidenceIDs:   []string{"EV-EXISTING", "EV-MISSING-1", "EV-MISSING-2"},
		},
	}

	policyList := []policies.Policy{
		{
			PolicyID:      "POL-501",
			PolicyVersion: "v1.0",
			Content:       "# Policy content",
		},
	}

	evidenceList := []evidence.Evidence{
		{
			EvidenceID: "EV-EXISTING",
			Content:    "Present evidence text",
		},
	}

	input, err := assessment.BuildAssessmentInput(claim, policyList, evidenceList)
	if err == nil {
		t.Fatalf("expected error for missing evidence, got nil")
	}

	if !errors.Is(err, assessment.ErrMissingEvidence) {
		t.Errorf("expected error to wrap ErrMissingEvidence, got: %v", err)
	}

	// Check that partial evidence is preserved
	if len(input.Evidence) != 1 || input.Evidence[0].EvidenceID != "EV-EXISTING" {
		t.Errorf("expected 1 existing evidence item, got %v", input.Evidence)
	}

	// Check that missing evidence IDs are explicitly recorded
	if len(input.MissingEvidenceIDs) != 2 {
		t.Fatalf("expected 2 missing evidence IDs, got %d", len(input.MissingEvidenceIDs))
	}
	if input.MissingEvidenceIDs[0] != "EV-MISSING-1" || input.MissingEvidenceIDs[1] != "EV-MISSING-2" {
		t.Errorf("unexpected missing evidence IDs: %v", input.MissingEvidenceIDs)
	}
}

func TestBuildAssessmentInput_BothPolicyAndEvidenceMissing(t *testing.T) {
	claim := claims.Claim{
		ClaimDetails: claims.ClaimDetails{
			ClaimID:       "SS-1001",
			PolicyID:      "NON_EXISTENT_POLICY",
			PolicyVersion: "v9.0",
			EvidenceIDs:   []string{"EV-MISSING"},
		},
	}

	input, err := assessment.BuildAssessmentInput(claim, nil, nil)
	if err == nil {
		t.Fatalf("expected error, got nil")
	}

	if !errors.Is(err, assessment.ErrMissingPolicy) {
		t.Errorf("expected error to wrap ErrMissingPolicy")
	}
	if !errors.Is(err, assessment.ErrMissingEvidence) {
		t.Errorf("expected error to wrap ErrMissingEvidence")
	}
	if len(input.MissingEvidenceIDs) != 1 || input.MissingEvidenceIDs[0] != "EV-MISSING" {
		t.Errorf("expected missing evidence recorded, got %v", input.MissingEvidenceIDs)
	}
}

func TestLoadAndBuildAssessmentInputs_ActualData(t *testing.T) {
	claimsPath := filepath.Join("..", "..", "data", "claims.csv")
	policiesDir := filepath.Join("..", "..", "data", "policies")
	evidenceDir := filepath.Join("..", "..", "data", "evidence")

	inputs, integrationErrs, err := assessment.LoadAndBuildAssessmentInputs(claimsPath, policiesDir, evidenceDir)
	if err != nil {
		t.Fatalf("LoadAndBuildAssessmentInputs failed: %v", err)
	}

	if len(inputs) != 15 {
		t.Fatalf("expected 15 assessment inputs, got %d", len(inputs))
	}

	if len(integrationErrs) != 0 {
		t.Errorf("expected 0 integration errors for real dataset, got %d: %v", len(integrationErrs), integrationErrs)
	}

	// Inspect first claim SS-1001
	first := inputs[0]
	if first.Claim.ClaimID != "SS-1001" {
		t.Errorf("expected SS-1001, got %s", first.Claim.ClaimID)
	}
	if first.Policy.PolicyID != "POL-501" {
		t.Errorf("expected policy ID POL-501 matching claim, got %s", first.Policy.PolicyID)
	}
	if first.Policy.PolicyVersion != "v1.0" {
		t.Errorf("expected policy v1.0, got %s", first.Policy.PolicyVersion)
	}
	if len(first.Evidence) != 2 {
		t.Errorf("expected 2 evidence records for SS-1001, got %d", len(first.Evidence))
	}
	if len(first.MissingEvidenceIDs) != 0 {
		t.Errorf("expected no missing evidence for SS-1001, got %v", first.MissingEvidenceIDs)
	}
}

func TestBuildAssessmentInput_ReconcilesProductPolicyID(t *testing.T) {
	claim := claims.Claim{
		ClaimDetails: claims.ClaimDetails{
			ClaimID:       "SS-1001",
			PolicyID:      "POL-501",
			PolicyVersion: "v1.0",
			EvidenceIDs:   []string{"EV-1001-A"},
		},
	}

	policyList := []policies.Policy{
		{
			PolicyID:      "POLICY-A",
			PolicyVersion: "v1.0",
			Content:       "# Policy v1.0 wording",
		},
	}

	evidenceList := []evidence.Evidence{
		{
			EvidenceID: "EV-1001-A",
			ClaimID:    "SS-1001",
			Content:    "Delay notice",
		},
	}

	input, err := assessment.BuildAssessmentInput(claim, policyList, evidenceList)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if input.Policy.PolicyID != "POL-501" {
		t.Errorf("expected input.Policy.PolicyID to match claim POL-501, got %s", input.Policy.PolicyID)
	}
	if input.Policy.PolicyVersion != "v1.0" {
		t.Errorf("expected input.Policy.PolicyVersion v1.0, got %s", input.Policy.PolicyVersion)
	}
	// Ensure the original slice element was not mutated
	if policyList[0].PolicyID != "POLICY-A" {
		t.Errorf("expected source policyList[0].PolicyID to remain POLICY-A, got %s", policyList[0].PolicyID)
	}
}
