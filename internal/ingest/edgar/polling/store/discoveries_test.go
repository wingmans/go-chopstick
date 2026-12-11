package store

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"wingmans/chopstick/internal/edgar/events"
)

func TestCatalogNormalizesCIK(t *testing.T) {
	ctx := t.Context()

	store, err := Initialize(ctx, filepath.Join(t.TempDir(), "polling.db"))
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = store.Close() }()

	_, err = store.SaveDiscoveries(ctx, []events.Event{
		{AccessionNumber: "known", EventID: "known", CIK: " 123 "},
		{AccessionNumber: "unknown", EventID: "unknown"},
	})
	if err != nil {
		t.Fatal(err)
	}

	filing, err := store.GetFiling(ctx, "unknown")
	if err != nil || filing.CIK != "" {
		t.Fatalf("get filing with unknown CIK = %+v, %v", filing, err)
	}

	if _, err := store.GetFiling(ctx, "missing"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("get missing filing = %v, want os.ErrNotExist", err)
	}

	for _, filter := range []string{"123", "0000000123"} {
		rows, err := store.ListFilings(ctx, FilingFilter{CIK: filter})
		if err != nil || len(rows) != 1 || rows[0].AccessionNumber != "known" ||
			rows[0].CIK != "0000000123" || rows[0].ProcessedAt.IsZero() {
			t.Fatalf("filter by CIK %q = %+v, %v", filter, rows, err)
		}
	}
}
