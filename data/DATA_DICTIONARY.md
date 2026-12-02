# Data Dictionary

| Field | Meaning |
|---|---|
| claim_id | Unique synthetic claim identifier |
| customer_id | Synthetic customer reference |
| policy_id | Synthetic policy product identifier |
| policy_version | Version recorded against the policy |
| policy_purchase_date | Date insurance was purchased |
| incident_date | Date of claimed flight incident |
| claim_type | Normalized incident category |
| claim_description | Customer's narrative |
| claimed_amount_usd | Amount requested, in USD |
| evidence_ids | Semicolon-separated evidence filenames/IDs |
| historical_status | Historical-style manual outcome: APPROVED or REJECTED |
| historical_reviewer_notes | Synthetic note explaining the previous decision |

Policy metadata contains effective-from and effective-to dates. Policy documents are in Markdown format. Evidence records are plain text files.
