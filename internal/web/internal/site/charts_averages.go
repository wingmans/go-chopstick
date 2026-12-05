package site

import (
	"context"
	"slices"
	"time"

	chartpages "wingman.com/chopstick/internal/web/internal/site/templates/pages/charts"

	"wingman.com/chopstick/internal/ingest/prices"
	"wingman.com/chopstick/internal/web/chart"
)

func configureAverages(
	ctx context.Context, selection chartpages.Selection,
	market *prices.HistoryReader, history []prices.DailyPrice, options *chart.Options,
) error {
	Params := selection.Params()
	Params.Del("sma")
	Params.Del("sma_hidden")
	options.AverageForm = &chart.AverageForm{
		Action: chartpages.Route, Fragment: chartpages.PlotRoute, Params: Params, Value: "20, 50, 200",
	}

	if selection.Averages == nil {
		return nil
	}

	options.AverageForm.Value = *selection.Averages

	periods, err := chart.ParseAveragePeriods(*selection.Averages)
	if err != nil {
		options.AverageForm.Notice = err.Error()
	}

	if len(periods) == 0 {
		return nil
	}

	toggle := selection
	toggle.HideAverages = !selection.HideAverages

	if selection.HideAverages {
		options.AverageForm.Toggle = toggle.Link("Show averages", false)

		return nil
	}

	options.AverageForm.Toggle = toggle.Link("Hide averages", false)

	first, err := time.Parse(time.DateOnly, history[0].Date)
	if err != nil {
		return err
	}

	before := first.AddDate(0, 0, -1).Format(time.DateOnly)

	lookback, err := market.DailyPrices(ctx, selection.Symbol, "", before, slices.Max(periods)-1)
	if err != nil {
		return err
	}

	closes := make([]float64, 0, len(lookback)+len(history))

	adjusted := selection.Basis == "adjusted"

	for _, rows := range [][]prices.DailyPrice{lookback, history} {
		for _, row := range rows {
			closes = append(closes, closingPrice(row, adjusted))
		}
	}

	options.Averages = chart.SimpleMovingAverages(closes, len(lookback), periods)

	return nil
}
