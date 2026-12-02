# Module: Policies (`internal/policies`)

## 1. Implementation Status
- **Status:** **Implemented**
- **Test Coverage:** Yes (`internal/policies/loader_test.go`)
- **Dependencies:** Go Standard Library only (`encoding/csv`, `fmt`, `os`, `path/filepath`, `strings`)

---

## 2. Package Purpose
The `policies` module manages insurance policy versions, reads policy documents, extracts policy identifiers and version tags, and preserves the full Markdown policy text for consumption by the assessment engine and AI agent.

---

## 3. Data Model (`model.go`)

```go
package policies

type Policy struct {
	PolicyID      string `json:"policy_id"`
	PolicyVersion string `json:"policy_version"`
	Content       string `json:"content"`
}
```

---

## 4. Key Functions (`loader.go`)

### `LoadPolicies(directory string) ([]Policy, error)`
Reads all `.md` policy files from `directory` and returns a slice of `Policy` structs.
- **Hidden & Non-Markdown File Filtering:** Skips subdirectories, hidden files (e.g., `.gitkeep`, `.DS_Store`), and non-Markdown files.
- **Deterministic Traversal:** Reads entries via `os.ReadDir` which preserves lexicographical ordering.
- **Full Content Preservation:** Reads raw bytes of each Markdown file and preserves the complete document text into `Policy.Content`.
- **Policy ID & Version Extraction:**
  - **Metadata Lookup (Primary):** Searches for `policy_metadata.csv` in `directory` or its parent directory (`..`). If present, maps `document_file` (e.g. `policy_v1.0.md`) to `policy_product_id` (`POLICY-A`) and `policy_version` (`v1.0`).
  - **Filename Convention (Fallback):** If metadata is absent, parses base filename tokens (e.g. `policy_v1.0.md` or `POLICY-A_v1.0.md`), separating the prefix (defaulting to `POLICY-A` if omitted or generic) and version suffix (`v1.0`).

---

## 5. Architectural Inconsistencies & Open Questions
- In `data/claims.csv`, claims specify individual synthetic policy IDs (e.g. `POL-501` to `POL-515`) alongside `policy_version` (e.g. `v1.0`). Meanwhile, `data/policy_metadata.csv` identifies the overall product as `POLICY-A`. The loader associates `PolicyID` as `POLICY-A` based on the product metadata.
- Open question: When a claim's `policy_purchase_date` does not match the effective date window of its specified `policy_version`, the assessment engine must deterministically escalate the claim to human review (`FORWARDED_TO_HUMAN`).
