package assessment

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"google.golang.org/adk/v2/runner"
	"skyshield/internal/agent"
)

// HumanEscalationThreshold is the financial threshold ($1,000) above which
// claims must be escalated to human review deterministically.
const HumanEscalationThreshold = 1000.00

// CleanJSONResponse extracts clean JSON content from an LLM response string,
// removing markdown formatting fences (e.g. ```json ... ```) and leading/trailing text.
func CleanJSONResponse(raw string) string {
	s := strings.TrimSpace(raw)
	if strings.Contains(s, "```") {
		idx := strings.Index(s, "```")
		if idx != -1 {
			rest := s[idx+3:]
			if strings.HasPrefix(strings.ToLower(rest), "json") {
				rest = rest[4:]
			}
			endIdx := strings.LastIndex(rest, "```")
			if endIdx != -1 {
				s = strings.TrimSpace(rest[:endIdx])
			} else {
				s = strings.TrimSpace(rest)
			}
		}
	} else {
		start := strings.Index(s, "{")
		end := strings.LastIndex(s, "}")
		if start != -1 && end != -1 && end > start {
			s = s[start : end+1]
		}
	}
	return s
}

// ParseClaimRecommendation parses a raw LLM response into a ClaimRecommendation.
func ParseClaimRecommendation(raw string) (*ClaimRecommendation, error) {
	cleaned := CleanJSONResponse(raw)
	if cleaned == "" {
		return nil, errors.New("empty response received from agent")
	}

	var rec ClaimRecommendation
	if err := json.Unmarshal([]byte(cleaned), &rec); err != nil {
		return nil, fmt.Errorf("failed to unmarshal claim recommendation JSON: %w", err)
	}

	return &rec, nil
}

// ValidateClaimRecommendation validates the recommendation identifiers, enums, benefit semantics,
// policy clause references, evidence references, and analysis items against the input.
func ValidateClaimRecommendation(rec *ClaimRecommendation, input ClaimAssessmentInput) error {
	if rec == nil {
		return errors.New("recommendation cannot be nil")
	}

	// 1. Validate core identifiers against both Claim and Policy inputs.
	if strings.TrimSpace(rec.ClaimID) == "" || rec.ClaimID != input.Claim.ClaimID {
		return fmt.Errorf("recommendation claim_id %q does not match input claim_id %q", rec.ClaimID, input.Claim.ClaimID)
	}
	if strings.TrimSpace(rec.PolicyID) == "" || rec.PolicyID != input.Claim.PolicyID || rec.PolicyID != input.Policy.PolicyID {
		return fmt.Errorf("recommendation policy_id %q does not match input claim policy %q and supplied policy %q", rec.PolicyID, input.Claim.PolicyID, input.Policy.PolicyID)
	}
	if strings.TrimSpace(rec.PolicyVersion) == "" || rec.PolicyVersion != input.Claim.PolicyVersion || rec.PolicyVersion != input.Policy.PolicyVersion {
		return fmt.Errorf("recommendation policy_version %q does not match input claim version %q and supplied policy version %q", rec.PolicyVersion, input.Claim.PolicyVersion, input.Policy.PolicyVersion)
	}

	// 2. Validate eligibility assessment and explanation.
	if !rec.EligibilityAssessment.IsValid() {
		return fmt.Errorf("invalid eligibility_assessment %q: must be ELIGIBLE, INELIGIBLE, or INDETERMINATE", rec.EligibilityAssessment)
	}
	if strings.TrimSpace(rec.EligibilityExplanation) == "" {
		return errors.New("eligibility_explanation cannot be empty")
	}

	// 3. Validate recommendation and routing reason.
	if !rec.Recommendation.IsValid() {
		return fmt.Errorf("invalid recommendation enum %q: must be APPROVE, REJECT, or FORWARDED_TO_HUMAN", rec.Recommendation)
	}
	if strings.TrimSpace(rec.RoutingReason) == "" {
		return errors.New("routing_reason cannot be empty")
	}

	// 4. Validate consistency across eligibility, recommendation, and nullable potential benefit.
	if rec.PotentialPolicyBenefitAmountUSD != nil && *rec.PotentialPolicyBenefitAmountUSD < 0 {
		return fmt.Errorf("potential_policy_benefit_amount_usd cannot be negative: %.2f", *rec.PotentialPolicyBenefitAmountUSD)
	}
	switch rec.Recommendation {
	case RecommendationApprove:
		if rec.EligibilityAssessment != EligibilityEligible {
			return fmt.Errorf("recommendation APPROVE requires eligibility_assessment ELIGIBLE, got %q", rec.EligibilityAssessment)
		}
		if rec.PotentialPolicyBenefitAmountUSD == nil || *rec.PotentialPolicyBenefitAmountUSD <= 0 {
			return errors.New("potential_policy_benefit_amount_usd must be a positive number when recommendation is APPROVE")
		}
	case RecommendationReject:
		if rec.EligibilityAssessment != EligibilityIneligible {
			return fmt.Errorf("recommendation REJECT requires eligibility_assessment INELIGIBLE, got %q", rec.EligibilityAssessment)
		}
	}
	if rec.EligibilityAssessment == EligibilityIneligible {
		if rec.PotentialPolicyBenefitAmountUSD == nil || *rec.PotentialPolicyBenefitAmountUSD != 0 {
			return errors.New("potential_policy_benefit_amount_usd must be 0 when eligibility_assessment is INELIGIBLE")
		}
	}
	if strings.TrimSpace(rec.BenefitCalculation) == "" {
		return errors.New("benefit_calculation cannot be empty")
	}

	// 5. Validate policy section references and applicable policy clauses against supplied policy text.
	if err := validatePolicyReferences(rec, input.Policy.Content); err != nil {
		return err
	}

	// 6. Validate evidence IDs and evidence analysis against supplied/missing evidence.
	if err := validateEvidenceReferences(rec, input); err != nil {
		return err
	}

	return nil
}

