# Module: Claims (`internal/claims`)

## 1. Implementation Status
- **Status:** **Implemented**
- **Test Coverage:** Yes (`internal/claims/loader_test.go`)
- **Dependencies:** Go Standard Library only (`encoding/csv`, `fmt`, `os`, `strconv`, `strings`, `time`)

---

## 2. Package Purpose
The `claims` module encapsulates the core domain entity for insurance claims and provides deterministic parsing of historical claim records from CSV data.

---

## 3. Data Model (`model.go`)

```go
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
```

---

## 4. Key Functions (`loader.go`)

### `LoadClaims(filePath string) ([]Claim, error)`
- Reads a CSV file (e.g., `data/claims.csv`).
- **Header Verification:** Ensures that all 12 expected columns exist and match expected headers.
- **Whitespace Trimming:** Trims all field values and individual semicolon-delimited `evidence_ids` before parsing.
- **Date Parsing:** Parses `policy_purchase_date` and `incident_date` using format `"2006-01-02"`.
- **Numeric Parsing:** Converts `claimed_amount_usd` to `float64` via `strconv.ParseFloat`.
- **Evidence IDs:** Splits semicolon-delimited strings (`"EV-1001-A;EV-1001-B"`) into clean `[]string`.

---

## 5. Security & Isolation Note
`HistoricalStatus` and `HistoricalNotes` are parsed for benchmarking and evaluation purposes only. They **must not** be exposed to `internal/agent` during claim assessment.
