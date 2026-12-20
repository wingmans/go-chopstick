package edgar

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/ingest/edgar/polling"
	"wingmans/chopstick/internal/ingest/edgar/polling/store"
)

const dailyHeader = "EDGAR master index\r\nCIK|Company Name|Form Type|Date Filed|File Name\r\n-----\r\n"

type indexFixtures map[string]string

func (fixtures indexFixtures) RoundTrip(req *http.Request) (*http.Response, error) {
	body, ok := fixtures[req.URL.Path]
	if !ok || req.Header.Get("User-Agent") != "index tests" {
		return nil, errors.New("unexpected request " + req.URL.Path)
	}

	delete(fixtures, req.URL.Path)

	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
}

func testIndexSchedule(t *testing.T, fixtures indexFixtures) indexSchedule {
	t.Helper()
	root := t.TempDir()

	db, err := store.Initialize(t.Context(), filepath.Join(root, "polling.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	return indexSchedule{
		client:   &http.Client{Transport: fixtures},
		store:    db,
		logger:   slog.New(slog.DiscardHandler),
		dailyDir: filepath.Join(root, "daily"),
		config: sec.Config{
			Directory:    filepath.Join(root, "quarterly"),
			ZipDirectory: filepath.Join(root, "zips"),
			MasterPath:   filepath.Join(root, "master.tsv"),
			UserAgent:    "index tests", SinceYear: 2026,
		},
	}
}

func quarterlyZip(t *testing.T, rows string) string {
	t.Helper()

	var raw bytes.Buffer

	writer := zip.NewWriter(&raw)

	file, err := writer.Create("master.idx")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := io.WriteString(file, strings.Repeat("header\n", 11)+rows); err != nil {
		t.Fatal(err)
	}

	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	return raw.String()
}

func readReport(t *testing.T, schedule indexSchedule, name string, result any) {
	t.Helper()

	raw, err := os.ReadFile(filepath.Join(schedule.dailyDir, name))
	if err != nil {
		t.Fatal(err)
	}

	if err := json.Unmarshal(raw, result); err != nil {
		t.Fatal(err)
	}
}

func TestIndexWindow(t *testing.T) {
	eastern, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	// Spring DST transition. Both runs must respect 06:00 local time.
	for _, test := range []struct {
		hour          int
		through, next string
	}{
		{5, "2026-03-06", "2026-03-08T06:00:00-04:00"},
		{6, "2026-03-07", "2026-03-09T06:00:00-04:00"},
	} {
		through, next := indexWindow(time.Date(2026, 3, 8, test.hour, 0, 0, 0, eastern))
		if through.Format(time.DateOnly) != test.through || next.Format(time.RFC3339) != test.next {
			t.Fatalf("hour %d: through %s, next %s", test.hour, through, next)
		}
	}
}

func TestDailyIndexCatchUp(t *testing.T) {
	const (
		dir     = "/Archives/edgar/daily-index/2026/QTR1/"
		quarter = "/Archives/edgar/full-index/2026/QTR1/master.zip"
		listing = `{"directory":{"item":[{"name":"master.20260110.idx"},{"name":"form.20260115.idx"},
			{"name":"master.20260116.idx"},{"name":"master.20260108.idx"},{"name":"master.20260115.idx"},
			{"name":"master.20260119.idx"}]}}`
		rows = "9|A|4|20260116|edgar/data/9/0000000009-26-000001.txt\r\n" +
			"9|A|8-K|20260116|edgar/data/9/0000000009-26-000002.txt\r\n" +
			"9|A|OTHER|20260116|edgar/data/9/0000000009-26-000003.txt\r\n" +
			"2|B|OTHER|20260116|edgar/data/2/0000000009-26-000003.txt\r\n" +
			"2|B|13F-HR/A|20260108|edgar/data/2/0000000009-26-000004.txt"
		earlier = "2|B|SCHEDULE 13G|2026-01-15|edgar/data/2/0000000009-26-000005.txt"
	)

	fixtures := indexFixtures{
		dir + "index.json": listing, dir + "master.20260116.idx": dailyHeader + rows,
		dir + "master.20260115.idx": dailyHeader + "invalid",
	}
	s := testIndexSchedule(t, fixtures)
	ctx := t.Context()

	_, err := polling.RecordDiscoveries(ctx, s.store, []events.Event{
		{AccessionNumber: "0000000009-26-000001", CIK: "9", FilingDate: "2026-01-17", FormType: "4", SourceFeed: "ATOM"},
		{AccessionNumber: "0000000009-26-000002", CIK: "9", FilingDate: "2026-01-16", FormType: "8-K", SourceFeed: "BATCH"},
	})
	if err != nil {
		t.Fatal(err)
	}

	friday := time.Date(2026, 1, 16, 0, 0, 0, 0, time.UTC)
	if err := s.sync(ctx, friday); err == nil {
		t.Fatal("expected failed publication")
	}

	var state indexProgress
	readReport(t, s, "state.json", &state)

	if !state.Through.IsZero() || state.Start.Day() != 10 {
		t.Fatalf("unexpected initial progress %+v", state)
	}

	var report map[string]dayCoverage
	readReport(t, s, "2026-01-16.json", &report)

	if report["2026-01-16"] != (dayCoverage{
		All:       coverageCounts{Indexed: 3, Atom: 1, KnownBatch: 1, New: 1},
		Ownership: coverageCounts{Indexed: 1, Atom: 1},
	}) || report["2026-01-08"].Ownership != (coverageCounts{Indexed: 1, New: 1}) {
		t.Fatalf("coverage %+v", report)
	}

	atom, err := s.store.GetFiling(ctx, "0000000009-26-000001")
	if err != nil || atom.FilingDate != "2026-01-16" || atom.SourceFeed != "ATOM" {
		t.Fatalf("expected index filing date and original source, got %+v, %v", atom, err)
	}

	got, err := s.store.GetFiling(ctx, "0000000009-26-000003")
	if err != nil || got.CIK != "0000000002" {
		t.Fatalf("multi-filer submission %+v, %v", got, err)
	}

	// Restart the next morning. The successful publication is never fetched
	// again. An unavailable weekly archive must not reset daily progress.
	fixtures[dir+"index.json"] = listing
	fixtures[dir+"master.20260115.idx"] = dailyHeader + earlier
	fixtures[dir+"master.20260110.idx"] = dailyHeader + strings.ReplaceAll(earlier, "000005", "000006")

	saturday := friday.AddDate(0, 0, 1)
	if err := s.sync(ctx, saturday); err == nil || !strings.Contains(err.Error(), "master.zip") {
		t.Fatalf("expected weekly failure, got %v", err)
	}

	readReport(t, s, "state.json", &state)

	if !state.Through.Equal(saturday) || !state.WeeklyThrough.IsZero() {
		t.Fatalf("progress %+v", state)
	}

	fixtures[quarter] = quarterlyZip(t, rows+"\n"+earlier)

	for range 2 {
		if err := s.sync(ctx, saturday); err != nil {
			t.Fatal(err)
		}
	}

	stats, err := s.store.Stats(ctx)
	if err != nil || stats.Accessions != 6 || stats.OutboxPending != 6 || len(fixtures) != 0 {
		t.Fatalf("unexpected catch-up %+v, %v, requests left %d", stats, err, len(fixtures))
	}
}

func TestWeeklyIndexReconciliation(t *testing.T) {
	const rows = "9|A|4|2026-01-15|edgar/data/9/0000000009-26-000001.txt\n" +
		"2|B|4|2026-01-15|edgar/data/2/0000000009-26-000001.txt\n" +
		"2|B|13F-HR|2026-01-16|edgar/data/2/0000000009-26-000003.txt\n" +
		"2|B|13F-HR|2026-01-01|edgar/data/2/0000000009-26-000004.txt"

	fixtures := indexFixtures{
		"/Archives/edgar/daily-index/2026/QTR1/index.json": `{"directory":{"item":[]}}`,
		"/Archives/edgar/full-index/2026/QTR1/master.zip":  quarterlyZip(t, rows),
	}
	s := testIndexSchedule(t, fixtures)
	ctx := t.Context()

	_, err := polling.RecordDiscoveries(ctx, s.store, []events.Event{
		{AccessionNumber: "0000000009-26-000001", CIK: "9", FilingDate: "2026-01-15", FormType: "5", SourceFeed: "ATOM"},
		{AccessionNumber: "0000000009-26-000002", CIK: "9", FilingDate: "2026-01-16", FormType: "4", SourceFeed: "ATOM"},
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := s.sync(ctx, time.Date(2026, 1, 18, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}

	var report weeklyReport
	readReport(t, s, "weekly-2026-01-16.json", &report)

	if !slices.Equal(report.Added, []string{"0000000009-26-000003"}) ||
		!slices.Equal(report.Missing, []string{"0000000009-26-000002"}) ||
		!slices.Equal(report.Changed, []string{"0000000009-26-000001"}) {
		t.Fatalf("unexpected weekly report %+v", report)
	}

	stats, err := s.store.Stats(ctx)
	if err != nil || stats.Accessions != 3 || stats.OutboxPending != 3 {
		t.Fatalf("unexpected catalog %+v, %v", stats, err)
	}

	raw, err := os.ReadFile(s.config.MasterPath)
	if err != nil || string(raw) != rows+"\n" {
		t.Fatalf("master %s, %v", raw, err)
	}
}

func TestIndexRolloverAndLatePublication(t *testing.T) {
	const (
		first  = "/Archives/edgar/daily-index/2026/QTR1/"
		second = "/Archives/edgar/daily-index/2026/QTR2/"
		left   = "2|B|4|20260331|edgar/data/2/0000000009-26-000111.txt"
		right  = "2|B|13F-NT|20260402|edgar/data/2/0000000009-26-000222.txt"
		empty  = `{"directory":{"item":[]}}`
	)

	fixtures := indexFixtures{
		first + "index.json":                              empty,
		second + "index.json":                             `{"directory":{"item":[{"name":"master.20260402.idx"}]}}`,
		second + "master.20260402.idx":                    dailyHeader + right,
		"/Archives/edgar/full-index/2026/QTR1/master.zip": quarterlyZip(t, left),
		"/Archives/edgar/full-index/2026/QTR2/master.zip": quarterlyZip(t, right),
	}
	s := testIndexSchedule(t, fixtures)
	ctx := t.Context()

	friday := time.Date(2026, 4, 3, 0, 0, 0, 0, time.UTC)
	if err := s.sync(ctx, friday); err != nil {
		t.Fatal(err)
	}

	var weekly weeklyReport
	readReport(t, s, "weekly-2026-04-03.json", &weekly)

	if !slices.Equal(weekly.Added, []string{"0000000009-26-000111"}) {
		t.Fatalf("unexpected weekly report %+v", weekly)
	}

	// A late directory entry for last quarter should still be picked up.
	fixtures[first+"index.json"] = `{"directory":{"item":[{"name":"master.20260331.idx"}]}}`
	fixtures[first+"master.20260331.idx"] = dailyHeader + left
	fixtures[second+"index.json"] = empty

	if err := s.sync(ctx, friday.AddDate(0, 0, 1)); err != nil {
		t.Fatal(err)
	}

	var counts map[string]dayCoverage
	readReport(t, s, "2026-03-31.json", &counts)

	if counts["2026-03-31"].Ownership.KnownBatch != 1 {
		t.Fatalf("late filing %+v", counts)
	}

	raw, err := os.ReadFile(filepath.Join(s.dailyDir, "master.20260331.idx"))
	if err != nil || string(raw) != dailyHeader+left {
		t.Fatalf("original index %q, %v", raw, err)
	}

	stats, err := s.store.Stats(ctx)
	if err != nil || stats.OutboxPending != 2 || len(fixtures) != 0 {
		t.Fatalf("unexpected outbox %+v, %v", stats, err)
	}
}

func TestIndexFallbackAndInvalidRefresh(t *testing.T) {
	const (
		dir     = "/Archives/edgar/daily-index/2026/QTR1/"
		quarter = "/Archives/edgar/full-index/2026/QTR1/master.zip"
		row     = "2|B|4|2026-01-16|edgar/data/2/0000000009-26-000001.txt"
		listing = `{"directory":{"item":[{"name":"master.20260116.idx"}]}}`
	)

	fixtures := indexFixtures{dir + "index.json": listing, quarter: quarterlyZip(t, row)}
	s := testIndexSchedule(t, fixtures)
	ctx := t.Context()

	friday := time.Date(2026, 1, 16, 0, 0, 0, 0, time.UTC)
	if err := s.sync(ctx, friday); err == nil || !strings.Contains(err.Error(), "master.20260116.idx") {
		t.Fatalf("expected daily failure, got %v", err)
	}

	var state indexProgress
	readReport(t, s, "state.json", &state)

	if !state.Through.IsZero() || !state.WeeklyThrough.Equal(friday) {
		t.Fatalf("unexpected checkpoints %+v", state)
	}

	fixtures[dir+"index.json"] = listing
	fixtures[dir+"master.20260116.idx"] = dailyHeader + row

	fixtures[quarter] = quarterlyZip(t, row+"\nbad row")
	if err := s.sync(ctx, friday.AddDate(0, 0, 7)); err == nil || !strings.Contains(err.Error(), "invalid master.idx") {
		t.Fatalf("expected malformed archive, got %v", err)
	}

	for _, path := range []string{s.config.MasterPath, filepath.Join(s.config.Directory, "2026-QTR1.tsv")} {
		raw, err := os.ReadFile(path)
		if err != nil || string(raw) != row+"\n" {
			t.Fatalf("previous index lost %s, %v", path, err)
		}
	}

	var report map[string]dayCoverage
	readReport(t, s, "2026-01-16.json", &report)

	if report["2026-01-16"].All != (coverageCounts{Indexed: 1, KnownBatch: 1}) {
		t.Fatalf("unexpected coverage %+v", report)
	}
}
