package main

import (
	"bytes"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"wingmans/chopstick/internal/ingest/forex"
)

func TestForexExportFlagsOverrideEnvironment(t *testing.T) {
	t.Setenv("CHOP_FOREX_CURRENCY", "cad")
	t.Setenv("CHOP_FOREX_CURRENCY_DENOM", "jpy")
	t.Setenv("CHOP_FOREX_START_PERIOD", "2025-01-01")
	unsetSettings(t, "CHOP_FOREX_END_PERIOD")
	t.Setenv("CHOP_FOREX_OUTPUT", "text")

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

	config := model.Forex.Export.config(environmentDefaults().Env, now)
	if parsed.Command() != "forex export" || config.Currency != "GBP" || config.CurrencyDenom != "JPY" ||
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

	if _, err := db.ExecContext(t.Context(), `INSERT INTO rates VALUES
		('USD', 'EUR', '2026-11-19', 1.1), ('USD', 'EUR', '2026-11-20', 1.11),
		('USD', 'EUR', '2026-11-24', 1.12), ('GBP', 'EUR', '2026-11-23', 0.85)`); err != nil {
		t.Fatal(err)
	}

	options := forexOptions{Database: path, From: new("2026-11-20"), To: new("2026-11-24")}
	status := forexStatusCLI{forexOptions: options}

	if err := status.printStatus(t.Context(), brokenReport{}, time.Now(), true); !errors.Is(err, io.ErrClosedPipe) {
		t.Errorf("forex write: %v", err)
	}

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
2 currency pairs shown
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

func TestForexExportValidatesCodesBeforeGateway(t *testing.T) {
	t.Setenv("CHOP_OUTBOUND_GATEWAY_URL", "invalid")
	t.Setenv("CHOP_FOREX_CURRENCY_DENOM", "EU1")

	for _, test := range []struct{ currency, want string }{
		{"USA123", "currency must be"},
		{"usd", "denomination must be"},
	} {
		got := failedCommand(t, "forex", "export", "--currency="+test.currency)
		if !strings.Contains(got, test.want) {
			t.Errorf("currency %s: %s", test.currency, got)
		}
	}
}
