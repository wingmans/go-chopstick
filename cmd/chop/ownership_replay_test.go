package main

import (
	"os"
	"path/filepath"
	"testing"
	"wingmans/chopstick/internal/edgar/ownership/store"
)

func TestOwnershipReplayOffline(t *testing.T) {
	root := t.TempDir()
	t.Setenv("CHOP_DATA_DIR", root)
	t.Setenv("CHOP_OWNERSHIP_FROM_DATE", "2026-06-30")
	t.Setenv("CHOP_OUTBOUND_GATEWAY_URL", "invalid")
	t.Setenv("CHOP_NATS_URL", "invalid")

	fixtures := filepath.Join("..", "..", "internal", "web", "site", "testdata", "duquesne")
	if err := os.CopyFS(filepath.Join(root, "cache", "filings"), os.DirFS(fixtures)); err != nil {
		t.Fatal(err)
	}

	if code := Run([]string{"setup", "--ownership"}); code != 0 {
		t.Fatalf("setup exit code %d", code)
	}

	for range 2 {
		if code := Run([]string{"ownership", "replay"}); code != 0 {
			t.Fatalf("replay exit code %d", code)
		}
	}

	db, err := store.OpenReadOnly(t.Context(), filepath.Join(root, "ownership.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	for _, accession := range []string{"0001536411-22-000009", "0001536411-26-000011"} {
		row, err := db.Status(t.Context(), accession)
		if err != nil || row.Status != "processed" {
			t.Fatalf("missing %s: %+v, %v", accession, row, err)
		}
	}

	report, err := db.LoadInvestorReport(t.Context(), "1536411")
	if err != nil || report.Current.Date != "2026-09-30" || !report.Current.ValueMismatch || len(report.Positions) != 65 {
		t.Fatalf("replayed portfolio: %+v, %v", report.Current, err)
	}
}
