//go:build integration

package queue

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"iter"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hibiken/asynq"
	"google.golang.org/adk/v2/model"
	"google.golang.org/genai"
	"skyshield/internal/agent"
	"skyshield/internal/assessment"
	"skyshield/internal/claims"
	"skyshield/internal/config"
	"skyshield/internal/connection"
	"skyshield/internal/evidence"
	"skyshield/internal/policies"
	"skyshield/internal/producer"
	"skyshield/internal/storage"
)

type routedMockLLM struct{}

func (m *routedMockLLM) Name() string { return "integration-mock-llm" }

func (m *routedMockLLM) GenerateContent(_ context.Context, req *model.LLMRequest, _ bool) iter.Seq2[*model.LLMResponse, error] {
	var promptText string
	for _, c := range req.Contents {
		for _, p := range c.Parts {
			promptText += p.Text
		}
	}

	var input assessment.ClaimAssessmentInput
	_ = json.Unmarshal([]byte(promptText), &input)

	benefit := 300.0
	rec := assessment.ClaimRecommendation{
		ClaimID:                         input.Claim.ClaimID,
		PolicyID:                        input.Claim.PolicyID,
		PolicyVersion:                   input.Claim.PolicyVersion,
		EvidenceIDs:                     input.Claim.EvidenceIDs,
		PolicySectionReferences:         []string{"General conditions"},
		EligibilityAssessment:           assessment.EligibilityEligible,
		EligibilityExplanation:          fmt.Sprintf("Mock eligibility check for %s.", input.Claim.ClaimID),
		Recommendation:                  assessment.RecommendationApprove,
		RoutingReason:                   "Criteria met.",
		PotentialPolicyBenefitAmountUSD: &benefit,
		BenefitCalculation:              "Policy fixed benefit USD 300.",
		ApplicablePolicyClauses: []assessment.PolicyClauseExplanation{
			{SectionReference: "General conditions", Explanation: "Coverage applies to insured traveller."},
		},
		EvidenceAnalysis: []assessment.EvidenceAnalysisItem{
			{EvidenceID: input.Claim.EvidenceIDs[0], Establishes: "Supporting document.", SupportStatus: assessment.EvidenceSupports},
		},
		FinalDecisionStatus: assessment.FinalDecisionPendingHumanReview,
	}
	if input.Claim.ClaimID == "SS-1003" {
		b1200 := 1200.0
		rec.PotentialPolicyBenefitAmountUSD = &b1200
		rec.BenefitCalculation = "Capped at policy limit USD 1,200."
	}
	if input.Claim.ClaimID == "SS-1007" {
		rec.EligibilityAssessment = assessment.EligibilityIndeterminate
		rec.Recommendation = assessment.RecommendationForwardedToHuman
		rec.RoutingReason = "Insufficient cancellation proof."
		rec.PotentialPolicyBenefitAmountUSD = nil
		rec.BenefitCalculation = "Cannot determine without cancellation notice."
		rec.EvidenceAnalysis[0].SupportStatus = assessment.EvidenceInsufficient
	}

	b, _ := json.Marshal(rec)
	return func(yield func(*model.LLMResponse, error) bool) {
		yield(&model.LLMResponse{
			Content:      genai.NewContentFromText(string(b), genai.RoleModel),
			TurnComplete: true,
		}, nil)
	}
}

