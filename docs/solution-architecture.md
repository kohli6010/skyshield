# SkyShield — Solution Architecture

## 1. Architectural Style
SkyShield follows a **Modular Monolith** architecture pattern in Go. The codebase is organized into cleanly decoupled domain packages inside `internal/`, coordinated by an application orchestration layer.

```mermaid
flowchart TD
    CLI[cmd/api/main.go] --> Assessment[internal/assessment]
    
    subgraph Ingestion ["Domain Loaders (Deterministic)"]
        ClaimsLdr[internal/claims: LoadClaims]
        EvidenceLdr[internal/evidence: LoadEvidence]
        PolicyLdr[internal/policies: LoadPolicies]
    end
    
    Assessment --> ClaimsLdr
    Assessment --> EvidenceLdr
    Assessment --> PolicyLdr
    
    subgraph Data ["Local Datasets"]
        CSVClaims[(claims.csv)] --> ClaimsLdr
        TxtEvidence[(evidence/*.txt)] --> EvidenceLdr
        MDPolicies[(policies/*.md + metadata.csv)] --> PolicyLdr
    end
    
    subgraph Evaluation ["Evaluation Pipeline"]
        Assessment --> DetRules["Deterministic Rules Engine\n(Amount > $1000, Policy Date Window)"]
        Assessment --> Agent["internal/agent: AI Reasoning\n(LLM Prompt + Context Isolation)"]
    end
    
    subgraph Output ["Review & Presentation"]
        Assessment --> Review["internal/review: Human Review\n(Audit Trail, Adjuster Confirmation)"]
    end
```

---

## 2. Component Responsibilities

### `cmd/api` (Application Entry Point)
- Initializes configuration and execution context.
- Invokes loaders and runs the assessment workflow.

### `internal/claims` (Claims Domain)
- Defines the `Claim` struct with full JSON tagging.
- Implements `LoadClaims(filePath string) ([]Claim, error)` which reads and parses `data/claims.csv`.
- Performs whitespace trimming, date parsing (`time.Time`), and numeric conversions (`float64`).

### `internal/evidence` (Evidence Domain)
- Defines the `Evidence` struct (`EvidenceID`, `ClaimID`, `Content`).
- Implements `LoadEvidence(directory string) ([]Evidence, error)` which reads text files (`data/evidence/*.txt`).
- Extracts `ClaimID` from `EvidenceID` based on prefix conventions (`EV-1001-A` $\rightarrow$ `SS-1001`).

### `internal/policies` (Policy Domain)
- Defines the `Policy` struct.
- Ingestion layer (to be completed) to parse `data/policy_metadata.csv` and load markdown policies from `data/policies/*.md`.
- Provides lookup mechanisms to find the active policy version matching a given `policy_purchase_date`.

### `internal/assessment` (Assessment Engine)
- Serves as the central coordinator.
- **Phase 1: Deterministic Filtering:**
  - Evaluates financial threshold (`ClaimedAmountUSD > 1000.00` $\rightarrow$ immediately flags `FORWARDED_TO_HUMAN`).
  - Validates purchase date against policy effective dates.
- **Phase 2: AI Agent Invocation:**
  - Prepares isolated context (Claim details + Evidence content + Active Policy markdown).
  - Explicitly strips `historical_status` and `historical_notes`.
  - Invokes `internal/agent`.
- **Phase 3: Synthesis & Output Validation:**
  - Validates that recommendation conforms to allowed enum (`APPROVE`, `REJECT`, `FORWARDED_TO_HUMAN`).
  - Verifies that evidence references in reasoning exist.

### `internal/agent` (AI Copilot Layer)
- Manages LLM interaction (via OpenRouter or OpenAI-compatible API).
- Constructs structured prompts incorporating policy clauses and raw evidence snippets.
- Enforces strict JSON response schema from the LLM.

### `internal/review` (Human Review & Audit)
- Planned module for human adjuster interface.
- Records final human approval or override alongside agent reasoning for audit logging.

---

## 3. Data Flow & Context Isolation Sequence

```mermaid
sequenceDiagram
    participant Assessor as Assessment Coordinator
    participant GoRules as Go Deterministic Rules
    participant Agent as AI Agent (internal/agent)
    participant LLM as External LLM API
    participant Reviewer as Human Adjuster

    Assessor->>GoRules: Check ClaimedAmountUSD > 1000?
    alt Amount > 1000
        GoRules-->>Assessor: Mandatory Escalation (FORWARDED_TO_HUMAN)
    else Amount <= 1000
        Assessor->>Agent: Evaluate(Claim, PolicyDoc, EvidenceList)
        Note over Assessor,Agent: Strictly excludes historical_status & notes
        Agent->>LLM: Prompt with Policy clauses + Evidence text
        LLM-->>Agent: JSON {recommendation, reasoning, cited_evidence}
        Agent-->>Assessor: Validated Recommendation
    end
    Assessor->>Reviewer: Present claim + recommendation + rationale
    Reviewer-->>Assessor: Final Human Decision (Approved/Denied/Adjusted)
```
