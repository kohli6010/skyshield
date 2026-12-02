# Module: Agent (`internal/agent`)

## 1. Implementation Status
- **Status:** **Implemented**
- **Files:**
  - `skyshield/internal/agent/agent.go`: ADK v2.6.0 initialization (`InitAgent`, `InitAgentWithModel`) and execution (`RunAgent`).
  - `skyshield/internal/agent/prompt.md`: System instruction embedded at compile time via `//go:embed prompt.md`.
  - `skyshield/internal/agent/agent_test.go`: Offline unit tests using a mock `model.LLM`.
  - `skyshield/internal/agent/agent_integration_test.go`: Live OpenRouter integration test (`//go:build integration`).
- **Dependencies:** `google.golang.org/adk/v2` (`v2.6.0`), `google.golang.org/genai`

---

## 2. Package Purpose
The `agent` module wraps Google ADK Go (`v2.6.0`) configured for OpenRouter's Chat Completions API (`openaimodel.APIChatCompletions`). Each claim assessment executes against an isolated session ID (`claim-<claim_id>`) using `AutoCreateSession: true` so unrelated claims never share conversation state.

---

## 3. Prompt Engineering & Context Design

### Input Provided to LLM
Serialized `ClaimAssessmentInput` JSON containing:
- **Sanitized Claim Details:** `claim_id`, `customer_id`, `policy_id`, `policy_version`, `policy_purchase_date`, `incident_date`, `claim_type`, `claim_description`, `claimed_amount_usd`, `evidence_ids`.
- **Policy Wording:** Applicable policy Markdown content.
- **Evidence Documents:** Text content of each resolved evidence ID, plus `missing_evidence_ids` if any references are missing.

### Strictly Forbidden in Prompt
- `historical_status`
- `historical_reviewer_notes`
- Any outcome data from prior human decisions.

---

## 4. Expected Structured LLM Output Schema

Matches `assessment.ClaimRecommendation`:

```json
{
  "type": "object",
  "properties": {
    "claim_id": { "type": "string" },
    "policy_id": { "type": "string" },
    "policy_version": { "type": "string" },
    "evidence_ids": {
      "type": "array",
      "items": { "type": "string" }
    },
    "policy_section_references": {
      "type": "array",
      "items": { "type": "string" }
    },
    "recommendation": {
      "type": "string",
      "enum": ["APPROVE", "REJECT", "FORWARDED_TO_HUMAN"]
    },
    "assessed_benefit_amount_usd": { "type": "number" },
    "rationale": { "type": "string" }
  },
  "required": [
    "claim_id",
    "policy_id",
    "policy_version",
    "evidence_ids",
    "policy_section_references",
    "recommendation",
    "assessed_benefit_amount_usd",
    "rationale"
  ]
}
```

---

## 5. Error & Fallback Behavior
If OpenRouter fails, returns malformed JSON, cites unknown/missing evidence, or emits mismatched IDs/enums, `agent.RunAgent` and `assessment.ValidateClaimRecommendation` return descriptive errors so the worker can retry transient failures or archive unrecoverable errors without silent corruption.
