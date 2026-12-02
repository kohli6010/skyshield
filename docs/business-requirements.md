# SkyShield — Business Requirements

This document codifies the agreed functional and business constraints governing SkyShield.

## 1. System Role & Authority
1. **Advisory Decision Support:** SkyShield is strictly a recommendation engine. It does not possess authority to finalize, pay, or decline insurance claims autonomously.
2. **Mandatory Human Review:** Every claim processed by the system must be presented to a human claim adjuster alongside the agent's recommendation and supporting rationale.
3. **Auditability:** All recommendations must be traceable to explicit evidence artifacts and specific policy wording.

---

## 2. Allowed Recommendation States
The recommendation generated for a claim must be exactly one of the following three values:

| Recommendation | Criteria |
|---|---|
| `APPROVE` | The policy was active on the purchase date; the incident occurred within the coverage period; the event type is covered; minimum disruption thresholds are satisfied; valid supporting evidence is present; no exclusions apply. |
| `REJECT` | A clear, non-ambiguous policy exclusion applies (e.g. passenger arrived late for check-in; separate-ticket connection; cancellation due to severe weather under policy v2.0/v2.1). |
| `FORWARDED_TO_HUMAN` | The claim exceeds the financial threshold ($1,000); evidence is missing or contradictory; flight numbers do not match; or any ambiguity prevents a confident recommendation. |

---

## 3. Deterministic Business Rules

### Rule 1: The $1,000 Financial Escalation Cap
- Any claim where `ClaimedAmountUSD > 1000.00` must be immediately assigned `FORWARDED_TO_HUMAN`.
- **Strict Boundary Definition:** The escalation applies strictly to amounts **greater than $1,000.00**.
  - Example: A claim of `$1,000.00` is **NOT** automatically escalated by this rule and can receive an `APPROVE` recommendation if all other conditions are met.
  - Example: A claim of `$1,001.00` must be escalated to a human.
- This rule is deterministic and must be enforced by Go code prior to or in conjunction with AI assessment.

### Rule 2: Evidence Sufficiency & Non-Rejection
- **Lack of evidence must NOT result in a `REJECT` recommendation.**
- If required documents are absent (e.g., flight cancellation claimed but only a booking confirmation is provided), the recommendation must be `FORWARDED_TO_HUMAN` or marked for evidence gathering. Rejection is reserved solely for verified policy violations and explicit exclusions.

### Rule 3: Policy Version Validity Window
- Policies are versioned (`v1.0`, `v2.0`, `v2.1`), each with explicit `effective_from` and `effective_to` dates.
- A claim must be assessed against the policy version in effect on the claim's `policy_purchase_date`.
- If a claim references a policy version inconsistent with its purchase date, the inconsistency must be flagged and escalated.

### Rule 4: Context Isolation (Anti-Bias Protection)
- Historical records contain `historical_status` and `historical_reviewer_notes`.
- These fields represent past human decisions and may contain legacy biases, outdated rules, or manual judgment calls.
- **Requirement:** Historical status and notes must NEVER be included in the prompt or context supplied to the AI model. They are reserved exclusively for offline evaluation against benchmarks.

---

## 4. Disruption-Specific Coverage Guidelines

### Flight Delay
- Delay must be measured at **arrival**, not departure.
- Fixed benefit requires arriving at least **3 hours** later than scheduled.
- Delays caused by the passenger arriving late at check-in are excluded.

### Flight Cancellation
- Operating airline cancelled flight not due to passenger.
- **Policy Difference Alert:**
  - `v1.0`: Rebooking offer does not negate eligibility; severe weather is NOT excluded.
  - `v2.0` & `v2.1`: Cancellation due solely to severe weather or airport closure is explicitly **excluded**.

### Missed Connection
- Requires that all connecting flights be under a **single booking/itinerary**.
- Inbound delay must directly cause the connection failure.
- Separate-ticket connections are universally **excluded**.

### Baggage Loss and Damage
- **Loss:** Requires written confirmation from the airline that baggage is declared lost.
- **Damage:** Covers repair/replacement costs up to version-specific limits.
- **Temporary Essentials:** Excluded in policy versions `v2.0` and `v2.1`.
