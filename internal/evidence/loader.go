package evidence

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// LoadEvidence reads all evidence files from the specified directory
// and returns a slice of Evidence structs.
func LoadEvidence(directory string) ([]Evidence, error) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil, fmt.Errorf("failed to read evidence directory %q: %w", directory, err)
	}

	var evidences []Evidence
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		// Skip hidden or non-data files (e.g., .DS_Store, .gitkeep)
		if strings.HasPrefix(name, ".") {
			continue
		}

		ext := filepath.Ext(name)
		if ext != ".txt" && ext != ".md" && ext != ".json" {
			continue
		}

		filePath := filepath.Join(directory, name)
		data, err := os.ReadFile(filePath)
		if err != nil {
			return nil, fmt.Errorf("failed to read evidence file %q: %w", filePath, err)
		}

		evidenceID := strings.TrimSpace(strings.TrimSuffix(name, ext))
		content := strings.TrimSpace(string(data))
		claimID := deriveClaimID(evidenceID)

		evidences = append(evidences, Evidence{
			EvidenceID: evidenceID,
			ClaimID:    claimID,
			Content:    content,
		})
	}

	return evidences, nil
}

// deriveClaimID extracts the claim ID (e.g., "SS-1001") from an evidence ID (e.g., "EV-1001-A").
func deriveClaimID(evidenceID string) string {
	parts := strings.Split(evidenceID, "-")
	if len(parts) >= 2 && parts[0] == "EV" {
		return "SS-" + parts[1]
	}
	return ""
}