func validatePolicyReferences(rec *ClaimRecommendation, policyContent string) error {
	headings := extractPolicyHeadings(policyContent)

	for _, ref := range rec.PolicySectionReferences {
		if !matchesPolicyReference(ref, headings, policyContent) {
			return fmt.Errorf("recommendation cites unsupported policy section reference %q", ref)
		}
	}

	if len(rec.ApplicablePolicyClauses) == 0 {
		return errors.New("applicable_policy_clauses must contain at least one clause explanation")
	}
	for _, clause := range rec.ApplicablePolicyClauses {
		if strings.TrimSpace(clause.SectionReference) == "" {
			return errors.New("applicable_policy_clauses entry has empty section_reference")
		}
		if strings.TrimSpace(clause.Explanation) == "" {
			return fmt.Errorf("applicable_policy_clauses entry %q has empty explanation", clause.SectionReference)
		}
		if !matchesPolicyReference(clause.SectionReference, headings, policyContent) {
			return fmt.Errorf("applicable_policy_clauses cites unsupported policy section %q", clause.SectionReference)
		}
	}

	return nil
}

func extractPolicyHeadings(content string) []string {
	var headings []string
	for _, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			heading := strings.TrimSpace(strings.TrimLeft(trimmed, "#"))
			if heading != "" {
				headings = append(headings, strings.ToLower(heading))
			}
		}
	}
	return headings
}

func matchesPolicyReference(ref string, headings []string, policyContent string) bool {
	cleaned := strings.TrimSpace(ref)
	if cleaned == "" {
		return false
	}

	// Strip optional markdown '#' markers or parenthetical clarifications such as
	// "Flight delay (3-hour threshold)".
	cleaned = strings.TrimSpace(strings.TrimLeft(cleaned, "#"))
	base := cleaned
	if idx := strings.Index(base, "("); idx != -1 {
		base = strings.TrimSpace(base[:idx])
	}

	lowerCleaned := strings.ToLower(cleaned)
	lowerBase := strings.ToLower(base)
	lowerContent := strings.ToLower(policyContent)

	for _, h := range headings {
		if lowerBase == h || lowerCleaned == h || strings.Contains(lowerCleaned, h) {
			return true
		}
	}
	return lowerBase != "" && strings.Contains(lowerContent, lowerBase)
}

