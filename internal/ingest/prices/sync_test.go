package prices

import (
	"bytes"
	"context"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"wingmans/chopstick/internal/platform/ctxlog"

	pricestore "wingmans/chopstick/internal/ingest/prices/internal/store"
	sourceyahoo "wingmans/chopstick/internal/ingest/prices/internal/yahoo"
)

type testFetcher struct {
	result fetchResult
	err    error
	calls  int
}

func (fetcher *testFetcher) Fetch(
	_ context.Context,
	_ string,
	_ time.Time,
	_ time.Time,
) (fetchResult, error) {
	fetcher.calls++

	return fetcher.result, fetcher.err
}

type testBatches struct {
	result   fetchResult
	recovery batchRecovery
}

func (batches *testBatches) Write(
	_ context.Context,
	_ pricestore.WorkItem,
	prices []pricestore.Price,
	actions []pricestore.CorporateAction,
) (string, error) {
	batches.result = fetchResult{Prices: prices, Actions: actions}

	return "batch.csv", nil
}

func (batches *testBatches) Read(
	_ context.Context,
	_ pricestore.WorkItem,
	_ string,
) ([]pricestore.Price, []pricestore.CorporateAction, error) {
	return batches.result.Prices, batches.result.Actions, nil
}

func (batches *testBatches) Recover(
	_ context.Context,
	_ pricestore.WorkItem,
) (batchRecovery, error) {
	return batches.recovery, nil
}

func TestSyncCompletesRequestedUniverse(t *testing.T) {
	var logs bytes.Buffer

	logger := slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	ctx := ctxlog.WithLogger(t.Context(), logger)
	store, security, cfg, now := testRepository(t)
	price := pricestore.Price{
		Date:          cfg.Through,
		Open:          new(10.0),
		Close:         11,
		AdjustedClose: 9,
	}
	fetcher := &testFetcher{result: fetchResult{
		Prices: []pricestore.Price{price},
	}}

	runner := syncRunner{
		Store:   store,
		Fetcher: fetcher,
		Batches: &testBatches{},
		Now:     func() time.Time { return now },
	}

	summary, err := runner.Sync(ctx, cfg)
	if err != nil {
		t.Fatalf("sync: %v", err)
	}

	if fetcher.calls != 1 || summary.Pending != 0 || summary.Completed != 1 {
		t.Fatalf("fetch calls=%d summary=%+v", fetcher.calls, summary)
	}

	if !strings.Contains(logs.String(), "fetching Yahoo market data") ||
		!strings.Contains(logs.String(), "stored Yahoo market data") {
		t.Errorf("per-ticker debug logs missing: %s", &logs)
	}

	items, err := pendingWork(
		ctx, store,
		cfg.Provider,
		[]pricestore.Security{security},
		cfg.BootstrapFrom,
		cfg.Through,
	)
	if err != nil || len(items) != 0 {
		t.Fatalf("pending work=%+v error=%v", items, err)
	}
}

func TestSyncReturnsWithFailedWorkPending(t *testing.T) {
	store, _, cfg, now := testRepository(t)

	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()

	fetcher := &testFetcher{}
	runner := syncRunner{
		Store:   store,
		Fetcher: fetcher,
		Batches: &testBatches{},
		Now:     func() time.Time { return now },
	}

	summary, err := runner.Sync(ctx, cfg)
	if err != nil {
		t.Fatalf("sync: %v", err)
	}

	if fetcher.calls != 1 || summary.Failed != 1 || summary.Pending != 1 {
		t.Fatalf("fetch calls=%d summary=%+v", fetcher.calls, summary)
	}
}

