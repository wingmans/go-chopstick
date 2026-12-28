package ownership

import (
	"context"
	"errors"
	"math"
	"os"
	"wingmans/chopstick/internal/edgar/calendar"
	"wingmans/chopstick/internal/edgar/ownership/store"
	"wingmans/chopstick/internal/ingest/prices"
	"wingmans/chopstick/internal/register"
)

func (s handler) investorActions(ctx context.Context, report *store.InvestorReport) {
	var splits []prices.StockSplit

	market, err := prices.OpenHistory(ctx, s.marketDB, prices.Provider)
	if err == nil {
		defer func() { _ = market.Close() }()

		splits, err = market.StockSplits(ctx, report.Previous.Date, report.Current.Date)
	}

	if err != nil {
		splits = nil
		report.ActionWarning = "Local market splits unavailable. No split adjustments applied."

		if s.logger != nil && !errors.Is(err, os.ErrNotExist) {
			s.logger.WarnContext(ctx, "read investor splits", "error", err)
		}
	}

	var entries []register.CalendarEntry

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

		entries = append(entries, events.Entries...)
	}

	report.ApplyActions(register.InvestorActions(report.Previous.Date, report.Current.Date, splits, entries))
}
