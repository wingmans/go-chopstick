package forex

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"wingman.com/chopstick/internal/ingest/forex/internal/ecb"
	"wingman.com/chopstick/internal/ingest/forex/internal/store"
)

func TestSyncRetriesMissingDatesAndSkipsCompleteRange(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "forex.db")
	cache := filepath.Join(root, "cache")
	config := ecb.Config{
		Currency: "USD", CurrencyDenom: "EUR", StartPeriod: "2026-11-20", EndPeriod: "2026-11-24",
	}
	ctx := t.Context()

	initializeDB(t, path)

	transport := &fixtureTransport{
		responses: []string{
			`<Obs><ObsDimension value="2026-11-20"/><ObsValue value="1.1"/></Obs>
			 <Obs><ObsDimension value="2026-11-23"/><ObsValue value=""/></Obs>
			 <Obs><ObsDimension value="2026-11-24"/><ObsValue value="1.2"/></Obs>`,
			`<Obs><ObsDimension value="2026-11-23"/><ObsValue value="1.15"/></Obs>`,
		},
	}
	client := &http.Client{Transport: transport}

	coverage, stored, err := Sync(ctx, client, path, cache, config)
	if err != nil || stored != 2 || coverage.Stored != 2 || coverage.Latest != "2026-11-24" ||
		!slices.Equal(coverage.Missing, []string{"2026-11-23"}) {
		t.Fatalf("first sync = %+v, stored = %d, error = %v", coverage, stored, err)
	}

	raw, err := os.ReadFile(filepath.Join(cache, "USD-EUR", "2026-11-20_2026-11-24.xml"))
	if err != nil || string(raw) != transport.bodies[0] {
		t.Fatalf("raw cache differs from upstream response, error = %v", err)
	}

	coverage, stored, err = Sync(ctx, client, path, cache, config)
	if err != nil || stored != 1 || coverage.Stored != 3 || len(coverage.Missing) != 0 {
		t.Fatalf("second sync = %+v, stored = %d, error = %v", coverage, stored, err)
	}

	coverage, stored, err = Sync(ctx, client, path, cache, config)
	if err != nil || stored != 0 || coverage.Stored != 3 ||
		!slices.Equal(transport.requests, []dateRange{{"2026-11-20", "2026-11-24"}, {"2026-11-23", "2026-11-23"}}) {
		t.Fatalf("completed sync = %+v, stored = %d, requests = %v, error = %v", coverage, stored, transport.requests, err)
	}

	restored := filepath.Join(root, "restored.db")
	initializeDB(t, restored)

	coverage, stored, err = Sync(ctx, client, restored, cache, config)
	if err != nil || stored != 3 || len(coverage.Missing) != 0 || len(transport.requests) != 2 {
		t.Fatalf("cache recovery = %+v, stored = %d, requests = %v, error = %v", coverage, stored, transport.requests, err)
	}

	replay := config
	replay.StartPeriod, replay.EndPeriod = "", ""

	reprocessed := filepath.Join(root, "reprocessed.db")
	initializeDB(t, reprocessed)

	if count, err := Reprocess(ctx, reprocessed, cache, replay); err != nil || count != 3 {
		t.Fatalf("reprocess stored = %d, error = %v", count, err)
	}

	coverage, err = Status(ctx, reprocessed, config)
	if err != nil || coverage.Stored != 3 || len(coverage.Missing) != 0 {
		t.Fatalf("reprocessed coverage = %+v, error = %v", coverage, err)
	}
}

