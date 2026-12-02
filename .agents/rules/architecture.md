# Architecture & Boundary Rules

SkyShield is designed as a clean Go **modular monolith**. The following architectural boundaries must be respected.

## 1. Package Structure
```text
cmd/
├── api/         # Producer entry point: loads claims and pushes jobs to Redis
└── event/       # Worker entry point: consumes Redis jobs and writes CSV output

internal/
├── claims/      # Pure domain model and ingestion for claims data
├── evidence/    # Pure domain model and file loader for evidence records
├── policies/    # Domain model, metadata registry, and markdown parser for insurance policies
├── assessment/  # Orchestrates business rule evaluations, validation, and joins domain inputs
├── agent/       # Google ADK v2.6.0 / OpenRouter client and embedded prompt
├── config/      # .env / environment variable configuration loader
├── connection/  # Redis client, connection options, and inspector
├── events/      # Shared queue event/payload contract
├── producer/    # Publishes minimal claim assessment tasks to Redis
├── storage/     # Lock-free single-goroutine CSV persistence
├── queue/       # Asynq worker handler consuming claim assessment tasks
└── review/      # Human review presentation, adjustment logging, and audit records
```

## 2. Dependency Direction & Layering
- **No Circular Dependencies:** Dependencies must flow downward.
  - `claims`, `evidence`, `policies`, `config`, and `events` are leaf packages. They MUST NOT import each other or higher-level orchestration packages.
  - `assessment` imports `claims`, `evidence`, `policies`, and `agent`.
  - `producer` imports `claims` and `events` (never `queue` or `storage`).
  - `queue` imports `assessment`, `claims`, `evidence`, `policies`, `events`, and `storage`.
  - `agent` interacts with LLM providers via Google ADK and accepts normalized prompts.
- **Internal Protection:** Code inside `internal/` cannot be imported outside this repository.
- **Entry Points:**
  - `cmd/api` wires `config`, `connection`, `claims`, and `producer` (separated from `queue`).
  - `cmd/event` wires `config`, `connection`, `agent`, `storage`, and `queue`.

## 3. Separation of Concerns: Deterministic vs. Probabilistic
- **Go owns determinism:**
  - Boundary checks (e.g., Claimed Amount > $1,000).
  - Effective policy date ranges (validating that `policy_purchase_date` falls within the policy version's effective window).
  - Schema validation of LLM outputs (ensuring JSON conforms to required enum recommendations).
- **AI Agent owns qualitative synthesis:**
  - Interpreting narrative descriptions against natural language policy clauses and exclusions.
  - Correlating flight evidence (delays, flight numbers, timestamps) with claims.
  - Providing human-readable reasoning and citing specific evidence IDs.

## 4. Zero Data Leakage Rule
- `historical_status` and `historical_reviewer_notes` belong exclusively to the benchmark evaluation harness.
- Under NO circumstance may `historical_status` or `historical_reviewer_notes` be passed into prompt generation in `internal/agent`.
