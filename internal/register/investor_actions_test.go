package register

import (
	"database/sql"
	"testing"
	"wingmans/chopstick/internal/edgar/calendar"
	"wingmans/chopstick/internal/ingest/prices"
)

func TestCalendarActionReview(t *testing.T) {
	const date = "2026-09-30"

	splits := []prices.StockSplit{{
		CIK: "100", Symbol: "ACME", ActionDate: date, Symbols: 1,
		Numerator:   sql.NullFloat64{Float64: 2, Valid: true},
		Denominator: sql.NullFloat64{Float64: 1, Valid: true},
	}}

	for _, tt := range []struct {
		kind, milestone, status, ratio string
		review                         bool
	}{
		{calendar.StockSplit, "record", "occurred", "", false},
		{calendar.StockSplit, "first_trading", "occurred", "2 for 1", false},
		{calendar.StockSplit, "first_trading", "review", "2 for 1", true},
		{calendar.StockSplit, "effective", "occurred", "3 for 1", true},
		{calendar.Merger, "signing", "occurred", "", false},
		{calendar.Merger, "closing", "cancelled", "", false},
		{calendar.Merger, "closing", "occurred", "", true},
		{calendar.Spinoff, "distribution", "postponed", "", false},
		{calendar.Spinoff, "distribution", "scheduled", "", true},
	} {
		actions := InvestorActions("2026-06-30", date, splits, []CalendarEntry{{
			CIK: "100", Kind: tt.kind, Milestone: tt.milestone, Date: date, Status: tt.status,
			Terms:        map[string]string{"ratio": tt.ratio},
			Participants: []calendar.Participant{{CIK: "200"}},
		}})

		if tt.review {
			if len(actions["100"]) != 2 || actions["100"][1].Review == "" || len(actions["200"]) != 1 {
				t.Errorf("missing review for %+v: %+v", tt, actions)
			}
		} else if len(actions["100"]) != 1 || len(actions["200"]) != 0 {
			t.Errorf("duplicate or inactive action for %+v: %+v", tt, actions)
		}
	}
}

func TestInvestorActionWindow(t *testing.T) {
	const previous, period = "2026-06-30", "2026-09-30"

	actions := InvestorActions(previous, period, []prices.StockSplit{
		{CIK: "100", ActionDate: previous}, {CIK: "100", ActionDate: period, Symbols: 2},
	}, []CalendarEntry{
		{CIK: "100", Date: previous, Kind: calendar.Merger, Milestone: "closing"},
		{CIK: "100", Date: "2026-10-01", Kind: calendar.Merger, Milestone: "closing"},
	})
	if got := actions["100"]; len(got) != 1 || got[0].Date != period || got[0].Review == "" {
		t.Fatalf("expected one ambiguous split at quarter end, got %+v", got)
	}
}
