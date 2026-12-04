package site

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/a-h/templ"

	"wingman.com/chopstick/internal/ingest/forex"
	"wingman.com/chopstick/internal/ingest/prices"
	"wingman.com/chopstick/internal/platform/sqlite"
	"wingman.com/chopstick/internal/web/chart"
)

const (
	chartsRoute    = "/charts"
	chartPlotRoute = "/charts/plot"
)

type chartPage struct {
	renderer *chart.Renderer
	marketDB string
	forexDB  string
	logger   *slog.Logger
}

type chartSelection struct {
	Symbol        string
	Window        string
	Basis         string
	Comparison    string
	ResumeCandles bool
	Averages      *string
	HideAverages  bool
}

type chartView struct {
	chartSelection

	Ranges          []chart.Range
	Bases           []chart.Range
	ClearComparison chart.Range
	Quote           *storedQuote
	Chart           templ.ComponentFunc
	Notice          string
}

type storedQuote struct {
	Date   string
	Close  string
	Change string
}

type chartSearch struct {
	Query   string
	Matches []prices.Security
	Notice  string
}

func mountCharts(mux *http.ServeMux, marketDB, forexDB string, logger *slog.Logger) {
	page := chartPage{renderer: chart.New(), marketDB: marketDB, forexDB: forexDB, logger: logger}
	mux.HandleFunc("GET "+chartsRoute, page.page)
	mux.HandleFunc("GET "+chartPlotRoute, page.fragment)
	chart.RegisterAssets(mux)
}

func (d chartPage) page(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	view, status := d.load(ctx, r.URL.Query())
	search := d.search(ctx, r.URL.Query().Get("q"))

	pairs, err := forex.ReferencePairs(ctx, d.forexDB)
	if err != nil && !errors.Is(err, os.ErrNotExist) && d.logger != nil {
		d.logger.DebugContext(ctx, "list currency pairs", "error", err)
	}

	symbols := make([]string, 0, len(pairs))
	for _, pair := range pairs {
		symbols = append(symbols, pair.Denomination+"/"+pair.Currency)
	}

	d.render(ctx, w, status, chartsPage(ctx, view, search, symbols))
}

func (d chartPage) fragment(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	view, status := d.load(ctx, r.URL.Query())
	if status == http.StatusOK && view.Symbol != "" {
		params := view.params()

		if current, err := url.Parse(r.Header.Get("Hx-Current-Url")); err == nil && current.Path == chartsRoute {
			if search := current.Query().Get("q"); search != "" {
				params.Set("q", search)
			}
		}

		w.Header().Set("Hx-Replace-Url", chartsRoute+"?"+params.Encode())
	}

	d.render(ctx, w, status, chartPanel(ctx, view))
}

func (d chartPage) search(ctx context.Context, raw string) chartSearch {
	search := chartSearch{Query: strings.TrimSpace(raw)}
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

func (d chartPage) load(ctx context.Context, query url.Values) (chartView, int) {
	view, status := d.loadSeries(ctx, query)
	if view.Chart == nil {
		message, ranges := view.Notice, view.Ranges
		view.Chart = templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
			return d.renderer.Empty(w, message, ranges...)
		})
	}

	return view, status
}

func (d chartPage) loadSeries(ctx context.Context, query url.Values) (chartView, int) {
	selection := chartSelectionFromQuery(query)
	if selection.Symbol == "" {
		return chartView{Notice: "Choose a stock or currency pair."}, http.StatusOK
	}

	view := chartView{chartSelection: selection}
	ranges := []string{"5D", "1M", "6M", "YTD", "1Y", "5Y", "MAX"}

	for _, label := range ranges {
		target := selection
		target.Window = label
		view.Ranges = append(view.Ranges, target.link(label, label == selection.Window))
	}

	if !slices.Contains(ranges, selection.Window) {
		view.Notice = "Choose an available daily range."

		return view, http.StatusBadRequest
	}

	if base, quote, isForex := strings.Cut(selection.Symbol, "/"); isForex {
		if len(base) != 3 || len(quote) != 3 {
			view.Notice = "Choose an available currency pair."

			return view, http.StatusBadRequest
		}

		view.Chart, view.Notice = d.forexPlot(ctx, base, quote, selection.Window, view.Ranges)
		if view.Notice != "" {
			return view, http.StatusServiceUnavailable
		}

		return view, http.StatusOK
	}

	view.setPriceLinks()

	if selection.Basis != "close" && selection.Basis != "adjusted" && selection.Basis != "candles" {
		view.Notice = "Choose Close, Adjusted close, or Candles."

		return view, http.StatusBadRequest
	}

	if selection.Comparison == selection.Symbol {
		view.Notice = "Choose a different ticker to compare."

		return view, http.StatusOK
	}

	return d.loadPrices(ctx, view)
}

