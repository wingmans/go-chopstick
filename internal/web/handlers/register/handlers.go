package register

import (
	"errors"
	"log/slog"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"wingmans/chopstick/internal/constituents"
	"wingmans/chopstick/internal/register"
	"wingmans/chopstick/internal/web/response"
	"wingmans/chopstick/internal/web/templates/base"

	registerpages "wingmans/chopstick/internal/web/templates/pages/register"
)

const (
	resultsPerPage = 25
	logoURLPrefix  = base.RegisterPath + "/logos/"
)

type registerPage struct {
	store    register.Register
	logger   *slog.Logger
	logosDir string
}

// Register mounts the securities register using the supplied data directory.
func Register(mux *http.ServeMux, dataDir string, logger *slog.Logger) {
	page := registerPage{store: register.At(dataDir), logger: logger, logosDir: filepath.Join(dataDir, "logos")}
	mux.HandleFunc("GET "+base.RegisterPath, page.serve)
	mux.HandleFunc("GET "+logoURLPrefix+"{file}", page.serveLogo)
	mux.HandleFunc("GET "+base.SICOptionsPath, page.sicOptions)
	mux.HandleFunc("GET "+base.CalendarPath, page.calendarReport)
	mux.HandleFunc("GET "+base.CalendarPath+"/{event_id}", page.calendarEvidence)
	mux.HandleFunc("GET "+base.IndexesPath, page.indexes)
	mux.HandleFunc("GET "+base.IndexesPath+"/{index}", page.indexes)
}

func (p registerPage) serveLogo(w http.ResponseWriter, r *http.Request) {
	cik, svg := strings.CutSuffix(r.PathValue("file"), ".svg")

	file := p.logoFile(cik)
	if !svg || file == "" {
		http.NotFound(w, r)

		return
	}

	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "sandbox")
	http.ServeFile(w, r, file)
}

func (p registerPage) logoFile(cik string) string {
	normalized, err := constituents.NormalizeCIK(cik)
	if err != nil || normalized != cik {
		return ""
	}

	file := filepath.Join(p.logosDir, normalized+".svg")
	if info, err := os.Stat(file); err == nil && info.Mode().IsRegular() {
		return file
	}

	return ""
}

func (p registerPage) logoURL(cik string) string {
	if p.logoFile(cik) == "" {
		return ""
	}

	return logoURLPrefix + cik + ".svg"
}

func (p registerPage) sicOptions(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	options, err := p.store.SICOptions(ctx, r.URL.Query().Get("sic"))
	if err != nil {
		if p.logger != nil {
			p.logger.ErrorContext(ctx, "load SIC options", "error", err)
		}

		response.HTML(w, r, p.logger, http.StatusServiceUnavailable, registerpages.SICOptions(options, err.Error()))

		return
	}

	response.HTML(w, r, p.logger, http.StatusOK, registerpages.SICOptions(options, ""))
}

func (p registerPage) serve(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	query := r.URL.Query()
	if query.Get("clear") == "1" {
		response.HTML(w, r, p.logger, http.StatusOK, registerpages.Page(ctx, registerpages.View{Cleared: true}))

		return
	}

	view := registerpages.View{
		Query:  strings.TrimSpace(query.Get("q")),
		Ticker: strings.TrimSpace(query.Get("ticker")),
		SIC:    strings.TrimSpace(query.Get("sic")),
		ISIN:   strings.TrimSpace(query.Get("isin")),
		CIK:    strings.TrimSpace(query.Get("cik")),
		AsOf:   query.Get("as_of"),
	}
	view.All = query.Has("q") && view.Query == "" && view.Ticker == "" && view.SIC == ""

	status := http.StatusOK

	err := p.load(r, &view)
	switch {
	case errors.Is(err, register.ErrInput):
		status = http.StatusBadRequest
		view.Notice = err.Error()
	case err != nil:
		status = http.StatusServiceUnavailable
		view.Notice = err.Error()

		if p.logger != nil {
			p.logger.ErrorContext(ctx, "load securities register", "error", err)
		}
	}

	response.HTML(w, r, p.logger, status, registerpages.Page(ctx, view))
}

func (p registerPage) load(r *http.Request, view *registerpages.View) error {
	ctx := r.Context()

	asOf, err := register.AsOf(view.AsOf)
	if err != nil {
		return err
	}

	view.AsOf = asOf

	if view.ISIN != "" {
		securities, err := p.store.LoadSecurities(ctx, asOf)
		if err != nil {
			return err
		}

		view.References, err = securities.Lookup(view.ISIN, view.CIK)
		if err != nil {
			return err
		}

		if len(view.References) == 0 {
			view.Notice = "No matching securities for this date."
		}

		return nil
	}

	if view.CIK != "" {
		filter := register.SearchFilter{CIK: view.CIK, AsOf: asOf}
		if err := p.store.Search(ctx, filter, func(result register.SearchResult) error {
			view.Filer = result.Filer

			return nil
		}); err != nil {
			return err
		}

		if view.Filer == nil {
			view.Notice = "No matching company for this date."

			return nil
		}

		view.LogoURL = p.logoURL(view.Filer.CIK)

		view.ProfileTickers = view.Filer.ListingTickers(asOf)
		if len(view.ProfileTickers) == 0 {
			view.ProfileTickers, err = p.store.IndexTickers(ctx, view.Filer.CIK, asOf)
			if err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}

				view.Notice = "Index ticker results may be incomplete."
				if p.logger != nil {
					p.logger.WarnContext(ctx, "load index tickers", "cik", view.Filer.CIK, "error", err)
				}
			}

			view.FromIndex = len(view.ProfileTickers) > 0
		}

		return nil
	}

	if !view.All && view.Query == "" && view.Ticker == "" && view.SIC == "" {
		return nil
	}

	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || page < 1 || page > math.MaxInt/resultsPerPage {
		page = 1
	}

	view.Page = page
	offset := (page - 1) * resultsPerPage
	view.First = offset + 1

	filter := register.SearchFilter{Query: view.Query, Ticker: view.Ticker, SIC: view.SIC, AsOf: asOf}

	view.Results, err = p.store.SearchPage(ctx, filter, offset, resultsPerPage+1)
	if err != nil {
		return err
	}

	if page > 1 {
		view.Previous = view.URL(page-1, "", "")
	}

	if len(view.Results) > resultsPerPage {
		view.Results = view.Results[:resultsPerPage]
		view.Next = view.URL(page+1, "", "")
	}

	if len(view.Results) == 0 {
		view.Notice = "No matching companies or stocks."
	}

	return nil
}
