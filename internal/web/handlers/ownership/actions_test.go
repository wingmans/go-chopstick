package ownership

import (
	"testing"
	"wingmans/chopstick/internal/edgar/calendar"
	"wingmans/chopstick/internal/edgar/ownership/store"
	"wingmans/chopstick/internal/register"
)

func TestCalendarActionReview(t *testing.T) {
	const date = "2026-08-11"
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
		actions := map[string][]store.InvestorAction{
			"100": {{Date: date, Symbol: "ACME", Numerator: 2, Denominator: 1}},
		}

		addEvent(actions, register.CalendarEntry{
			CIK: "100", Kind: tt.kind, Milestone: tt.milestone, Date: date, Status: tt.status,
			Terms:        map[string]string{"ratio": tt.ratio},
			Participants: []calendar.Participant{{CIK: "200"}},
		})

		if tt.review {
			if len(actions["100"]) != 2 || actions["100"][1].Review == "" || len(actions["200"]) != 1 {
				t.Errorf("missing review for %+v: %+v", tt, actions)
			}
		} else if len(actions["100"]) != 1 || len(actions["200"]) != 0 {
			t.Errorf("duplicate or inactive action for %+v: %+v", tt, actions)
		}
	}
}
