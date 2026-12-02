package producer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/hibiken/asynq"
	"skyshield/internal/claims"
	"skyshield/internal/events"
)

const (
	defaultTaskMaxRetry  = 3
	defaultTaskRetention = 24 * time.Hour
)

// TaskEnqueuer abstracts task enqueueing for testability.
type TaskEnqueuer interface {
	EnqueueContext(ctx context.Context, task *asynq.Task, opts ...asynq.Option) (*asynq.TaskInfo, error)
}

// CompletionChecker optionally checks whether a claim has already been completed.
type CompletionChecker interface {
	IsCompleted(ctx context.Context, claimID string) (bool, error)
}

// EnqueueSummary reports the outcomes of enqueueing a batch of claims.
type EnqueueSummary struct {
	TotalClaims      int
	Enqueued         int
	SkippedCompleted int
	SkippedDuplicate int
	Failed           int
}

// Producer publishes claim assessment events to Redis.
type Producer struct {
	enqueuer TaskEnqueuer
	checker  CompletionChecker
	logger   *log.Logger
}

// New constructs a Producer with the given enqueuer, optional completion checker, and logger.
func New(enqueuer TaskEnqueuer, checker CompletionChecker, logger *log.Logger) (*Producer, error) {
	if enqueuer == nil {
		return nil, errors.New("task enqueuer cannot be nil")
	}
	if logger == nil {
		logger = log.Default()
	}
	return &Producer{
		enqueuer: enqueuer,
		checker:  checker,
		logger:   logger,
	}, nil
}

// EnqueueClaims creates one minimal event per claim and pushes it to Redis.
// Duplicate active/retained task IDs in Redis are skipped gracefully.
func (p *Producer) EnqueueClaims(ctx context.Context, claimsList []claims.Claim) (EnqueueSummary, error) {
	summary := EnqueueSummary{
		TotalClaims: len(claimsList),
	}
	var errs []error

	for _, claim := range claimsList {
		if p.checker != nil {
			completed, err := p.checker.IsCompleted(ctx, claim.ClaimID)
			if err != nil {
				summary.Failed++
				p.logger.Printf("producer: failed completion check for claim %s: %v", claim.ClaimID, err)
				errs = append(errs, fmt.Errorf("completion check failed for claim %s: %w", claim.ClaimID, err))
				continue
			}
			if completed {
				summary.SkippedCompleted++
				p.logger.Printf("producer: skipping already-completed claim %s", claim.ClaimID)
				continue
			}
		}

		payloadBytes, err := json.Marshal(events.ClaimAssessmentPayload{ClaimID: claim.ClaimID})
		if err != nil {
			summary.Failed++
			p.logger.Printf("producer: failed to marshal payload for claim %s: %v", claim.ClaimID, err)
			errs = append(errs, fmt.Errorf("marshal payload for claim %s: %w", claim.ClaimID, err))
			continue
		}

		taskID := events.TaskIDForClaim(claim.ClaimID)
		task := asynq.NewTask(
			events.TaskTypeAssessClaim,
			payloadBytes,
			asynq.TaskID(taskID),
			asynq.MaxRetry(defaultTaskMaxRetry),
			asynq.Retention(defaultTaskRetention),
		)

		info, err := p.enqueuer.EnqueueContext(ctx, task)
		if err != nil {
			if errors.Is(err, asynq.ErrTaskIDConflict) || errors.Is(err, asynq.ErrDuplicateTask) {
				summary.SkippedDuplicate++
				p.logger.Printf("producer: skipping duplicate queued task for claim %s (task_id=%s)", claim.ClaimID, taskID)
				continue
			}
			summary.Failed++
			p.logger.Printf("producer: failed to enqueue claim %s: %v", claim.ClaimID, err)
			errs = append(errs, fmt.Errorf("enqueue claim %s: %w", claim.ClaimID, err))
			continue
		}

		summary.Enqueued++
		p.logger.Printf("producer: enqueued claim %s (task_id=%s, queue=%s)", claim.ClaimID, info.ID, info.Queue)
	}

	if len(errs) > 0 {
		return summary, errors.Join(errs...)
	}
	return summary, nil
}
