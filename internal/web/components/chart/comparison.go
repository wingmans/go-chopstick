package chart

import (
	"fmt"
	"io"
	"math"
	"slices"
	"sort"
)

// ComparisonPoint holds the two values observed on the same ISO date.
type ComparisonPoint struct {
	Date      string  `json:"date"`
	Primary   float64 `json:"primary"`
	Reference float64 `json:"reference"`
	Volume    *int64  `json:"volume,omitempty"`
	// Candle retains the primary stock's original prices for the hover readout.
	Candle *Candle `json:"candle,omitempty"`
}

// AlignComparison intersects two ordered price series after calculating
// averages on all primary sessions. The indices map back to primary candles.
func AlignComparison(primary, reference []Price, averages []MovingAverage) ([]ComparisonPoint, []MovingAverage, []int) {
	points := make([]ComparisonPoint, 0, min(len(primary), len(reference)))
	primaryIndices := make([]int, 0, cap(points))

	for i, j := 0, 0; i < len(primary) && j < len(reference); {
		a, b := primary[i], reference[j]

		switch {
		case a.Date < b.Date:
			i++
		case a.Date > b.Date:
			j++
		default:
			points = append(points, ComparisonPoint{
				Date: a.Date, Primary: a.Value, Reference: b.Value, Volume: a.Volume,
			})
			primaryIndices = append(primaryIndices, i)
			i++
			j++
		}
	}

	return points, alignAveragesToSharedDates(averages, primaryIndices), primaryIndices
}

func alignAveragesToSharedDates(averages []MovingAverage, primaryIndices []int) []MovingAverage {
	aligned := make([]MovingAverage, 0, len(averages))
	for _, average := range averages {
		offset := sort.SearchInts(primaryIndices, average.Offset)
		result := MovingAverage{Period: average.Period, Offset: offset}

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

type comparisonReadout struct {
	Date            string
	BaseDate        string
	PrimaryLabel    string
	ReferenceLabel  string
	PrimaryReturn   string
	ReferenceReturn string
	Volume          *int64
}

// Compare rebases two aligned series to 100 on their first date. Points must
// have positive finite values and be in increasing date order. Average
// overlays are aligned with the points and use the primary series' units.
func (r *Renderer) Compare(w io.Writer, points []ComparisonPoint, primary, reference string, opts Options) error {
	if len(points) == 0 {
		return r.Empty(w, "", opts.Ranges...)
	}

	base := points[0]
	indexed := make([]ComparisonPoint, 0, len(points))
	complete := 0

	for _, point := range points {
		if !positiveFinite(point.Primary) || !positiveFinite(point.Reference) {
			return fmt.Errorf("invalid comparison values on %s", point.Date)
		}

		if (base.Candle == nil) != (point.Candle == nil) ||
			point.Candle != nil && (point.Candle.Close != point.Primary || point.Candle.Date != point.Date) {
			return fmt.Errorf("invalid primary candle on %s", point.Date)
		}

		if point.Candle != nil && point.Candle.complete() {
			complete++
		}

		point.Primary = 100 * (point.Primary / base.Primary)
		point.Reference = 100 * (point.Reference / base.Reference)
		indexed = append(indexed, point)
	}

	latest := indexed[len(indexed)-1]
	opts.Averages = rebaseAverages(opts.Averages, base.Primary)

	view := plot{Mode: "comparison", Options: opts, Comparison: comparisonReadout{
		Date: latest.Date, BaseDate: base.Date, PrimaryLabel: primary, ReferenceLabel: reference,
		PrimaryReturn: comparisonPercent(latest.Primary), ReferenceReturn: comparisonPercent(latest.Reference),
		Volume: latest.Volume,
	}}
	if latest.Candle != nil {
		view.Candle = *latest.Candle
		view.Message = candleNotice(complete, len(points))
	}

	return r.render(w, view, indexed)
}

func rebaseAverages(averages []MovingAverage, base float64) []MovingAverage {
	indexed := slices.Clone(averages)
	for i, average := range indexed {
		values := slices.Clone(average.Values)
		for j, value := range values {
			values[j] = 100 * (value / base)
		}

		indexed[i].Values = values
	}

	return indexed
}

func positiveFinite(value float64) bool {
	return value > 0 && !math.IsInf(value, 0)
}

func comparisonPercent(index float64) string {
	value := fmt.Sprintf("%+.2f", index-100)
	if value == "+0.00" || value == "-0.00" {
		value = "0.00"
	}

	return value + "%"
}
