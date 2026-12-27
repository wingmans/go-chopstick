package ownership

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"wingmans/chopstick/internal/edgar/calendar"
	"wingmans/chopstick/internal/edgar/ownership/store"
	"wingmans/chopstick/internal/ingest/prices"
	"wingmans/chopstick/internal/register"
)

func (s handler) investorActions(ctx context.Context, report *store.InvestorReport) {
	actions := make(map[string][]store.InvestorAction)

	market, err := prices.OpenHistory(ctx, s.marketDB, prices.Provider)
	if err == nil {
		defer func() { _ = market.Close() }()

		var splits []prices.StockSplit

		splits, err = market.StockSplits(ctx, report.Previous.Date, report.Current.Date)
		for _, split := range splits {
			a := store.InvestorAction{
				Date: split.ActionDate, Symbol: split.Symbol,
				Numerator: split.Numerator.Float64, Denominator: split.Denominator.Float64,
			}
			if split.Symbols != 1 {
				a.Review = "Split affects an issuer with multiple symbols"
			}

			actions[split.CIK] = append(actions[split.CIK], a)
		}
	}

	if err != nil {
		report.ActionWarning = "Local market splits unavailable. No split adjustments applied."

		if s.logger != nil && !errors.Is(err, os.ErrNotExist) {
			s.logger.WarnContext(ctx, "read investor splits", "error", err)
		}
	}

	for _, kind := range []string{calendar.StockSplit, calendar.Merger, calendar.Spinoff} {
		events, err := s.register.CalendarReport(ctx, register.CalendarFilter{
			Kind: kind, From: report.Previous.Date,
		}, 0, math.MaxInt)
		if err != nil || !events.HasData {
			report.ActionWarning += " Local SEC event calendar unavailable."

			if err != nil && s.logger != nil && !errors.Is(err, os.ErrNotExist) {
				s.logger.WarnContext(ctx, "read investor calendar", "error", err)
			}

			break
		}

		for _, e := range events.Entries {
			if e.Date > report.Previous.Date && e.Date <= report.Current.Date {
				addEvent(actions, e)
			}
		}
	}

	report.ApplyActions(actions)
}

// A calendar milestone can block a comparison, but is never a second
// multiplier. A record date or a proposed transaction is not an execution.
func addEvent(actions map[string][]store.InvestorAction, e register.CalendarEntry) {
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
