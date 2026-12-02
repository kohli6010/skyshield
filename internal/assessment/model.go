package assessment

import (
	"errors"

	"skyshield/internal/claims"
	"skyshield/internal/evidence"
	"skyshield/internal/policies"
)

var (
	// ErrMissingPolicy indicates a claim's referenced policy version or ID could not be resolved.
	ErrMissingPolicy = errors.New("missing policy reference")
	// ErrMissingEvidence indicates one or more evidence IDs on a claim could not be found.
	ErrMissingEvidence = errors.New("missing evidence reference")
)

// ClaimAssessmentInput bundles all claim-specific context required for assessment,
// pairing the sanitized claim details with its applicable policy and verified evidence.
type ClaimAssessmentInput struct {
	Claim              claims.ClaimDetails `json:"claim"`
	Policy             policies.Policy     `json:"policy"`
	Evidence           []evidence.Evidence `json:"evidence"`
	MissingEvidenceIDs []string            `json:"missing_evidence_ids,omitempty"`
}

// EligibilityAssessmentType represents whether the claim qualifies under policy terms.
type EligibilityAssessmentType string

const (
	EligibilityEligible      EligibilityAssessmentType = "ELIGIBLE"
	EligibilityIneligible    EligibilityAssessmentType = "INELIGIBLE"
	EligibilityIndeterminate EligibilityAssessmentType = "INDETERMINATE"
)

// IsValid checks if the eligibility assessment matches one of the three permitted states.
func (e EligibilityAssessmentType) IsValid() bool {
	switch e {
	case EligibilityEligible, EligibilityIneligible, EligibilityIndeterminate:
		return true
	default:
		return false
	}
}

// RecommendationType represents the allowed advisory routing outcomes from the agent.
type RecommendationType string

const (
	RecommendationApprove          RecommendationType = "APPROVE"
	RecommendationReject           RecommendationType = "REJECT"
	RecommendationForwardedToHuman RecommendationType = "FORWARDED_TO_HUMAN"
)

// IsValid checks if the recommendation matches one of the three permitted states.
func (r RecommendationType) IsValid() bool {
	switch r {
	case RecommendationApprove, RecommendationReject, RecommendationForwardedToHuman:
		return true
	default:
		return false
	}
}

// FinalDecisionStatusType represents the authoritative claim decision status.
type FinalDecisionStatusType string

const (
	// FinalDecisionPendingHumanReview enforces that AI output is strictly advisory.
	FinalDecisionPendingHumanReview FinalDecisionStatusType = "PENDING_HUMAN_REVIEW"
)

// PolicyClauseExplanation explains an applicable policy section or exclusion.
type PolicyClauseExplanation struct {
	SectionReference string `json:"section_reference"`
	Explanation      string `json:"explanation"`
}

// EvidenceSupportStatus describes how an evidence document bears on the claim.
type EvidenceSupportStatus string

const (
	EvidenceSupports     EvidenceSupportStatus = "SUPPORTS"
	EvidenceContradicts  EvidenceSupportStatus = "CONTRADICTS"
	EvidenceInsufficient EvidenceSupportStatus = "INSUFFICIENT"
)

// IsValid checks if the evidence support status is one of the allowed values.
func (s EvidenceSupportStatus) IsValid() bool {
	switch s {
	case EvidenceSupports, EvidenceContradicts, EvidenceInsufficient:
		return true
	default:
		return false
	}
}

// EvidenceAnalysisItem summarizes what a specific evidence document establishes.
type EvidenceAnalysisItem struct {
	EvidenceID        string                `json:"evidence_id"`
	Establishes       string                `json:"establishes"`
	SupportStatus     EvidenceSupportStatus `json:"support_status"`
	MissingOrConflict string                `json:"missing_or_conflicting_info,omitempty"`
}

// ClaimRecommendation represents the structured advisory assessment output for human review.
type ClaimRecommendation struct {
	ClaimID                         string                    `json:"claim_id"`
	PolicyID                        string                    `json:"policy_id"`
	PolicyVersion                   string                    `json:"policy_version"`
	EvidenceIDs                     []string                  `json:"evidence_ids"`
	PolicySectionReferences         []string                  `json:"policy_section_references"`
	EligibilityAssessment           EligibilityAssessmentType `json:"eligibility_assessment"`
	EligibilityExplanation          string                    `json:"eligibility_explanation"`
	Recommendation                  RecommendationType        `json:"recommendation"`
	RoutingReason                   string                    `json:"routing_reason"`
	PotentialPolicyBenefitAmountUSD *float64                  `json:"potential_policy_benefit_amount_usd"`
	BenefitCalculation              string                    `json:"benefit_calculation"`
	ApplicablePolicyClauses         []PolicyClauseExplanation `json:"applicable_policy_clauses"`
	EvidenceAnalysis                []EvidenceAnalysisItem    `json:"evidence_analysis"`
	FinalDecisionStatus             FinalDecisionStatusType   `json:"final_decision_status"`
}
