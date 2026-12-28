package charts

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"slices"
	"sort"
	"strings"
	"time"
	"wingmans/chopstick/internal/ingest/forex"
	"wingmans/chopstick/internal/ingest/prices"
	"wingmans/chopstick/internal/platform/sqlite"
	"wingmans/chopstick/internal/web/components/chart"

	"github.com/a-h/templ"

	chartpages "wingmans/chopstick/internal/web/templates/pages/charts"
)

type plotLoader struct {
	renderer *chart.Renderer
	marketDB string
	forexDB  string
	logger   *slog.Logger
}

type plotStatus int

const (
	plotReady plotStatus = iota
	plotInvalid
	plotUnavailable
)

func (d plotLoader) currencyPairs(ctx context.Context) ([]string, string) {
	pairs, err := forex.Inventory(ctx, d.forexDB)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		if d.logger != nil {
			d.logger.WarnContext(ctx, "list currency pairs", "error", err)
		}

		return nil, "Could not load currency pairs."
	}

	symbols := make([]string, 0, len(pairs))
	for _, pair := range pairs {
		symbols = append(symbols, pair.Denomination+"/"+pair.Currency)
	}

	return symbols, ""
}

func (d plotLoader) search(ctx context.Context, raw string) chartpages.SearchResults {
	search := chartpages.SearchResults{Query: strings.TrimSpace(raw)}
	if search.Query == "" {
		return search
	}

	market, err := prices.OpenHistory(ctx, d.marketDB, prices.Provider)
	if err != nil {
		search.Notice, _ = d.marketError(ctx, err)

		return search
	}
	defer func() { _ = market.Close() }()

	search.Matches, err = market.Search(ctx, search.Query)
	switch {
	case err != nil:
		search.Notice, _ = d.marketError(ctx, err)
	case len(search.Matches) == 0:
		search.Notice = "No matching symbols or companies."
	}

	return search
}

func (d plotLoader) load(ctx context.Context, selection chartpages.Selection) (chartpages.View, plotStatus) {
	view, status := d.buildChartView(ctx, selection)
	if view.Chart == nil {
		message, ranges := view.Notice, view.Ranges
		view.Chart = templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
			return d.renderer.Empty(w, message, ranges...)
		})
	}

	return view, status
}

func (d plotLoader) buildChartView(ctx context.Context, selection chartpages.Selection) (chartpages.View, plotStatus) {
	if selection.Symbol == "" {
		return chartpages.View{Notice: "Choose a stock or currency pair."}, plotReady
	}

	view := chartpages.View{Selection: selection}
	ranges := []string{"5D", "1M", "6M", "YTD", "1Y", "5Y", "MAX"}

	for _, label := range ranges {
		target := selection
		target.Window = label
		view.Ranges = append(view.Ranges, target.Link(label, label == selection.Window))
	}

	if !slices.Contains(ranges, selection.Window) {
		view.Notice = "Choose an available daily range."

		return view, plotInvalid
	}

	if base, quote, isForex := strings.Cut(selection.Symbol, "/"); isForex {
		if len(base) != 3 || len(quote) != 3 {
			view.Notice = "Choose an available currency pair."

			return view, plotInvalid
		}

		view.Chart, view.Notice = d.forexPlot(ctx, base, quote, selection.Window, view.Ranges)
		if view.Notice != "" {
			return view, plotUnavailable
		}

		return view, plotReady
	}

	view.SetPriceLinks()

	if selection.Basis != "close" && selection.Basis != "adjusted" && selection.Basis != "candles" {
		view.Notice = "Choose Close, Adjusted close, or Candles."

		return view, plotInvalid
	}

	if selection.Comparison == selection.Symbol {
		view.ComparisonNotice = "Choose a different ticker to compare."

		return view, plotReady
	}

	return d.loadPrices(ctx, view)
}

func (d plotLoader) loadPrices(ctx context.Context, view chartpages.View) (chartpages.View, plotStatus) {
	market, err := prices.OpenHistory(ctx, d.marketDB, prices.Provider)
	if err != nil {
		return d.marketFailure(ctx, view, err)
	}
	defer func() { _ = market.Close() }()

	recent, err := market.DailyPrices(ctx, view.Symbol, "", "", 5)
	if err != nil {
		return d.marketFailure(ctx, view, err)
	}

	if len(recent) == 0 {
		view.Notice = "No stored daily prices for " + view.Symbol + "."

		return view, plotReady
	}

	history := recent
	if view.Window != "5D" {
		through := recent[len(recent)-1].Date

		latest, err := time.Parse(time.DateOnly, through)
		if err != nil {
			return d.marketFailure(ctx, view, err)
		}

		history, err = market.DailyPrices(ctx, view.Symbol, chartStart(latest, view.Window), through, 0)
		if err != nil {
			return d.marketFailure(ctx, view, err)
		}
	}

	if len(history) == 0 {
		view.Notice = "No stored daily prices for " + view.Symbol + "."

		return view, plotReady
	}

	view.Quote = closingQuote(history, recent)

	options := chart.Options{Ranges: view.Ranges}
	if err := configureAverages(ctx, view.Selection, market, history, &options); err != nil {
		return d.marketFailure(ctx, view, err)
	}

	if view.Comparison != "" {
		return d.comparePrices(ctx, market, view, history, options)
	}

	latest := history[len(history)-1]

	actions, err := market.ChartActions(ctx, view.Symbol, history[0].Date, latest.Date)
	if err != nil {
		return d.marketFailure(ctx, view, err)
	}

	options.Events = chartEvents(actions, latest.Currency)
	view.Chart = priceChart(d.renderer, history, view.Basis, latest.Currency, options)

	return view, plotReady
}

