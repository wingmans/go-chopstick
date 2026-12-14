package store

import (
	"context"
	"encoding/json"
	"wingmans/chopstick/internal/ingest/edgar/polling/store/dbgen"
)

// WalkCalendarFilings streams every scoped accession in catalog order.
func (s *Store) WalkCalendarFilings(ctx context.Context, from string, ciks, forms []string, visit func(Filing) error) error {
	cikJSON, err := json.Marshal(ciks)
	if err != nil {
		return err
	}

	formJSON, err := json.Marshal(forms)
	if err != nil {
		return err
	}

	args := dbgen.ListCalendarFilingsParams{FromDate: from, CIKJSON: string(cikJSON), Forms: string(formJSON)}
	for {
		rows, err := s.queries.ListCalendarFilings(ctx, args)
		if err != nil || len(rows) == 0 {
			return err
		}

		for _, row := range rows {
			filing, err := filingFromRow(row)
			if err != nil {
				return err
			}

			if err := visit(filing); err != nil {
				return err
			}
		}

		args.AfterAccession = rows[len(rows)-1].AccessionNumber
	}
}
