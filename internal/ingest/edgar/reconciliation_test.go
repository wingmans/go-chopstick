package edgar

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/edgar/ownership"
	"wingmans/chopstick/internal/edgar/sec"
)

func TestDiscoveryScopeSeparatesFinancialAndOwnershipForms(t *testing.T) {
	t.Parallel()

	filter := sec.IndexFilter{
		CIKs: []string{"0000320193"},
		FormTypes: []string{
			"10-K", "10-K/A", "10-Q", "10-Q/A", "8-K", "8-K/A",
		},
	}
	record := func(cik, form string) sec.EdgarIndex {
		return sec.EdgarIndex{
			CIK: cik, FormType: form,
			DateFiled: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		}
	}

	tests := []struct {
		name   string
		record sec.EdgarIndex
		want   bool
	}{
		{name: "financial member", record: record("320193", "10-K/A"), want: true},
		{name: "financial outside set", record: record("1", "10-K"), want: false},
		{name: "member form 4", record: record("320193", "4/A"), want: true},
		{name: "outside form 4", record: record("1", "4/A"), want: true},
		{name: "member schedule 13d", record: record("320193", "SCHEDULE 13D/A"), want: true},
		{name: "member schedule 13g", record: record("320193", "SCHEDULE 13G"), want: true},
		{name: "legacy schedule", record: record("320193", "SC 13G"), want: false},
		{name: "on demand", record: record("320193", "S-1"), want: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			today := test.record.DateFiled
			if got := shouldDiscover(test.record, filter, today, today); got != test.want {
				t.Fatalf("shouldDiscover() = %t, want %t", got, test.want)
			}
		})
	}
}

func TestNewsSeedUsesRecentFilingDates(t *testing.T) {
	t.Parallel()

	through := time.Date(2027, time.January, 15, 0, 0, 0, 0, time.UTC)
	from := through.AddDate(0, 0, 1-newsSeedDays)

	for _, test := range []struct {
		form, date string
		want       bool
	}{
		{"S-1", "2026-10-17", false},
		{"S-1", "2026-10-18", true},
		{"F-1/A", "2027-01-15", true},
		{"10-12B/A", "2027-01-15", true},
		{"10-12B", "2027-01-16", false},
		{"424B4", "2027-01-15", false},
		{"8-K", "2027-01-15", false},
	} {
		date, err := time.Parse(time.DateOnly, test.date)
		if err != nil {
			t.Fatal(err)
		}

		record := sec.EdgarIndex{FormType: test.form, DateFiled: date, CIK: "999"}
		if got := matchesNewsSeed(record, from, through); got != test.want {
			t.Errorf("include %s filed %s = %t, want %t", test.form, test.date, got, test.want)
		}
	}
}

func TestOwnershipHistoryRequiresDate(t *testing.T) {
	t.Parallel()

	today := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	from := time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)

	for _, form := range ownership.SupportedFormTypes() {
		record := sec.EdgarIndex{FormType: form, DateFiled: from, CIK: "900"}
		if shouldDiscover(record, sec.IndexFilter{}, time.Time{}, today) {
			t.Errorf("queued %s without an ownership date", form)
		}

		if !shouldDiscover(record, sec.IndexFilter{}, from, today) {
			t.Errorf("missed %s on the requested date", form)
		}

		selected, _ := selectionDecision(events.Event{FormType: form, CIK: "900"}, "", nil, nil)
		if !selected {
			t.Errorf("selection rejected %s", form)
		}

		for _, outside := range []time.Time{from.AddDate(0, 0, -1), today.AddDate(0, 0, 1)} {
			record.DateFiled = outside
			if shouldDiscover(record, sec.IndexFilter{}, from, today) {
				t.Errorf("selected %s outside window at %s", form, outside)
			}
		}
	}
}