func validateEvidenceReferences(rec *ClaimRecommendation, input ClaimAssessmentInput) error {
	missingEvidence := make(map[string]bool, len(input.MissingEvidenceIDs))
	for _, id := range input.MissingEvidenceIDs {
		missingEvidence[id] = true
	}

	suppliedEvidence := make(map[string]bool, len(input.Evidence))
	for _, ev := range input.Evidence {
		suppliedEvidence[ev.EvidenceID] = true
	}

	for _, citedID := range rec.EvidenceIDs {
		if !suppliedEvidence[citedID] || missingEvidence[citedID] {
			return fmt.Errorf("recommendation cites unknown or missing evidence ID %q", citedID)
		}
	}

	for _, item := range rec.EvidenceAnalysis {
		id := strings.TrimSpace(item.EvidenceID)
		if id == "" {
			return errors.New("evidence_analysis entry has empty evidence_id")
		}
		if !item.SupportStatus.IsValid() {
			return fmt.Errorf("evidence_analysis entry %q has invalid support_status %q", id, item.SupportStatus)
		}
		if strings.TrimSpace(item.Establishes) == "" {
			return fmt.Errorf("evidence_analysis entry %q has empty establishes explanation", id)
		}

		if missingEvidence[id] {
			if item.SupportStatus != EvidenceInsufficient {
				return fmt.Errorf("missing evidence ID %q in evidence_analysis must have support_status INSUFFICIENT, got %q", id, item.SupportStatus)
			}
			continue
		}

		if !suppliedEvidence[id] {
			return fmt.Errorf("evidence_analysis cites unknown evidence ID %q", id)
		}
	}

	return nil
}

// ApplyDeterministicRules enforces deterministic Go governance rules:
//  1. FinalDecisionStatus is always PENDING_HUMAN_REVIEW (AI never makes final decisions).
//  2. Claims where ClaimedAmountUSD > $1,000 must be routed to FORWARDED_TO_HUMAN while
//     preserving EligibilityAssessment and PotentialPolicyBenefitAmountUSD.
//  3. Claims with missing referenced evidence are routed to FORWARDED_TO_HUMAN as INDETERMINATE.
func ApplyDeterministicRules(rec *ClaimRecommendation, input ClaimAssessmentInput) {
	rec.FinalDecisionStatus = FinalDecisionPendingHumanReview

	if input.Claim.ClaimedAmountUSD > HumanEscalationThreshold {
		if rec.Recommendation != RecommendationForwardedToHuman {
			rec.Recommendation = RecommendationForwardedToHuman
			escalationNote := fmt.Sprintf(" [Deterministic Escalation: Claimed amount $%.2f exceeds the $%.2f threshold requiring mandatory human review]", input.Claim.ClaimedAmountUSD, HumanEscalationThreshold)
			rec.RoutingReason += escalationNote
		}
	}

	if len(input.MissingEvidenceIDs) > 0 {
		rec.EligibilityAssessment = EligibilityIndeterminate
		rec.PotentialPolicyBenefitAmountUSD = nil
		if rec.Recommendation != RecommendationForwardedToHuman {
			rec.Recommendation = RecommendationForwardedToHuman
			missingNote := fmt.Sprintf(" [Deterministic Escalation: Missing referenced evidence (%s) requires human review]", strings.Join(input.MissingEvidenceIDs, ", "))
			rec.RoutingReason += missingNote
		}
	}
}

// AssessClaim executes an end-to-end assessment for a single claim:
// 1. Serializes ClaimAssessmentInput into JSON.
// 2. Passes the JSON to the ADK agent with an isolated claim-specific session ID.
// 3. Parses the response into ClaimRecommendation.
// 4. Validates all identifiers, policy references, evidence references, and values.
// 5. Enforces deterministic business rules and PENDING_HUMAN_REVIEW status.
func AssessClaim(ctx context.Context, r *runner.Runner, input ClaimAssessmentInput) (*ClaimRecommendation, error) {
	inputJSON, err := json.MarshalIndent(input, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to serialize claim assessment input: %w", err)
	}

	sessionID := fmt.Sprintf("claim-%s", input.Claim.ClaimID)
	userID := input.Claim.CustomerID
	if strings.TrimSpace(userID) == "" {
		userID = "claims-adjuster"
	}

	rawResp, err := agent.RunAgent(ctx, r, userID, sessionID, string(inputJSON))
	if err != nil {
		return nil, fmt.Errorf("agent assessment execution failed for claim %s: %w", input.Claim.ClaimID, err)
	}

	rec, err := ParseClaimRecommendation(rawResp)
	if err != nil {
		return nil, fmt.Errorf("failed to parse agent response: %w\nraw response was:\n%s", err, rawResp)
	}

	if err := ValidateClaimRecommendation(rec, input); err != nil {
		return nil, fmt.Errorf("claim recommendation validation failed: %w", err)
	}

	ApplyDeterministicRules(rec, input)

	return rec, nil
}
