package edgar

import (
	"os"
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
			if got := shouldDiscover(test.record, filter, ownership.AutomaticStart(today), today); got != test.want {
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

func TestAutomaticOwnershipWindow(t *testing.T) {
	t.Parallel()

	for _, test := range []struct{ today, start string }{
		{"2026-12-19", "2026-06-30"},
		{"2026-12-31", "2026-06-30"},
		{"2027-01-01", "2026-09-30"},
		{"2027-04-01", "2026-12-31"},
		{"2027-07-01", "2027-03-31"},
	} {
		today, err := time.Parse(time.DateOnly, test.today)
		if err != nil {
			t.Fatal(err)
		}

		from := ownership.AutomaticStart(today)
		if from.Format(time.DateOnly) != test.start {
			t.Fatalf("window on %s starts at %s", test.today, from)
		}

		for _, form := range ownership.SupportedFormTypes() {
			record := sec.EdgarIndex{FormType: form, DateFiled: from, CIK: "900"}
			if !shouldDiscover(record, sec.IndexFilter{}, from, today) {
				t.Errorf("missed %s without a constituent set", form)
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
}

func TestMarketWideMasterDiscovery(t *testing.T) {
	t.Parallel()
	s := testIndexSchedule(t, nil)
	cfg := DiscoveryConfig{
		MasterPath: s.config.MasterPath, FromYear: 2022, SetName: "test",
		CIKs: []string{"0000000001"}, FormTypes: []string{"10-K"},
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
	}
	if err := os.WriteFile(cfg.MasterPath, []byte(strings.Join(rows, "\n")), 0o600); err != nil {
		t.Fatal(err)
	}

	ctx := t.Context()
	for range 2 {
		if err := discover(ctx, nil, s.store, cfg, s.logger, false, time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC)); err != nil {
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
