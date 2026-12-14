package calendar

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"wingmans/chopstick/internal/edgar/parser"
)

func TestCalendarExtractsDatedResultsAndDatelinedCall(t *testing.T) {
	path := filepath.Join("..", "..", "..", "golden", "formtypes", "sample_8-K.txt")

	filing, err := NewExtractor().Extract(t.Context(), path, Company{CIK: "0000789019", Name: "Microsoft"}, nil)
	if err != nil {
		t.Fatal(err)
	}

	for _, kind := range []string{EarningsRelease, EarningsCall} {
		if !slices.ContainsFunc(filing.Observations, func(obs Observation) bool {
			return obs.Kind == kind && obs.Date == "2026-04-29" && (kind != EarningsCall || obs.Time == "14:30")
		}) {
			t.Fatalf("missing dated %s in %+v", kind, filing.Observations)
		}
	}
}

func TestCalendarEventRules(t *testing.T) {
	filer := Company{CIK: "0000000123", Name: "Example Company"}

	for _, test := range []struct{ kind, stage, date, form, text string }{
		{EarningsRelease, "release", "2026-08-03", "8-K", "On August 3, 2026, the company reported financial results for the quarter ended June 30, 2026."},
		{EarningsCall, "call", "2026-08-03", "6-K", "The earnings conference call is scheduled for August 3, 2026 at 5:00 p.m. Eastern Time."},
		{
			ShareholderMeeting, "meeting", "2026-05-28", "DEF 14A",
			"The annual meeting of stockholders will be held on May 28, 2026 at 9:00 a.m. Pacific Time.",
		},
		{
			CashDividend, "payment", "2026-10-31", "8-K",
			"The company declared a cash dividend of USD 0.40 per share, payable October 31, 2026 to shareholders of record on October 12, 2026.",
		},
		{
			IPO, "first_trading", "2026-09-10", "424B4",
			"After pricing its initial public offering, the company expects its shares to begin trading on September 10, 2026.",
		},
		{Spinoff, "distribution", "2026-09-10", "10-12B", "The spin-off distribution date is September 10, 2026."},
		{StockSplit, "effective", "2026-07-21", "8-K", "The 2-for-1 stock split will become effective on July 21, 2026."},
		{Merger, "closing", "2026-08-15", "8-K", "The company completed the merger pursuant to the merger agreement on August 15, 2026."},
	} {
		t.Run(test.kind, func(t *testing.T) {
			blocks, err := documentBlocks(strings.NewReader("<p>" + test.text + "</p>"))
			if err != nil {
				t.Fatal(err)
			}

			observations := NewExtractor().extractDocument(test.form, parser.SubmissionDocument{Filename: "example.htm", Sequence: "1"}, blocks, filer, nil)
			if !slices.ContainsFunc(observations, func(obs Observation) bool {
				return obs.Kind == test.kind && obs.Milestone == test.stage && obs.Date == test.date && obs.Evidence != ""
			}) {
				t.Fatalf("missing %s %s on %s: %+v", test.kind, test.stage, test.date, observations)
			}

			for _, observation := range observations {
				if test.kind == EarningsRelease && observation.Date == "2026-06-30" {
					t.Fatal("used fiscal period as release date")
				}

				if test.kind == EarningsCall && observation.Kind == EarningsCall &&
					(observation.Time != "17:00" || observation.Zone != "Eastern Time") {
					t.Fatalf("lost call time or zone: %+v", observation)
				}
			}
		})
	}
}

func TestCalendarTradingVenuesAndResale(t *testing.T) {
	filer := Company{CIK: "0002071668", Name: "Magnum Ice Cream Co N.V."}
	doc := parser.SubmissionDocument{Filename: "admission.htm", Sequence: "1"}

	blocks, err := documentBlocks(strings.NewReader(`<p>Initial admission to the Official List</p>
<table><tr><td>Admission to trading on Euronext Amsterdam</td><td>9:00 a.m. (Amsterdam time) on Monday 8 December 2025</td></tr>
<tr><td>Admission to trading on the London Stock Exchange</td><td>8:00 a.m. (London time) on Monday 8 December 2025</td></tr>
<tr><td>Admission to trading on the New York Stock Exchange</td><td>9:30 a.m. (New York time) on Monday 8 December 2025</td></tr></table>`))
	if err != nil {
		t.Fatal(err)
	}

	observations := NewExtractor().extractDocument("6-K", doc, blocks, filer, nil)
	for exchange, clock := range map[string]string{"Euronext Amsterdam": "09:00", "London Stock Exchange": "08:00", "NYSE": "09:30"} {
		if !slices.ContainsFunc(observations, func(obs Observation) bool {
			return obs.Kind == Spinoff && obs.Date == "2025-12-08" && obs.Exchange == exchange && obs.Time == clock
		}) {
			t.Fatalf("missing trading milestone for %s: %+v", exchange, observations)
		}
	}

	resale := NewExtractor().extractDocument("424B4", doc, []string{
		"This prospectus registers ordinary shares for resale by selling securityholders.",
		"The issuer's initial public offering is discussed as a historical example.",
	}, filer, nil)
	if slices.ContainsFunc(resale, func(obs Observation) bool { return obs.Kind == IPO }) {
		t.Fatalf("resale yielded IPO claims: %+v", resale)
	}
}

