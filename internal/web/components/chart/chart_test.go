package chart

import (
	"bytes"
	"encoding/json"
	"math"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestEncodesChartDataInInputOrder(t *testing.T) {
	renderer := New()
	at := time.Date(2026, time.November, 17, 21, 0, 0, 0, time.UTC)
	bars := []Bar{
		{At: at, Open: 233, High: 236, Low: 232, Close: 235, Volume: 100_000},
		{At: at.Add(time.Minute), Open: 235, High: 240, Low: 234, Close: 239, Volume: 200_000},
	}
	rates := []Rate{{Date: "2026-11-16", Value: 1.0863}, {Date: "2026-11-17", Value: 1.0902}}

	var body bytes.Buffer

	if err := renderer.OHLCV(&body, bars, true, Options{}); err != nil {
		t.Fatal(err)
	}

	if err := renderer.Rates(&body, rates, "USD per EUR", Options{}); err != nil {
		t.Fatal(err)
	}

	parts := strings.Split(body.String(), `<script type="application/json" data-chart-points>`)
	if len(parts) != 3 {
		t.Fatal("expected separate payloads for the two charts")
	}

	stockJSON, _, _ := strings.Cut(parts[1], "</script>")
	forexJSON, _, _ := strings.Cut(parts[2], "</script>")

	var gotBars []Bar
	if err := json.Unmarshal([]byte(stockJSON), &gotBars); err != nil || !slices.Equal(gotBars, bars) {
		t.Fatalf("unexpected OHLCV JSON: %v, %v", gotBars, err)
	}

	var gotRates []Rate
	if err := json.Unmarshal([]byte(forexJSON), &gotRates); err != nil || !slices.Equal(gotRates, rates) {
		t.Fatalf("unexpected rate JSON: %v, %v", gotRates, err)
	}
}

func TestRejectsNonFiniteChartData(t *testing.T) {
	renderer := New()

	var body bytes.Buffer

	err := renderer.OHLCV(&body, []Bar{{Close: math.NaN()}}, false, Options{})
	if err == nil || body.Len() != 0 {
		t.Fatalf("non-finite bar: error = %v, rendered bytes = %d", err, body.Len())
	}

	err = renderer.Rates(&body, []Rate{{Date: "2026-11-17", Value: math.Inf(1)}}, "USD per EUR", Options{})
	if err == nil || body.Len() != 0 {
		t.Fatalf("non-finite rate: error = %v, rendered bytes = %d", err, body.Len())
	}
}
