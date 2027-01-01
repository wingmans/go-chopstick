package operator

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

	filter := forex.Config{StartPeriod: "2026-11-20", EndPeriod: "2026-11-24", Output: "text"}

	if err := ForexStatus(t.Context(), failedWriter{}, path, filter, time.Now(), true); !errors.Is(err, io.ErrClosedPipe) {
		t.Errorf("forex write: %v", err)
	}

	var report bytes.Buffer
	if err := ForexStatus(t.Context(), &report, path, filter, time.Now(), false); err != nil {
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

	filter.Currency = "usd"

	report.Reset()

	if err := ForexStatus(t.Context(), &report, path, filter, time.Now(), true); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(report.String(), "    Observations in window 2\n      Missing 2026-11-23") ||
		strings.Contains(report.String(), "GBP/EUR") {
		t.Errorf("unexpected filtered details:\n%s", &report)
	}
}

func TestForexReprocessFindsAllPairsInCache(t *testing.T) {
	root := t.TempDir()

	path, cache := filepath.Join(root, "forex.db"), filepath.Join(root, "xml")
	if err := forex.Setup(t.Context(), path); err != nil {
		t.Fatal(err)
	}

	for _, currency := range []string{"BRL", "USD"} {
		directory := filepath.Join(cache, currency+"-EUR")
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

	if err := ForexReprocess(t.Context(), io.Discard, path, cache, forex.Config{Output: "text"}); err != nil {
		t.Fatal(err)
	}

	series, err := forex.Inventory(t.Context(), path)
	if err != nil || len(series) != 2 || series[0].Currency != "BRL" || series[1].Currency != "USD" {
		t.Fatalf("reprocessed pairs = %+v, %v", series, err)
	}
}
