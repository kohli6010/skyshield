# SkyShield

An AI-assisted flight insurance claims assessment platform built in Go using **Google ADK Go (`v2.6.0`)**, **OpenRouter**, **Redis (`hibiken/asynq`)**, and a lock-free single-writer CSV pipeline.

SkyShield is an **advisory decision-support system**: every assessment ends in `PENDING_HUMAN_REVIEW` so a human adjuster has the full eligibility reasoning, policy clause explanations, evidence analysis, and calculated benefit cap without repeatedly reading the original policy documents.

---

## Architecture

```text
Claims CSV ──▶ cmd/api (Producer) ──▶ Redis Queue (Asynq) ──▶ cmd/event (Workers + ADK Agent)
                                                                        │
                                                                 Results Channel
                                                                        ▼
                                                             Single CSVWriter (internal/storage)
                                                                        │
                                                                        ▼
                                                          output/claim_assessments.csv
```

### Package Structure

| Path | Responsibility |
|---|---|
| `cmd/api` | Producer entrypoint: loads `claims.csv` and enqueues minimal claim events (`{"claim_id": "..."}`) into Redis |
| `cmd/event` | Worker entrypoint: loads datasets, initializes the ADK agent and single CSV writer, consumes Redis tasks, and shuts down gracefully |
| `internal/config` | Loads `.env` via `godotenv` and validates environment configuration |
| `internal/connection` | Initializes and pings the Redis client (`asynq.Client`, `asynq.Inspector`) |
| `internal/events` | Shared event payload and task ID helpers |
| `internal/producer` | Publishes deduplicated tasks into Redis (`TaskID` + `MaxRetry(3)` + `Retention(24h)`) |
| `internal/queue` | Asynq task handler (`Processor`) coordinating claim assessment and persistence acknowledgement |
| `internal/storage` | Single-goroutine, lock-free `CSVWriter` with startup idempotency seeding |
| `internal/agent` | Google ADK Go `v2.6.0` wrapper for OpenRouter Chat Completions + embedded `prompt.md` |
| `internal/assessment` | Data integration (`BuildAssessmentInput`), strict output validation, and deterministic business rules |
| `internal/claims` | Claims CSV loader and sanitization (`ClaimDetails` vs benchmark-only historical fields) |
| `internal/evidence` | Evidence `.txt` loader and claim ID mapping |
| `internal/policies` | Policy Markdown loader and `policy_metadata.csv` resolution |

---

## Key Business & Safety Rules

- **Advisory Only:** `final_decision_status` is deterministically set to `PENDING_HUMAN_REVIEW`. The AI never makes final claim decisions.
- **$1,000 Financial Escalation Cap:** Claims with `claimed_amount_usd > 1000.00` are deterministically routed to `FORWARDED_TO_HUMAN`, while retaining `eligibility_assessment` (e.g., `ELIGIBLE`) and `potential_policy_benefit_amount_usd`.
- **Missing or Conflicting Evidence:** Missing referenced evidence is routed to `FORWARDED_TO_HUMAN` with `eligibility_assessment = INDETERMINATE` and `potential_policy_benefit_amount_usd = null`. Missing evidence never triggers `REJECT`.
- **Zero Context Leakage:** `historical_status` and `historical_reviewer_notes` are stripped before LLM prompt construction.
- **Strict Reference Validation:** Policy section references and evidence IDs returned by the LLM are verified against the actual supplied policy document and evidence files.

---

## Prerequisites

- **Go:** `1.26` or newer
- **Redis:** Running locally or in Docker
- **OpenRouter API Key:** Required by `cmd/event` to invoke the LLM

---

## Configuration

Copy `.env.example` to `.env` inside `skyshield/` and set your API key:

```bash
cp .env.example .env
```

| Variable | Default | Required | Description |
|---|---|---|---|
| `OPENROUTER_API_KEY` | — | Yes (`cmd/event`) | OpenRouter API key (never commit `.env`) |
| `OPENROUTER_MODEL` | `openrouter/free` | No | OpenRouter model identifier |
| `REDIS_ADDR` | `localhost:6379` | No | Redis `host:port` |
| `REDIS_PASSWORD` | `""` | No | Redis password |
| `REDIS_DB` | `0` | No | Redis database index |
| `WORKER_CONCURRENCY` | `3` | No | Max concurrent worker goroutines |
| `OUTPUT_CSV_PATH` | `output/claim_assessments.csv` | No | Destination CSV file written by `cmd/event` |

---

## Running Locally

### 1. Start Redis

Using Homebrew (macOS):
```bash
brew services start redis
# or run in foreground:
redis-server
```

Or using Docker:
```bash
docker run -d --name skyshield-redis -p 6379:6379 redis:7-alpine
```

Verify Redis is reachable:
```bash
redis-cli ping
# Expected output: PONG
```

### 2. Start the Event Worker (`cmd/event`)

In terminal 1, from `skyshield/`:
```bash
make run-event
# or:
go run ./cmd/event
```

### 3. Enqueue Claim Assessments (`cmd/api`)

In terminal 2, from `skyshield/`:
```bash
make run-api
# or:
go run ./cmd/api
```

Press `Ctrl+C` in terminal 1 after processing finishes to shut down the worker gracefully (waits for active assessments and flushes the CSV writer).

---

## Output CSV Schema

Results are written sequentially to `OUTPUT_CSV_PATH` (default: `output/claim_assessments.csv`) with the following columns:

1. `claim_id`
2. `policy_id`
3. `policy_version`
4. `eligibility_assessment` (`ELIGIBLE`, `INELIGIBLE`, `INDETERMINATE`)
5. `eligibility_explanation`
6. `recommendation` (`APPROVE`, `REJECT`, `FORWARDED_TO_HUMAN`)
7. `routing_reason`
8. `potential_policy_benefit_amount_usd` (`""` when `null`/indeterminate, `0.00` when ineligible, or positive dollar amount)
9. `benefit_calculation`
10. `evidence_ids` (`;`-delimited)
11. `policy_section_references` (`;`-delimited)
12. `applicable_policy_clauses` (JSON array)
13. `evidence_analysis` (JSON array)
14. `final_decision_status` (`PENDING_HUMAN_REVIEW`)
15. `assessment_status` (`COMPLETED`)
16. `assessed_at` (RFC3339 UTC timestamp)

### Re-running the Full Dataset

Tasks are retained in Redis for 24 hours (`TaskID("claim-" + claim_id)`) and completed `claim_id`s are tracked in `OUTPUT_CSV_PATH` for idempotency. To re-process everything from scratch:

```bash
redis-cli FLUSHDB
rm -f output/claim_assessments.csv
```

---

## Testing & Development Commands

Run from `skyshield/`:

```bash
make test              # Run fast offline unit tests with -race (uses mock ADK model)
make test-integration  # Run Redis & live OpenRouter integration tests (-tags=integration)
make fmt               # Format Go source files
make vet               # Run go vet
make tidy              # Tidy Go module dependencies
```