func TestSyncRejectsInvalidBatchWithoutStoringRates(t *testing.T) {
	path := filepath.Join(t.TempDir(), "forex.db")
	config := ecb.Config{
		Currency: "USD", CurrencyDenom: "EUR", StartPeriod: "2026-11-23", EndPeriod: "2026-11-24",
	}
	client := &http.Client{Transport: &fixtureTransport{responses: []string{
		`<Obs><ObsDimension value="2026-11-23"/><ObsValue value="1.1"/></Obs>
		 <Obs><ObsDimension value="2026-11-23"/><ObsValue value="1.2"/></Obs>`,
	}}}

	initializeDB(t, path)

	cache := filepath.Join(filepath.Dir(path), "cache")
	if _, _, err := Sync(t.Context(), client, path, cache, config); err == nil {
		t.Fatal("expected duplicate observation to fail")
	}

	if coverage, err := Status(t.Context(), path, config); err != nil || coverage.Stored != 0 {
		t.Fatalf("invalid response stored observations: %+v, error = %v", coverage, err)
	}

	if _, err := os.Stat(filepath.Join(cache, "USD-EUR", "2026-11-23_2026-11-24.xml")); !os.IsNotExist(err) {
		t.Fatalf("invalid response should leave no retained XML, got %v", err)
	}
}

