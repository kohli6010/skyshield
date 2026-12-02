# AI Agent Guidelines & Safety Rules

SkyShield integrates Large Language Models to assist claim adjusters. Because insurance claims involve legal terms and financial disbursements, strict safety and governance rules apply.

## 1. Recommendations Only — Never Final Decisions
- The AI agent is strictly an advisory copilot.
- The agent outputs a **recommendation**, a **confidence assessment**, and **explanatory reasoning**.
- Every claim requires human review and confirmation before any payout or denial action.

## 2. Recommendation Taxonomy
The agent must only emit one of three strictly valid recommendation statuses:
1. `APPROVE`: The claim satisfies coverage criteria, incident occurred within policy period, delay/loss thresholds are met, and valid evidence is present.
2. `REJECT`: The claim explicitly violates policy terms (e.g. self-caused delay, weather exclusion under policy v2.0/v2.1, separate-ticket connection).
3. `FORWARDED_TO_HUMAN`: Triggered when:
   - Claimed amount exceeds $1,000 (enforced deterministically in Go).
   - Evidence is missing, contradictory, or inconclusive.
   - Ambiguity exists in event timing or flight numbers.
   - Any scenario requiring human policy interpretation.

## 3. Mandatory Escalation Rules
- **The $1,000 Threshold:** Any claim where `ClaimedAmountUSD > 1000.00` must be designated `FORWARDED_TO_HUMAN`. Note: Exactly $1,000 is NOT escalated by this rule.
- **Missing / Insufficient Evidence:** Insufficient evidence must **NEVER** produce an automatic `REJECT` recommendation. Missing evidence must be flagged for human review or claimant outreach.

## 4. Context Isolation (Anti-Bias & Ground Truth Leakage)
- The dataset includes historical claims with `historical_status` and `historical_reviewer_notes`.
- **CRITICAL RESTRICTION:** These fields must NEVER be included in the LLM prompt or context.
- Historical data is solely for comparing model recommendations against past manual adjuster outcomes during offline analysis.

## 5. Output Format & Validation
- The agent response must be structured JSON containing:
  - `recommendation`: Enum (`APPROVE`, `REJECT`, `FORWARDED_TO_HUMAN`)
  - `reasoning`: Concise, factual explanation grounded in policy terms
  - `cited_evidence`: List of `EvidenceID`s supporting the recommendation
  - `flags`: List of identified anomalies (e.g., flight number mismatch, weather exclusion clause)
- Go code must parse and validate this JSON before returning it to the caller.