func TestSyncRetriesUnpublishedLatestClose(t *testing.T) {
	var logs bytes.Buffer

	ctx := ctxlog.WithLogger(t.Context(), slog.New(slog.NewTextHandler(&logs, nil)))
	store, security, cfg, _ := testRepository(t)
	now := cfg.Through.Add(26 * time.Hour)
	previous := cfg.Through.AddDate(0, 0, -3)
	bootstrap := pricestore.WorkItem{
		Provider: cfg.Provider, Security: security, Kind: pricestore.WorkBootstrap,
		From: cfg.BootstrapFrom, Through: previous,
	}

	if _, err := store.SaveSyncResult(ctx, bootstrap, []pricestore.Price{testPrice(previous)}, nil, now); err != nil {
		t.Fatal(err)
	}

	fetcher := &testFetcher{err: &sourceyahoo.MissingCloseError{
		Ticker: security.Symbol, Date: cfg.Through.Add(14 * time.Hour), Field: "close", AtTarget: true,
	}}
	runner := syncRunner{Store: store, Fetcher: fetcher, Batches: &testBatches{}, Now: func() time.Time { return now }}

	summary, err := runner.Sync(ctx, cfg)
	if err != nil || summary.AwaitingClose != 1 || summary.Failed != 0 || summary.Pending != 1 || fetcher.calls != 1 {
		t.Fatalf("pending close: summary=%+v calls=%d error=%v", summary, fetcher.calls, err)
	}

	if !strings.Contains(logs.String(), "level=WARN") || strings.Contains(logs.String(), "level=ERROR") {
		t.Fatalf("expected a warning for the missing close: %s", &logs)
	}

	summary, err = runner.Sync(ctx, cfg)
	if err != nil || summary.Pending != 1 || fetcher.calls != 1 {
		t.Fatalf("backoff: summary=%+v calls=%d error=%v", summary, fetcher.calls, err)
	}

	now = now.Add(time.Minute)
	fetcher.err = nil
	fetcher.result.Prices = []pricestore.Price{testPrice(cfg.Through)}

	summary, err = runner.Sync(ctx, cfg)
	if err != nil || summary.Completed != 1 || summary.Pending != 0 || fetcher.calls != 2 {
		t.Fatalf("retry: summary=%+v calls=%d error=%v", summary, fetcher.calls, err)
	}
}

func TestAwaitingLatestCloseRejectsHistoricalTarget(t *testing.T) {
	now := time.Date(2026, 12, 4, 2, 30, 0, 0, time.UTC)
	historical := &sourceyahoo.MissingCloseError{Date: now.AddDate(0, 0, -7), AtTarget: true}

	if awaitingLatestClose(historical, now) {
		t.Fatal("a missing historical close should remain an error")
	}
}

func TestSyncRecoversCSVBeforeFetching(t *testing.T) {
	store, _, cfg, now := testRepository(t)
	fetcher := &testFetcher{}
	batches := &testBatches{recovery: batchRecovery{
		From:    cfg.BootstrapFrom,
		Through: cfg.Through,
		Prices: []pricestore.Price{{
			Date:          cfg.Through,
			Open:          new(10.0),
			Close:         11,
			AdjustedClose: 9,
		}},
		Paths: []string{"bootstrap.csv"},
	}}

	runner := syncRunner{
		Store:   store,
		Fetcher: fetcher,
		Batches: batches,
		Now:     func() time.Time { return now },
	}

	summary, err := runner.Sync(t.Context(), cfg)
	if err != nil {
		t.Fatalf("sync: %v", err)
	}

	if fetcher.calls != 0 || summary.Recovered != 1 || summary.Pending != 0 {
		t.Fatalf("fetch calls=%d summary=%+v", fetcher.calls, summary)
	}
}

func TestRunBatchRejectsSuspiciousPriceGap(t *testing.T) {
	store, security, cfg, now := testRepository(t)
	fetcher := &testFetcher{result: fetchResult{
		Prices: []pricestore.Price{
			testPrice(time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)),
			testPrice(cfg.Through),
		},
	}}
	batches := &testBatches{}
	runner := syncRunner{
		Store:   store,
		Fetcher: fetcher,
		Batches: batches,
		Now:     func() time.Time { return now },
	}

	summary, err := runner.RunBatch(t.Context(), cfg)
	if err != nil {
		t.Fatalf("run batch: %v", err)
	}

	if summary.Failed != 1 || summary.Completed != 0 {
		t.Fatalf("summary = %+v", summary)
	}

	if len(batches.result.Prices) != 0 {
		t.Fatalf("invalid prices reached batch storage: %+v", batches.result)
	}

	items, err := pendingWork(
		t.Context(), store, cfg.Provider, []pricestore.Security{security},
		cfg.BootstrapFrom, cfg.Through,
	)
	if err != nil {
		t.Fatalf("pending work: %v", err)
	}

	if len(items) != 1 ||
		!strings.Contains(items[0].LastError, "suspicious gap") {
		t.Fatalf("pending work = %+v", items)
	}
}

