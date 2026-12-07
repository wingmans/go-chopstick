package cli

import (
	"bytes"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"wingman.com/chopstick/internal/ingest/forex"
)

func TestForexExportKeepsLegacyOptionsAndDefaults(t *testing.T) {
	t.Setenv("ECB_CURRENCY", "cad")
	t.Setenv("ECB_CURRENCY_DENOM", "eur")
	t.Setenv("ECB_START_PERIOD", "2025-01-01")
	t.Setenv("ECB_END_PERIOD", "")
	t.Setenv("ECB_OUTPUT", "text")

	var model cli

	parser, err := newParser(&model, testDefaults())
	if err != nil {
		t.Fatal(err)
	}

	parsed, err := parser.Parse([]string{"forex", "export", "-c", "gbp", "-d", "", "--output", "JSON"})
	if err != nil {
		t.Fatal(err)
	}

	now := time.Date(2026, time.March, 12, 15, 30, 0, 0, time.FixedZone("CET", 3600))

	config := model.Forex.Export.config(now)
	if parsed.Command() != "forex export" || config.Currency != "GBP" || config.CurrencyDenom != "EUR" ||
		config.StartPeriod != "" || config.EndPeriod != "2026-03-12" || config.Output != "json" {
		t.Fatalf("command = %q, config = %+v", parsed.Command(), config)
	}
}

func TestForexStatusListsStoredPairsAndDateRanges(t *testing.T) {
	path := filepath.Join(t.TempDir(), "forex.db")
	if err := forex.Setup(t.Context(), path); err != nil {
		t.Fatal(err)
	}

	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = db.Close() }()

	if _, err := db.ExecContext(t.Context(), `INSERT INTO forex_rates VALUES
		('USD', 'EUR', '2026-11-19', 1.1), ('USD', 'EUR', '2026-11-20', 1.11),
		('USD', 'EUR', '2026-11-24', 1.12), ('GBP', 'EUR', '2026-11-23', 0.85)`); err != nil {
		t.Fatal(err)
	}

	options := forexOptions{Database: path, From: "2026-11-20", To: "2026-11-24"}
	status := forexStatusCLI{forexOptions: options}

	var report bytes.Buffer
	if err := status.printStatus(t.Context(), &report, time.Now(), false); err != nil {
		t.Fatal(err)
	}

	const want = `ECB forex
  weekday gaps checked 2026-11-20 through 2026-11-24
  GBP/EUR
    2026-11-23 through 2026-11-23
    stored 1
    possible gaps 2

  USD/EUR
    2026-11-19 through 2026-11-24
    stored 3
    possible gaps 1
`
	if report.String() != want {
		t.Errorf("summary:\n%s\nwant:\n%s", &report, want)
	}

	status.Currency = "usd"

	report.Reset()

	if err := status.printStatus(t.Context(), &report, time.Now(), true); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(report.String(), "    Observations in window 2\n      Missing 2026-11-23") ||
		strings.Contains(report.String(), "GBP/EUR") {
		t.Errorf("unexpected filtered details:\n%s", &report)
	}
}

func TestForexSyncUsesLatestStoredRateAsDefaultStart(t *testing.T) {
	t.Setenv("ECB_START_PERIOD", "")
	t.Setenv("ECB_END_PERIOD", "")

	path := filepath.Join(t.TempDir(), "forex.db")
	if err := forex.Setup(t.Context(), path); err != nil {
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
			var command forexSyncCLI

			command.forexOptions = forexOptions{
				Database: path, Currency: test.currency, CurrencyDenom: "EUR", From: test.from,
			}

			config, err := command.syncConfig(t.Context(), now)
			if err != nil || config.StartPeriod != test.want || config.EndPeriod != "2026-11-24" {
				t.Fatalf("sync config = %+v, error = %v, want %s through 2026-11-24", config, err, test.want)
			}
		})
	}
}

func TestForexPairSelection(t *testing.T) {
	available := []forex.Pair{{Currency: "BRL", Denomination: "EUR"}, {Currency: "USD", Denomination: "EUR"}}
	if got := selectForexPairs(forex.Config{}, available); !slices.Equal(got, available) {
		t.Fatalf("default pairs = %+v, want %+v", got, available)
	}

	if got := selectForexPairs(forex.Config{Currency: "BRL"}, available); !slices.Equal(got, available[:1]) {
		t.Fatalf("filtered pairs = %+v, want BRL/EUR", got)
	}

	newPair := []forex.Pair{{Currency: "GBP", Denomination: "EUR"}}
	if got := selectForexPairs(forex.Config{Currency: "GBP"}, available); !slices.Equal(got, newPair) {
		t.Fatalf("new pair = %+v, want GBP/EUR", got)
	}
}

func TestForexReprocessFindsAllPairsInCache(t *testing.T) {
	root := t.TempDir()

	var command forexReprocessCLI

	command.Database, command.CacheDir = filepath.Join(root, "forex.db"), filepath.Join(root, "xml")
	if err := forex.Setup(t.Context(), command.Database); err != nil {
		t.Fatal(err)
	}

	for _, currency := range []string{"BRL", "USD"} {
		directory := filepath.Join(command.CacheDir, currency+"-EUR")
		if err := os.MkdirAll(directory, 0o750); err != nil {
			t.Fatal(err)
		}

		xml := fmt.Sprintf(`<GenericData><DataSet><Series><SeriesKey>
	<Value id="FREQ" value="D"/><Value id="CURRENCY" value="%s"/><Value id="CURRENCY_DENOM" value="EUR"/>
	<Value id="EXR_TYPE" value="SP00"/><Value id="EXR_SUFFIX" value="A"/>
	</SeriesKey><Obs><ObsDimension value="2026-11-27"/><ObsValue value="1.09"/></Obs>
	</Series></DataSet></GenericData>`, currency)
		if err := os.WriteFile(filepath.Join(directory, "2026-11-27_2026-11-27.xml"), []byte(xml), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	if err := command.Run(t.Context()); err != nil {
		t.Fatal(err)
	}

	series, err := forex.Inventory(t.Context(), command.Database)
	if err != nil || len(series) != 2 || series[0].Currency != "BRL" || series[1].Currency != "USD" {
		t.Fatalf("reprocessed pairs = %+v, %v", series, err)
	}
}
