# SkyShield Initial Claims Dataset — Simulation Pack

IMPORTANT: All records, customers, claims, policy documents, dates, amounts, reviewer notes and evidence in this pack are synthetic and were generated solely for the SkyShield client simulation. They are not real insurance records or legal policy wording.

## Contents
- `claims.csv`: 15 historical-style claim records and prior statuses.
- `policy_metadata.csv`: policy version effective-date mapping.
- `policies/`: three fictional policy versions (v1.0, v2.0, v2.1).
- `evidence/`: synthetic text evidence files referenced by `evidence_ids`.

## Suggested data-discovery cautions
- Historical status is a comparison label, not ground truth.
- The > USD 1,000 human-review rule is a current project rule and applies even if a historical status says approved/rejected.
- Exactly USD 1,000 is not greater than USD 1,000 under the stated rule.
- Missing-evidence handling remains a business decision and is intentionally unresolved.
- Some evidence contains mismatches or contradictions; do not silently resolve them.
- Policy purchase date and explicit policy version are both present in this generated sample. Verify that the version is within the metadata effective period.
- The sample is intentionally small and not statistically representative of production claim volumes.
