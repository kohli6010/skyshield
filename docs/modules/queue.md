# Module: Asynchronous Queue & Pipeline (`internal/queue`, `internal/producer`, `internal/storage`)

## 1. Implementation Status
- **Status:** **Implemented**
- **Separated Packages:**
  - `internal/config`: Environment loading via `github.com/joho/godotenv` and validated configuration (`config.go`, `config_test.go`).
  - `internal/connection`: Redis client (`Init` / `Ping`), connection options, and queue inspector (`redis.go`).
  - `internal/events`: Shared event contract (`TaskTypeAssessClaim`, `ClaimAssessmentPayload`, `TaskIDForClaim` in `claim.go`).
  - `internal/producer`: Publishes minimal `claim_id` tasks to Redis (`producer.go`, `producer_test.go`).
  - `internal/storage`: Lock-free single-goroutine sequential CSV writer (`csv_writer.go`, `csv_writer_test.go`).
  - `internal/queue`: Asynq task handler (`Processor`, `HandleTask`, `RegisterHandlers` in `worker.go`, `worker_test.go`, `queue_integration_test.go`).
- **Dependencies:** `github.com/hibiken/asynq`, `github.com/joho/godotenv`, Go standard library (`encoding/csv`, `encoding/json`, `os`, `path/filepath`, `strconv`, `strings`, `time`)

---

## 2. Architecture

```text
Claims CSV → cmd/api (Producer) → Redis (Asynq) → cmd/event (Workers) → Channel → Single CSVWriter → Output CSV
```

- **Producer (`cmd/api` + `internal/producer`):** Decoupled from `internal/queue` and `internal/storage`. Reads `claims.csv`, connects to Redis via `internal/connection`, and enqueues minimal `ClaimAssessmentPayload` (`{"claim_id": "..."}`) jobs with `TaskID("claim-"+claimID)`, `MaxRetry(3)`, and `Retention(24h)`.
- **Workers (`cmd/event` + `internal/queue`):** Load datasets (`claims`, `policies`, `evidence`), check `CSVWriter.IsCompleted` before calling the LLM, build isolated `ClaimAssessmentInput` via `assessment.BuildAssessmentInput`, run `assessment.AssessClaim`, and synchronously await `CSVWriter.Write` confirmation before acknowledging the Redis task.
- **Single CSV Writer (`internal/storage`):** A dedicated goroutine owns the output CSV file and in-memory `completed` map via channels (`writeCh`, `checkCh`, `stopCh`) with zero mutexes. Seeds completed claim IDs from any existing output CSV on startup and writes headers when creating a new file.

---

## 3. Configuration (Environment Variables)

Loaded automatically by `config.LoadFromEnv()` (reading `.env` / `../.env` when present):

| Variable | Default | Description |
|---|---|---|
| `REDIS_ADDR` | `localhost:6379` | Redis `host:port` |
| `REDIS_PASSWORD` | `""` | Redis password (optional) |
| `REDIS_DB` | `0` | Redis database index |
| `WORKER_CONCURRENCY` | `3` | Maximum concurrent assessment workers |
| `OPENROUTER_API_KEY` | *(required by `cmd/event`)* | OpenRouter API key |
| `OPENROUTER_MODEL` | `openrouter/free` | OpenRouter model ID |
| `OUTPUT_CSV_PATH` | `output/claim_assessments.csv` | Destination CSV path |

---

## 4. Running Locally

### Start Redis

Using Homebrew on macOS:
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
```

### Run the Processing Pipeline

Start the event worker service (`cmd/event`) in one terminal to consume jobs and write `OUTPUT_CSV_PATH`:
```bash
cd skyshield && make run-event
# or:
go run ./cmd/event
```

Then run the API producer (`cmd/api`) in another terminal to enqueue claim assessment events into Redis:
```bash
cd skyshield && make run-api
# or:
go run ./cmd/api
```

### Run Tests

```bash
cd skyshield
make test              # Race-enabled offline unit tests (uses mock ADK model)
make test-integration  # Live OpenRouter + Redis integration tests
```
