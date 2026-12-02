package claims

import "time"

// ClaimDetails represents sanitized claim data without historical reviewer status or notes.
type ClaimDetails struct {
	ClaimID            string    `json:"claim_id"`
	CustomerID         string    `json:"customer_id"`
	PolicyID           string    `json:"policy_id"`
	PolicyVersion      string    `json:"policy_version"`
	PolicyPurchaseDate time.Time `json:"policy_purchase_date"`
	IncidentDate       time.Time `json:"incident_date"`
	ClaimType          string    `json:"claim_type"`
	ClaimDescription   string    `json:"claim_description"`
	ClaimedAmountUSD   float64   `json:"claimed_amount_usd"`
	EvidenceIDs        []string  `json:"evidence_ids"`
}

// Claim embeds ClaimDetails and includes historical reviewer outcome fields for benchmarking.
type Claim struct {
	ClaimDetails
	HistoricalStatus string `json:"historical_status"`
	HistoricalNotes  string `json:"historical_notes"`
}
