package site

import (
	"context"
	"io"
	"net/http"

	"wingman.com/chopstick/internal/ingest/prices"
	"wingman.com/chopstick/internal/web/chart"
)

func (d chartPage) comparePrices(ctx context.Context, market *prices.HistoryReader, view chartView, history []prices.DailyPrice) (chartView, int) {
	reference, err := market.DailyPrices(ctx, view.Comparison, history[0].Date, history[len(history)-1].Date, 0)
	if err != nil {
		return d.marketFailure(ctx, view, err)
	}

	if len(reference) == 0 {
		view.Notice = "No stored prices for " + view.Comparison + " in this range."

		return view, http.StatusOK
	}

	points := sharedPrices(history, reference, view.Basis == "adjusted")
	if len(points) < 2 {
		view.Notice = view.Symbol + " and " + view.Comparison + " need at least two shared trading dates in this range."

		return view, http.StatusOK
	}

	primaryLabel, referenceLabel := view.Symbol, view.Comparison
	options := chart.Options{Ranges: view.Ranges}
	view.Chart = func(_ context.Context, w io.Writer) error {
		return d.renderer.Compare(w, points, primaryLabel, referenceLabel, options)
	}

	return view, http.StatusOK
}

func sharedPrices(primary, reference []prices.DailyPrice, adjusted bool) []chart.ComparisonPoint {
	points := make([]chart.ComparisonPoint, 0, min(len(primary), len(reference)))
	for i, j := 0, 0; i < len(primary) && j < len(reference); {
		a, b := primary[i], reference[j]

		switch {
		case a.Date < b.Date:
			i++
		case a.Date > b.Date:
			j++
		default:
			points = append(points, chart.ComparisonPoint{
				Date: a.Date, Primary: closingPrice(a, adjusted), Reference: closingPrice(b, adjusted),
			})
			i++
			j++
		}
	}

	return points
}

func closingPrice(price prices.DailyPrice, adjusted bool) float64 {
	if adjusted {
		return price.AdjustedClose
	}

	return price.Close
}
