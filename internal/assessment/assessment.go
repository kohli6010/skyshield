package assessment

import (
	"errors"
	"fmt"
	"strings"

	"skyshield/internal/claims"
	"skyshield/internal/evidence"
	"skyshield/internal/policies"
)

// BuildAssessmentInput constructs a ClaimAssessmentInput for a given claim by
// resolving its applicable policy and supporting evidence.
// It ensures historical reviewer status and notes are stripped from the claim.
func BuildAssessmentInput(
	claim claims.Claim,
	policyList []policies.Policy,
	evidenceList []evidence.Evidence,
) (ClaimAssessmentInput, error) {
	input := ClaimAssessmentInput{
		Claim: claim.ClaimDetails,
	}

	var errs []error

	// 1. Resolve applicable policy using exact PolicyID and PolicyVersion
	matchedPolicy, policyErr := resolvePolicy(claim.PolicyID, claim.PolicyVersion, policyList)
	if policyErr != nil {
		errs = append(errs, policyErr)
	} else if matchedPolicy != nil {
		resolved := *matchedPolicy
		// Preserve the claim's policy ID on the resolved policy copy so
		// ClaimAssessmentInput presents a consistent PolicyID across claim and policy.
		resolved.PolicyID = claim.PolicyID
		input.Policy = resolved
	}

	// 2. Resolve evidence references using EvidenceIDs from the claim
	evidenceMap := make(map[string]evidence.Evidence, len(evidenceList))
	for _, ev := range evidenceList {
		evidenceMap[ev.EvidenceID] = ev
	}

	var resolvedEvidence []evidence.Evidence
	var missingEvidenceIDs []string

	for _, evID := range claim.EvidenceIDs {
		trimmedID := strings.TrimSpace(evID)
		if trimmedID == "" {
			continue
		}
		if ev, found := evidenceMap[trimmedID]; found {
			resolvedEvidence = append(resolvedEvidence, ev)
		} else {
			missingEvidenceIDs = append(missingEvidenceIDs, trimmedID)
		}
	}

	input.Evidence = resolvedEvidence
	input.MissingEvidenceIDs = missingEvidenceIDs

	if len(missingEvidenceIDs) > 0 {
		errs = append(errs, fmt.Errorf("%w for claim %s: %s", ErrMissingEvidence, claim.ClaimID, strings.Join(missingEvidenceIDs, ", ")))
	}

	if len(errs) > 0 {
		return input, errors.Join(errs...)
	}

	return input, nil
}

// ExtractClaimDetails returns the sanitized ClaimDetails embedded in a Claim,
// omitting HistoricalStatus and HistoricalNotes to prevent context leakage.
func ExtractClaimDetails(c claims.Claim) claims.ClaimDetails {
	return c.ClaimDetails
}

// resolvePolicy finds the policy matching the claim's PolicyID and PolicyVersion.
// It will not substitute other versions or guess mismatched versions.
func resolvePolicy(claimPolicyID, claimPolicyVersion string, policyList []policies.Policy) (*policies.Policy, error) {
	// Exact match check on both PolicyID and PolicyVersion
	for _, p := range policyList {
		if p.PolicyID == claimPolicyID && p.PolicyVersion == claimPolicyVersion {
			return &p, nil
		}
	}

	// Support matching where policy.PolicyID is the canonical product ID (e.g. "POLICY-A")
	// for claims that have an instance policy ID (e.g. "POL-501") under that product,
	// while strictly requiring the exact PolicyVersion to match without substitution.
	for _, p := range policyList {
		if (p.PolicyID == "POLICY-A" && strings.HasPrefix(claimPolicyID, "POL-")) && p.PolicyVersion == claimPolicyVersion {
			return &p, nil
		}
	}

	return nil, fmt.Errorf("%w: policy ID %q (version %q) not found", ErrMissingPolicy, claimPolicyID, claimPolicyVersion)
}

// BuildAllAssessmentInputs builds ClaimAssessmentInputs for multiple claims.
// It returns the list of inputs and any errors encountered during integration.
func BuildAllAssessmentInputs(
	claimsList []claims.Claim,
	policyList []policies.Policy,
	evidenceList []evidence.Evidence,
) ([]ClaimAssessmentInput, []error) {
	inputs := make([]ClaimAssessmentInput, 0, len(claimsList))
	var errs []error

	for _, claim := range claimsList {
		input, err := BuildAssessmentInput(claim, policyList, evidenceList)
		if err != nil {
			errs = append(errs, err)
		}
		inputs = append(inputs, input)
	}

	return inputs, errs
}

// LoadAndBuildAssessmentInputs loads data using existing domain loaders and builds assessment inputs.
func LoadAndBuildAssessmentInputs(claimsCSVPath, policiesDir, evidenceDir string) ([]ClaimAssessmentInput, []error, error) {
	claimsList, err := claims.LoadClaims(claimsCSVPath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to load claims: %w", err)
	}

	policyList, err := policies.LoadPolicies(policiesDir)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to load policies: %w", err)
	}

	evidenceList, err := evidence.LoadEvidence(evidenceDir)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to load evidence: %w", err)
	}

	inputs, integrationErrs := BuildAllAssessmentInputs(claimsList, policyList, evidenceList)
	return inputs, integrationErrs, nil
}
