package register

import (
	"fmt"
	"wingmans/chopstick/internal/edgar/calendar"
	"wingmans/chopstick/internal/edgar/ownership/store"
	"wingmans/chopstick/internal/ingest/prices"
)

// InvestorActions reconciles market splits with SEC milestones between closes.
// ApplyActions decides which positions can use the resulting adjustments.
func InvestorActions(previous, period string, splits []prices.StockSplit, entries []CalendarEntry) map[string][]store.InvestorAction {
	actions := make(map[string][]store.InvestorAction)

	for _, split := range splits {
		if split.ActionDate <= previous || split.ActionDate > period {
			continue
		}

		a := store.InvestorAction{
			Date: split.ActionDate, Symbol: split.Symbol,
			Numerator: split.Numerator.Float64, Denominator: split.Denominator.Float64,
		}
		if split.Symbols != 1 {
			a.Review = "Split affects an issuer with multiple symbols"
		}

		actions[split.CIK] = append(actions[split.CIK], a)
	}

	for _, e := range entries {
		if e.Date > previous && e.Date <= period {
			addEvent(actions, e)
		}
	}

	return actions
}

// A calendar milestone can block a comparison, but is never a second
// multiplier. A record date or a proposed transaction is not an execution.
func addEvent(actions map[string][]store.InvestorAction, e CalendarEntry) {
	if e.Status == "cancelled" || e.Status == "postponed" {
		return
	}

	var reason string

	switch e.Kind {
	case calendar.StockSplit:
		if e.Milestone != "effective" && e.Milestone != "first_trading" {
			return
		}

		for _, a := range actions[e.CIK] {
			if a.Review == "" && a.Date == e.Date && e.Status != "review" &&
				(e.Terms["ratio"] == "" || e.Terms["ratio"] == fmt.Sprintf("%g for %g", a.Numerator, a.Denominator)) {
				return
			}
		}

		reason = "Split requires review"
	case calendar.Merger:
		if e.Milestone != "closing" && e.Milestone != "effective" {
			return
		}

		reason = "Possible merger"
	case calendar.Spinoff:
		if e.Milestone != "distribution" && e.Milestone != "effective" && e.Milestone != "first_trading" {
			return
		}

		reason = "Possible spin-off"
	default:
		return
	}

	a := store.InvestorAction{Date: e.Date, Review: reason + " · " + e.Accession}

	actions[e.CIK] = append(actions[e.CIK], a)
	for _, p := range e.Participants {
		if p.CIK != "" && p.CIK != e.CIK {
			actions[p.CIK] = append(actions[p.CIK], a)
		}
	}
}