func chartSelectionFromQuery(query url.Values) chartSelection {
	selection := chartSelection{
		Symbol: strings.ToUpper(strings.TrimSpace(query.Get("symbol"))),
		Window: strings.ToUpper(strings.TrimSpace(query.Get("range"))),
	}
	if selection.Window == "" {
		selection.Window = "1M"
	}

	if strings.Contains(selection.Symbol, "/") {
		return selection
	}

	selection.Basis = query.Get("price")
	selection.Comparison = strings.ToUpper(strings.TrimSpace(query.Get("compare")))
	selection.ResumeCandles = selection.Comparison != "" && (selection.Basis == "candles" || query.Get("resume") == "candles")

	if selection.Basis == "" || selection.Basis == "candles" && selection.Comparison != "" {
		selection.Basis = "close"
	}

	if query.Has("sma") {
		selection.Averages = new(strings.TrimSpace(query.Get("sma")))
		selection.HideAverages = query.Get("sma_hidden") == "1"
	}

	return selection
}

func (view *chartView) setPriceLinks() {
	target := view.chartSelection
	target.Basis = "close"
	view.Bases = append(view.Bases, target.link("Close", view.Basis == target.Basis))

	target.Basis = "adjusted"
	view.Bases = append(view.Bases, target.link("Adjusted close", view.Basis == target.Basis))

	if view.Comparison == "" {
		target.Basis = "candles"
		view.Bases = append(view.Bases, target.link("Candles", view.Basis == target.Basis))

		return
	}

	target = view.chartSelection
	target.Comparison = ""

	if view.ResumeCandles {
		target.Basis = "candles"
	}

	view.ClearComparison = target.link("Clear comparison", false)
}

func (selection chartSelection) link(label string, selected bool) chart.Range {
	query := "?" + selection.params().Encode()

	return chart.Range{Label: label, Href: chartsRoute + query, Fragment: chartPlotRoute + query, Selected: selected}
}

func (selection chartSelection) params() url.Values {
	params := url.Values{"symbol": {selection.Symbol}, "range": {selection.Window}}
	if selection.Basis != "" {
		params.Set("price", selection.Basis)
	}

	if selection.Comparison != "" {
		params.Set("compare", selection.Comparison)

		if selection.ResumeCandles {
			params.Set("resume", "candles")
		}
	}

	if selection.Averages != nil {
		params.Set("sma", *selection.Averages)

		if selection.HideAverages {
			params.Set("sma_hidden", "1")
		}
	}

	return params
}

func (d chartPage) loadPrices(ctx context.Context, view chartView) (chartView, int) {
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

		return view, http.StatusOK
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

		return view, http.StatusOK
	}

	view.Quote = closingQuote(history, recent)

	options := chart.Options{Ranges: view.Ranges}
	if err := view.configureAverages(ctx, market, history, &options); err != nil {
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

	return view, http.StatusOK
}

func priceChart(renderer *chart.Renderer, history []prices.DailyPrice, basis, currency string, options chart.Options) templ.ComponentFunc {
	if basis == "candles" {
		bars := make([]chart.Candle, 0, len(history))
		for _, row := range history {
			bars = append(bars, chart.Candle{
				Date: row.Date, Open: row.Open, High: row.High, Low: row.Low, Close: row.Close, Volume: row.Volume,
			})
		}

		return func(_ context.Context, w io.Writer) error {
			return renderer.Candles(w, bars, options)
		}
	}

	points := make([]chart.Price, 0, len(history))

	adjusted := basis == "adjusted"

	label := "Close"
	if adjusted {
		label = "Adjusted close"
	}

	for _, row := range history {
		points = append(points, chart.Price{Date: row.Date, Value: closingPrice(row, adjusted)})
	}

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

func closingQuote(history, recent []prices.DailyPrice) *storedQuote {
	latest := history[len(history)-1]
	quote := &storedQuote{Date: latest.Date, Close: fmt.Sprintf("%.2f %s", latest.Close, latest.Currency)}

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

func (d chartPage) marketFailure(ctx context.Context, view chartView, err error) (chartView, int) {
	var status int

	view.Notice, status = d.marketError(ctx, err)

	return view, status
}

func (d chartPage) marketError(ctx context.Context, err error) (string, int) {
	if sqlite.NeedsSetup(err) {
		return "Set up the market database and fetch prices to chart stocks.", http.StatusOK
	}

	if d.logger != nil {
		d.logger.ErrorContext(ctx, "read stored market data", "error", err)
	}

	return "Could not read the local market prices.", http.StatusServiceUnavailable
}

func (d chartPage) forexPlot(ctx context.Context, base, quote, window string, ranges []chart.Range) (templ.ComponentFunc, string) {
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

func (d chartPage) render(ctx context.Context, w http.ResponseWriter, status int, component templ.Component) {
	var body bytes.Buffer

	if err := component.Render(ctx, &body); err != nil {
		if d.logger != nil {
			d.logger.ErrorContext(ctx, "render price chart", "error", err)
		}

		body.Reset()
		body.WriteString("<p role=\"alert\">Could not render the chart.</p>")

		status = http.StatusInternalServerError
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = body.WriteTo(w)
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
