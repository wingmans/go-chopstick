package register

import (
	"errors"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"strings"

	"wingmans/chopstick/internal/register"
	"wingmans/chopstick/internal/web/response"
	"wingmans/chopstick/internal/web/templates/base"

	registerpages "wingmans/chopstick/internal/web/templates/pages/register"
)

const resultsPerPage = 25

var errPageFull = errors.New("register page full")

type registerPage struct {
	store  register.Register
	logger *slog.Logger
}

// Register mounts the securities register using the supplied data directory.
func Register(mux *http.ServeMux, dataDir string, logger *slog.Logger) {
	page := registerPage{store: register.At(dataDir), logger: logger}
	mux.HandleFunc("GET "+base.RegisterPath, page.serve)
	mux.HandleFunc("GET "+base.SICOptionsPath, page.sicOptions)
	mux.HandleFunc("GET "+base.CalendarPath, page.calendarReport)
	mux.HandleFunc("GET "+base.CalendarPath+"/{event_id}", page.calendarEvidence)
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
	view := registerpages.View{
		Query: strings.TrimSpace(query.Get("q")),
		SIC:   strings.TrimSpace(query.Get("sic")),
		ISIN:  strings.TrimSpace(query.Get("isin")),
		CIK:   strings.TrimSpace(query.Get("cik")),
		AsOf:  query.Get("as_of"),
	}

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
		}

		return nil
	}

	if view.Query == "" && view.SIC == "" {
		return nil
	}

	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || page < 1 || page > math.MaxInt/resultsPerPage {
		page = 1
	}
	view.Page = page
	toskip := (page - 1) * resultsPerPage
	view.First = toskip + 1
	filter := register.SearchFilter{Query: view.Query, SIC: view.SIC, AsOf: asOf}
	err = p.store.Search(ctx, filter, func(result register.SearchResult) error {
		if toskip > 0 {
			toskip--
			return nil
		}
		if len(view.Results) == resultsPerPage {
			return errPageFull
		}
		view.Results = append(view.Results, result)
		return nil
	})
	if err != nil && !errors.Is(err, errPageFull) {
		return err
	}
	if page > 1 {
		view.Previous = view.URL(page-1, "", "")
	}
	if errors.Is(err, errPageFull) {
		view.Next = view.URL(page+1, "", "")
	}
	if len(view.Results) == 0 {
		view.Notice = "No matching companies or stocks."
	}
	return nil
}
