package queue

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"iter"
	"log"
	"testing"
	"time"

	"github.com/hibiken/asynq"
	"google.golang.org/adk/v2/model"
	"google.golang.org/genai"
	"skyshield/internal/agent"
	"skyshield/internal/assessment"
	"skyshield/internal/claims"
	"skyshield/internal/events"
	"skyshield/internal/evidence"
	"skyshield/internal/policies"
	"skyshield/internal/storage"
)

type mockModel struct {
	responseText string
	err          error
	calls        int
}

func (m *mockModel) Name() string { return "mock-worker-model" }

func (m *mockModel) GenerateContent(_ context.Context, _ *model.LLMRequest, _ bool) iter.Seq2[*model.LLMResponse, error] {
	m.calls++
	return func(yield func(*model.LLMResponse, error) bool) {
		if m.err != nil {
			yield(nil, m.err)
			return
		}
		yield(&model.LLMResponse{
			Content:      genai.NewContentFromText(m.responseText, genai.RoleModel),
			TurnComplete: true,
		}, nil)
	}
}

type mockWriter struct {
	completed map[string]bool
	written   []storage.AssessmentResult
	writeErr  error
	checkErr  error
}

func (w *mockWriter) Write(_ context.Context, res storage.AssessmentResult) error {
	if w.writeErr != nil {
		return w.writeErr
	}
	if w.completed == nil {
		w.completed = make(map[string]bool)
	}
	w.completed[res.ClaimID] = true
	w.written = append(w.written, res)
	return nil
}

func (w *mockWriter) IsCompleted(_ context.Context, claimID string) (bool, error) {
	if w.checkErr != nil {
		return false, w.checkErr
	}
	return w.completed[claimID], nil
}

func testDatasets() ([]claims.Claim, []policies.Policy, []evidence.Evidence) {
	claimList := []claims.Claim{
		{
			ClaimDetails: claims.ClaimDetails{
				ClaimID:            "SS-1001",
				CustomerID:         "CUS-501",
				PolicyID:           "POL-501",
				PolicyVersion:      "v1.0",
				PolicyPurchaseDate: time.Date(2025, 1, 12, 0, 0, 0, 0, time.UTC),
				IncidentDate:       time.Date(2025, 2, 3, 0, 0, 0, 0, time.UTC),
				ClaimType:          "FLIGHT_DELAY",
				ClaimDescription:   "Flight delayed by 4 hours",
				ClaimedAmountUSD:   450,
				EvidenceIDs:        []string{"EV-1001-A", "EV-1001-B"},
			},
			HistoricalStatus: "APPROVED",
			HistoricalNotes:  "Must never leak",
		},
	}
	policyList := []policies.Policy{
		{
			PolicyID:      "POLICY-A",
			PolicyVersion: "v1.0",
			Content:       "## Flight delay\nFixed USD 300 benefit for >=3h arrival delay.",
		},
	}
	evidenceList := []evidence.Evidence{
		{EvidenceID: "EV-1001-A", ClaimID: "SS-1001", Content: "Delayed 4h05m."},
		{EvidenceID: "EV-1001-B", ClaimID: "SS-1001", Content: "Boarding pass CUS-501."},
	}
	return claimList, policyList, evidenceList
}

const validApproveJSON = `{
	"claim_id": "SS-1001",
	"policy_id": "POL-501",
	"policy_version": "v1.0",
	"evidence_ids": ["EV-1001-A", "EV-1001-B"],
	"policy_section_references": ["Flight delay"],
	"eligibility_assessment": "ELIGIBLE",
	"eligibility_explanation": "Arrival delay of 4h05m meets 3-hour threshold.",
	"recommendation": "APPROVE",
	"routing_reason": "Eligible and claimed amount is within $1,000 limit.",
	"potential_policy_benefit_amount_usd": 300,
	"benefit_calculation": "Fixed policy benefit is USD 300.00.",
	"applicable_policy_clauses": [{"section_reference": "Flight delay", "explanation": "Fixed USD 300 benefit for >=3h arrival delay."}],
	"evidence_analysis": [
		{"evidence_id": "EV-1001-A", "establishes": "4h05m arrival delay.", "support_status": "SUPPORTS"},
		{"evidence_id": "EV-1001-B", "establishes": "Passenger boarding pass.", "support_status": "SUPPORTS"}
	],
	"final_decision_status": "PENDING_HUMAN_REVIEW"
}`

