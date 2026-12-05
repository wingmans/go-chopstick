package charts

import (
	"net/url"

	"github.com/a-h/templ"
	"wingman.com/chopstick/internal/ingest/prices"
	"wingman.com/chopstick/internal/web/chart"
	"wingman.com/chopstick/internal/web/ui"
)

const plotRoute = ui.ChartsPath + "/plot"

type selection struct {
	Symbol        string
	Window        string
	Basis         string
	Comparison    string
	ResumeCandles bool
	Averages      *string
	HideAverages  bool
}

type pageView struct {
	selection

	Ranges          []chart.Range
	Bases           []chart.Range
	ClearComparison chart.Range
	Quote           *chartQuote
	Chart           templ.ComponentFunc
	Notice          string
}

type chartQuote struct {
	Date   string
	Close  string
	Change string
}

type searchResults struct {
	Query   string
	Matches []prices.Security
	Notice  string
}

func (view *pageView) setPriceLinks() {
	target := view.selection
	target.Basis = "close"
	view.Bases = append(view.Bases, target.link("Close", view.Basis == target.Basis))

	target.Basis = "adjusted"
	view.Bases = append(view.Bases, target.link("Adjusted close", view.Basis == target.Basis))

	if view.Comparison == "" {
		target.Basis = "candles"
		view.Bases = append(view.Bases, target.link("Candles", view.Basis == target.Basis))

		return
	}

	target = view.selection
	target.Comparison = ""

	if view.ResumeCandles {
		target.Basis = "candles"
	}

	view.ClearComparison = target.link("Clear comparison", false)
}

func (selection selection) link(label string, selected bool) chart.Range {
	query := "?" + selection.params().Encode()

	return chart.Range{Label: label, Href: ui.ChartsPath + query, Fragment: plotRoute + query, Selected: selected}
}

func (selection selection) params() url.Values {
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
