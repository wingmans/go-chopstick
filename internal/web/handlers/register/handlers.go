package register

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"wingman.com/chopstick/internal/platform/sqlite"
	"wingman.com/chopstick/internal/register"
	"wingman.com/chopstick/internal/web/response"
	"wingman.com/chopstick/internal/web/templates/base"
	registerpages "wingman.com/chopstick/internal/web/templates/pages/register"
)

type registerPage struct {
	store  register.Register
	logger *slog.Logger
}

// Register mounts the securities register using the supplied data directory.
func Register(mux *http.ServeMux, dataDir string, logger *slog.Logger) {
	page := registerPage{store: register.At(dataDir), logger: logger}
	mux.HandleFunc("GET "+base.RegisterPath, page.serve)
}

func (p registerPage) serve(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	query := r.URL.Query()
	view := registerpages.View{
		Query: strings.TrimSpace(query.Get("q")),
		ISIN:  strings.TrimSpace(query.Get("isin")),
		CIK:   strings.TrimSpace(query.Get("cik")),
		Date:  query.Get("as_of"),
	}

	status, err := p.load(r, &view)
	switch {
	case errors.Is(err, register.ErrInput):
		view.Notice = err.Error()
	case err != nil && sqlite.NeedsSetup(err):
		view.Notice = "Run chop setup --register to initialize the register."
	case err != nil:
		view.Notice = "The securities register is temporarily unavailable."

		if p.logger != nil {
			p.logger.ErrorContext(ctx, "load securities register", "error", err)
		}
	}

	response.HTML(w, r, p.logger, status, registerpages.Page(ctx, view))
}

func (p registerPage) load(r *http.Request, view *registerpages.View) (int, error) {
	ctx := r.Context()

	snapshot, err := p.store.Snapshot(ctx, view.Date)
	if errors.Is(err, register.ErrInput) {
		return http.StatusBadRequest, err
	}

	if err != nil {
		return http.StatusServiceUnavailable, err
	}

	view.Date, view.Coverage, view.Ready = snapshot.Date, snapshot.Coverage(), true

	view.Batches, err = p.store.BatchStatus(ctx)
	if err != nil {
		return http.StatusServiceUnavailable, err
	}

	if len(view.Batches) > 10 {
		view.Batches = view.Batches[:10]
	}

	if view.ISIN != "" || view.CIK != "" {
		view.References, err = snapshot.Lookup(view.ISIN, view.CIK)
		if err != nil {
			return http.StatusBadRequest, err
		}

		if len(view.References) == 0 {
			view.Notice = "No matching securities for this date."
		}
	}

	view.SetResults(snapshot.Search(view.Query), r.URL.Query().Get("page"))

	return http.StatusOK, nil
}
