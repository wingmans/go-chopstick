package chart

import (
	"errors"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

const (
	minAveragePeriod = 2
	maxAveragePeriod = 1000
	maxAverages      = 4
)

// AverageForm supplies the host routes and parameters for the SMA picker.
// The picker submits the comma-separated periods in a field named sma.
type AverageForm struct {
	Action   string
	Fragment string
	Params   url.Values
	Value    string
	Notice   string
	Toggle   Range
}

// MovingAverage contains the values for one period. Offset is the number of
// chart observations before the first value.
type MovingAverage struct {
	Period int       `json:"period"`
	Offset int       `json:"offset"`
	Values []float64 `json:"values"`
}

type averageReadout struct {
	Period int
	Latest *float64
}

// ParseAveragePeriods parses the SMA picker input in the user's order.
func ParseAveragePeriods(input string) ([]int, error) {
	if strings.TrimSpace(input) == "" {
		return nil, nil
	}

	var periods []int

	for part := range strings.SplitSeq(input, ",") {
		period, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil || period < minAveragePeriod || period > maxAveragePeriod {
			return nil, errors.New("enter comma-separated periods from 2 to 1000")
		}

		if slices.Contains(periods, period) {
			continue
		}

		if len(periods) == maxAverages {
			return nil, errors.New("enter up to four SMA periods")
		}

		periods = append(periods, period)
	}

	return periods, nil
}

// SimpleMovingAverages calculates trailing averages from ordered closes.
// The first preceding closes provide lookback but have no plotted values.
func SimpleMovingAverages(closes []float64, preceding int, periods []int) []MovingAverage {
	if preceding < 0 || preceding >= len(closes) {
		return nil
	}

	averages := make([]MovingAverage, 0, len(periods))
	for _, period := range periods {
		if period < 1 {
			continue
		}

		first := min(len(closes), max(preceding, period-1))
		averages = append(averages, MovingAverage{
			Period: period, Offset: first - preceding, Values: averageValues(closes, first, period),
		})
	}

	return averages
}

func averageValues(closes []float64, first, period int) []float64 {
	if first == len(closes) {
		return nil
	}

	values := make([]float64, 0, len(closes)-first)

	var sum float64
	for _, closingValue := range closes[first-period+1 : first+1] {
		sum += closingValue
	}

	divisor := float64(period)

	values = append(values, sum/divisor)
	for i := first + 1; i < len(closes); i++ {
		sum += closes[i] - closes[i-period]
		values = append(values, sum/divisor)
	}

	return values
}