func TestValidateFetchedPrices1933BankHoliday(t *testing.T) {
	for _, test := range []struct {
		symbol, last, next string
		valid              bool
	}{
		{"^GSPC", "1933-03-03", "1933-03-15", true},
		{"^GSPC", "1933-03-02", "1933-03-15", false},
		{"^GSPC", "1933-03-03", "1933-03-16", false},
		{"^GSPC", "2026-03-03", "2026-03-15", false},
		{"OTHER", "1933-03-03", "1933-03-15", false},
	} {
		item := pricestore.WorkItem{
			Kind: pricestore.WorkBootstrap, Security: pricestore.Security{Symbol: test.symbol},
			From: mustDate(t, "1900-01-01"), Through: mustDate(t, test.next),
		}
		prices := []pricestore.Price{testPrice(mustDate(t, test.last)), testPrice(item.Through)}

		err := validateFetchedPrices(item, prices)
		if test.valid && err != nil {
			t.Fatal(err)
		}

		if !test.valid && (err == nil || !strings.Contains(err.Error(), "suspicious gap")) {
			t.Errorf("%s %s to %s: expected suspicious gap, got %v", test.symbol, test.last, test.next, err)
		}
	}
}

func TestValidateFetchedPrices(t *testing.T) {
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	item := pricestore.WorkItem{
		Kind:     pricestore.WorkIncremental,
		From:     from,
		Through:  from.AddDate(0, 0, 20),
		Security: pricestore.Security{Symbol: "AAPL"},
	}

	tests := []struct {
		name    string
		prices  []pricestore.Price
		wantErr string
	}{
		{
			name: "continuous",
			prices: []pricestore.Price{
				testPrice(from.AddDate(0, 0, 2)),
				testPrice(from.AddDate(0, 0, 6)),
				testPrice(from.AddDate(0, 0, 13)),
				testPrice(from.AddDate(0, 0, 20)),
			},
		},
		{
			name: "missing middle",
			prices: []pricestore.Price{
				testPrice(from),
				testPrice(from.AddDate(0, 0, 8)),
				testPrice(from.AddDate(0, 0, 20)),
			},
			wantErr: "suspicious gap",
		},
		{
			name: "stale tail",
			prices: []pricestore.Price{
				testPrice(from),
				testPrice(from.AddDate(0, 0, 7)),
			},
			wantErr: "is stale",
		},
		{
			name: "skipped incremental start",
			prices: []pricestore.Price{
				testPrice(from.AddDate(0, 0, 8)),
				testPrice(from.AddDate(0, 0, 15)),
				testPrice(from.AddDate(0, 0, 20)),
			},
			wantErr: "skips work start",
		},
		{
			name: "unordered",
			prices: []pricestore.Price{
				testPrice(from),
				testPrice(from),
				testPrice(from.AddDate(0, 0, 20)),
			},
			wantErr: "duplicate or unordered",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validateFetchedPrices(item, test.prices)
			if test.wantErr == "" && err != nil {
				t.Fatalf("validate prices: %v", err)
			}

			if test.wantErr != "" &&
				(err == nil || !strings.Contains(err.Error(), test.wantErr)) {
				t.Fatalf("error = %v, want %q", err, test.wantErr)
			}
		})
	}
}

func testPrice(date time.Time) pricestore.Price {
	return pricestore.Price{
		Date: date, Open: new(10.0), Close: 11, AdjustedClose: 9,
	}
}

func testRepository(
	t *testing.T,
) (*pricestore.Store, pricestore.Security, syncConfig, time.Time) {
	t.Helper()

	store, err := pricestore.Initialize(
		t.Context(),
		filepath.Join(t.TempDir(), "market.db"),
	)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}

	t.Cleanup(func() { _ = store.Close() })

	now := time.Date(2026, 10, 26, 21, 0, 0, 0, time.UTC)
	security := pricestore.Security{
		CIK: "0000789019", Symbol: "MSFT", Name: "Microsoft",
	}

	if err := store.RegisterSecurities(
		t.Context(),
		"yahoo",
		[]pricestore.Security{security},
		now,
	); err != nil {
		t.Fatalf("register security: %v", err)
	}

	return store, security, syncConfig{
		Provider:      "yahoo",
		Securities:    []pricestore.Security{security},
		BootstrapFrom: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		Through:       time.Date(2026, 10, 26, 0, 0, 0, 0, time.UTC),
		MaxItems:      25,
	}, now
}