func TestMarketWideMasterDiscovery(t *testing.T) {
	t.Parallel()
	s := testIndexSchedule(t, nil)
	cfg := DiscoveryConfig{
		MasterPath: s.config.MasterPath, FromYear: 2022, SetName: "test",
		OwnershipFrom: time.Date(2026, 6, 30, 0, 0, 0, 0, time.UTC),
		CIKs:          []string{"0000000001"}, FormTypes: []string{"10-K"},
	}

	rows := []string{
		"9|Manager|13F-HR|2026-06-30|edgar/data/9/0000000009-26-000001.txt",
		"9|Manager|13F-HR/A|2026-10-12|edgar/data/9/0000000009-26-000002.txt",
		"9|Manager|13F-NT|2026-11-15|edgar/data/9/0000000009-26-000003.txt",
		"9|Director|3|2026-12-01|edgar/data/9/0000000009-26-000004.txt",
		"2|Issuer|3|2026-12-01|edgar/data/2/0000000009-26-000004.txt",
		"9|Director|5/A|2026-12-02|edgar/data/9/0000000009-26-000005.txt",
		"9|Owner|SCHEDULE 13G/A|2026-12-02|edgar/data/9/0000000009-26-000006.txt",
		"1|Member|10-K|2022-01-01|edgar/data/1/0000000001-22-000001.txt",
		"1|Member|4|2022-01-01|edgar/data/1/0000000001-22-000002.txt",
		"9|Outside|10-K|2026-12-02|edgar/data/9/0000000009-26-000007.txt",
		"9|Owner|SC 13G|2026-12-02|edgar/data/9/0000000009-26-000008.txt",
		"9|Manager|13F-HR|2026-12-18|edgar/data/9/0000000009-26-000009.txt",
	}
	if err := os.WriteFile(cfg.MasterPath, []byte(strings.Join(rows, "\n")), 0o600); err != nil {
		t.Fatal(err)
	}

	ctx := t.Context()
	today := time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC)
	liveOnly := cfg
	liveOnly.OwnershipFrom = time.Time{}

	if err := discover(ctx, nil, s.store, liveOnly, s.logger, false, today); err != nil {
		t.Fatal(err)
	}

	if stats, err := s.store.Stats(ctx); err != nil || stats.Accessions != 1 {
		t.Fatalf("expected only the financial filing without a date: %+v, %v", stats, err)
	}

	for range 2 {
		if err := discover(ctx, nil, s.store, cfg, s.logger, false, today); err != nil {
			t.Fatal(err)
		}
	}

	stats, err := s.store.Stats(ctx)
	if err != nil || stats.Accessions != 7 || stats.OutboxPending != 7 {
		t.Fatalf("unexpected discovery stats %+v, %v", stats, err)
	}

	if _, err := s.store.GetFiling(ctx, "0000000001-22-000001"); err != nil {
		t.Fatalf("financial history was lost: %v", err)
	}
}

func TestScheduledOwnershipRemainsLive(t *testing.T) {
	const (
		day = "/Archives/edgar/daily-index/2026/QTR1/"
		row = "9|Manager|13F-HR|20260115|edgar/data/9/0000000009-26-000001.txt"
	)

	s := testIndexSchedule(t, indexFixtures{day + "master.20260116.idx": dailyHeader + row})
	ctx := t.Context()
	friday := time.Date(2026, 1, 16, 0, 0, 0, 0, time.UTC)

	if err := writeIndexState(filepath.Join(s.dailyDir, "state.json"), indexProgress{Start: friday.AddDate(0, 0, -6)}); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(s.config.MasterPath, []byte(strings.Replace(row, "20260115", "2026-01-15", 1)+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	// A restart after a long break must use the saved schedule start.
	cfg := DiscoveryConfig{MasterPath: s.config.MasterPath, FromYear: 2026}
	if err := discover(ctx, nil, s.store, cfg, s.logger, false, friday.AddDate(0, 1, 0)); err != nil {
		t.Fatal(err)
	}

	if err := s.importDay(ctx, s.config, friday); err != nil {
		t.Fatal(err)
	}

	rows, err := s.store.PendingOutboxMessages(ctx)
	if err != nil || len(rows) != 1 {
		t.Fatalf("discovery events = %d, %v", len(rows), err)
	}

	var event events.Event
	if err := json.Unmarshal(rows[0].Payload, &event); err != nil {
		t.Fatal(err)
	}

	if event.SourceFeed != "BATCH" || historicalOwnership(event) {
		t.Fatalf("scheduled discovery routed to history: %+v", event)
	}
}

func TestHistoricalOwnership(t *testing.T) {
	for _, test := range []struct {
		source, mode, form string
		history            bool
	}{
		{"BATCH", "automatic", "13F-HR/A", true},
		{"BATCH", "", "SCHEDULE 13D", true},
		{"BATCH", "scheduled", "4", false},
		{"BATCH", "on-demand", "4", false},
		{"BATCH", "automatic", "10-K", false},
		{"ATOM", "automatic", "4", false},
	} {
		event := events.Event{SourceFeed: test.source, SelectionMode: test.mode, FormType: test.form}
		if historicalOwnership(event) != test.history {
			t.Errorf("unexpected route for %+v", event)
		}
	}
}