func dailyCandle(row prices.DailyPrice) chart.Candle {
	return chart.Candle{
		Date: row.Date, Open: row.Open, High: row.High, Low: row.Low, Close: row.Close, Volume: row.Volume,
	}
}

func closingPrice(price prices.DailyPrice, adjusted bool) float64 {
	if adjusted {
		return price.AdjustedClose
	}

	return price.Close
}

func chartPrices(history []prices.DailyPrice, adjusted bool) []chart.Price {
	points := make([]chart.Price, 0, len(history))
	for _, row := range history {
		points = append(points, chart.Price{Date: row.Date, Value: closingPrice(row, adjusted), Volume: row.Volume})
	}

	return points
}

func priceChart(renderer *chart.Renderer, history []prices.DailyPrice, basis, currency string, options chart.Options) templ.ComponentFunc {
	if basis == "candles" {
		bars := make([]chart.Candle, 0, len(history))
		for _, row := range history {
			bars = append(bars, dailyCandle(row))
		}

		return func(_ context.Context, w io.Writer) error {
			return renderer.Candles(w, bars, options)
		}
	}

	adjusted := basis == "adjusted"

	label := "Close"
	if adjusted {
		label = "Adjusted close"
	}

	points := chartPrices(history, adjusted)

	return func(_ context.Context, w io.Writer) error {
		return renderer.Prices(w, points, label, currency, options)
	}
}

func chartEvents(actions []prices.DatedAction, currency string) []chart.Event {
	events := make([]chart.Event, 0, len(actions))
	for _, action := range actions {
		switch action.Type {
		case "dividend":
			events = append(events, chart.Event{
				Date: action.Date, Marker: "D", Label: fmt.Sprintf("Dividend %g %s", action.Amount, currency),
			})
		case "split":
			events = append(events, chart.Event{
				Date: action.Date, Marker: "S", Label: fmt.Sprintf("%g:%g split", action.Numerator, action.Denominator),
			})
		}
	}

	return events
}

func closingQuote(history, recent []prices.DailyPrice) *chartpages.Quote {
	latest := history[len(history)-1]
	quote := &chartpages.Quote{Date: latest.Date, Close: fmt.Sprintf("%.2f %s", latest.Close, latest.Currency)}

	var previous float64

	switch {
	case len(history) > 1:
		previous = history[len(history)-2].Close
	case len(recent) > 1 && recent[len(recent)-2].Date < latest.Date:
		previous = recent[len(recent)-2].Close
	}

	if previous > 0 {
		change := latest.Close - previous
		quote.Change = fmt.Sprintf("%+.2f (%+.2f%%)", change, change/previous*100)
	}

	return quote
}

func (d plotLoader) marketFailure(ctx context.Context, view chartpages.View, err error) (chartpages.View, plotStatus) {
	var status plotStatus

	view.Notice, status = d.marketError(ctx, err)

	return view, status
}

func (d plotLoader) marketError(ctx context.Context, err error) (string, plotStatus) {
	if sqlite.NeedsSetup(err) {
		return "Set up the market database and fetch prices to chart stocks.", plotReady
	}

	if d.logger != nil {
		d.logger.ErrorContext(ctx, "read stored market data", "error", err)
	}

	return "Could not read the local market prices.", plotUnavailable
}

func (d plotLoader) forexPlot(ctx context.Context, base, quote, window string, ranges []chart.Range) (templ.ComponentFunc, string) {
	observations, err := forex.ReadObservations(ctx, d.forexDB, quote, base)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		if d.logger != nil {
			d.logger.ErrorContext(ctx, "read local ECB rates", "error", err)
		}

		return nil, "Could not read the local ECB rates."
	}

	if len(observations) > 0 {
		switch window {
		case "5D":
			observations = observations[max(0, len(observations)-5):]
		case "MAX":
		default:
			end, err := time.Parse(time.DateOnly, observations[len(observations)-1].Date)
			if err != nil {
				return nil, "Could not read the ECB publication date."
			}

			start := chartStart(end, window)
			first := sort.Search(len(observations), func(i int) bool { return observations[i].Date >= start })
			observations = observations[first:]
		}
	}

	rates := make([]chart.Rate, 0, len(observations))
	for _, row := range observations {
		rates = append(rates, chart.Rate{Date: row.Date, Value: row.Value})
	}

	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		return d.renderer.Rates(w, rates, quote+" per "+base, chart.Options{Ranges: ranges})
	}), ""
}

func chartStart(end time.Time, window string) string {
	var months int

	switch window {
	case "1M":
		months = 1
	case "6M":
		months = 6
	case "YTD":
		return time.Date(end.Year(), time.January, 1, 0, 0, 0, 0, end.Location()).Format(time.DateOnly)
	case "1Y":
		months = 12
	case "5Y":
		months = 60
	default:
		return ""
	}

	first := end.AddDate(0, -months, 1-end.Day())
	lastDay := first.AddDate(0, 1, -1).Day()

	return first.AddDate(0, 0, min(end.Day(), lastDay)-1).Format(time.DateOnly)
}
