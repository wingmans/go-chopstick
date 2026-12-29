package store

import (
	"context"
	"encoding/json"
	"fmt"
	"wingmans/chopstick/internal/edgar/filing/store/dbgen"

	filingview "wingmans/chopstick/internal/edgar/filing"
)

// FilingFilter selects filing summaries. An empty CIK list matches all issuers.
type FilingFilter struct {
	ReviewOnly bool
	CIKs       []string
	FormType   string
	DatePrefix string
}

// FilingSummary contains the projected filing metadata and processing counts.
type FilingSummary struct {
	NeedsReview bool
	Metadata    filingview.Metadata
	Status      string
	Facts       int
}

// ListFilingSummaries reads matching metadata without loading filing payloads.
func (s *Store) ListFilingSummaries(ctx context.Context, filter FilingFilter) ([]FilingSummary, error) {
	ciks := make([]string, len(filter.CIKs))
	for index, cik := range filter.CIKs {
		ciks[index] = padNumericCIK(cik)
	}

	encoded, err := json.Marshal(ciks)
	if err != nil {
		return nil, fmt.Errorf("encode filing CIK filter: %w", err)
	}

	rows, err := s.queries.ListFilingSummaries(ctx, dbgen.ListFilingSummariesParams{
		ReviewOnly: filter.ReviewOnly, CIKListJSON: string(encoded),
		FormType: filter.FormType, DatePrefix: filter.DatePrefix,
	})
	if err != nil {
		return nil, fmt.Errorf("list filing summaries: %w", err)
	}

	results := make([]FilingSummary, 0, len(rows))
	for _, row := range rows {
		results = append(results, FilingSummary{
			Metadata: filingview.Metadata{
				CIK: row.CIK, Company: row.Company, Accession: row.Accession,
				FormType: row.FormType, FilingDate: row.FilingDate, ReportDate: row.ReportDate,
			},
			NeedsReview: row.NeedsReview != 0, Status: row.Status, Facts: int(row.FactCount),
		})
	}

	return results, nil
}
