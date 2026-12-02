//go:build integration

package assessment

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"skyshield/internal/agent"
	"skyshield/internal/claims"
	"skyshield/internal/evidence"
	"skyshield/internal/policies"
)

func loadIntegrationDataset(t *testing.T) ([]claims.Claim, []policies.Policy, []evidence.Evidence) {
	t.Helper()

	claimsList, err := claims.LoadClaims(filepath.Join("..", "..", "data", "claims.csv"))
	if err != nil {
		t.Fatalf("LoadClaims failed: %v", err)
	}
	policyList, err := policies.LoadPolicies(filepath.Join("..", "..", "data", "policies"))
	if err != nil {
		t.Fatalf("LoadPolicies failed: %v", err)
	}
	evidenceList, err := evidence.LoadEvidence(filepath.Join("..", "..", "data", "evidence"))
	if err != nil {
		t.Fatalf("LoadEvidence failed: %v", err)
	}

	return claimsList, policyList, evidenceList
}

func TestAssessClaim_MissingEvidence_Integration(t *testing.T) {
	if os.Getenv("OPENROUTER_API_KEY") == "" {
		t.Skip("skipping integration test: OPENROUTER_API_KEY not configured")
	}

	claimsList, policyList, evidenceList := loadIntegrationDataset(t)

	var filteredEvidence []evidence.Evidence
	for _, ev := range evidenceList {
		if ev.EvidenceID == "EV-1001-A" {
			continue
		}
		filteredEvidence = append(filteredEvidence, ev)
	}

	input, err := BuildAssessmentInput(claimsList[0], policyList, filteredEvidence)
	if !errors.Is(err, ErrMissingEvidence) {
		t.Fatalf("expected ErrMissingEvidence, got: %v", err)
	}

	ctx := context.Background()
	r, err := agent.InitAgent(ctx)
	if err != nil {
		t.Fatalf("InitAgent failed: %v", err)
	}

	rec, err := AssessClaim(ctx, r, input)
	if err != nil {
		t.Fatalf("AssessClaim failed: %v", err)
	}

	recJSON, _ := json.MarshalIndent(rec, "", "  ")
	t.Logf("Missing evidence assessment result:\n%s", string(recJSON))

	if rec.EligibilityAssessment != EligibilityIndeterminate {
		t.Fatalf("expected INDETERMINATE eligibility, got %s", rec.EligibilityAssessment)
	}
	if rec.Recommendation != RecommendationForwardedToHuman {
		t.Fatalf("expected FORWARDED_TO_HUMAN when arrival delay evidence is missing, got %s", rec.Recommendation)
	}
	if rec.PotentialPolicyBenefitAmountUSD != nil {
		t.Fatalf("expected nil potential benefit when indeterminate, got %.2f", *rec.PotentialPolicyBenefitAmountUSD)
	}
	if rec.FinalDecisionStatus != FinalDecisionPendingHumanReview {
		t.Fatalf("expected PENDING_HUMAN_REVIEW, got %s", rec.FinalDecisionStatus)
	}
}

func TestAssessClaim_ExplicitExclusion_Integration(t *testing.T) {
	if os.Getenv("OPENROUTER_API_KEY") == "" {
		t.Skip("skipping integration test: OPENROUTER_API_KEY not configured")
	}

	claimsList, policyList, evidenceList := loadIntegrationDataset(t)

	claim := claimsList[0]
	claim.EvidenceIDs = append([]string(nil), claim.EvidenceIDs...)
	claim.EvidenceIDs = append(claim.EvidenceIDs, "EV-1001-C")

	extendedEvidence := append([]evidence.Evidence(nil), evidenceList...)
	extendedEvidence = append(extendedEvidence, evidence.Evidence{
		EvidenceID: "EV-1001-C",
		ClaimID:    "SS-1001",
		Content:    "Official airline check-in and gate log for CUS-501 on 2025-02-03: records confirm passenger CUS-501 arrived late for check-in after check-in closure and that the traveller's late arrival for check-in caused the delay claimed under SS-1001.",
	})

	input, err := BuildAssessmentInput(claim, policyList, extendedEvidence)
	if err != nil {
		t.Fatalf("BuildAssessmentInput failed: %v", err)
	}

	ctx := context.Background()
	r, err := agent.InitAgent(ctx)
	if err != nil {
		t.Fatalf("InitAgent failed: %v", err)
	}

	rec, err := AssessClaim(ctx, r, input)
	if err != nil {
		t.Fatalf("AssessClaim failed: %v", err)
	}

	recJSON, _ := json.MarshalIndent(rec, "", "  ")
	t.Logf("Explicit exclusion assessment result:\n%s", string(recJSON))

	if rec.EligibilityAssessment != EligibilityIneligible {
		t.Fatalf("expected INELIGIBLE due to explicit exclusion, got %s", rec.EligibilityAssessment)
	}
	if rec.Recommendation != RecommendationReject {
		t.Fatalf("expected REJECT due to explicit late check-in exclusion, got %s", rec.Recommendation)
	}
	if rec.PotentialPolicyBenefitAmountUSD == nil || *rec.PotentialPolicyBenefitAmountUSD != 0 {
		t.Fatalf("expected *0 benefit when rejected, got %v", rec.PotentialPolicyBenefitAmountUSD)
	}
	if rec.FinalDecisionStatus != FinalDecisionPendingHumanReview {
		t.Fatalf("expected PENDING_HUMAN_REVIEW, got %s", rec.FinalDecisionStatus)
	}
}
