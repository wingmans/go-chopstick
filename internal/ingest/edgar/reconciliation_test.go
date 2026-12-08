package edgar

import (
	"testing"
	"time"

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
		{name: "outside form 4", record: record("1", "4/A"), want: false},
		{name: "member schedule 13d", record: record("320193", "SCHEDULE 13D/A"), want: true},
		{name: "member schedule 13g", record: record("320193", "SCHEDULE 13G"), want: true},
		{name: "legacy schedule", record: record("320193", "SC 13G"), want: false},
		{name: "deferred form 3", record: record("320193", "3"), want: false},
		{name: "deferred form 5", record: record("320193", "5"), want: false},
		{name: "deferred institutional", record: record("320193", "13F-HR"), want: false},
		{name: "on demand", record: record("320193", "S-1"), want: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			if got := shouldDiscover(test.record, filter); got != test.want {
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