func TestRedisQueuePipeline_Integration(t *testing.T) {
	cfg, err := config.LoadFromEnv()
	if err != nil {
		t.Fatalf("LoadFromEnv failed: %v", err)
	}
	cfg.RedisDB = 15

	client, err := connection.NewRedisClient(cfg)
	if err != nil {
		t.Skipf("skipping Redis integration test: %v", err)
	}
	defer client.Close()

	inspector := connection.NewRedisInspector(cfg)
	defer inspector.Close()
	_, _ = inspector.DeleteAllPendingTasks("default")
	_, _ = inspector.DeleteAllCompletedTasks("default")
	_, _ = inspector.DeleteAllArchivedTasks("default")
	_, _ = inspector.DeleteAllRetryTasks("default")

	claimsList, err := claims.LoadClaims(filepath.Join("..", "..", "data", "claims.csv"))
	if err != nil {
		t.Fatalf("LoadClaims failed: %v", err)
	}
	policyList, err := policies.LoadPolicies(filepath.Join("..", "..", "data", "policies"))
	if err != nil {
		t.Fatalf("LoadPolicies failed: %v", err)
	}
	evidenceList, err := evidence.LoadEvidence(filepath.Join("..", "..", "data", "evidence"))
	if err != nil {
		t.Fatalf("LoadEvidence failed: %v", err)
	}

	subset := []claims.Claim{claimsList[0], claimsList[2], claimsList[6]}

	outCSV := filepath.Join(t.TempDir(), "integration_results.csv")
	writer, err := storage.NewCSVWriter(outCSV)
	if err != nil {
		t.Fatalf("NewCSVWriter failed: %v", err)
	}

	r, err := agent.InitAgentWithModel(&routedMockLLM{})
	if err != nil {
		t.Fatalf("InitAgentWithModel failed: %v", err)
	}

	logger := log.New(io.Discard, "", 0)
	proc, err := NewProcessor(subset, policyList, evidenceList, r, writer, logger)
	if err != nil {
		t.Fatalf("NewProcessor failed: %v", err)
	}

	mux := asynq.NewServeMux()
	proc.RegisterHandlers(mux)
	srv := asynq.NewServer(connection.RedisConnOpt(cfg), asynq.Config{
		Concurrency:       2,
		TaskCheckInterval: 100 * time.Millisecond,
		LogLevel:          asynq.ErrorLevel,
	})
	if err := srv.Start(mux); err != nil {
		t.Fatalf("srv.Start failed: %v", err)
	}

	p, err := producer.New(client, writer, logger)
	if err != nil {
		t.Fatalf("producer.New failed: %v", err)
	}

	summary, err := p.EnqueueClaims(context.Background(), subset)
	if err != nil {
		t.Fatalf("EnqueueClaims failed: %v", err)
	}
	if summary.Enqueued != 3 {
		t.Fatalf("expected 3 enqueued tasks, got %+v", summary)
	}

	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		info, err := inspector.GetQueueInfo("default")
		if err == nil && info.Pending == 0 && info.Active == 0 && info.Retry == 0 && info.Scheduled == 0 && info.Completed >= 3 {
			break
		}
		time.Sleep(150 * time.Millisecond)
	}

	srv.Shutdown()
	if err := writer.Close(); err != nil {
		t.Fatalf("writer.Close failed: %v", err)
	}

	f, err := os.Open(outCSV)
	if err != nil {
		t.Fatalf("open output CSV failed: %v", err)
	}
	defer f.Close()

	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatalf("read output CSV failed: %v", err)
	}

	if len(rows) != 4 {
		t.Fatalf("expected 4 rows (header + 3 claims), got %d", len(rows))
	}

	byClaim := make(map[string][]string)
	for _, row := range rows[1:] {
		byClaim[row[0]] = row
	}
	if row := byClaim["SS-1003"]; len(row) == 0 || row[3] != "ELIGIBLE" || row[5] != "FORWARDED_TO_HUMAN" || row[7] != "1200.00" || row[13] != "PENDING_HUMAN_REVIEW" || !strings.Contains(row[6], "Deterministic Escalation") {
		t.Errorf("expected SS-1003 ELIGIBLE + FORWARDED_TO_HUMAN + 1200.00 + PENDING_HUMAN_REVIEW, got %v", row)
	}
	if row := byClaim["SS-1001"]; len(row) == 0 || row[3] != "ELIGIBLE" || row[5] != "APPROVE" || row[7] != "300.00" {
		t.Errorf("expected SS-1001 ELIGIBLE + APPROVE + 300.00, got %v", row)
	}
	if row := byClaim["SS-1007"]; len(row) == 0 || row[3] != "INDETERMINATE" || row[5] != "FORWARDED_TO_HUMAN" || row[7] != "" {
		t.Errorf("expected SS-1007 INDETERMINATE + FORWARDED_TO_HUMAN + empty benefit, got %v", row)
	}
}
