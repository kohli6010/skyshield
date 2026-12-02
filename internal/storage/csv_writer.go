package storage

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"skyshield/internal/assessment"
)

const (
	// AssessmentStatusCompleted denotes a claim assessment persisted after successful validation.
	AssessmentStatusCompleted = "COMPLETED"
)

var outputCSVHeaders = []string{
	"claim_id",
	"policy_id",
	"policy_version",
	"eligibility_assessment",
	"eligibility_explanation",
	"recommendation",
	"routing_reason",
	"potential_policy_benefit_amount_usd",
	"benefit_calculation",
	"evidence_ids",
	"policy_section_references",
	"applicable_policy_clauses",
	"evidence_analysis",
	"final_decision_status",
	"assessment_status",
	"assessed_at",
}

// AssessmentResult represents a single persisted row in the assessment output CSV.
type AssessmentResult struct {
	ClaimID                         string
	PolicyID                        string
	PolicyVersion                   string
	EligibilityAssessment           assessment.EligibilityAssessmentType
	EligibilityExplanation          string
	Recommendation                  assessment.RecommendationType
	RoutingReason                   string
	PotentialPolicyBenefitAmountUSD *float64
	BenefitCalculation              string
	EvidenceIDs                     []string
	PolicySectionReferences         []string
	ApplicablePolicyClauses         []assessment.PolicyClauseExplanation
	EvidenceAnalysis                []assessment.EvidenceAnalysisItem
	FinalDecisionStatus             assessment.FinalDecisionStatusType
	AssessmentStatus                string
	AssessedAt                      time.Time
}

// NewAssessmentResult builds an AssessmentResult from a validated ClaimRecommendation.
func NewAssessmentResult(rec *assessment.ClaimRecommendation, assessedAt time.Time) AssessmentResult {
	var benefitCopy *float64
	if rec.PotentialPolicyBenefitAmountUSD != nil {
		val := *rec.PotentialPolicyBenefitAmountUSD
		benefitCopy = &val
	}

	finalDecision := rec.FinalDecisionStatus
	if finalDecision == "" {
		finalDecision = assessment.FinalDecisionPendingHumanReview
	}

	return AssessmentResult{
		ClaimID:                         rec.ClaimID,
		PolicyID:                        rec.PolicyID,
		PolicyVersion:                   rec.PolicyVersion,
		EligibilityAssessment:           rec.EligibilityAssessment,
		EligibilityExplanation:          rec.EligibilityExplanation,
		Recommendation:                  rec.Recommendation,
		RoutingReason:                   rec.RoutingReason,
		PotentialPolicyBenefitAmountUSD: benefitCopy,
		BenefitCalculation:              rec.BenefitCalculation,
		EvidenceIDs:                     append([]string(nil), rec.EvidenceIDs...),
		PolicySectionReferences:         append([]string(nil), rec.PolicySectionReferences...),
		ApplicablePolicyClauses:         append([]assessment.PolicyClauseExplanation(nil), rec.ApplicablePolicyClauses...),
		EvidenceAnalysis:                append([]assessment.EvidenceAnalysisItem(nil), rec.EvidenceAnalysis...),
		FinalDecisionStatus:             finalDecision,
		AssessmentStatus:                AssessmentStatusCompleted,
		AssessedAt:                      assessedAt.UTC(),
	}
}

type writeRequest struct {
	result AssessmentResult
	respCh chan error
}

type checkRequest struct {
	claimID string
	respCh  chan bool
}

// CSVWriter coordinates sequential, lock-free persistence of assessment results
// through a single dedicated writer goroutine.
type CSVWriter struct {
	path      string
	file      *os.File
	csvWriter *csv.Writer
	completed map[string]bool

	writeCh  chan writeRequest
	checkCh  chan checkRequest
	stopCh   chan struct{}
	closedCh chan struct{}
}

// NewCSVWriter opens or creates the output CSV at outputPath, seeds idempotency tracking
// from any existing rows, writes the CSV header for new files, and starts the single writer goroutine.
func NewCSVWriter(outputPath string) (*CSVWriter, error) {
	if strings.TrimSpace(outputPath) == "" {
		return nil, errors.New("output CSV path must not be empty")
	}

	dir := filepath.Dir(outputPath)
	if dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("failed to create output directory %q: %w", dir, err)
		}
	}

	completed, err := loadCompletedClaimIDs(outputPath)
	if err != nil {
		return nil, err
	}

	file, err := os.OpenFile(outputPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, fmt.Errorf("failed to open output CSV %q: %w", outputPath, err)
	}

	info, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, fmt.Errorf("failed to stat output CSV %q: %w", outputPath, err)
	}

	csvWriter := csv.NewWriter(file)
	if info.Size() == 0 {
		if err := csvWriter.Write(outputCSVHeaders); err != nil {
			file.Close()
			return nil, fmt.Errorf("failed to write CSV header: %w", err)
		}
		csvWriter.Flush()
		if err := csvWriter.Error(); err != nil {
			file.Close()
			return nil, fmt.Errorf("failed to flush CSV header: %w", err)
		}
	}

	w := &CSVWriter{
		path:      outputPath,
		file:      file,
		csvWriter: csvWriter,
		completed: completed,
		writeCh:   make(chan writeRequest, 32),
		checkCh:   make(chan checkRequest, 32),
		stopCh:    make(chan struct{}),
		closedCh:  make(chan struct{}),
	}

	go w.run()
	return w, nil
}

