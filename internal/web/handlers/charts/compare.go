package charts

import (
	"context"
	"io"
	"net/http"
	"sort"

	"wingman.com/chopstick/internal/ingest/prices"
	"wingman.com/chopstick/internal/web/components/chart"
	chartpages "wingman.com/chopstick/internal/web/templates/pages/charts"
)

func (d chartPage) comparePrices(
	ctx context.Context,
	market *prices.HistoryReader,
	view chartpages.View,
	history []prices.DailyPrice,
	options chart.Options,
) (chartpages.View, int) {
	reference, err := market.DailyPrices(ctx, view.Comparison, history[0].Date, history[len(history)-1].Date, 0)
	if err != nil {
		return d.marketFailure(ctx, view, err)
	}

	if len(reference) == 0 {
		view.Notice = "No stored prices for " + view.Comparison + " in this range."

		return view, http.StatusOK
	}

	points, primaryIndices := alignPricesByDate(history, reference, view.Basis == "adjusted")
	if len(points) < 2 {
		view.Notice = view.Symbol + " and " + view.Comparison + " need at least two shared trading dates in this range."

		return view, http.StatusOK
	}

	primaryLabel, referenceLabel := view.Symbol, view.Comparison
	options.Averages = alignAveragesToSharedDates(options.Averages, primaryIndices)
	view.Chart = func(_ context.Context, w io.Writer) error {
		return d.renderer.Compare(w, points, primaryLabel, referenceLabel, options)
	}

	return view, http.StatusOK
}

func alignPricesByDate(primary, reference []prices.DailyPrice, adjusted bool) ([]chart.ComparisonPoint, []int) {
	points := make([]chart.ComparisonPoint, 0, min(len(primary), len(reference)))
	primaryIndices := make([]int, 0, cap(points))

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
			primaryIndices = append(primaryIndices, i)
			i++
			j++
		}
	}

	return points, primaryIndices
}

// Select shared dates after averaging over the primary stock's own sessions.
func alignAveragesToSharedDates(averages []chart.MovingAverage, primaryIndices []int) []chart.MovingAverage {
	aligned := make([]chart.MovingAverage, 0, len(averages))
	for _, average := range averages {
		offset := sort.SearchInts(primaryIndices, average.Offset)
		result := chart.MovingAverage{Period: average.Period, Offset: offset}

		if offset < len(primaryIndices) {
			result.Values = make([]float64, 0, len(primaryIndices)-offset)
			for _, index := range primaryIndices[offset:] {
				result.Values = append(result.Values, average.Values[index-average.Offset])
			}
		}

		aligned = append(aligned, result)
	}

	return aligned
}

func closingPrice(price prices.DailyPrice, adjusted bool) float64 {
	if adjusted {
		return price.AdjustedClose
	}

	return price.Close
}
