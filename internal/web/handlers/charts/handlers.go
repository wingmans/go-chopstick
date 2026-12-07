package charts

import (
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"wingman.com/chopstick/internal/web/components/chart"
	"wingman.com/chopstick/internal/web/response"
	"wingman.com/chopstick/internal/web/templates/base"
	chartpages "wingman.com/chopstick/internal/web/templates/pages/charts"
)

type chartPage struct {
	plotLoader
}

// Register mounts the Charts page and its plot fragment.
func Register(mux *http.ServeMux, marketDB, forexDB string, logger *slog.Logger) {
	loader := plotLoader{renderer: chart.New(), marketDB: marketDB, forexDB: forexDB, logger: logger}
	page := chartPage{plotLoader: loader}
	mux.HandleFunc("GET "+base.ChartsPath, page.page)
	mux.HandleFunc("GET "+chartpages.PlotPath, page.fragment)
}

func (d chartPage) page(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	view, status := d.load(ctx, chartSelectionFromQuery(r.URL.Query()))
	search := d.search(ctx, r.URL.Query().Get("q"))

	symbols := d.currencyPairs(ctx)

	w.Header().Set("Cache-Control", "no-store")
	response.HTML(w, r, d.logger, status.httpStatus(), chartpages.Page(ctx, view, search, symbols))
}

func (d chartPage) fragment(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	view, status := d.load(ctx, chartSelectionFromQuery(r.URL.Query()))
	if status == plotReady && view.Symbol != "" {
		params := view.Params()

		if current, err := url.Parse(r.Header.Get("Hx-Current-Url")); err == nil && current.Path == base.ChartsPath {
			if search := current.Query().Get("q"); search != "" {
				params.Set("q", search)
			}
		}

		w.Header().Set("Hx-Replace-Url", base.ChartsPath+"?"+params.Encode())
	}

	w.Header().Set("Cache-Control", "no-store")
	response.HTML(w, r, d.logger, status.httpStatus(), chartpages.Panel(ctx, view))
}

func chartSelectionFromQuery(query url.Values) chartpages.Selection {
	selection := chartpages.Selection{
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

func (status plotStatus) httpStatus() int {
	switch status {
	case plotInvalid:
		return http.StatusBadRequest
	case plotUnavailable:
		return http.StatusServiceUnavailable
	case plotReady:
		return http.StatusOK
	}

	return http.StatusInternalServerError
}
