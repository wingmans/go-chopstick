package store

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"wingmans/chopstick/internal/platform/sqlite"
)

func TestPriceUpsertReplacesFullObservation(t *testing.T) {
	ctx := t.Context()
	writer := testStore(t)
	date := testDate(t, "2026-11-23")

	security := Security{Symbol: "MSFT", CIK: "0000789019", Name: "Microsoft"}
	if err := writer.RegisterSecurities(ctx, "yahoo", []Security{security}, date); err != nil {
		t.Fatal(err)
	}

	item := WorkItem{Provider: "yahoo", Security: security, Kind: WorkRepair, From: date, Through: date}
	legacy := Price{Date: date, Open: new(99.0), Close: 101, AdjustedClose: 100}
	full := legacy
	full.High, full.Low, full.Volume = new(104.0), new(97.0), new(int64(5_000))

	if _, err := writer.SaveSyncResult(ctx, item, []Price{full}, nil, date); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("save result for missing repair = %v, want os.ErrNotExist", err)
	}

	state, err := writer.ReadSyncState(ctx, item.Provider, security.Symbol)
	if err != nil || state.HasPrices || state.CoveredThrough != "" {
		t.Fatalf("market state after failed repair = %+v, %v", state, err)
	}

	if err := writer.QueueRepair(ctx, item.Provider, security, item.From, item.Through, date); err != nil {
		t.Fatal(err)
	}

	if _, err := writer.SaveSyncResult(ctx, item, []Price{full}, nil, date); err != nil {
		t.Fatal(err)
	}

	rows, err := writer.DailyPrices(ctx, "yahoo", "MSFT", "", "", 1)
	if err != nil || len(rows) != 1 || rows[0].Volume == nil || *rows[0].Volume != 5_000 ||
		rows[0].High == nil || *rows[0].High != 104 || rows[0].Low == nil || *rows[0].Low != 97 {
		t.Fatalf("stored daily bar = %+v, %v", rows, err)
	}

	if err := writer.UpsertRetainedRows(ctx, item, []Price{legacy}, nil, date); err != nil {
		t.Fatal(err)
	}

	rows, err = writer.DailyPrices(ctx, "yahoo", "MSFT", "", "", 1)
	if err != nil || len(rows) != 1 || rows[0].Close != 101 ||
		rows[0].High != nil || rows[0].Low != nil || rows[0].Volume != nil {
		t.Fatalf("daily bar after replaying incomplete observation = %+v, %v", rows, err)
	}
}

func TestMarketRejectsOtherV1Database(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "other.db")

	db, _, err := sqlite.Initialize(ctx, path, "other", marketSchemaVersion, `CREATE TABLE filers (cik TEXT)`)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	if reader, err := OpenReadOnly(ctx, path); err == nil {
		_ = reader.Close()

		t.Fatal("market read accepted a non-market v1 database")
	}

	if writer, err := Initialize(ctx, path); err == nil {
		_ = writer.Close()

		t.Fatal("market setup accepted a non-market v1 database")
	}
}
