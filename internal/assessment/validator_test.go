package assessment

import (
	"context"
	"encoding/json"
	"iter"
	"strings"
	"testing"
	"time"

	"google.golang.org/adk/v2/model"
	"google.golang.org/genai"
	"skyshield/internal/agent"
	"skyshield/internal/claims"
	"skyshield/internal/evidence"
	"skyshield/internal/policies"
)

type mockLLM struct {
	responseText string
	lastPrompt   string
}

func (m *mockLLM) Name() string { return "mock-llm" }

func (m *mockLLM) GenerateContent(_ context.Context, req *model.LLMRequest, _ bool) iter.Seq2[*model.LLMResponse, error] {
	if req != nil {
		for _, content := range req.Contents {
			for _, part := range content.Parts {
				m.lastPrompt += part.Text
			}
		}
	}
	return func(yield func(*model.LLMResponse, error) bool) {
		yield(&model.LLMResponse{
			Content:      genai.NewContentFromText(m.responseText, genai.RoleModel),
			TurnComplete: true,
		}, nil)
	}
}

func float64Ptr(v float64) *float64 { return &v }

func sampleTestInput() ClaimAssessmentInput {
	return ClaimAssessmentInput{
		Claim: claims.ClaimDetails{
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
		Policy: policies.Policy{
			PolicyID:      "POL-501",
			PolicyVersion: "v1.0",
			Content: `# SkyShield Flight Protection Policy — Version 1.0
## Flight delay
A fixed benefit of USD 300 is payable where the insured flight arrives at least 3 hours later than its scheduled arrival time. Delays caused by the traveller arriving late for check-in are not covered.
## Baggage loss or damage
Loss benefit: up to USD 1,200 where the airline confirms the checked baggage is lost.
## Exclusions
No benefit is payable for losses caused by intentional acts, fraud, or events occurring before policy purchase.`,
		},
		Evidence: []evidence.Evidence{
			{EvidenceID: "EV-1001-A", ClaimID: "SS-1001", Content: "Airline delay notification: delayed 4 hours 5 minutes."},
			{EvidenceID: "EV-1001-B", ClaimID: "SS-1001", Content: "Boarding pass for CUS-501."},
		},
	}
}

func validSampleRecommendation() *ClaimRecommendation {
	return &ClaimRecommendation{
		ClaimID:                         "SS-1001",
		PolicyID:                        "POL-501",
		PolicyVersion:                   "v1.0",
		EvidenceIDs:                     []string{"EV-1001-A", "EV-1001-B"},
		PolicySectionReferences:         []string{"Flight delay"},
		EligibilityAssessment:           EligibilityEligible,
		EligibilityExplanation:          "Flight arrival delay of 4h05m exceeds the 3-hour policy threshold.",
		Recommendation:                  RecommendationApprove,
		RoutingReason:                   "All policy requirements are met and claimed amount does not exceed $1,000.",
		PotentialPolicyBenefitAmountUSD: float64Ptr(300.00),
		BenefitCalculation:              "Policy v1.0 provides a fixed benefit of USD 300.00 for eligible flight delays regardless of higher claimed expenses ($450.00).",
		ApplicablePolicyClauses: []PolicyClauseExplanation{
			{
				SectionReference: "Flight delay",
				Explanation:      "Fixed USD 300 benefit applies when arrival is at least 3 hours late and not caused by late check-in.",
			},
		},
		EvidenceAnalysis: []EvidenceAnalysisItem{
			{
				EvidenceID:    "EV-1001-A",
				Establishes:   "Confirms flight arrival delay of 4 hours 5 minutes.",
				SupportStatus: EvidenceSupports,
			},
			{
				EvidenceID:    "EV-1001-B",
				Establishes:   "Confirms claimant held a boarding pass for the flight.",
				SupportStatus: EvidenceSupports,
			},
		},
		FinalDecisionStatus: FinalDecisionPendingHumanReview,
	}
}

func TestCleanJSONResponse(t *testing.T) {
	rawMarkdown := "Here is the result:\n```json\n{\"claim_id\": \"SS-1001\"}\n```\nDone."
	if got := CleanJSONResponse(rawMarkdown); got != `{"claim_id": "SS-1001"}` {
		t.Fatalf("CleanJSONResponse failed: got %q", got)
	}
}

func TestParseClaimRecommendation_NullableVsZeroBenefit(t *testing.T) {
	rawNull := `{
		"claim_id": "SS-1001",
		"policy_id": "POL-501",
		"policy_version": "v1.0",
		"evidence_ids": ["EV-1001-B"],
		"policy_section_references": ["Flight delay"],
		"eligibility_assessment": "INDETERMINATE",
		"eligibility_explanation": "Arrival time evidence missing.",
		"recommendation": "FORWARDED_TO_HUMAN",
		"routing_reason": "Requires human follow-up for missing arrival delay record.",
		"potential_policy_benefit_amount_usd": null,
		"benefit_calculation": "Cannot be determined without arrival delay confirmation.",
		"applicable_policy_clauses": [{"section_reference": "Flight delay", "explanation": "Requires >=3h arrival delay."}],
		"evidence_analysis": [{"evidence_id": "EV-1001-B", "establishes": "Passenger boarded.", "support_status": "INSUFFICIENT", "missing_or_conflicting_info": "Missing EV-1001-A delay record."}],
		"final_decision_status": "PENDING_HUMAN_REVIEW"
	}`

	recNull, err := ParseClaimRecommendation(rawNull)
	if err != nil {
		t.Fatalf("ParseClaimRecommendation (null) error: %v", err)
	}
	if recNull.PotentialPolicyBenefitAmountUSD != nil {
		t.Fatalf("expected nil benefit for JSON null, got %.2f", *recNull.PotentialPolicyBenefitAmountUSD)
	}

	rawZero := `{
		"claim_id": "SS-1001",
		"policy_id": "POL-501",
		"policy_version": "v1.0",
		"evidence_ids": ["EV-1001-A"],
		"policy_section_references": ["Flight delay"],
		"eligibility_assessment": "INELIGIBLE",
		"eligibility_explanation": "Late check-in exclusion applies.",
		"recommendation": "REJECT",
		"routing_reason": "Clear exclusion established.",
		"potential_policy_benefit_amount_usd": 0,
		"benefit_calculation": "No benefit payable due to late check-in exclusion.",
		"applicable_policy_clauses": [{"section_reference": "Flight delay", "explanation": "Delays caused by late check-in are not covered."}],
		"evidence_analysis": [{"evidence_id": "EV-1001-A", "establishes": "Passenger arrived late for check-in.", "support_status": "CONTRADICTS"}],
		"final_decision_status": "PENDING_HUMAN_REVIEW"
	}`

	recZero, err := ParseClaimRecommendation(rawZero)
	if err != nil {
		t.Fatalf("ParseClaimRecommendation (zero) error: %v", err)
	}
	if recZero.PotentialPolicyBenefitAmountUSD == nil || *recZero.PotentialPolicyBenefitAmountUSD != 0 {
		t.Fatalf("expected non-nil *0 benefit for JSON 0, got %v", recZero.PotentialPolicyBenefitAmountUSD)
	}
}

func TestValidateClaimRecommendation_Valid(t *testing.T) {
	input := sampleTestInput()
	rec := validSampleRecommendation()

	if err := ValidateClaimRecommendation(rec, input); err != nil {
		t.Fatalf("expected validation success, got error: %v", err)
	}
}

func TestValidateClaimRecommendation_RejectsInvalidAndUnsupportedReferences(t *testing.T) {
	input := sampleTestInput()

	cases := []struct {
		name   string
		mutate func(*ClaimRecommendation, *ClaimAssessmentInput)
	}{
		{
			name: "ClaimID mismatch",
			mutate: func(r *ClaimRecommendation, _ *ClaimAssessmentInput) {
				r.ClaimID = "SS-9999"
			},
		},
		{
			name: "PolicyID mismatch",
			mutate: func(r *ClaimRecommendation, _ *ClaimAssessmentInput) {
				r.PolicyID = "POLICY-A"
			},
		},
		{
			name: "PolicyVersion mismatch",
			mutate: func(r *ClaimRecommendation, _ *ClaimAssessmentInput) {
				r.PolicyVersion = "v2.0"
			},
		},
		{
			name: "Unsupported policy section reference",
			mutate: func(r *ClaimRecommendation, _ *ClaimAssessmentInput) {
				r.PolicySectionReferences = []string{"Space Travel Exclusion"}
			},
		},
		{
			name: "Unsupported policy clause reference",
			mutate: func(r *ClaimRecommendation, _ *ClaimAssessmentInput) {
				r.ApplicablePolicyClauses = []PolicyClauseExplanation{
					{SectionReference: "Invented Section 99", Explanation: "Made up clause."},
				}
			},
		},
		{
			name: "Empty applicable policy clauses",
			mutate: func(r *ClaimRecommendation, _ *ClaimAssessmentInput) {
				r.ApplicablePolicyClauses = nil
			},
		},
		{
			name: "Unknown evidence ID in evidence_ids",
			mutate: func(r *ClaimRecommendation, _ *ClaimAssessmentInput) {
				r.EvidenceIDs = []string{"EV-9999-Z"}
			},
		},
		{
			name: "Missing evidence ID cited in evidence_ids",
			mutate: func(r *ClaimRecommendation, in *ClaimAssessmentInput) {
				in.Evidence = in.Evidence[1:]
				in.MissingEvidenceIDs = []string{"EV-1001-A"}
				r.EvidenceIDs = []string{"EV-1001-A"}
			},
		},
		{
			name: "Unknown evidence ID in evidence_analysis",
			mutate: func(r *ClaimRecommendation, _ *ClaimAssessmentInput) {
				r.EvidenceAnalysis = append(r.EvidenceAnalysis, EvidenceAnalysisItem{
					EvidenceID:    "EV-HALLUCINATED",
					Establishes:   "Fabricated doc.",
					SupportStatus: EvidenceSupports,
				})
			},
		},
		{
			name: "Negative benefit",
			mutate: func(r *ClaimRecommendation, _ *ClaimAssessmentInput) {
				r.PotentialPolicyBenefitAmountUSD = float64Ptr(-50)
			},
		},
		{
			name: "APPROVE with nil benefit",
			mutate: func(r *ClaimRecommendation, _ *ClaimAssessmentInput) {
				r.PotentialPolicyBenefitAmountUSD = nil
			},
		},
		{
			name: "APPROVE with INELIGIBLE eligibility",
			mutate: func(r *ClaimRecommendation, _ *ClaimAssessmentInput) {
				r.EligibilityAssessment = EligibilityIneligible
				r.PotentialPolicyBenefitAmountUSD = float64Ptr(0)
			},
		},
		{
			name: "INELIGIBLE with positive benefit",
			mutate: func(r *ClaimRecommendation, _ *ClaimAssessmentInput) {
				r.EligibilityAssessment = EligibilityIneligible
				r.Recommendation = RecommendationReject
				r.PotentialPolicyBenefitAmountUSD = float64Ptr(300)
			},
		},
		{
			name: "Empty eligibility explanation",
			mutate: func(r *ClaimRecommendation, _ *ClaimAssessmentInput) {
				r.EligibilityExplanation = ""
			},
		},
		{
			name: "Empty routing reason",
			mutate: func(r *ClaimRecommendation, _ *ClaimAssessmentInput) {
				r.RoutingReason = " "
			},
		},
		{
			name: "Empty benefit calculation",
			mutate: func(r *ClaimRecommendation, _ *ClaimAssessmentInput) {
				r.BenefitCalculation = ""
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			inCopy := input
			inCopy.Evidence = append([]evidence.Evidence(nil), input.Evidence...)
			rec := validSampleRecommendation()
			tc.mutate(rec, &inCopy)
			if err := ValidateClaimRecommendation(rec, inCopy); err == nil {
				t.Fatalf("expected validation error for %s, got nil", tc.name)
			}
		})
	}
}

func TestApplyDeterministicRules_EscalationAbove1000RetainsEligibilityAndBenefit(t *testing.T) {
	input := sampleTestInput()
	input.Claim.ClaimedAmountUSD = 1250.00

	rec := validSampleRecommendation()
	rec.PotentialPolicyBenefitAmountUSD = float64Ptr(1200.00)
	rec.FinalDecisionStatus = "" // Go must enforce PENDING_HUMAN_REVIEW

	ApplyDeterministicRules(rec, input)

	if rec.EligibilityAssessment != EligibilityEligible {
		t.Fatalf("expected eligibility to remain ELIGIBLE, got %s", rec.EligibilityAssessment)
	}
	if rec.PotentialPolicyBenefitAmountUSD == nil || *rec.PotentialPolicyBenefitAmountUSD != 1200.00 {
		t.Fatalf("expected potential benefit 1200.00 to be retained, got %v", rec.PotentialPolicyBenefitAmountUSD)
	}
	if rec.Recommendation != RecommendationForwardedToHuman {
		t.Fatalf("expected recommendation FORWARDED_TO_HUMAN, got %s", rec.Recommendation)
	}
	if !strings.Contains(rec.RoutingReason, "exceeds the $1000.00 threshold") {
		t.Fatalf("expected routing_reason to include threshold escalation note, got %q", rec.RoutingReason)
	}
	if rec.FinalDecisionStatus != FinalDecisionPendingHumanReview {
		t.Fatalf("expected final_decision_status PENDING_HUMAN_REVIEW, got %q", rec.FinalDecisionStatus)
	}
}

func TestApplyDeterministicRules_AlwaysEnforcesPendingHumanReview(t *testing.T) {
	input := sampleTestInput()
	rec := validSampleRecommendation()
	rec.FinalDecisionStatus = FinalDecisionStatusType("APPROVED")

	ApplyDeterministicRules(rec, input)

	if rec.FinalDecisionStatus != FinalDecisionPendingHumanReview {
		t.Fatalf("expected PENDING_HUMAN_REVIEW to override LLM value, got %q", rec.FinalDecisionStatus)
	}
}

func TestAssessClaim_MockAgent_Scenarios(t *testing.T) {
	t.Run("1_EligibleWithBenefit", func(t *testing.T) {
		input := sampleTestInput()
		payloadBytes, _ := json.Marshal(validSampleRecommendation())
		r, _ := agent.InitAgentWithModel(&mockLLM{responseText: string(payloadBytes)})

		rec, err := AssessClaim(context.Background(), r, input)
		if err != nil {
			t.Fatalf("AssessClaim failed: %v", err)
		}
		if rec.EligibilityAssessment != EligibilityEligible || rec.Recommendation != RecommendationApprove {
			t.Fatalf("unexpected result: eligibility=%s rec=%s", rec.EligibilityAssessment, rec.Recommendation)
		}
		if rec.PotentialPolicyBenefitAmountUSD == nil || *rec.PotentialPolicyBenefitAmountUSD != 300 {
			t.Fatalf("expected potential benefit 300, got %v", rec.PotentialPolicyBenefitAmountUSD)
		}
		if rec.FinalDecisionStatus != FinalDecisionPendingHumanReview {
			t.Fatalf("expected PENDING_HUMAN_REVIEW, got %s", rec.FinalDecisionStatus)
		}
	})

	t.Run("2_IneligibleClearExclusion", func(t *testing.T) {
		input := sampleTestInput()
		exclRec := validSampleRecommendation()
		exclRec.EligibilityAssessment = EligibilityIneligible
		exclRec.EligibilityExplanation = "Passenger arrived late for check-in, triggering an explicit exclusion."
		exclRec.Recommendation = RecommendationReject
		exclRec.RoutingReason = "Clear policy exclusion supported by airline check-in log."
		exclRec.PotentialPolicyBenefitAmountUSD = float64Ptr(0)
		exclRec.BenefitCalculation = "USD 0.00 payable because late check-in delays are explicitly excluded."
		exclRec.EvidenceAnalysis[0].SupportStatus = EvidenceContradicts

		payloadBytes, _ := json.Marshal(exclRec)
		r, _ := agent.InitAgentWithModel(&mockLLM{responseText: string(payloadBytes)})

		rec, err := AssessClaim(context.Background(), r, input)
		if err != nil {
			t.Fatalf("AssessClaim failed: %v", err)
		}
		if rec.EligibilityAssessment != EligibilityIneligible || rec.Recommendation != RecommendationReject {
			t.Fatalf("expected INELIGIBLE + REJECT, got %s + %s", rec.EligibilityAssessment, rec.Recommendation)
		}
		if rec.PotentialPolicyBenefitAmountUSD == nil || *rec.PotentialPolicyBenefitAmountUSD != 0 {
			t.Fatalf("expected *0 benefit on exclusion, got %v", rec.PotentialPolicyBenefitAmountUSD)
		}
	})

	t.Run("3_IndeterminateMissingEvidence", func(t *testing.T) {
		input := sampleTestInput()
		input.Evidence = input.Evidence[1:] // remove EV-1001-A
		input.MissingEvidenceIDs = []string{"EV-1001-A"}

		missRec := validSampleRecommendation()
		missRec.EvidenceIDs = []string{"EV-1001-B"}
		missRec.EligibilityAssessment = EligibilityIndeterminate
		missRec.EligibilityExplanation = "Arrival delay evidence EV-1001-A is missing; boarding pass alone does not confirm delay."
		missRec.Recommendation = RecommendationForwardedToHuman
		missRec.RoutingReason = "Missing required delay evidence must be reviewed by a human."
		missRec.PotentialPolicyBenefitAmountUSD = nil
		missRec.BenefitCalculation = "Benefit cannot be reliably determined without arrival delay confirmation."
		missRec.EvidenceAnalysis = []EvidenceAnalysisItem{
			{
				EvidenceID:        "EV-1001-A",
				Establishes:       "Referenced document is missing.",
				SupportStatus:     EvidenceInsufficient,
				MissingOrConflict: "Missing airline delay notification.",
			},
			{
				EvidenceID:        "EV-1001-B",
				Establishes:       "Confirms passenger boarded flight.",
				SupportStatus:     EvidenceInsufficient,
				MissingOrConflict: "Does not show arrival time or delay.",
			},
		}

		payloadBytes, _ := json.Marshal(missRec)
		r, _ := agent.InitAgentWithModel(&mockLLM{responseText: string(payloadBytes)})

		rec, err := AssessClaim(context.Background(), r, input)
		if err != nil {
			t.Fatalf("AssessClaim failed: %v", err)
		}
		if rec.EligibilityAssessment != EligibilityIndeterminate || rec.Recommendation != RecommendationForwardedToHuman {
			t.Fatalf("expected INDETERMINATE + FORWARDED_TO_HUMAN, got %s + %s", rec.EligibilityAssessment, rec.Recommendation)
		}
		if rec.PotentialPolicyBenefitAmountUSD != nil {
			t.Fatalf("expected nil benefit for INDETERMINATE missing evidence, got %v", *rec.PotentialPolicyBenefitAmountUSD)
		}
	})

	t.Run("4_ConflictingEvidence", func(t *testing.T) {
		input := sampleTestInput()
		conflictRec := validSampleRecommendation()
		conflictRec.EligibilityAssessment = EligibilityIndeterminate
		conflictRec.EligibilityExplanation = "Evidence documents conflict on flight number and delay duration."
		conflictRec.Recommendation = RecommendationForwardedToHuman
		conflictRec.RoutingReason = "Conflicting evidence requires human verification."
		conflictRec.PotentialPolicyBenefitAmountUSD = nil
		conflictRec.BenefitCalculation = "Cannot calculate payable benefit while material facts conflict."
		conflictRec.EvidenceAnalysis = []EvidenceAnalysisItem{
			{
				EvidenceID:        "EV-1001-A",
				Establishes:       "Records delay on flight SS809.",
				SupportStatus:     EvidenceContradicts,
				MissingOrConflict: "Flight number differs from boarding pass EV-1001-B.",
			},
			{
				EvidenceID:        "EV-1001-B",
				Establishes:       "Boarding pass shows flight SS808.",
				SupportStatus:     EvidenceContradicts,
				MissingOrConflict: "Mismatches delay record flight number.",
			},
		}

		payloadBytes, _ := json.Marshal(conflictRec)
		r, _ := agent.InitAgentWithModel(&mockLLM{responseText: string(payloadBytes)})

		rec, err := AssessClaim(context.Background(), r, input)
		if err != nil {
			t.Fatalf("AssessClaim failed: %v", err)
		}
		if rec.EligibilityAssessment != EligibilityIndeterminate || rec.Recommendation != RecommendationForwardedToHuman {
			t.Fatalf("expected INDETERMINATE + FORWARDED_TO_HUMAN, got %s + %s", rec.EligibilityAssessment, rec.Recommendation)
		}
		if rec.EvidenceAnalysis[0].SupportStatus != EvidenceContradicts {
			t.Fatalf("expected CONTRADICTS status preserved, got %s", rec.EvidenceAnalysis[0].SupportStatus)
		}
	})

	t.Run("5_EligibleExceeding1000RetainsEligibilityAndBenefit", func(t *testing.T) {
		input := sampleTestInput()
		input.Claim.ClaimedAmountUSD = 1250.00
		overRec := validSampleRecommendation()
		overRec.PolicySectionReferences = []string{"Baggage loss or damage"}
		overRec.ApplicablePolicyClauses = []PolicyClauseExplanation{
			{SectionReference: "Baggage loss or damage", Explanation: "Loss benefit up to USD 1,200 upon airline confirmation."},
		}
		overRec.PotentialPolicyBenefitAmountUSD = float64Ptr(1200.00)
		overRec.BenefitCalculation = "Claimed $1,250 exceeds the USD 1,200 policy cap; potential benefit is USD 1,200."

		payloadBytes, _ := json.Marshal(overRec)
		r, _ := agent.InitAgentWithModel(&mockLLM{responseText: string(payloadBytes)})

		rec, err := AssessClaim(context.Background(), r, input)
		if err != nil {
			t.Fatalf("AssessClaim failed: %v", err)
		}
		if rec.EligibilityAssessment != EligibilityEligible {
			t.Fatalf("expected ELIGIBLE retained, got %s", rec.EligibilityAssessment)
		}
		if rec.PotentialPolicyBenefitAmountUSD == nil || *rec.PotentialPolicyBenefitAmountUSD != 1200.00 {
			t.Fatalf("expected potential benefit 1200.00 retained, got %v", rec.PotentialPolicyBenefitAmountUSD)
		}
		if rec.Recommendation != RecommendationForwardedToHuman {
			t.Fatalf("expected FORWARDED_TO_HUMAN, got %s", rec.Recommendation)
		}
		if rec.FinalDecisionStatus != FinalDecisionPendingHumanReview {
			t.Fatalf("expected PENDING_HUMAN_REVIEW, got %s", rec.FinalDecisionStatus)
		}
	})

	t.Run("8_InvalidLLMResponseErrors", func(t *testing.T) {
		input := sampleTestInput()
		rBadJSON, _ := agent.InitAgentWithModel(&mockLLM{responseText: "not valid json"})
		if _, err := AssessClaim(context.Background(), rBadJSON, input); err == nil {
			t.Fatal("expected error for malformed JSON")
		}

		badClauseRec := validSampleRecommendation()
		badClauseRec.PolicySectionReferences = []string{"Nonexistent Policy Clause"}
		badBytes, _ := json.Marshal(badClauseRec)
		rBadRef, _ := agent.InitAgentWithModel(&mockLLM{responseText: string(badBytes)})
		if _, err := AssessClaim(context.Background(), rBadRef, input); err == nil {
			t.Fatal("expected error for unsupported policy section reference")
		}
	})
}
