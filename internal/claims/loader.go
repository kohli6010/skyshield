package claims

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const dateFormat = "2006-01-02"

// LoadClaims reads a CSV file from filePath and returns a slice of Claim structs.
func LoadClaims(filePath string) ([]Claim, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open claims file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to parse claims csv: %w", err)
	}
	expectedHeaders := []string{
		"claim_id",
		"customer_id",
		"policy_id",
		"policy_version",
		"policy_purchase_date",
		"incident_date",
		"claim_type",
		"claim_description",
		"claimed_amount_usd",
		"evidence_ids",
		"historical_status",
		"historical_reviewer_notes",
	}

	if len(records[0]) != len(expectedHeaders) {
		return nil, fmt.Errorf("invalid CSV header: expected %d columns, got %d",
			len(expectedHeaders), len(records[0]))
	}

	for i, header := range expectedHeaders {
		if strings.TrimSpace(records[0][i]) != header {
			return nil, fmt.Errorf("invalid CSV header at column %d: expected %q, got %q",
				i+1, header, records[0][i])
		}
	}

	if len(records) <= 1 {
		return []Claim{}, nil
	}

	claims := make([]Claim, 0, len(records)-1)
	for i, record := range records[1:] {
		rowNum := i + 2
		if len(record) < 12 {
			return nil, fmt.Errorf("row %d has insufficient columns: expected 12, got %d", rowNum, len(record))
		}

		for j := range record {
			record[j] = strings.TrimSpace(record[j])
		}

		purchaseDate, err := time.Parse(dateFormat, record[4])
		if err != nil {
			return nil, fmt.Errorf("row %d: invalid policy_purchase_date %q: %w", rowNum, record[4], err)
		}

		incidentDate, err := time.Parse(dateFormat, record[5])
		if err != nil {
			return nil, fmt.Errorf("row %d: invalid incident_date %q: %w", rowNum, record[5], err)
		}

		amount, err := strconv.ParseFloat(record[8], 64)
		if err != nil {
			return nil, fmt.Errorf("row %d: invalid claimed_amount_usd %q: %w", rowNum, record[8], err)
		}

		var evidenceIDs []string
		if record[9] != "" {
			parts := strings.Split(record[9], ";")
			for _, part := range parts {
				trimmed := strings.TrimSpace(part)
				if trimmed != "" {
					evidenceIDs = append(evidenceIDs, trimmed)
				}
			}
		}

		claims = append(claims, Claim{
			ClaimDetails: ClaimDetails{
				ClaimID:            record[0],
				CustomerID:         record[1],
				PolicyID:           record[2],
				PolicyVersion:      record[3],
				PolicyPurchaseDate: purchaseDate,
				IncidentDate:       incidentDate,
				ClaimType:          record[6],
				ClaimDescription:   record[7],
				ClaimedAmountUSD:   amount,
				EvidenceIDs:        evidenceIDs,
			},
			HistoricalStatus: record[10],
			HistoricalNotes:  record[11],
		})
	}

	return claims, nil
}