func TestProcessor_HandleTask_Success(t *testing.T) {
	claimList, policyList, evidenceList := testDatasets()
	mockLLM := &mockModel{responseText: validApproveJSON}

	r, err := agent.InitAgentWithModel(mockLLM)
	if err != nil {
		t.Fatalf("InitAgentWithModel failed: %v", err)
	}

	writer := &mockWriter{completed: make(map[string]bool)}
	proc, err := NewProcessor(claimList, policyList, evidenceList, r, writer, log.New(io.Discard, "", 0))
	if err != nil {
		t.Fatalf("NewProcessor failed: %v", err)
	}

	payload, _ := json.Marshal(events.ClaimAssessmentPayload{ClaimID: "SS-1001"})
	task := asynq.NewTask(events.TaskTypeAssessClaim, payload)

	if err := proc.HandleTask(context.Background(), task); err != nil {
		t.Fatalf("HandleTask failed: %v", err)
	}

	if len(writer.written) != 1 {
		t.Fatalf("expected 1 persisted result, got %d", len(writer.written))
	}
	got := writer.written[0]
	if got.ClaimID != "SS-1001" ||
		got.EligibilityAssessment != assessment.EligibilityEligible ||
		got.Recommendation != assessment.RecommendationApprove ||
		got.PotentialPolicyBenefitAmountUSD == nil || *got.PotentialPolicyBenefitAmountUSD != 300 ||
		got.FinalDecisionStatus != assessment.FinalDecisionPendingHumanReview {
		t.Errorf("unexpected persisted result: %+v", got)
	}
}

func TestProcessor_HandleTask_WriteFailurePreventsAck(t *testing.T) {
	claimList, policyList, evidenceList := testDatasets()
	mockLLM := &mockModel{responseText: validApproveJSON}

	r, err := agent.InitAgentWithModel(mockLLM)
	if err != nil {
		t.Fatalf("InitAgentWithModel failed: %v", err)
	}

	writer := &mockWriter{
		completed: make(map[string]bool),
		writeErr:  errors.New("disk full"),
	}
	proc, err := NewProcessor(claimList, policyList, evidenceList, r, writer, log.New(io.Discard, "", 0))
	if err != nil {
		t.Fatalf("NewProcessor failed: %v", err)
	}

	payload, _ := json.Marshal(events.ClaimAssessmentPayload{ClaimID: "SS-1001"})
	err = proc.HandleTask(context.Background(), asynq.NewTask(events.TaskTypeAssessClaim, payload))
	if err == nil {
		t.Fatal("expected error when writer fails so job is not acknowledged")
	}
	if errors.Is(err, asynq.SkipRetry) {
		t.Errorf("writer I/O error should be retryable, not SkipRetry: %v", err)
	}
}

func TestProcessor_HandleTask_AlreadyCompletedSkipsAgent(t *testing.T) {
	claimList, policyList, evidenceList := testDatasets()
	mockLLM := &mockModel{}
	r, err := agent.InitAgentWithModel(mockLLM)
	if err != nil {
		t.Fatalf("InitAgentWithModel failed: %v", err)
	}

	writer := &mockWriter{
		completed: map[string]bool{"SS-1001": true},
	}
	proc, err := NewProcessor(claimList, policyList, evidenceList, r, writer, log.New(io.Discard, "", 0))
	if err != nil {
		t.Fatalf("NewProcessor failed: %v", err)
	}

	payload, _ := json.Marshal(events.ClaimAssessmentPayload{ClaimID: "SS-1001"})
	if err := proc.HandleTask(context.Background(), asynq.NewTask(events.TaskTypeAssessClaim, payload)); err != nil {
		t.Fatalf("expected nil on already-completed claim, got %v", err)
	}
	if mockLLM.calls != 0 {
		t.Errorf("expected 0 LLM calls for completed claim, got %d", mockLLM.calls)
	}
}

