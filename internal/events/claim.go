package events

const (
	// TaskTypeAssessClaim is the queue task type for claim assessments.
	TaskTypeAssessClaim = "claim:assess"
)

// ClaimAssessmentPayload carries only the minimal identifier needed to load and assess a claim.
type ClaimAssessmentPayload struct {
	ClaimID string `json:"claim_id"`
}

// TaskIDForClaim returns the deterministic task ID used for deduplicating a claim in Redis.
func TaskIDForClaim(claimID string) string {
	return "claim-" + claimID
}
