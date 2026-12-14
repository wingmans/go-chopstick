package store

import (
	"fmt"
	"path/filepath"
	"testing"
	"wingmans/chopstick/internal/edgar/events"
)

func TestWalkCalendarFilingsAcrossCatalogPages(t *testing.T) {
	db, err := Initialize(t.Context(), filepath.Join(t.TempDir(), "polling.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	discoveries := make([]events.Event, 0, 501)

	for i := range 501 {
		accession := fmt.Sprintf("0000000123-26-%06d", i+1)
		discoveries = append(discoveries, events.Event{
			AccessionNumber: accession, EventID: "filing.discovered:" + accession,
			CIK: "123", FormType: "6-K", FilingDate: "2026-01-04",
			FilingPath: "edgar/data/123/" + accession + ".txt",
		})
	}

	if _, err := db.SaveDiscoveries(t.Context(), discoveries); err != nil {
		t.Fatal(err)
	}

	var count int

	err = db.WalkCalendarFilings(t.Context(), "2026-01-01", []string{"0000000123"}, []string{"6-K"}, func(filing Filing) error {
		if filing.AccessionNumber != discoveries[count].AccessionNumber {
			t.Fatalf("unexpected filing at position %d: %s", count, filing.AccessionNumber)
		}

		count++

		return nil
	})
	if err != nil || count != len(discoveries) {
		t.Fatalf("walked %d filings, error: %v", count, err)
	}
}
