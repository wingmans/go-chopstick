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
