package producer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"strings"
	"testing"

	"github.com/hibiken/asynq"
	"skyshield/internal/claims"
	"skyshield/internal/events"
)

type fakeEnqueuer struct {
	enqueued []*asynq.Task
	errByID  map[string]error
}

func (f *fakeEnqueuer) EnqueueContext(_ context.Context, task *asynq.Task, _ ...asynq.Option) (*asynq.TaskInfo, error) {
	var p events.ClaimAssessmentPayload
	_ = json.Unmarshal(task.Payload(), &p)

	if err, ok := f.errByID[p.ClaimID]; ok {
		return nil, err
	}
	f.enqueued = append(f.enqueued, task)
	return &asynq.TaskInfo{
		ID:    events.TaskIDForClaim(p.ClaimID),
		Queue: "default",
	}, nil
}

type fakeChecker struct {
	completed map[string]bool
	err       error
}

func (c *fakeChecker) IsCompleted(_ context.Context, claimID string) (bool, error) {
	if c.err != nil {
		return false, c.err
	}
	return c.completed[claimID], nil
}

func TestProducer_EnqueueClaims_MinimalPayloadAndDeduplication(t *testing.T) {
	enqueuer := &fakeEnqueuer{
		errByID: map[string]error{
			"SS-1002": asynq.ErrTaskIDConflict,
		},
	}
	checker := &fakeChecker{
		completed: map[string]bool{
			"SS-1003": true,
		},
	}

	var logBuf bytes.Buffer
	p, err := New(enqueuer, checker, log.New(&logBuf, "", 0))
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	inputClaims := []claims.Claim{
		{
			ClaimDetails: claims.ClaimDetails{
				ClaimID:          "SS-1001",
				ClaimDescription: "Flight delayed 4 hours",
			},
			HistoricalStatus: "APPROVED",
			HistoricalNotes:  "Sensitive historical note",
		},
		{ClaimDetails: claims.ClaimDetails{ClaimID: "SS-1002"}},
		{ClaimDetails: claims.ClaimDetails{ClaimID: "SS-1003"}},
	}

	summary, err := p.EnqueueClaims(context.Background(), inputClaims)
	if err != nil {
		t.Fatalf("EnqueueClaims failed: %v", err)
	}

	if summary.TotalClaims != 3 || summary.Enqueued != 1 || summary.SkippedDuplicate != 1 || summary.SkippedCompleted != 1 || summary.Failed != 0 {
		t.Fatalf("unexpected summary: %+v", summary)
	}

	if len(enqueuer.enqueued) != 1 {
		t.Fatalf("expected 1 enqueued task, got %d", len(enqueuer.enqueued))
	}

	task := enqueuer.enqueued[0]
	if task.Type() != events.TaskTypeAssessClaim {
		t.Errorf("expected task type %q, got %q", events.TaskTypeAssessClaim, task.Type())
	}

	payloadStr := string(task.Payload())
	if payloadStr != `{"claim_id":"SS-1001"}` {
		t.Errorf("expected minimal payload {\"claim_id\":\"SS-1001\"}, got %s", payloadStr)
	}
	if strings.Contains(payloadStr, "Sensitive") || strings.Contains(payloadStr, "delayed") {
		t.Errorf("payload must not contain claim descriptions or historical fields: %s", payloadStr)
	}
}

func TestProducer_EnqueueClaims_FailureReturned(t *testing.T) {
	enqueuer := &fakeEnqueuer{
		errByID: map[string]error{
			"SS-1001": errors.New("redis connection refused"),
		},
	}

	p, err := New(enqueuer, nil, log.New(io.Discard, "", 0))
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	summary, err := p.EnqueueClaims(context.Background(), []claims.Claim{
		{ClaimDetails: claims.ClaimDetails{ClaimID: "SS-1001"}},
	})
	if err == nil {
		t.Fatal("expected error when Redis enqueue fails, got nil")
	}
	if summary.Failed != 1 || summary.Enqueued != 0 {
		t.Fatalf("unexpected summary on failure: %+v", summary)
	}
}