func TestRetainedXMLSurvivesDatabaseWriteFailure(t *testing.T) {
	root := t.TempDir()
	cache := filepath.Join(root, "cache")
	config := ecb.Config{
		Currency: "USD", CurrencyDenom: "EUR", StartPeriod: "2026-11-23", EndPeriod: "2026-11-23",
	}

	directory, lock, err := lockCache(cache, config)
	if err != nil {
		t.Fatal(err)
	}

	client := &http.Client{Transport: &fixtureTransport{responses: []string{
		`<Obs><ObsDimension value="2026-11-23"/><ObsValue value="1.1"/></Obs>`,
	}}}

	path := filepath.Join(root, "forex.db")
	initializeDB(t, path)

	db, err := store.OpenReadOnly(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	_, saveErr := fetchAndStore(t.Context(), client, db, directory, config)
	if err := lock.Close(); err != nil {
		t.Fatal(err)
	}

	if saveErr == nil {
		t.Fatal("expected SQLite to reject a write on the read-only connection")
	}

	if count, err := Reprocess(t.Context(), path, cache, config); err != nil || count != 1 {
		t.Fatalf("reprocess after failed write = %d, error = %v", count, err)
	}
}

func TestDefaultTargetDateUsesFrankfurtCutoff(t *testing.T) {
	for _, test := range []struct {
		now  time.Time
		want string
	}{
		{time.Date(2026, time.July, 13, 13, 59, 0, 0, time.UTC), "2026-07-10"},
		{time.Date(2026, time.July, 13, 14, 0, 0, 0, time.UTC), "2026-07-13"},
		{time.Date(2026, time.November, 23, 14, 59, 0, 0, time.UTC), "2026-11-20"},
		{time.Date(2026, time.November, 23, 15, 0, 0, 0, time.UTC), "2026-11-23"},
		{time.Date(2025, time.January, 1, 15, 0, 0, 0, time.UTC), "2024-12-31"},
		{time.Date(2025, time.April, 22, 13, 59, 0, 0, time.UTC), "2025-04-17"},
	} {
		if got := DefaultTargetDate(test.now).Format(time.DateOnly); got != test.want {
			t.Errorf("target at %s = %s, want %s", test.now, got, test.want)
		}
	}
}

func TestStatusSkipsTARGETClosures(t *testing.T) {
	root := t.TempDir()
	config := ecb.Config{
		Currency: "USD", CurrencyDenom: "EUR", StartPeriod: "2025-04-17", EndPeriod: "2025-04-22",
	}

	path := filepath.Join(root, "forex.db")
	initializeDB(t, path)

	coverage, err := Status(t.Context(), path, config)
	if err != nil || !slices.Equal(coverage.Missing, []string{"2025-04-17", "2025-04-22"}) {
		t.Fatalf("coverage = %+v, error = %v", coverage, err)
	}

	if gaps := missingRanges(coverage); !slices.Equal(gaps, []dateRange{{"2025-04-17", "2025-04-22"}}) {
		t.Fatalf("expected one request covering both publication dates, got %v", gaps)
	}
}

func TestMissingRangesBoundHistoricalRequests(t *testing.T) {
	config := ecb.Config{
		Currency: "USD", CurrencyDenom: "EUR", StartPeriod: "2020-01-02", EndPeriod: "2022-01-06",
	}
	path := filepath.Join(t.TempDir(), "forex.db")

	initializeDB(t, path)

	coverage, err := Status(t.Context(), path, config)
	if err != nil {
		t.Fatal(err)
	}

	want := []dateRange{
		{from: "2020-01-02", through: "2020-12-31"},
		{from: "2021-01-04", through: "2022-01-03"},
		{from: "2022-01-04", through: "2022-01-06"},
	}
	if got := missingRanges(coverage); !slices.Equal(got, want) {
		t.Fatalf("requests = %v, want %v", got, want)
	}
}

func TestHistoricalTARGETClosures(t *testing.T) {
	for _, test := range []struct {
		date string
		open bool
	}{
		{date: "1999-04-02", open: true},
		{date: "1999-12-31", open: false},
		{date: "2000-04-21", open: false},
		{date: "2001-12-31", open: false},
		{date: "2002-12-31", open: true},
	} {
		date, err := time.Parse(time.DateOnly, test.date)
		if err != nil {
			t.Fatal(err)
		}

		if got := publicationDay(date); got != test.open {
			t.Errorf("publicationDay(%s) = %v, want %v", test.date, got, test.open)
		}
	}
}

func TestSyncLeavesGapOnEmptyResponse(t *testing.T) {
	root := t.TempDir()
	config := ecb.Config{
		Currency: "USD", CurrencyDenom: "EUR", StartPeriod: "2025-04-22", EndPeriod: "2025-04-22",
	}
	client := &http.Client{Transport: &fixtureTransport{responses: []string{""}}}

	path := filepath.Join(root, "forex.db")
	initializeDB(t, path)

	coverage, stored, err := Sync(t.Context(), client, path, filepath.Join(root, "cache"), config)
	if err != nil || stored != 0 || !slices.Equal(coverage.Missing, []string{"2025-04-22"}) {
		t.Fatalf("coverage = %+v, stored = %d, error = %v", coverage, stored, err)
	}
}

func TestForexRequiresSetupBeforeReadingOrSyncing(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "missing.db")
	cache := filepath.Join(root, "cache")
	config := ecb.Config{
		Currency: "USD", CurrencyDenom: "EUR", StartPeriod: "2025-04-22", EndPeriod: "2025-04-22",
	}
	transport := &fixtureTransport{}
	client := &http.Client{Transport: transport}

	_, statusErr := Status(t.Context(), path, config)
	_, _, syncErr := Sync(t.Context(), client, path, cache, config)

	_, replayErr := Reprocess(t.Context(), path, cache, config)
	for _, err := range []error{statusErr, syncErr, replayErr} {
		if err == nil || !strings.Contains(err.Error(), "chop setup --forex --database") ||
			!strings.Contains(err.Error(), path) {
			t.Fatalf("missing database error = %v", err)
		}
	}

	if len(transport.requests) != 0 {
		t.Fatalf("sync made requests before setup: %v", transport.requests)
	}

	for _, target := range []string{path, cache} {
		if _, err := os.Stat(target); !os.IsNotExist(err) {
			t.Fatalf("%s should be absent, got %v", target, err)
		}
	}
}

func initializeDB(t *testing.T, path string) {
	t.Helper()

	if err := Setup(t.Context(), path); err != nil {
		t.Fatal(err)
	}
}

type fixtureTransport struct {
	responses []string
	requests  []dateRange
	bodies    []string
}

func (fixture *fixtureTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	query := request.URL.Query()

	fixture.requests = append(fixture.requests, dateRange{from: query.Get("startPeriod"), through: query.Get("endPeriod")})
	if len(fixture.responses) == 0 {
		return nil, context.Canceled
	}

	body := fixture.responses[0]
	if body != "" {
		body = `<GenericData><DataSet><Series><SeriesKey>
	<Value id="FREQ" value="D"/><Value id="CURRENCY" value="USD"/><Value id="CURRENCY_DENOM" value="EUR"/>
	<Value id="EXR_TYPE" value="SP00"/><Value id="EXR_SUFFIX" value="A"/>
	</SeriesKey>` + body + `</Series></DataSet></GenericData>`
	}

	fixture.responses = fixture.responses[1:]
	fixture.bodies = append(fixture.bodies, body)

	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
}
