package policies

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type policyMetadata struct {
	productID string
	version   string
}

// LoadPolicies reads all Markdown policy files from the specified directory
// and returns a slice of Policy structs with complete content preserved.
func LoadPolicies(directory string) ([]Policy, error) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil, fmt.Errorf("failed to read policies directory %q: %w", directory, err)
	}

	metaMap := loadPolicyMetadata(directory)

	var policies []Policy
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		// Skip hidden or non-policy files (e.g., .DS_Store, .gitkeep)
		if strings.HasPrefix(name, ".") {
			continue
		}

		if filepath.Ext(name) != ".md" {
			continue
		}

		filePath := filepath.Join(directory, name)
		data, err := os.ReadFile(filePath)
		if err != nil {
			return nil, fmt.Errorf("failed to read policy file %q: %w", filePath, err)
		}

		policyID, policyVersion := extractPolicyDetails(name, metaMap)

		policies = append(policies, Policy{
			PolicyID:      policyID,
			PolicyVersion: policyVersion,
			Content:       string(data),
		})
	}

	return policies, nil
}

// loadPolicyMetadata attempts to load policy_metadata.csv from directory or its parent.
// If the metadata file is missing or unreadable, an empty map is returned.
func loadPolicyMetadata(directory string) map[string]policyMetadata {
	metaMap := make(map[string]policyMetadata)

	candidates := []string{
		filepath.Join(directory, "policy_metadata.csv"),
		filepath.Join(filepath.Dir(directory), "policy_metadata.csv"),
	}

	var metadataPath string
	for _, cand := range candidates {
		if info, err := os.Stat(cand); err == nil && !info.IsDir() {
			metadataPath = cand
			break
		}
	}

	if metadataPath == "" {
		return metaMap
	}

	file, err := os.Open(metadataPath)
	if err != nil {
		return metaMap
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil || len(records) <= 1 {
		return metaMap
	}

	// Columns: policy_product_id, policy_version, effective_from, effective_to, document_title, document_file
	for _, record := range records[1:] {
		if len(record) < 6 {
			continue
		}
		docFile := strings.TrimSpace(record[5])
		productID := strings.TrimSpace(record[0])
		version := strings.TrimSpace(record[1])

		if docFile != "" {
			metaMap[docFile] = policyMetadata{
				productID: productID,
				version:   version,
			}
		}
	}

	return metaMap
}

// extractPolicyDetails extracts PolicyID and PolicyVersion using metadata if present,
// falling back to filename conventions (e.g. "policy_v1.0.md" or "POLICY-A_v1.0.md").
func extractPolicyDetails(filename string, metaMap map[string]policyMetadata) (string, string) {
	if meta, exists := metaMap[filename]; exists {
		return meta.productID, meta.version
	}

	ext := filepath.Ext(filename)
	base := strings.TrimSuffix(filename, ext)

	policyID := "POLICY-A"
	policyVersion := ""

	if idx := strings.LastIndex(base, "_v"); idx != -1 {
		prefix := base[:idx]
		policyVersion = base[idx+1:] // retains "v1.0"
		if prefix != "" && !strings.EqualFold(prefix, "policy") {
			policyID = prefix
		}
	} else if idx := strings.LastIndex(base, "_"); idx != -1 {
		prefix := base[:idx]
		policyVersion = base[idx+1:]
		if prefix != "" && !strings.EqualFold(prefix, "policy") {
			policyID = prefix
		}
	} else {
		policyVersion = base
	}

	return policyID, policyVersion
}
