package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/hibiken/asynq"
	"google.golang.org/adk/v2/runner"
	"skyshield/internal/claims"
	"skyshield/internal/evidence"
	"skyshield/internal/policies"
	"skyshield/internal/queue"
	"skyshield/internal/storage"
)

type datasets struct {
	claims   []claims.Claim
	policies []policies.Policy
	evidence []evidence.Evidence
}

func locateDataPaths() (claimsCSV, policiesDir, evidenceDir string, err error) {
	for _, base := range []string{"data", "skyshield/data", "../data"} {
		cCSV := filepath.Join(base, "claims.csv")
		if _, statErr := os.Stat(cCSV); statErr == nil {
			return cCSV, filepath.Join(base, "policies"), filepath.Join(base, "evidence"), nil
		}
	}
	return "", "", "", fmt.Errorf("failed to locate data directory")
}

func loadDatasets() (datasets, error) {
	claimsCSV, policiesDir, evidenceDir, err := locateDataPaths()
	if err != nil {
		return datasets{}, err
	}

	claimsList, err := claims.LoadClaims(claimsCSV)
	if err != nil {
		return datasets{}, fmt.Errorf("load claims: %w", err)
	}

	policyList, err := policies.LoadPolicies(policiesDir)
	if err != nil {
		return datasets{}, fmt.Errorf("load policies: %w", err)
	}

	evidenceList, err := evidence.LoadEvidence(evidenceDir)
	if err != nil {
		return datasets{}, fmt.Errorf("load evidence: %w", err)
	}

	return datasets{
		claims:   claimsList,
		policies: policyList,
		evidence: evidenceList,
	}, nil
}

// newMux initializes the worker processor and registers queue task handlers.
func newMux(data datasets, r *runner.Runner, writer *storage.CSVWriter, logger *log.Logger) (*asynq.ServeMux, error) {
	processor, err := queue.NewProcessor(data.claims, data.policies, data.evidence, r, writer, logger)
	if err != nil {
		return nil, fmt.Errorf("initialize worker processor: %w", err)
	}

	mux := asynq.NewServeMux()
	processor.RegisterHandlers(mux)
	return mux, nil
}