func loadCompletedClaimIDs(outputPath string) (map[string]bool, error) {
	completed := make(map[string]bool)

	file, err := os.Open(outputPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return completed, nil
		}
		return nil, fmt.Errorf("failed to read existing output CSV %q: %w", outputPath, err)
	}
	defer file.Close()

	records, err := csv.NewReader(file).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to parse existing output CSV %q: %w", outputPath, err)
	}

	if len(records) <= 1 {
		return completed, nil
	}

	for _, row := range records[1:] {
		if len(row) == 0 {
			continue
		}
		claimID := strings.TrimSpace(row[0])
		if claimID != "" {
			completed[claimID] = true
		}
	}

	return completed, nil
}

func (w *CSVWriter) run() {
	defer close(w.closedCh)

	for {
		select {
		case req := <-w.writeCh:
			req.respCh <- w.persistRecord(req.result)
		case req := <-w.checkCh:
			req.respCh <- w.completed[req.claimID]
		case <-w.stopCh:
			w.drainPendingWrites()
			w.csvWriter.Flush()
			_ = w.file.Close()
			return
		}
	}
}

func (w *CSVWriter) drainPendingWrites() {
	for {
		select {
		case req := <-w.writeCh:
			req.respCh <- w.persistRecord(req.result)
		case req := <-w.checkCh:
			req.respCh <- w.completed[req.claimID]
		default:
			return
		}
	}
}

func formatNullableBenefit(amount *float64) string {
	if amount == nil {
		return ""
	}
	return strconv.FormatFloat(*amount, 'f', 2, 64)
}

func (w *CSVWriter) persistRecord(res AssessmentResult) error {
	if strings.TrimSpace(res.ClaimID) == "" {
		return errors.New("cannot persist assessment result with empty claim_id")
	}

	// Idempotency guard: never emit duplicate rows for the same claim.
	if w.completed[res.ClaimID] {
		return nil
	}

	clausesJSON, err := json.Marshal(res.ApplicablePolicyClauses)
	if err != nil {
		return fmt.Errorf("failed to marshal applicable_policy_clauses for claim %s: %w", res.ClaimID, err)
	}
	evidenceJSON, err := json.Marshal(res.EvidenceAnalysis)
	if err != nil {
		return fmt.Errorf("failed to marshal evidence_analysis for claim %s: %w", res.ClaimID, err)
	}

	finalDecision := res.FinalDecisionStatus
	if finalDecision == "" {
		finalDecision = assessment.FinalDecisionPendingHumanReview
	}

	row := []string{
		res.ClaimID,
		res.PolicyID,
		res.PolicyVersion,
		string(res.EligibilityAssessment),
		res.EligibilityExplanation,
		string(res.Recommendation),
		res.RoutingReason,
		formatNullableBenefit(res.PotentialPolicyBenefitAmountUSD),
		res.BenefitCalculation,
		strings.Join(res.EvidenceIDs, ";"),
		strings.Join(res.PolicySectionReferences, ";"),
		string(clausesJSON),
		string(evidenceJSON),
		string(finalDecision),
		res.AssessmentStatus,
		res.AssessedAt.UTC().Format(time.RFC3339),
	}

	if err := w.csvWriter.Write(row); err != nil {
		return fmt.Errorf("failed to write CSV row for claim %s: %w", res.ClaimID, err)
	}
	w.csvWriter.Flush()
	if err := w.csvWriter.Error(); err != nil {
		return fmt.Errorf("failed to flush CSV row for claim %s: %w", res.ClaimID, err)
	}

	w.completed[res.ClaimID] = true
	return nil
}

// Write submits an assessment result to the single writer goroutine and blocks
// until the row is flushed to disk (or ctx/writer stops), returning the write error.
func (w *CSVWriter) Write(ctx context.Context, res AssessmentResult) error {
	req := writeRequest{
		result: res,
		respCh: make(chan error, 1),
	}

	select {
	case w.writeCh <- req:
	case <-w.closedCh:
		return errors.New("csv writer is closed")
	case <-ctx.Done():
		return ctx.Err()
	}

	select {
	case err := <-req.respCh:
		return err
	case <-w.closedCh:
		select {
		case err := <-req.respCh:
			return err
		default:
			return errors.New("csv writer closed before acknowledging write")
		}
	case <-ctx.Done():
		return ctx.Err()
	}
}

// IsCompleted reports whether a claim ID has already been persisted to the output CSV.
func (w *CSVWriter) IsCompleted(ctx context.Context, claimID string) (bool, error) {
	req := checkRequest{
		claimID: claimID,
		respCh:  make(chan bool, 1),
	}

	select {
	case w.checkCh <- req:
	case <-w.closedCh:
		return false, errors.New("csv writer is closed")
	case <-ctx.Done():
		return false, ctx.Err()
	}

	select {
	case done := <-req.respCh:
		return done, nil
	case <-w.closedCh:
		return false, errors.New("csv writer closed before responding")
	case <-ctx.Done():
		return false, ctx.Err()
	}
}

// Close gracefully stops the CSV writer after draining any pending writes and flushing to disk.
// Callers must stop producers/workers from calling Write before calling Close.
func (w *CSVWriter) Close() error {
	select {
	case <-w.stopCh:
	default:
		close(w.stopCh)
	}
	<-w.closedCh
	return nil
}
