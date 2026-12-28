package charts

import (
	"net/url"
	"wingmans/chopstick/internal/ingest/prices"
	"wingmans/chopstick/internal/web/components/chart"
	"wingmans/chopstick/internal/web/templates/base"

	"github.com/a-h/templ"
)

// PlotPath serves the plot fragment for a chart selection.
const PlotPath = base.ChartsPath + "/plot"

// ComparisonNoticeID is the target for feedback from the comparison form.
const ComparisonNoticeID = "chart-comparison-notice"

// Selection is the current symbol and chart settings.
type Selection struct {
	Symbol        string
	Window        string
	Basis         string
	Comparison    string
	ResumeCandles bool
	Averages      *string
	HideAverages  bool
}

// View holds the selected plot and its controls.
type View struct {
	Selection

	Ranges           []chart.Range
	Bases            []chart.Range
	ClearComparison  chart.Range
	Quote            *Quote
	Chart            templ.ComponentFunc
	Notice           string
	ComparisonNotice string
	CurrencyNotice   string
}

// Quote is a display-ready closing price.
type Quote struct {
	Date   string
	Close  string
	Change string
}

// SearchResults contains the symbols matching the Charts search.
type SearchResults struct {
	Query   string
	Matches []prices.Security
	Notice  string
}

// SetPriceLinks prepares the available price-series and comparison links.
func (view *View) SetPriceLinks() {
	target := view.Selection
	target.Basis = "close"
	view.Bases = append(view.Bases, target.Link("Close", view.Basis == target.Basis))

	target.Basis = "adjusted"
	view.Bases = append(view.Bases, target.Link("Adjusted close", view.Basis == target.Basis))

	target.Basis = "candles"

	view.Bases = append(view.Bases, target.Link("Candles", view.Basis == target.Basis))
	if view.Comparison == "" {
		return
	}

	target = view.Selection
	target.Comparison = ""

	if view.ResumeCandles {
		target.Basis = "candles"
	}

	view.ClearComparison = target.Link("Clear comparison", false)
}

// Link builds the page and fragment URLs for a selection.
func (selection Selection) Link(label string, selected bool) chart.Range {
	query := "?" + selection.Params().Encode()

	return chart.Range{Label: label, Href: base.ChartsPath + query, Fragment: PlotPath + query, Selected: selected}
}

// Params encodes the current selection as chart URL parameters.
func (selection Selection) Params() url.Values {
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
