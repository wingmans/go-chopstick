package site

import (
	"bytes"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	registerpages "wingman.com/chopstick/internal/web/internal/site/templates/pages/register"

	"wingman.com/chopstick/internal/platform/appdata"
	"wingman.com/chopstick/internal/platform/sqlite"
	"wingman.com/chopstick/internal/register"
)

type registerPage struct {
	store  register.Register
	logger *slog.Logger
}

func localRegister() register.Register {
	return register.At(appdata.Root())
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

	var body bytes.Buffer
	if err := registerpages.Page(ctx, view).Render(ctx, &body); err != nil {
		http.Error(w, "Could not render securities register", http.StatusInternalServerError)

		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = body.WriteTo(w)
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
