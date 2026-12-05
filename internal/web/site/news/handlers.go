package news

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	filingforms "wingman.com/chopstick/internal/edgar/filing/forms"
	newsstore "wingman.com/chopstick/internal/edgar/news/store"
	"wingman.com/chopstick/internal/web/http/htmx"
	"wingman.com/chopstick/internal/web/http/response"
	"wingman.com/chopstick/internal/web/ui"
)

const downloadPrefix = ui.NewsPath + "/actions/download/"

// DownloadRequester submits one explicit filing acquisition request.
type DownloadRequester interface {
	RequestDownload(ctx context.Context, item newsstore.Item) error
}

// Handler serves the stream-backed EDGAR news page and its download action.
type Handler struct {
	store     *newsstore.Store
	logger    *slog.Logger
	requester DownloadRequester
}

// NewHandler creates a news page backed by a disposable read model.
func NewHandler(store *newsstore.Store, requester DownloadRequester,
	logger *slog.Logger,
) *Handler {
	return &Handler{
		store:     store,
		logger:    logger,
		requester: requester,
	}
}

// Register mounts News and its download action on the application router.
func (s *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET "+ui.NewsPath, s.index)
	mux.HandleFunc("GET "+ui.NewsPath+"/{$}", s.index)
	mux.HandleFunc("POST "+downloadPrefix+"{accession}", s.requestDownload)
}

func (s *Handler) index(w http.ResponseWriter, r *http.Request) {
	filter := newsstore.Filter{
		Query:     strings.TrimSpace(r.URL.Query().Get("q")),
		CIK:       strings.TrimSpace(r.URL.Query().Get("cik")),
		FormType:  strings.TrimSpace(r.URL.Query().Get("form")),
		Selection: strings.TrimSpace(r.URL.Query().Get("selection")),
		From:      strings.TrimSpace(r.URL.Query().Get("from")),
		To:        strings.TrimSpace(r.URL.Query().Get("to")),
		Limit:     100,
	}

	items, err := s.store.List(r.Context(), filter)
	if err != nil {
		response.Error(w, r, s.logger, http.StatusInternalServerError, "could not read news", err)

		return
	}

	data := pageView{
		Page: ui.Page{
			Title: "EDGAR news", BodyClass: "news-page",
			ActivePath: ui.NewsPath, UseHTMX: true,
		},
		Items: items, Filter: filter,
		SupportedForms: filingforms.SupportedFormTypes(),
	}

	ctx := r.Context()

	component := page(ctx, data)
	if htmx.Target(r) == "feed" {
		component = feed(ctx, data)
	}

	htmx.VaryByTarget(w)
	response.HTML(w, r, s.logger, http.StatusOK, component)
}

func (s *Handler) requestDownload(w http.ResponseWriter, r *http.Request) {
	if s.requester == nil {
		http.Error(w, "event publisher unavailable",
			http.StatusServiceUnavailable)

		return
	}

	accession := r.PathValue("accession")
	if accession == "" || strings.Contains(accession, "/") {
		http.NotFound(w, r)

		return
	}

	item, err := s.store.Get(r.Context(), accession)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)

		return
	}

	if err != nil {
		response.Error(w, r, s.logger, http.StatusInternalServerError, "could not read filing", err)

		return
	}

	if err := s.requester.RequestDownload(
		context.WithoutCancel(r.Context()), item,
	); err != nil {
		response.Error(w, r, s.logger, http.StatusServiceUnavailable, "could not queue filing", err)

		return
	}

	if !htmx.IsRequest(r) {
		http.Redirect(w, r, ui.NewsPath, http.StatusSeeOther)

		return
	}

	response.HTML(w, r, s.logger, http.StatusOK, queued())
}