func TestRoutineCalendarMilestones(t *testing.T) {
	type milestone struct{ kind, stage, date, status, time, zone string }

	for _, tc := range []struct {
		name, form string
		blocks     []string
		want       []milestone
	}{
		{
			name: "Chevron earnings exhibit", form: "8-K",
			blocks: []string{
				"FOR RELEASE AT 5:15 AM CT EXHIBIT 99.1",
				"OCTOBER 30, 2026",
				"Chevron Reports Third Quarter 2026 Results",
				"Chevron’s discussion of third quarter 2026 earnings with security analysts will take place on Friday, " +
					"October 30, 2026, at 10:00 a.m. CT.",
			},
			want: []milestone{
				{EarningsRelease, "release", "2026-10-30", "occurred", "05:15", "CT"},
				{EarningsCall, "call", "2026-10-30", "scheduled", "10:00", "CT"},
			},
		},
		{
			name: "Bank of America plan expiry", form: "8-K",
			blocks: []string{"The Plan term is extended through April 21, 2035 (i.e., 10 years after the date of the annual meeting)."},
			want:   []milestone{{ShareholderMeeting, "disclosure", "", "review", "", ""}},
		},
		{
			name: "Linde proxy", form: "DEF 14A",
			blocks: []string{
				"Vote at the Annual General Meeting of Shareholders of Linde plc to be held at The Corinthia Hotel, " +
					"Whitehall Place, Westminster, London, SW1A2BD, United Kingdom on July 28, 2026 at 1:00 P.M., " +
					"local time, or any adjournment or postponement thereof.",
				"ANNUAL GENERAL MEETING OF SHAREHOLDERS - JULY 28, 2026 AT 1:00 P.M., LOCAL TIME. " +
					"Bring evidence of your ownership as of the April 28, 2026, record date.",
			},
			want: []milestone{
				{ShareholderMeeting, "meeting", "2026-07-28", "scheduled", "13:00", ""},
				{ShareholderMeeting, "record", "2026-04-28", "scheduled", "", ""},
			},
		},
		{
			name: "Linde confirmation", form: "8-K",
			blocks: []string{"The Linde plc Annual General Meeting of Shareholders was held on July 28, 2026."},
			want:   []milestone{{ShareholderMeeting, "meeting", "2026-07-28", "occurred", "", ""}},
		},
		{
			name: "Honeywell proxy notice", form: "DEF 14A",
			blocks: []string{"ANNUAL MEETING OF SHAREOWNERS TIME AND DATE May 22, 2026, 10:30 a.m. EDT"},
			want:   []milestone{{ShareholderMeeting, "meeting", "2026-05-22", "scheduled", "10:30", "EDT"}},
		},
		{
			name: "Costco confirmation", form: "8-K",
			blocks: []string{"On January 15, 2026, Costco Wholesale Corporation held its Annual Meeting of Shareholders."},
			want:   []milestone{{ShareholderMeeting, "meeting", "2026-01-15", "occurred", "", ""}},
		},
		{
			name: "time before meeting date", form: "DEF 14A",
			blocks: []string{"Our Annual Meeting will be held at 10:30 a.m. EDT on May 22, 2026."},
			want:   []milestone{{ShareholderMeeting, "meeting", "2026-05-22", "scheduled", "10:30", "EDT"}},
		},
		{
			name: "explicit meeting postponement", form: "8-K",
			blocks: []string{"Our Annual Meeting has been postponed until May 22, 2026."},
			want:   []milestone{{ShareholderMeeting, "meeting", "2026-05-22", "scheduled", "", ""}},
		},
		{
			name: "undated earnings preview", form: "8-K",
			blocks: []string{"April 1, 2026 - The company will report quarterly results later this month."},
			want:   []milestone{{EarningsRelease, "disclosure", "", "review", "", ""}},
		},
		{
			name: "Bank of America dividend", form: "10-Q",
			blocks: []string{
				"On October 21, 2026, the Corporation’s Board of Directors declared a quarterly common stock dividend " +
					"of $0.32 per share, payable on December 24, 2026 to shareholders of record as of December 4, 2026.",
				"The previous cash dividend was paid on September 25, 2026.",
			},
			want: []milestone{
				{CashDividend, "declaration", "2026-10-21", "occurred", "", ""},
				{CashDividend, "payment", "2026-12-24", "scheduled", "", ""},
				{CashDividend, "record", "2026-12-04", "scheduled", "", ""},
				{CashDividend, "payment", "2026-09-25", "occurred", "", ""},
			},
		},
		{
			name: "generic 8-K language", form: "8-K",
			blocks: []string{"Actual results may differ from anticipated earnings due to the factors described below."},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			filer := Company{CIK: "0000000123", Name: "Example Company"}
			doc := parser.SubmissionDocument{Filename: "example.htm", Sequence: "1"}
			got := []milestone{}

			for _, obs := range NewExtractor().extractDocument(tc.form, doc, tc.blocks, filer, nil) {
				entry := milestone{obs.Kind, obs.Milestone, obs.Date, obs.Status, obs.Time, obs.Zone}
				if !slices.Contains(got, entry) {
					got = append(got, entry)
				}
			}

			for _, want := range tc.want {
				if !slices.Contains(got, want) {
					t.Errorf("missing %+v in %+v", want, got)
				}
			}

			if len(got) != len(tc.want) {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}
