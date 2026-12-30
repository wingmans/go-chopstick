package prices

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"
	"wingmans/chopstick/internal/platform/appdata"

	pricestore "wingmans/chopstick/internal/ingest/prices/internal/store"
	sourceyahoo "wingmans/chopstick/internal/ingest/prices/internal/yahoo"
)

func TestDefaultTargetDateUsesNewYorkWallClock(t *testing.T) {
	location, err := time.LoadLocation(marketTimezone)
	if err != nil {
		t.Fatalf("load timezone: %v", err)
	}

	before := time.Date(2026, 10, 26, 20, 59, 0, 0, location)
	after := time.Date(2026, 10, 26, 21, 0, 0, 0, location)

	if got := DefaultTargetDate(before).Format(dateLayout); got != "2026-10-25" {
		t.Fatalf("target before cutoff = %s", got)
	}

	if got := DefaultTargetDate(after).Format(dateLayout); got != "2026-10-26" {
		t.Fatalf("target at cutoff = %s", got)
	}
}

func TestPriceStatusRequiresProvisionedDatabase(t *testing.T) {
	root := t.TempDir()
	cfg := Config{
		Command: "status", ManifestPath: filepath.Join(root, "manifest.json"),
		DatabasePath: filepath.Join(root, "market with spaces.db"),
		BatchDir:     filepath.Join(root, "batches"),
		From:         mustDate(t, "2020-01-01"), Through: mustDate(t, "2026-10-23"),
	}

	logger := slog.New(slog.DiscardHandler)

	err := Run(t.Context(), cfg, nil, io.Discard, io.Discard, logger, time.Now)
	if err == nil || !strings.Contains(err.Error(), "./bin/chop setup --market --database '") {
		t.Fatalf("status error = %v", err)
	}

	if _, err := os.Stat(cfg.DatabasePath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("status created the market database: %v", err)
	}

	for range 2 {
		if err := Setup(t.Context(), cfg.DatabasePath, cfg.BatchDir); err != nil {
			t.Fatalf("setup market storage: %v", err)
		}
	}

	store, err := pricestore.OpenExisting(t.Context(), cfg.DatabasePath)
	if err != nil {
		t.Fatalf("open provisioned market store: %v", err)
	}

	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestReprocessAndSyncUseRetainedPricesWithoutGateway(t *testing.T) {
	t.Setenv("CHOP_OUTBOUND_GATEWAY_URL", "invalid://gateway")

	root := t.TempDir()
	from, through := mustDate(t, "2026-10-22"), mustDate(t, "2026-10-23")
	cfg := Config{
		Command: "reprocess", From: through, Through: through, Verbose: true,
		ManifestPath: filepath.Join(root, "manifest.json"), DatabasePath: filepath.Join(root, "market.db"),
		BatchDir: filepath.Join(root, "batches"),
	}

	manifest := `{"name":"test","as_of":"2026-10-22","source":"test","members":[
		{"cik":"0000789019","ticker":"MSFT","name":"Microsoft"},
		{"cik":"0000320193","ticker":"AAPL","name":"Apple"}]}`
	if err := os.WriteFile(cfg.ManifestPath, []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := Setup(t.Context(), cfg.DatabasePath, cfg.BatchDir); err != nil {
		t.Fatal(err)
	}

	item := pricestore.WorkItem{
		Provider: providerYahoo, Security: pricestore.Security{Symbol: "MSFT"},
		Kind: pricestore.WorkBootstrap, From: from, Through: through,
	}

	directory := filepath.Join(cfg.BatchDir, item.Security.Symbol)
	if err := os.MkdirAll(directory, 0o750); err != nil {
		t.Fatal(err)
	}

	const batch = `record_type,symbol,date,currency,open,close,adjusted_close,action_type,amount,numerator,denominator,source_id
price,MSFT,2026-10-22,USD,,10,10,,,,,
price,MSFT,2026-10-23,USD,,11,11,,,,,
action,MSFT,2026-10-23,USD,,,,dividend,1,,,dividend:1
`
	if err := os.WriteFile(filepath.Join(directory, batchFilename(item)), []byte(batch), 0o600); err != nil {
		t.Fatal(err)
	}

	var output, diag bytes.Buffer

	logger := slog.New(slog.DiscardHandler)
	for range 2 {
		if err := Run(t.Context(), cfg, nil, &output, &diag, logger, time.Now); err != nil {
			t.Fatal(err)
		}
	}

	for _, line := range []string{
		"[1/2] MSFT: stored 1 prices and 1 corporate actions (1 CSV batches)",
		"[2/2] AAPL: no retained rows in the selected dates",
	} {
		if strings.Count(diag.String(), line) != 2 {
			t.Fatalf("expected progress on both runs for %q: %s", line, &output)
		}
	}

	db, err := pricestore.OpenReadOnly(t.Context(), cfg.DatabasePath)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = db.Close() }()

	rows, err := db.DailyPrices(t.Context(), providerYahoo, "MSFT", "", "", 0)
	if err != nil || len(rows) != 1 || rows[0].Date != "2026-10-23" ||
		rows[0].High != nil || rows[0].Low != nil || rows[0].Volume != nil {
		t.Fatalf("reprocessed rows = %+v, %v", rows, err)
	}

	work, err := pendingWork(t.Context(), db, providerYahoo, []pricestore.Security{item.Security}, from, through)
	if err != nil || len(work) != 1 || work[0].Kind != pricestore.WorkBootstrap {
		t.Fatalf("reprocess changed online coverage: %+v, %v", work, err)
	}

	if strings.Contains(output.String(), "[1/2]") || !strings.Contains(output.String(), "Yahoo reprocess stored") {
		t.Fatalf("unexpected result %s", &output)
	}

	output.Reset()
	diag.Reset()

	cfg.Command, cfg.From = "sync", from

	// A conflicting issuer must not block recovery of the other ticker.
	manifest = strings.Replace(manifest, "0000320193", "0000000042", 1)
	if err := os.WriteFile(cfg.ManifestPath, []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := Run(t.Context(), cfg, nil, &output, &diag, logger, time.Now); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(diag.String(), "skipped 1 due to stored CIK conflicts: AAPL") ||
		!strings.HasSuffix(output.String(), "skipped 1: AAPL\n") {
		t.Errorf("missing issuer warning: %s", &output)
	}

	if !strings.Contains(output.String(), "attempted 0 Yahoo requests") || !strings.Contains(output.String(), "recovered 1") {
		t.Fatalf("sync did not use retained data: %s", &output)
	}

	work, err = pendingWork(t.Context(), db, providerYahoo, []pricestore.Security{item.Security}, from, through)
	if err != nil || len(work) != 0 {
		t.Fatalf("retained coverage still pending: %+v, %v", work, err)
	}
}

func TestPriceCommandsPreserveStoredIssuerAcrossRuns(t *testing.T) {
	for _, first := range []string{"0000000042", "0000000043"} {
		t.Run(first, func(t *testing.T) {
			root := t.TempDir()
			ctx := t.Context()
			date := mustDate(t, "2026-10-23")

			cfg := Config{
				Command: "reprocess", From: date, Through: date,
				ManifestPath: filepath.Join(root, "manifest.json"), DatabasePath: filepath.Join(root, "market.db"),
				BatchDir: filepath.Join(root, "batches"),
			}
			if err := Setup(ctx, cfg.DatabasePath, cfg.BatchDir); err != nil {
				t.Fatal(err)
			}

			writeManifest := func(cik, name string) {
				t.Helper()

				const data = `{"name":"test","as_of":"2026-10-22","source":"test","members":[{"cik":%q,"ticker":"ABC","name":%q}]}`
				if err := os.WriteFile(cfg.ManifestPath, fmt.Appendf(nil, data, cik, name), 0o600); err != nil {
					t.Fatal(err)
				}
			}

			writeManifest(first, "Original")

			logger := slog.New(slog.DiscardHandler)
			if err := Run(ctx, cfg, nil, io.Discard, io.Discard, logger, time.Now); err != nil {
				t.Fatal(err)
			}

			db, err := pricestore.OpenExisting(ctx, cfg.DatabasePath)
			if err != nil {
				t.Fatal(err)
			}

			defer func() { _ = db.Close() }()

			original := pricestore.Security{Symbol: "ABC", Name: "Original", CIK: first}

			item := pricestore.WorkItem{Provider: Provider, Security: original, Kind: pricestore.WorkBootstrap, From: date, Through: date}
			if _, err := db.SaveSyncResult(ctx, item, []pricestore.Price{{Date: date, Close: 11, AdjustedClose: 10}},
				[]pricestore.CorporateAction{{Date: date, Type: "dividend", Amount: 1, SourceID: "dividend:1"}}, date); err != nil {
				t.Fatal(err)
			}

			before, err := db.ReadSyncState(ctx, Provider, "ABC")
			if err != nil {
				t.Fatal(err)
			}

			second := "0000000043"
			if first == second {
				second = "0000000042"
			}

			writeManifest(second, "Other")

			cfg.Through = date.AddDate(0, 0, 1)
			for _, command := range []string{"fetch", "reprocess", "repair", "sync"} {
				cfg.Command = command

				var out, diag bytes.Buffer

				err := Run(ctx, cfg, nil, &out, &diag, logger, time.Now)
				if command == "sync" {
					if err != nil || !strings.Contains(diag.String(), "skipped 1") || !strings.Contains(diag.String(), "ABC") {
						t.Errorf("sync: %s %v", &out, err)
					}
				} else if err == nil || !strings.Contains(err.Error(), "ABC") {
					t.Errorf("%s: %v", command, err)
				}

				got, err := db.SearchSecurities(ctx, Provider, "ABC")
				if err != nil || len(got) != 1 || got[0] != original {
					t.Errorf("%s issuer: %+v %v", command, got, err)
				}

				state, err := db.ReadSyncState(ctx, Provider, "ABC")
				if err != nil || state != before {
					t.Errorf("%s state: %+v %v", command, state, err)
				}
			}

			bars, err := db.DailyPrices(ctx, Provider, "ABC", "", "", 0)
			if err != nil || len(bars) != 1 || bars[0].Close != 11 {
				t.Errorf("bars: %+v %v", bars, err)
			}

			actions, err := db.ChartActions(ctx, Provider, "ABC", "2026-10-22", "2026-10-24")
			if err != nil || len(actions) != 1 || actions[0].Amount != 1 {
				t.Errorf("actions: %+v %v", actions, err)
			}
		})
	}
}

func TestManifestAllowsDistinctShareClassesForOneCIK(t *testing.T) {
	manifest := constituentManifest{
		Name: "index", AsOf: "2026-10-26", Source: "test",
		Members: []member{
			{CIK: "0001652044", Ticker: "GOOG", Name: "Alphabet Class C"},
			{CIK: "0001652044", Ticker: "GOOGL", Name: "Alphabet Class A"},
		},
	}

	if err := validateManifest(&manifest); err != nil {
		t.Fatalf("validate manifest: %v", err)
	}

	if manifest.Members[0].Ticker == manifest.Members[1].Ticker {
		t.Fatalf("share-class tickers were not distinct: %+v", manifest.Members)
	}
}

func TestPriceSetsIncludeBenchmarks(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)

	const manifest = `{"name":"test","as_of":"2026-10-22","source":"test","benchmark":%q,"members":[
		{"cik":"0000789019","ticker":"MSFT","name":"Microsoft","mic":"XNAS","isin":"US5949181045"}]}`

	stock := pricestore.Security{CIK: "0000789019", Symbol: "MSFT", Name: "Microsoft"}
	sp500 := pricestore.Security{Symbol: "^GSPC", Name: "S&P 500"}
	ndx := pricestore.Security{Symbol: "^NDX", Name: "Nasdaq-100"}

	for _, test := range []struct {
		path, benchmark string
		want            []pricestore.Security
	}{
		{DefaultManifest, "", []pricestore.Security{stock, sp500, ndx}},
		{appdata.Dir(root).Path("sets", "us-gaap.json"), "", []pricestore.Security{stock, sp500, ndx}},
		{appdata.Dir(root).Path("sets", "sp500.json"), "^GSPC", []pricestore.Security{stock, sp500}},
		{appdata.Dir(root).Path("sets", "nasdaq100.json"), "^NDX", []pricestore.Security{stock, ndx}},
		{"custom.json", "", []pricestore.Security{stock}},
		{"export.json", "^NDX", []pricestore.Security{stock, ndx}},
	} {
		if err := os.MkdirAll(filepath.Dir(test.path), 0o750); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(test.path, fmt.Appendf(nil, manifest, test.benchmark), 0o600); err != nil {
			t.Fatal(err)
		}

		got, _, err := loadSecurities(Config{DataDir: appdata.Dir(root), ManifestPath: test.path}, io.Discard, io.Discard)
		if err != nil || !slices.Equal(got, test.want) {
			t.Fatalf("%s securities = %+v, %v", test.path, got, err)
		}
	}

	got, _, err := loadSecurities(Config{ManifestPath: DefaultManifest, Tickers: []string{"^GSPC", "^NDX"}}, io.Discard, io.Discard)
	if err != nil || !slices.Equal(got, []pricestore.Security{sp500, ndx}) {
		t.Fatalf("benchmark selection = %+v, %v", got, err)
	}
}

func TestExecuteFetchBootstrapsOneSecurity(t *testing.T) {
	for _, security := range []pricestore.Security{
		{Symbol: "IWB", Name: "iShares Russell 1000 ETF"},
		{Symbol: "SMMD", Name: "iShares Russell 2500 ETF"},
		{CIK: "0000789019", Symbol: "MSFT", Name: "Microsoft Corporation"},
		{Symbol: "^GSPC", Name: "S&P 500"},
		{Symbol: "^NDX", Name: "Nasdaq-100"},
	} {
		t.Run(security.Symbol, func(t *testing.T) {
			testFetchBootstrap(t, security)
		})
	}
}

func testFetchBootstrap(t *testing.T, security pricestore.Security) {
	t.Helper()
	date := mustDate(t, "2026-10-23")

	fixture := yahooFixture(security.Symbol, []int64{date.Add(14 * time.Hour).Unix()})
	transport := http.NewFileTransportFS(fstest.MapFS{
		security.Symbol: {Data: []byte(fixture)},
	})

	root := t.TempDir()

	store, err := pricestore.Initialize(context.Background(), filepath.Join(root, "market.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}

	defer func() { _ = store.Close() }()

	now := time.Date(2026, 10, 26, 12, 0, 0, 0, time.UTC)
	if err := store.RegisterSecurities(t.Context(), providerYahoo, []pricestore.Security{security}, now); err != nil {
		t.Fatalf("register security: %v", err)
	}

	client := sourceyahoo.NewClient(
		&http.Client{Transport: transport}, "https://fixture.test", slog.New(slog.DiscardHandler),
	)

	batches, err := newCSVBatchStore(filepath.Join(root, "batches"))
	if err != nil {
		t.Fatalf("create CSV batch store: %v", err)
	}

	cfg := config{
		from: mustDate(t, "2020-01-01"), to: date, maxSymbols: 1,
		databasePath: "test.db", batchDir: filepath.Join(root, "batches"),
	}

	var output bytes.Buffer

	logger := slog.New(slog.NewTextHandler(&output, nil))

	err = executeFetch(
		t.Context(), &output, logger, store, batches, &yahooFetcher{client: client},
		[]pricestore.Security{security}, cfg,
	)
	if err != nil {
		t.Fatalf("execute fetch: %v\n%s", err, output.String())
	}

	if !strings.Contains(output.String(), "completed 1") {
		t.Fatalf("output = %q", output.String())
	}

	if strings.Contains(output.String(), "fetching Yahoo market data") ||
		strings.Contains(output.String(), "stored Yahoo market data") {
		t.Errorf("per-ticker logging at info level: %s", output.String())
	}

	batchPath := filepath.Join(
		root, "batches", security.Symbol, "bootstrap_2020-01-01_2026-10-23.csv",
	)
	if _, err := os.Stat(batchPath); err != nil {
		t.Fatalf("inspect retained CSV batch: %v", err)
	}

	matches, err := store.SearchSecurities(t.Context(), providerYahoo, security.Symbol)
	if err != nil || len(matches) != 1 || matches[0] != security {
		t.Fatalf("search for %s = %+v, %v", security.Symbol, matches, err)
	}

	rows, err := store.DailyPrices(t.Context(), providerYahoo, security.Symbol, "", "", 1)
	if err != nil {
		t.Fatal(err)
	}

	if len(rows) != 1 || rows[0].High == nil || *rows[0].High != 27 ||
		rows[0].Low == nil || *rows[0].Low != 24 ||
		rows[0].Volume == nil || *rows[0].Volume != 1_000_000 {
		t.Fatalf("daily bar after fetch, CSV replay, and SQLite save = %+v", rows)
	}

	pending, err := pendingWork(
		t.Context(), store, providerYahoo, []pricestore.Security{security},
		cfg.from, cfg.to,
	)
	if err != nil {
		t.Fatalf("plan after bootstrap: %v", err)
	}

	if len(pending) != 0 {
		t.Fatalf("pending after bootstrap = %+v", pending)
	}
}

func TestExecuteSyncReturnsErrorForTickerFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		response.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()

	ctx := t.Context()
	root := t.TempDir()

	store, err := pricestore.Initialize(ctx, filepath.Join(root, "market.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer func() { _ = store.Close() }()

	securities := []pricestore.Security{{
		CIK: "0000789019", Symbol: "MSFT", Name: "Microsoft Corporation",
	}}
	if err := store.RegisterSecurities(ctx, providerYahoo, securities, time.Now()); err != nil {
		t.Fatalf("register security: %v", err)
	}

	batches, err := newCSVBatchStore(filepath.Join(root, "batches"))
	if err != nil {
		t.Fatalf("create CSV batch store: %v", err)
	}

	logger := slog.New(slog.DiscardHandler)
	client := sourceyahoo.NewClient(server.Client(), server.URL, logger)
	cfg := config{from: mustDate(t, "2020-01-01"), to: mustDate(t, "2026-10-23")}

	var output bytes.Buffer
	if err := executeSync(ctx, &output, logger, store, batches, &yahooFetcher{client: client}, securities, cfg); !errors.Is(err, ErrSyncIncomplete) {
		t.Fatalf("execute sync error = %v, want ErrSyncIncomplete", err)
	}

	for _, want := range []string{"attempted 1", "failed 1", "1 symbols remain"} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("summary missing %q: %s", want, output.String())
		}
	}

	expired, cancel := context.WithDeadline(ctx, time.Now().Add(-time.Second))
	defer cancel()

	err = executeSync(expired, io.Discard, logger, store, batches, &yahooFetcher{client: client}, securities, cfg)
	if !errors.Is(err, ErrSyncIncomplete) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("sync timeout lost a cause: %v", err)
	}
}

func yahooFixture(symbol string, timestamps []int64) string {
	opens := make([]string, len(timestamps))
	highs := make([]string, len(timestamps))
	lows := make([]string, len(timestamps))
	volumes := make([]string, len(timestamps))
	closes := make([]string, len(timestamps))
	adjusted := make([]string, len(timestamps))
	formattedTimestamps := make([]string, len(timestamps))

	for index, timestamp := range timestamps {
		opens[index] = strconv.Itoa(25 + index)
		highs[index] = strconv.Itoa(27 + index)
		lows[index] = strconv.Itoa(24 + index)
		volumes[index] = strconv.Itoa(1_000_000 + index)
		closes[index] = strconv.Itoa(26 + index)
		adjusted[index] = fmt.Sprintf("0.%02d", 6+index)
		formattedTimestamps[index] = strconv.FormatInt(timestamp, 10)
	}

	return fmt.Sprintf(`{
  "chart": {
    "result": [{
      "meta": {"currency": "USD", "symbol": %q},
      "timestamp": [%s],
      "indicators": {
        "quote": [{"open": [%s], "close": [%s], "high": [%s], "low": [%s], "volume": [%s]}],
        "adjclose": [{"adjclose": [%s]}]
      }
    }],
    "error": null
  }
}`,
		symbol, strings.Join(formattedTimestamps, ","),
		strings.Join(opens, ","),
		strings.Join(closes, ","),
		strings.Join(highs, ","),
		strings.Join(lows, ","),
		strings.Join(volumes, ","),
		strings.Join(adjusted, ","),
	)
}
