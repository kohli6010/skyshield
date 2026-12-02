package queue

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/hibiken/asynq"
	"google.golang.org/adk/v2/runner"
	"skyshield/internal/assessment"
	"skyshield/internal/claims"
	"skyshield/internal/events"
	"skyshield/internal/evidence"
	"skyshield/internal/policies"
	"skyshield/internal/storage"
)

// AssessFunc evaluates a ClaimAssessmentInput and returns a validated ClaimRecommendation.
type AssessFunc func(ctx context.Context, input assessment.ClaimAssessmentInput) (*assessment.ClaimRecommendation, error)

// ResultWriter abstracts result persistence and completion checking for workers.
type ResultWriter interface {
	Write(ctx context.Context, res storage.AssessmentResult) error
	IsCompleted(ctx context.Context, claimID string) (bool, error)
}

// Processor processes queued claim assessment tasks concurrently.
type Processor struct {
	claimsByID map[string]claims.Claim
	policies   []policies.Policy
	evidence   []evidence.Evidence
	assessFn   AssessFunc
	writer     ResultWriter
	logger     *log.Logger
	nowFn      func() time.Time
}

// NewProcessor constructs a Processor backed by the given domain datasets, ADK runner, and result writer.
func NewProcessor(
	claimsList []claims.Claim,
	policyList []policies.Policy,
	evidenceList []evidence.Evidence,
	r *runner.Runner,
	writer ResultWriter,
	logger *log.Logger,
) (*Processor, error) {
	if r == nil {
		return nil, errors.New("runner cannot be nil")
	}
	return newProcessorWithAssessFunc(
		claimsList,
		policyList,
		evidenceList,
		func(ctx context.Context, input assessment.ClaimAssessmentInput) (*assessment.ClaimRecommendation, error) {
			return assessment.AssessClaim(ctx, r, input)
		},
		writer,
		logger,
	)
}

func newProcessorWithAssessFunc(
	claimsList []claims.Claim,
	policyList []policies.Policy,
	evidenceList []evidence.Evidence,
	assessFn AssessFunc,
	writer ResultWriter,
	logger *log.Logger,
) (*Processor, error) {
	if assessFn == nil {
		return nil, errors.New("assessFn cannot be nil")
	}
	if writer == nil {
		return nil, errors.New("writer cannot be nil")
	}
	if logger == nil {
		logger = log.Default()
	}

	claimsMap := make(map[string]claims.Claim, len(claimsList))
	for _, c := range claimsList {
		claimsMap[c.ClaimID] = c
	}

	return &Processor{
		claimsByID: claimsMap,
		policies:   policyList,
		evidence:   evidenceList,
		assessFn:   assessFn,
		writer:     writer,
		logger:     logger,
		nowFn:      time.Now,
	}, nil
}

// RegisterHandlers wires the processor task handlers onto an Asynq ServeMux.
func (p *Processor) RegisterHandlers(mux *asynq.ServeMux) {
	mux.HandleFunc(events.TaskTypeAssessClaim, p.HandleTask)
}

// HandleTask processes a single claim assessment task.
// It only returns nil (acknowledging the task) after the writer confirms persistence.
func (p *Processor) HandleTask(ctx context.Context, task *asynq.Task) error {
	var payload events.ClaimAssessmentPayload
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return fmt.Errorf("%w: invalid task payload: %v", asynq.SkipRetry, err)
	}
	payload.ClaimID = strings.TrimSpace(payload.ClaimID)
	if payload.ClaimID == "" {
		return fmt.Errorf("%w: empty claim_id in payload", asynq.SkipRetry)
	}

	completed, err := p.writer.IsCompleted(ctx, payload.ClaimID)
	if err != nil {
		return fmt.Errorf("failed to check completion for claim %s: %w", payload.ClaimID, err)
	}
	if completed {
		p.logger.Printf("worker: claim %s already persisted; acknowledging duplicate task", payload.ClaimID)
		return nil
	}

	claim, ok := p.claimsByID[payload.ClaimID]
	if !ok {
		return fmt.Errorf("%w: claim %q not found in dataset", asynq.SkipRetry, payload.ClaimID)
	}

	input, err := assessment.BuildAssessmentInput(claim, p.policies, p.evidence)
	if err != nil {
		if errors.Is(err, assessment.ErrMissingPolicy) || !errors.Is(err, assessment.ErrMissingEvidence) {
			return fmt.Errorf("%w: failed to build assessment input for claim %s: %v", asynq.SkipRetry, payload.ClaimID, err)
		}
		p.logger.Printf("worker: claim %s has incomplete evidence (%v); forwarding to assessment for human escalation", payload.ClaimID, err)
	}

	rec, err := p.assessFn(ctx, input)
	if err != nil {
		return fmt.Errorf("assessment failed for claim %s: %w", payload.ClaimID, err)
	}

	result := storage.NewAssessmentResult(rec, p.nowFn())
	if err := p.writer.Write(ctx, result); err != nil {
		return fmt.Errorf("failed to persist assessment result for claim %s: %w", payload.ClaimID, err)
	}

	benefitStr := "null"
	if rec.PotentialPolicyBenefitAmountUSD != nil {
		benefitStr = fmt.Sprintf("$%.2f", *rec.PotentialPolicyBenefitAmountUSD)
	}
	p.logger.Printf("worker: completed and persisted claim %s (eligibility=%s, recommendation=%s, potential_benefit=%s, final_status=%s)",
		rec.ClaimID, rec.EligibilityAssessment, rec.Recommendation, benefitStr, rec.FinalDecisionStatus)
	return nil
}
