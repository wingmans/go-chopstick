package chart

import (
	"bytes"
	"context"
	_ "embed"
	"errors"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

//go:embed chart_browser_test.js
var browserChecks []byte

func TestChartInBrowser(t *testing.T) {
	if os.Getenv("CHOP_CHART_BROWSER") != "1" {
		t.Skip("set CHOP_CHART_BROWSER=1 to run the headless browser test")
	}

	file := writeBrowserFixture(t)
	page := (&url.URL{Scheme: "file", Path: file}).String()

	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "chromium")
	if cmd.Err != nil {
		cmd = exec.CommandContext(ctx, "google-chrome")
	}

	if cmd.Err != nil {
		cmd = exec.CommandContext(ctx, "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome")
	}

	cmd.Args = append(cmd.Args,
		"--headless", "--no-first-run", "--disable-background-networking",
		"--user-data-dir="+filepath.Join(t.TempDir(), "profile"),
		"--force-device-scale-factor=2", "--window-size=800,800",
		"--run-all-compositor-stages-before-draw", "--virtual-time-budget=3000",
		"--dump-dom", page,
	)

	output, err := cmd.Output()
	if err != nil {
		exit := &exec.ExitError{}
		if errors.As(err, &exit) {
			t.Fatalf("headless browser: %v\n%s", err, exit.Stderr)
		}

		t.Fatal(err)
	}

	_, result, found := strings.Cut(string(output), `<pre id="result">`)
	result, _, _ = strings.Cut(result, "</pre>")

	if !found || result != "passed" {
		t.Fatalf("chart browser checks: %q", result)
	}
}

func writeBrowserFixture(t *testing.T) string {
	t.Helper()

	renderer := New()
	start := time.Date(2026, time.November, 17, 14, 30, 0, 0, time.FixedZone("EST", -5*60*60))
	bars := []Bar{
		{At: start, Open: 101, High: 104, Low: 99, Close: 102, Volume: 1200},
		{At: start.Add(time.Minute), Open: 102, High: 109, Low: 101, Close: 107, Volume: 2400},
		{At: start.Add(2 * time.Minute), Open: 107, High: 112, Low: 106, Close: 110, Volume: 3600},
	}
	rates := []Rate{{Date: "2026-11-16", Value: 1.0837}, {Date: "2026-11-17", Value: 1.0921}}
	prices := []Price{
		{Date: "2026-11-05", Value: 300},
		{Date: "2026-11-06", Value: 325},
		{Date: "2026-11-09", Value: 348},
		{Date: "2026-11-10", Value: 347},
		{Date: "2026-11-11", Value: 350},
		{Date: "2026-11-12", Value: 346},
		{Date: "2026-11-13", Value: 351},
		{Date: "2026-11-16", Value: 354.07},
		{Date: "2026-11-17", Value: 355.58, Volume: new(int64(3_000_000))},
	}

	var page bytes.Buffer

	page.WriteString(`<!doctype html><meta charset="utf-8"><link rel="stylesheet" href="chart.css">
<style>#stock { --price-chart-crosshair: #577577 }</style>
<div id="stock" style="width:480px">`)

	if err := renderer.OHLCV(&page, bars, true, Options{}); err != nil {
		t.Fatal(err)
	}

	page.WriteString(`</div><div id="forex" style="width:480px">`)

	if err := renderer.Rates(&page, rates, "USD per EUR", Options{}); err != nil {
		t.Fatal(err)
	}

	page.WriteString(`</div><div id="daily" style="width:480px">`)

	ranges := []Range{
		{Label: "1M", Href: "#month"},
		{Label: "1Y", Href: "#year", Selected: true},
	}

	closes := make([]float64, 0, len(prices))
	for _, price := range prices {
		closes = append(closes, price.Value)
	}

	options := Options{Ranges: ranges, Averages: SimpleMovingAverages(closes, 0, []int{2, 3, 200})}
	if err := renderer.Prices(&page, prices, "Adjusted close", "USD", options); err != nil {
		t.Fatal(err)
	}

	page.WriteString(`</div><div id="candles" style="width:480px;--price-chart-height:320px">`)

	candles := []Candle{
		{Date: "2026-11-12", Close: 350},
		{Date: "2026-11-13", Open: new(342.0), Close: 350},
		{
			Date: "2026-11-16", Open: new(356.0), High: new(359.0), Low: new(352.0),
			Close: 354.07, Volume: new(int64(2_000_000)),
		},
		{
			Date: "2026-11-17", Open: new(353.0), High: new(358.0), Low: new(351.0),
			Close: 355.58, Volume: new(int64(3_000_000)),
		},
	}

	events := []Event{
		{Date: "2026-11-16", Marker: "D", Label: "Dividend 0.25 USD"},
		{Date: "2026-11-17", Marker: "S", Label: "2:1 split"},
	}
	if err := renderer.Candles(&page, candles, Options{Events: events}); err != nil {
		t.Fatal(err)
	}

	page.WriteString(`</div><div id="comparison" style="width:480px">`)

	comparison := []ComparisonPoint{
		{Date: "2026-11-10", Primary: 40, Reference: 200},
		{Date: "2026-11-11", Primary: 42, Reference: 180, Volume: new(int64(0))},
		{Date: "2026-11-12", Primary: 44, Reference: 190, Volume: new(int64(1200))},
		{Date: "2026-11-13", Primary: 38, Reference: 210, Volume: new(int64(1300))},
		{Date: "2026-11-16", Primary: 48, Reference: 170, Volume: new(int64(1400))},
	}
	comparisonOptions := Options{Averages: []MovingAverage{
		{Period: 2, Offset: 1, Values: []float64{41, 43, 41, 43}},
	}}

	if err := renderer.Compare(&page, comparison, "AAPL", "MSFT", comparisonOptions); err != nil {
		t.Fatal(err)
	}

	page.WriteString(`</div><div id="comparison-candles" style="width:480px">`)

	for i, point := range comparison {
		comparison[i].Volume = nil
		comparison[i].Candle = &Candle{
			Date: point.Date, Open: new(point.Primary + 2), High: new(point.Primary + 3),
			Low: new(point.Primary - 1), Close: point.Primary, Volume: new(int64(1000 + i)),
		}
	}

	if err := renderer.Compare(&page, comparison, "AAPL", "MSFT", comparisonOptions); err != nil {
		t.Fatal(err)
	}

	page.WriteString(`</div><div id="calendar" style="width:720px">`)

	var history []Price

	end := time.Date(2024, time.January, 9, 0, 0, 0, 0, time.UTC)
	for day := end.AddDate(-20, 0, 0); !day.After(end); day = day.AddDate(0, 0, 1) {
		date := day.Format(time.DateOnly)
		if day.Weekday() == time.Saturday || day.Weekday() == time.Sunday || date == "2024-01-01" {
			continue
		}

		history = append(history, Price{Date: date, Value: 100 + float64(len(history))/50})
	}

	if err := renderer.Prices(&page, history, "Close", "USD", Options{}); err != nil {
		t.Fatal(err)
	}

	page.WriteString(`</div><pre id="result">pending</pre>
<script src="checks.js"></script><script src="chart.js"></script>`)

	dir := t.TempDir()

	for _, name := range []string{"chart.css", "chart.js"} {
		content, err := assets.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}

		writeFixtureFile(t, filepath.Join(dir, name), content)
	}

	writeFixtureFile(t, filepath.Join(dir, "checks.js"), browserChecks)

	file := filepath.Join(dir, "index.html")
	writeFixtureFile(t, file, page.Bytes())

	return file
}

func writeFixtureFile(t *testing.T, path string, data []byte) {
	t.Helper()

	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}
