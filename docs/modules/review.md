# Module: Review (`internal/review`)

## 1. Implementation Status
- **Status:** **Planned**
  - Package directory does not yet exist.
- **Test Coverage:** None.

---

## 2. Package Purpose
The `review` module handles the human-in-the-loop interface and auditing. Because SkyShield recommendations are strictly advisory, every claim assessment must be presented to a human adjuster for final sign-off, adjustment, or rejection.

---

## 3. Planned Responsibilities
1. **Presentation Layer:**
   - Expose endpoints or data structures for adjusters to view the claim, evidence documents, agent recommendation, and policy excerpts side-by-side.
2. **Review Record Storage:**
   - Record adjuster decisions (Approved, Rejected, Amount Adjusted) along with adjuster notes.
3. **Audit Trail & Feedback Loop:**
   - Track concordance between agent recommendations and human decisions to monitor accuracy and calibration over time.
   - Maintain immutable audit logs for compliance with insurance regulations.

---

## 4. Planned Data Model
```go
type ReviewDecision struct {
	ReviewID        string    `json:"review_id"`
	ClaimID         string    `json:"claim_id"`
	ReviewerID      string    `json:"reviewer_id"`
	AgentRec        string    `json:"agent_recommendation"`
	FinalDecision   string    `json:"final_decision"` // APPROVED, REJECTED, ADJUSTED
	ApprovedAmount  float64   `json:"approved_amount_usd"`
	ReviewerNotes   string    `json:"reviewer_notes"`
	ReviewedAt      time.Time `json:"reviewed_at"`
}
```
