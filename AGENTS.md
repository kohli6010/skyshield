# SkyShield Agent Instructions

Welcome to **SkyShield**, an AI-assisted flight insurance claims assessment system built in Go.

## 1. Project & Business Objective
SkyShield is an automated decision-support platform designed to assist insurance claim adjusters in reviewing flight disruption claims (delay, cancellation, baggage loss/damage, missed connections).

Key operational tenets:
- **Human-in-the-Loop:** The AI system produces **recommendations**, NEVER binding decisions. Every claim requires final human review.
- **Allowed Recommendations:** `APPROVE`, `REJECT`, `FORWARDED_TO_HUMAN`.
- **Hard Financial Threshold:** Any claim with a claimed amount strictly greater than **$1,000** must be automatically escalated to human adjusters (`FORWARDED_TO_HUMAN`). Note that exactly $1,000 is not subject to mandatory escalation under the current rule.
- **Fairness & Evidence Handling:** Insufficient or missing evidence must not result in an automatic rejection; it must be flagged for manual review or clarification.
- **Data Privacy & Context Isolation:** Historical reviewer outcomes (`historical_status`, `historical_reviewer_notes`) exist strictly for benchmarking and MUST NEVER be injected into the AI agent's inference context.

---

## 2. Codebase Navigation Map

```text
skyshield/
├── cmd/
│   ├── api/                # Event producer entry point (cmd/api/main.go) [IMPLEMENTED]
│   └── event/              # Async worker & CSV writer service (cmd/event/) [IMPLEMENTED]
├── internal/               # Core domain & pipeline packages (modular monolith)
│   ├── claims/             # Claims model & CSV loader [IMPLEMENTED]
│   ├── evidence/           # Evidence model & text loader [IMPLEMENTED]
│   ├── policies/           # Policy model & markdown loader [IMPLEMENTED]
│   ├── assessment/         # Data integration, validation & deterministic rules [IMPLEMENTED]
│   ├── agent/              # Google ADK Go v2.6.0 agent & embedded prompt [IMPLEMENTED]
│   ├── config/             # Environment / .env configuration loader [IMPLEMENTED]
│   ├── connection/         # Redis client, connection options & inspector [IMPLEMENTED]
│   ├── events/             # Shared queue event contract [IMPLEMENTED]
│   ├── producer/           # Redis job producer [IMPLEMENTED]
│   ├── queue/              # Asynq task consumer / worker handler [IMPLEMENTED]
│   ├── storage/            # Lock-free single-goroutine CSV writer [IMPLEMENTED]
│   └── review/             # Human review interface & audit logging [PLANNED]
├── data/                   # Simulation datasets & dictionaries
│   ├── claims.csv          # 15 synthetic historical claims
│   ├── policy_metadata.csv # Policy version validity dates and doc mapping
│   ├── policies/           # Policy markdown documents (v1.0, v2.0, v2.1)
│   └── evidence/           # 29 synthetic evidence text files (EV-*.txt)
├── docs/                   # System documentation & module guides
│   ├── project-overview.md
│   ├── business-requirements.md
│   ├── solution-architecture.md
│   └── modules/            # Detailed per-module documentation
├── .agents/
│   └── rules/              # Modular agent governance rules
│       ├── go-conventions.md
│       ├── architecture.md
│       └── ai-agent-guidelines.md
├── Makefile                # Run, test, integration-test, fmt, and vet targets
└── go.mod                  # Go module definition (Go 1.26, ADK v2.6.0, Asynq, godotenv)
```

---

## 3. Developer & AI Agent Working Rules

Before modifying or adding code in this repository, all agents must adhere to the following principles:

1. **Inspect Before Modifying:** Always read existing code, types, and unit tests before proposing changes. The existing codebase is the definitive source of truth.
2. **Small, Focused Changes:** Make surgical, incremental modifications. Never refactor unrelated packages or perform large-scale rewrites.
3. **Zero Overengineering:** Do not add third-party dependencies unless explicitly requested. The project currently relies strictly on the Go standard library (`encoding/csv`, `os`, `path/filepath`, `strconv`, `strings`, `time`).
4. **Preserve Modular Monolith Boundaries:** Keep internal domain packages decoupled. Logic in `internal/claims` must not depend on `internal/assessment`. See [.agents/rules/architecture.md](.agents/rules/architecture.md).
5. **Enforce Determinism in Go:** All hard boundaries (financial caps, date eligibility, JSON validation) must be enforced deterministically in Go code, not left to LLM discretion.
6. **Mandatory Testing:** Every new parser, validator, or business rule must be accompanied by unit tests in a corresponding `*_test.go` file.
7. **Business Rule Immutability:** Never alter business thresholds, allowed recommendations, or exclusion rules without explicit user sign-off.

---

## 4. Documentation Index

- **Project Overview:** [docs/project-overview.md](docs/project-overview.md)
- **Business Requirements:** [docs/business-requirements.md](docs/business-requirements.md)
- **Architecture & Data Flow:** [docs/solution-architecture.md](docs/solution-architecture.md)
- **Module Documentation:**
  - Claims: [docs/modules/claims.md](docs/modules/claims.md)
  - Evidence: [docs/modules/evidence.md](docs/modules/evidence.md)
  - Policies: [docs/modules/policies.md](docs/modules/policies.md)
  - Assessment: [docs/modules/assessment.md](docs/modules/assessment.md)
  - Agent: [docs/modules/agent.md](docs/modules/agent.md)
  - Queue & Async Pipeline: [docs/modules/queue.md](docs/modules/queue.md)
  - Review: [docs/modules/review.md](docs/modules/review.md)
- **Rules & Governance:**
  - Go Coding Conventions: [.agents/rules/go-conventions.md](.agents/rules/go-conventions.md)
  - Architecture Boundaries: [.agents/rules/architecture.md](.agents/rules/architecture.md)
  - AI Safety & Prompt Guidelines: [.agents/rules/ai-agent-guidelines.md](.agents/rules/ai-agent-guidelines.md)
