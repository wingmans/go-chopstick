package charts

import (
	"context"
	"io"
	"wingmans/chopstick/internal/ingest/prices"
	"wingmans/chopstick/internal/web/components/chart"

	chartpages "wingmans/chopstick/internal/web/templates/pages/charts"
)

func (d plotLoader) comparePrices(
	ctx context.Context,
	market *prices.HistoryReader,
	view chartpages.View,
	history []prices.DailyPrice,
	options chart.Options,
) (chartpages.View, plotStatus) {
	reference, err := market.DailyPrices(ctx, view.Comparison, history[0].Date, history[len(history)-1].Date, 0)
	if err != nil {
		return d.marketFailure(ctx, view, err)
	}

	if len(reference) == 0 {
		view.ComparisonNotice = "No stored prices for " + view.Comparison + " in this range."

		return view, plotReady
	}

	adjusted := view.Basis == "adjusted"

	points, averages, primaryIndices := chart.AlignComparison(
		chartPrices(history, adjusted), chartPrices(reference, adjusted), options.Averages,
	)
	if len(points) < 2 {
		view.ComparisonNotice = view.Symbol + " and " + view.Comparison + " need at least two shared trading dates in this range."

		return view, plotReady
	}

	if view.Basis == "candles" {
		for i, index := range primaryIndices {
			points[i].Candle = new(dailyCandle(history[index]))
			points[i].Volume = nil
		}
	}

	primaryLabel, referenceLabel := view.Symbol, view.Comparison
	options.Averages = averages
	view.Chart = func(_ context.Context, w io.Writer) error {
		return d.renderer.Compare(w, points, primaryLabel, referenceLabel, options)
	}

	return view, plotReady
}
