package evidence

type Evidence struct {
	EvidenceID string `json:"evidence_id"`
	ClaimID    string `json:"claim_id"`
	Content    string `json:"content"`
}
