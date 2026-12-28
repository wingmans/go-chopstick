package chart

import (
	"reflect"
	"slices"
	"testing"
)

func TestSimpleMovingAveragesUsesLookbackAndWaitsForFullWindows(t *testing.T) {
	got := SimpleMovingAverages([]float64{10, 20, 30, 40, 50}, 1, []int{2, 3, 6})

	want := []MovingAverage{
		{Period: 2, Offset: 0, Values: []float64{15, 25, 35, 45}},
		{Period: 3, Offset: 1, Values: []float64{20, 30, 40}},
		{Period: 6, Offset: 4},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("averages = %+v, want %+v", got, want)
	}
}

func TestParseAveragePeriods(t *testing.T) {
	got, err := ParseAveragePeriods(" 50, 20,50, 200,1000 ")
	if err != nil || !slices.Equal(got, []int{50, 20, 200, 1000}) {
		t.Fatalf("periods = %v, error = %v", got, err)
	}

	for _, input := range []string{"1", "1001", "20,", "2, 3, 4, 5, 6"} {
		if _, err := ParseAveragePeriods(input); err == nil {
			t.Errorf("accepted invalid SMA input %q", input)
		}
	}
}

func TestAlignComparisonKeepsPrimarySessions(t *testing.T) {
	// Adjusted closes include a warm-up session and a primary-only trading day.
	primary := []Price{
		{Date: "2026-01-05", Value: 10},
		{Date: "2026-01-06", Value: 20, Volume: new(int64(200))},
		{Date: "2026-01-07", Value: 40, Volume: new(int64(400))},
	}
	reference := []Price{
		{Date: "2026-01-05", Value: 50, Volume: new(int64(500))},
		{Date: "2026-01-07", Value: 60},
		{Date: "2026-01-08", Value: 70},
	}
	closes := []float64{8, 10, 20, 40}
	averages := SimpleMovingAverages(closes, 1, []int{2, 3, 5})
	points, aligned, indices := AlignComparison(primary, reference, averages)

	want := []ComparisonPoint{
		{Date: "2026-01-05", Primary: 10, Reference: 50},
		{Date: "2026-01-07", Primary: 40, Reference: 60, Volume: new(int64(400))},
	}
	if !reflect.DeepEqual(points, want) || !slices.Equal(indices, []int{0, 2}) {
		t.Fatalf("points=%+v indices=%v", points, indices)
	}

	wantAverages := []MovingAverage{
		{Period: 2, Values: []float64{9, 30}},
		{Period: 3, Offset: 1, Values: []float64{70.0 / 3}},
		{Period: 5, Offset: 2},
	}
	if !reflect.DeepEqual(aligned, wantAverages) {
		t.Fatalf("aligned averages=%+v want %+v", aligned, wantAverages)
	}
}
