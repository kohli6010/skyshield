# Module: Evidence (`internal/evidence`)

## 1. Implementation Status
- **Status:** **Implemented**
- **Test Coverage:** Yes (`internal/evidence/loader_test.go`)
- **Dependencies:** Go Standard Library only (`fmt`, `os`, `path/filepath`, `strings`)

---

## 2. Package Purpose
The `evidence` module models supporting claim documents (flight telemetry, boarding passes, delay notices, baggage irregularity reports, photos, receipts) and loads them from plain-text storage.

---

## 3. Data Model (`model.go`)

```go
package evidence

type Evidence struct {
	EvidenceID string `json:"evidence_id"`
	ClaimID    string `json:"claim_id"`
	Content    string `json:"content"`
}
```

---

## 4. Key Functions (`loader.go`)

### `LoadEvidence(directory string) ([]Evidence, error)`
- Iterates over all files in `data/evidence`.
- Ignores hidden files (`.DS_Store`, `.gitkeep`) and non-text files.
- Extracts `EvidenceID` from the base filename (e.g., `EV-1001-A.txt` $\rightarrow$ `EV-1001-A`).
- Derives `ClaimID` by calling `deriveClaimID(evidenceID)` (`EV-1001-A` $\rightarrow$ `SS-1001`).
- Reads and trims the file content (`strings.TrimSpace(string(data))`).

---

## 5. Known Data Characteristics & Edge Cases
- **Ambiguities & Mismatches:** Certain evidence records intentionally contain anomalies (e.g. `EV-1014-B.txt` notes a flight number mismatch). The loader accurately preserves these anomalies without attempting silent resolution.
- **Missing Evidence:** Some claims have fewer evidence files than expected or lack essential documents (e.g., `SS-1007` provides only a booking confirmation for a flight cancellation).
