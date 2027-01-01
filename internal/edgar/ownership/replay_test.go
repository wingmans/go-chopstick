package ownership_test

import (
	"os"
	"path/filepath"
	"testing"
	"wingmans/chopstick/internal/edgar/ownership/importer"
	"wingmans/chopstick/internal/edgar/ownership/store"
)

func TestOwnershipReplayOffline(t *testing.T) {
	ctx := t.Context()
	root := t.TempDir()
	cache := filepath.Join(root, "filings")

	if err := os.CopyFS(cache, os.DirFS("../../web/site/testdata/duquesne")); err != nil {
		t.Fatal(err)
	}

	db, err := store.Initialize(ctx, filepath.Join(root, "ownership.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	for range 2 {
		if _, err := importer.Replay(ctx, db, cache, false, nil); err != nil {
			t.Fatal(err)
		}
	}

	for _, accession := range []string{"0001536411-22-000009", "0001536411-26-000011"} {
		row, err := db.Status(ctx, accession)
		if err != nil || row.Status != "processed" {
			t.Fatalf("missing %s: %+v, %v", accession, row, err)
		}
	}

	report, err := db.LoadInvestorReport(ctx, "1536411")
	if err != nil {
		t.Fatal(err)
	}

	if report.Current.Date != "2026-09-30" || !report.Current.ValueMismatch || len(report.Positions) != 65 {
		t.Fatalf("replayed portfolio: %+v, %d positions", report.Current, len(report.Positions))
	}
}
