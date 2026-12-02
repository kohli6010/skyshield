# SkyShield — Project Overview

## 1. Executive Summary
**SkyShield** is an AI-assisted flight insurance claims assessment prototype designed to evaluate disruption and damage claims with speed, consistency, and auditable reasoning.

In modern aviation insurance, adjusters face a deluge of high-frequency, complex claims: flight delays, cancellations, missed connections, lost luggage, and damaged bags. Evaluating these requires checking:
1. Which version of a policy was active when the policy was purchased.
2. Whether the claimed event meets policy thresholds (e.g. 3+ hours delay at arrival).
3. Whether supporting flight telemetry, boarding passes, or damage reports substantiate the claim.
4. Whether policy exclusions (e.g., severe weather exclusions in newer policy versions) apply.

SkyShield acts as an adjuster's intelligent copilot: deterministic Go logic enforces hard business and regulatory rules, while an AI reasoning engine reviews unstructured evidence against relevant policy clauses to produce an evidence-backed recommendation.

---

## 2. Core Philosophy: Human-in-the-Loop
SkyShield does not replace human adjusters and never makes legally binding determinations:
- **Advisory Role:** AI produces **recommendations** (`APPROVE`, `REJECT`, `FORWARDED_TO_HUMAN`).
- **Human Review:** Every claim requires final human approval before payment authorization or denial notification.
- **Mandatory Escalation:** High-value claims (> $1,000) and ambiguous cases automatically route to human specialists.

---

## 3. Current Codebase State

| Layer / Component | Location | Implementation Status | Description |
|---|---|---|---|
| **API Producer** | `cmd/api/` | **Implemented** | Enqueues claim assessment events into Redis. |
| **Event Worker** | `cmd/event/` | **Implemented** | Consumes Redis jobs, runs assessments, persists CSV output. |
| **Claims Domain** | `internal/claims/` | **Implemented** | Model, CSV loader, trimming, unit tests. |
| **Evidence Domain** | `internal/evidence/` | **Implemented** | Model, text file loader, claim ID derivation, unit tests. |
| **Policies Domain** | `internal/policies/` | **Implemented** | Model, markdown loader, metadata resolution, unit tests. |
| **Assessment Engine** | `internal/assessment/` | **Implemented** | Data integration, output validation, and deterministic rules. |
| **AI Agent** | `internal/agent/` | **Implemented** | Google ADK Go v2.6.0 + OpenRouter integration & `prompt.md`. |
| **Config & Connection** | `internal/config/`, `internal/connection/` | **Implemented** | `.env` / env parsing and Redis/Asynq connectivity. |
| **Queue & Storage** | `internal/events/`, `internal/producer/`, `internal/queue/`, `internal/storage/` | **Implemented** | Event contract, producer, worker handler, and single-writer CSV storage. |
| **Review Service** | `internal/review/` | **Planned** | Package not yet created. |
| **Sample Data** | `data/` | **Complete** | 15 claims, 3 policy versions, 29 evidence files. |

---

## 4. Technology Stack
- **Language:** Go 1.26
- **AI Runtime:** Google ADK Go `v2.6.0` (OpenAI Chat Completions adapter targeting OpenRouter)
- **Queue / Config:** Redis + `github.com/hibiken/asynq`, `github.com/joho/godotenv`
- **Data Formats:** CSV (claims, metadata, output), Markdown (policies), Plain Text (evidence), JSON (agent & queue payloads)
