package storage

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"skyshield/internal/assessment"
)

func floatPtr(v float64) *float64 { return &v }

func TestCSVWriter_SequentialWriteAppendAndIdempotency(t *testing.T) {
	outPath := filepath.Join(t.TempDir(), "nested", "assessments.csv")
	ctx := context.Background()

	w, err := NewCSVWriter(outPath)
	if err != nil {
		t.Fatalf("NewCSVWriter failed: %v", err)
	}

	ts := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	res1 := AssessmentResult{
		ClaimID:                         "SS-1001",
		PolicyID:                        "POL-501",
		PolicyVersion:                   "v1.0",
		EligibilityAssessment:           assessment.EligibilityEligible,
		EligibilityExplanation:          "4h arrival delay exceeds 3h threshold.",
		Recommendation:                  assessment.RecommendationApprove,
		RoutingReason:                   "Eligible and under $1,000 cap.",
		PotentialPolicyBenefitAmountUSD: floatPtr(300.00),
		BenefitCalculation:              "Fixed benefit USD 300.00.",
		EvidenceIDs:                     []string{"EV-1001-A", "EV-1001-B"},
		PolicySectionReferences:         []string{"Flight delay"},
		ApplicablePolicyClauses: []assessment.PolicyClauseExplanation{
			{SectionReference: "Flight delay", Explanation: "Fixed USD 300 benefit for >=3h delay."},
		},
		EvidenceAnalysis: []assessment.EvidenceAnalysisItem{
			{EvidenceID: "EV-1001-A", Establishes: "Delayed 4h05m.", SupportStatus: assessment.EvidenceSupports},
		},
		FinalDecisionStatus: assessment.FinalDecisionPendingHumanReview,
		AssessmentStatus:    AssessmentStatusCompleted,
		AssessedAt:          ts,
	}

	if err := w.Write(ctx, res1); err != nil {
		t.Fatalf("Write res1 failed: %v", err)
	}
	if err := w.Write(ctx, res1); err != nil {
		t.Fatalf("duplicate Write res1 failed: %v", err)
	}

	done, err := w.IsCompleted(ctx, "SS-1001")
	if err != nil || !done {
		t.Fatalf("expected SS-1001 completed=true, got done=%v err=%v", done, err)
	}

	if err := w.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	w2, err := NewCSVWriter(outPath)
	if err != nil {
		t.Fatalf("second NewCSVWriter failed: %v", err)
	}

	if err := w2.Write(ctx, res1); err != nil {
		t.Fatalf("re-write res1 after restart failed: %v", err)
	}

	// Second claim with nil benefit (indeterminate missing evidence)
	res2 := res1
	res2.ClaimID = "SS-1002"
	res2.PolicyID = "POL-502"
	res2.EligibilityAssessment = assessment.EligibilityIndeterminate
	res2.Recommendation = assessment.RecommendationForwardedToHuman
	res2.PotentialPolicyBenefitAmountUSD = nil
	res2.BenefitCalculation = "Cannot determine without delay record."
	if err := w2.Write(ctx, res2); err != nil {
		t.Fatalf("Write res2 failed: %v", err)
	}
	if err := w2.Close(); err != nil {
		t.Fatalf("second Close failed: %v", err)
	}

	file, err := os.Open(outPath)
	if err != nil {
		t.Fatalf("failed to open output CSV: %v", err)
	}
	defer file.Close()

	rows, err := csv.NewReader(file).ReadAll()
	if err != nil {
		t.Fatalf("failed to read output CSV: %v", err)
	}

	if len(rows) != 3 {
		t.Fatalf("expected 3 CSV rows (header + 2 claims), got %d", len(rows))
	}
	if len(rows[0]) != len(outputCSVHeaders) {
		t.Fatalf("expected %d columns, got %d", len(outputCSVHeaders), len(rows[0]))
	}
	if rows[1][0] != "SS-1001" || rows[1][3] != "ELIGIBLE" || rows[1][5] != "APPROVE" || rows[1][7] != "300.00" || rows[1][13] != "PENDING_HUMAN_REVIEW" {
		t.Errorf("unexpected first data row: %v", rows[1])
	}

	var clauses []assessment.PolicyClauseExplanation
	if err := json.Unmarshal([]byte(rows[1][11]), &clauses); err != nil || len(clauses) != 1 {
		t.Errorf("expected structured clauses JSON in CSV column 11, got %q (err=%v)", rows[1][11], err)
	}
	var evAnalysis []assessment.EvidenceAnalysisItem
	if err := json.Unmarshal([]byte(rows[1][12]), &evAnalysis); err != nil || len(evAnalysis) != 1 {
		t.Errorf("expected structured evidence analysis JSON in CSV column 12, got %q (err=%v)", rows[1][12], err)
	}

	if rows[2][0] != "SS-1002" || rows[2][3] != "INDETERMINATE" || rows[2][5] != "FORWARDED_TO_HUMAN" || rows[2][7] != "" {
		t.Errorf("unexpected second data row (expected empty nullable benefit): %v", rows[2])
	}
}

func TestCSVWriter_ConcurrentWorkers(t *testing.T) {
	outPath := filepath.Join(t.TempDir(), "concurrent.csv")
	w, err := NewCSVWriter(outPath)
	if err != nil {
		t.Fatalf("NewCSVWriter failed: %v", err)
	}

	const total = 20
	var wg sync.WaitGroup
	for i := 0; i < total; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			res := AssessmentResult{
				ClaimID:                         fmt.Sprintf("SS-%04d", idx+1),
				PolicyID:                        fmt.Sprintf("POL-%03d", idx+1),
				PolicyVersion:                   "v1.0",
				EligibilityAssessment:           assessment.EligibilityEligible,
				EligibilityExplanation:          "Eligible.",
				Recommendation:                  assessment.RecommendationApprove,
				RoutingReason:                   "Approved.",
				PotentialPolicyBenefitAmountUSD: floatPtr(300),
				BenefitCalculation:              "Fixed USD 300.",
				FinalDecisionStatus:             assessment.FinalDecisionPendingHumanReview,
				AssessmentStatus:                AssessmentStatusCompleted,
				AssessedAt:                      time.Now().UTC(),
			}
			if err := w.Write(context.Background(), res); err != nil {
				t.Errorf("concurrent Write failed: %v", err)
			}
		}(i)
	}
	wg.Wait()
	if err := w.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	file, err := os.Open(outPath)
	if err != nil {
		t.Fatalf("open CSV failed: %v", err)
	}
	defer file.Close()

	rows, err := csv.NewReader(file).ReadAll()
	if err != nil {
		t.Fatalf("read CSV failed: %v", err)
	}
	if len(rows) != total+1 {
		t.Fatalf("expected %d rows (header + %d records), got %d", total+1, total, len(rows))
	}
}

func TestCSVWriter_ErrorsAndClosed(t *testing.T) {
	if _, err := NewCSVWriter(""); err == nil {
		t.Fatal("expected error for empty output path")
	}

	outPath := filepath.Join(t.TempDir(), "errors.csv")
	w, err := NewCSVWriter(outPath)
	if err != nil {
		t.Fatalf("NewCSVWriter failed: %v", err)
	}

	if err := w.Write(context.Background(), AssessmentResult{}); err == nil {
		t.Error("expected error when writing empty ClaimID")
	}

	if err := w.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	if err := w.Write(context.Background(), AssessmentResult{ClaimID: "SS-1001"}); err == nil {
		t.Error("expected error writing to closed CSVWriter")
	}
	if _, err := w.IsCompleted(context.Background(), "SS-1001"); err == nil {
		t.Error("expected error querying closed CSVWriter")
	}
}