func TestProcessor_HandleTask_ErrorPathsAndMissingEvidence(t *testing.T) {
	claimList, policyList, evidenceList := testDatasets()

	r, err := agent.InitAgentWithModel(&mockModel{})
	if err != nil {
		t.Fatalf("InitAgentWithModel failed: %v", err)
	}
	writer := &mockWriter{completed: make(map[string]bool)}
	proc, err := NewProcessor(claimList, policyList, evidenceList, r, writer, log.New(io.Discard, "", 0))
	if err != nil {
		t.Fatalf("NewProcessor failed: %v", err)
	}

	if err := proc.HandleTask(context.Background(), asynq.NewTask(events.TaskTypeAssessClaim, []byte("{bad"))); !errors.Is(err, asynq.SkipRetry) {
		t.Errorf("expected SkipRetry on malformed payload, got %v", err)
	}

	unknownPayload, _ := json.Marshal(events.ClaimAssessmentPayload{ClaimID: "SS-9999"})
	if err := proc.HandleTask(context.Background(), asynq.NewTask(events.TaskTypeAssessClaim, unknownPayload)); !errors.Is(err, asynq.SkipRetry) {
		t.Errorf("expected SkipRetry on unknown claim, got %v", err)
	}

	rFail, err := agent.InitAgentWithModel(&mockModel{err: errors.New("upstream 503")})
	if err != nil {
		t.Fatalf("InitAgentWithModel failed: %v", err)
	}
	procFail, _ := NewProcessor(claimList, policyList, evidenceList, rFail, writer, log.New(io.Discard, "", 0))
	validPayload, _ := json.Marshal(events.ClaimAssessmentPayload{ClaimID: "SS-1001"})
	err = procFail.HandleTask(context.Background(), asynq.NewTask(events.TaskTypeAssessClaim, validPayload))
	if err == nil || errors.Is(err, asynq.SkipRetry) {
		t.Errorf("expected retryable error on transient LLM failure, got %v", err)
	}

	rMissing, _ := agent.InitAgentWithModel(&mockModel{
		responseText: `{
			"claim_id": "SS-1001",
			"policy_id": "POL-501",
			"policy_version": "v1.0",
			"evidence_ids": ["EV-1001-B"],
			"policy_section_references": ["Flight delay"],
			"eligibility_assessment": "INDETERMINATE",
			"eligibility_explanation": "Delay notification EV-1001-A is missing.",
			"recommendation": "FORWARDED_TO_HUMAN",
			"routing_reason": "Missing delay evidence requires human review.",
			"potential_policy_benefit_amount_usd": null,
			"benefit_calculation": "Cannot determine without delay record.",
			"applicable_policy_clauses": [{"section_reference": "Flight delay", "explanation": "Requires >=3h arrival delay."}],
			"evidence_analysis": [{"evidence_id": "EV-1001-B", "establishes": "Passenger boarded.", "support_status": "INSUFFICIENT"}],
			"final_decision_status": "PENDING_HUMAN_REVIEW"
		}`,
	})
	partialEvidence := evidenceList[1:]
	procMissing, _ := NewProcessor(claimList, policyList, partialEvidence, rMissing, writer, log.New(io.Discard, "", 0))
	if err := procMissing.HandleTask(context.Background(), asynq.NewTask(events.TaskTypeAssessClaim, validPayload)); err != nil {
		t.Fatalf("expected missing evidence claim to escalate cleanly, got %v", err)
	}
	if len(writer.written) != 1 || writer.written[0].Recommendation != assessment.RecommendationForwardedToHuman || writer.written[0].PotentialPolicyBenefitAmountUSD != nil {
		t.Fatalf("expected FORWARDED_TO_HUMAN with nil benefit persisted for missing evidence, got %+v", writer.written)
	}
}
