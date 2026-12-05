package charts

import (
	"net/url"

	"github.com/a-h/templ"
	"wingman.com/chopstick/internal/ingest/prices"
	"wingman.com/chopstick/internal/web/chart"
)

const (
	Route     = "/charts"
	PlotRoute = "/charts/plot"
)

type Selection struct {
	Symbol        string
	Window        string
	Basis         string
	Comparison    string
	ResumeCandles bool
	Averages      *string
	HideAverages  bool
}

type View struct {
	Selection

	Ranges          []chart.Range
	Bases           []chart.Range
	ClearComparison chart.Range
	Quote           *Quote
	Chart           templ.ComponentFunc
	Notice          string
}

type Quote struct {
	Date   string
	Close  string
	Change string
}

type Search struct {
	Query   string
	Matches []prices.Security
	Notice  string
}

func (view *View) SetPriceLinks() {
	target := view.Selection
	target.Basis = "close"
	view.Bases = append(view.Bases, target.Link("Close", view.Basis == target.Basis))

	target.Basis = "adjusted"
	view.Bases = append(view.Bases, target.Link("Adjusted close", view.Basis == target.Basis))

	if view.Comparison == "" {
		target.Basis = "candles"
		view.Bases = append(view.Bases, target.Link("Candles", view.Basis == target.Basis))

		return
	}

	target = view.Selection
	target.Comparison = ""

	if view.ResumeCandles {
		target.Basis = "candles"
	}

	view.ClearComparison = target.Link("Clear comparison", false)
}

func (selection Selection) Link(label string, selected bool) chart.Range {
	query := "?" + selection.Params().Encode()

	return chart.Range{Label: label, Href: Route + query, Fragment: PlotRoute + query, Selected: selected}
}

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
