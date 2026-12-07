package store

import (
	"errors"
	"path/filepath"
	"testing"

	"wingman.com/chopstick/internal/platform/sqlite"
)

func TestAddsBarDetailsToExistingMarketDatabase(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "market.db")

	db, _, err := sqlite.Initialize(ctx, path, "market", marketSchemaVersion, marketSchema)
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.ExecContext(ctx, `
		INSERT INTO market_securities (provider, symbol, cik, name, updated_at)
		VALUES ('yahoo', 'MSFT', '0000789019', 'Microsoft', '');
		INSERT INTO market_prices (provider, symbol, observation_date, currency, open, close, adjusted_close, updated_at)
		VALUES ('yahoo', 'MSFT', '2026-11-23', 'USD', 99, 101, 100, '');
	`)
	if err != nil {
		t.Fatal(err)
	}

	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	reader, err := OpenReadOnly(ctx, path)
	if err != nil {
		t.Fatal(err)
	}

	rows, err := reader.DailyPrices(ctx, "yahoo", "MSFT", "", "", 1)
	if err != nil || len(rows) != 1 || rows[0].Close != 101 || rows[0].High != nil {
		t.Fatalf("existing database read = %+v, %v", rows, err)
	}

	if err := reader.Close(); err != nil {
		t.Fatal(err)
	}

	if writer, err := OpenExisting(ctx, path); !errors.Is(err, sqlite.ErrUninitialized) {
		if writer != nil {
			_ = writer.Close()
		}

		t.Fatalf("legacy writable open = %v, want setup required", err)
	}

	writer, err := Initialize(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = writer.Close() }()

	date := testDate(t, "2026-11-23")
	item := WorkItem{Provider: "yahoo", Security: Security{Symbol: "MSFT"}, Kind: WorkRepair, From: date, Through: date}
	legacy := Price{Date: date, Open: new(99.0), Close: 101, AdjustedClose: 100}
	full := legacy
	full.High, full.Low, full.Volume = new(104.0), new(97.0), new(int64(5_000))

	for _, bar := range []Price{full, legacy} {
		if _, err := writer.SaveSyncResult(ctx, item, []Price{bar}, nil, date); err != nil {
			t.Fatal(err)
		}
	}

	rows, err = writer.DailyPrices(ctx, "yahoo", "MSFT", "", "", 1)
	if err != nil || len(rows) != 1 || rows[0].Volume == nil || *rows[0].Volume != 5_000 ||
		rows[0].High == nil || *rows[0].High != 104 || rows[0].Low == nil || *rows[0].Low != 97 {
		t.Fatalf("daily bar after replaying old CSV data = %+v, %v", rows, err)
	}

	legacy.Close = 102
	if _, err := writer.SaveSyncResult(ctx, item, []Price{legacy}, nil, date); err != nil {
		t.Fatal(err)
	}

	rows, err = writer.DailyPrices(ctx, "yahoo", "MSFT", "", "", 1)
	if err != nil || len(rows) != 1 || rows[0].Close != 102 || rows[0].High != nil || rows[0].Volume != nil {
		t.Fatalf("revised close reused stale details: %+v, %v", rows, err)
	}
}
