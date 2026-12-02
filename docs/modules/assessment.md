# Module: Assessment (`internal/assessment`)

## 1. Implementation Status
- **Status:** **Implemented**
  - Data Integration & Models (`model.go`, `assessment.go`): **Implemented**
  - AI Agent Orchestration, Validation & Deterministic Rules (`validator.go`): **Implemented**
- **Test Coverage:**
  - Offline unit tests (`assessment_test.go`, `validator_test.go`)
  - Live OpenRouter integration tests (`validator_integration_test.go` under `//go:build integration`)
- **Dependencies:** `skyshield/internal/agent`, `skyshield/internal/claims`, `skyshield/internal/evidence`, `skyshield/internal/policies`, `google.golang.org/adk/v2/runner`

---

## 2. Package Purpose
The `assessment` module coordinates claim evaluation:
1. Joins sanitized claim details, applicable policy wording, and supporting evidence into `ClaimAssessmentInput`.
2. Serializes `ClaimAssessmentInput` and invokes the ADK agent (`AssessClaim`) with a claim-scoped session ID.
3. Parses and validates `ClaimRecommendation` outputs against the submitted claim, policy, and evidence.
4. Enforces deterministic Go business rules (`ApplyDeterministicRules`).

---

## 3. Data Models (`model.go`)

- `ClaimAssessmentInput`: Bundles sanitized `claims.ClaimDetails`, resolved `policies.Policy`, `[]evidence.Evidence`, and `MissingEvidenceIDs`.
- `ClaimRecommendation`: Holds `claim_id`, `policy_id`, `policy_version`, `evidence_ids`, `policy_section_references`, `recommendation`, `assessed_benefit_amount_usd`, and `rationale`.

---

## 4. Key Functions

### Data Integration (`assessment.go`)
- **`BuildAssessmentInput`:** Resolves the exact policy version matching the claim (preserving `claim.PolicyID` on the resolved policy copy so claim and policy IDs align), links `EvidenceIDs`, records `MissingEvidenceIDs` with `ErrMissingEvidence`, and excludes `HistoricalStatus` and `HistoricalNotes`.
- **`BuildAllAssessmentInputs` / `LoadAndBuildAssessmentInputs`:** Batch integration helpers.

### Execution & Deterministic Rules (`validator.go`)
- **`AssessClaim`:** Marshals `ClaimAssessmentInput` to JSON, invokes `agent.RunAgent` with `sessionID = "claim-" + claim.ClaimID`, parses `ClaimRecommendation`, runs `ValidateClaimRecommendation`, and applies `ApplyDeterministicRules`.
- **`ValidateClaimRecommendation`:** Verifies matching `claim_id`, `policy_id`, and `policy_version` against both input claim and policy, checks `Recommendation.IsValid()`, ensures `assessed_benefit_amount_usd >= 0` (`> 0` for `APPROVE`), requires a non-empty rationale, and rejects citations to unknown or missing evidence IDs.
- **`ApplyDeterministicRules`:**
  - Escalates claims with `ClaimedAmountUSD > 1000.00` to `FORWARDED_TO_HUMAN` while preserving any valid `AssessedBenefitAmountUSD` for human review.
  - Escalates claims with `len(MissingEvidenceIDs) > 0` to `FORWARDED_TO_HUMAN` (resetting `AssessedBenefitAmountUSD` to `0`).
