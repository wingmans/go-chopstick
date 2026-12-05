package charts

import (
	"context"
	"slices"
	"time"

	"wingman.com/chopstick/internal/ingest/prices"
	"wingman.com/chopstick/internal/web/chart"
	"wingman.com/chopstick/internal/web/ui"
)

func configureAverages(
	ctx context.Context, selection selection,
	market *prices.HistoryReader, history []prices.DailyPrice, options *chart.Options,
) error {
	params := selection.params()
	params.Del("sma")
	params.Del("sma_hidden")
	options.AverageForm = &chart.AverageForm{
		Action: ui.ChartsPath, Fragment: plotRoute, Params: params, Value: "20, 50, 200",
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
		options.AverageForm.Toggle = toggle.link("Show averages", false)

		return nil
	}

	options.AverageForm.Toggle = toggle.link("Hide averages", false)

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
