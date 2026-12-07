package forex

import (
	"database/sql"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestSyncPairsReportsSuccessAfterAnotherPairFails(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "forex.db")
	initializeDB(t, path)

	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	if _, err := db.ExecContext(t.Context(), `INSERT INTO forex_rates VALUES
		('GBP', 'EUR', '2026-11-24', 0.85), ('USD', 'EUR', '2026-11-23', 1.1),
		('USD', 'EUR', '2026-11-24', 1.12)`); err != nil {
		t.Fatal(err)
	}

	cache := filepath.Join(root, "cache")

	broken := filepath.Join(cache, "GBP-EUR")
	if err := os.MkdirAll(broken, 0o750); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(broken, "invalid.xml"), nil, 0o600); err != nil {
		t.Fatal(err)
	}

	transport := &fixtureTransport{}
	client := &http.Client{Transport: transport}
	filter := Config{StartPeriod: "2026-11-23", EndPeriod: "2026-11-24"}

	var reports []SyncResult

	selected, err := SyncPairs(t.Context(), client, path, cache, filter, time.Now(), func(result SyncResult) {
		reports = append(reports, result)
	})
	if selected != 2 || err == nil || !strings.Contains(err.Error(), "sync GBP/EUR: invalid ECB cache filename") {
		t.Fatalf("selected = %d, error = %v", selected, err)
	}

	if len(reports) != 1 || reports[0].Config.Currency != "USD" || reports[0].History == nil ||
		reports[0].History.Observations != 2 || len(transport.requests) != 0 {
		t.Fatalf("reports = %+v, requests = %+v", reports, transport.requests)
	}
}

func TestForexSyncUsesLatestStoredRateAsDefaultStart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "forex.db")
	if err := Setup(t.Context(), path); err != nil {
		t.Fatal(err)
	}

	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = db.Close() }()

	if _, err := db.ExecContext(t.Context(), `INSERT INTO forex_rates VALUES
		('USD', 'EUR', '2026-01-02', 1.1), ('GBP', 'EUR', '2026-11-23', 0.85)`); err != nil {
		t.Fatal(err)
	}

	now := time.Date(2026, time.November, 24, 17, 0, 0, 0, time.UTC)

	for _, test := range []struct{ name, currency, from, want string }{
		{name: "resume after a long gap", currency: "USD", want: "2026-01-02"},
		{name: "explicit backfill", currency: "USD", from: "2025-12-31", want: "2025-12-31"},
		{name: "new pair starts with a month", currency: "BRL", want: "2026-10-24"},
	} {
		t.Run(test.name, func(t *testing.T) {
			config, err := syncWindow(t.Context(), path, Config{
				Currency: test.currency, CurrencyDenom: "EUR", StartPeriod: test.from,
			}, now)
			if err != nil || config.StartPeriod != test.want || config.EndPeriod != "2026-11-24" {
				t.Fatalf("sync config = %+v, error = %v, want %s through 2026-11-24", config, err, test.want)
			}
		})
	}
}

func TestForexPairSelection(t *testing.T) {
	available := []Pair{{Currency: "BRL", Denomination: "EUR"}, {Currency: "USD", Denomination: "EUR"}}
	if got := selectPairs(Config{}, available); !slices.Equal(got, available) {
		t.Fatalf("default pairs = %+v, want %+v", got, available)
	}

	if got := selectPairs(Config{Currency: "BRL"}, available); !slices.Equal(got, available[:1]) {
		t.Fatalf("filtered pairs = %+v, want BRL/EUR", got)
	}

	newPair := []Pair{{Currency: "GBP", Denomination: "EUR"}}
	if got := selectPairs(Config{Currency: "GBP"}, available); !slices.Equal(got, newPair) {
		t.Fatalf("new pair = %+v, want GBP/EUR", got)
	}
}
