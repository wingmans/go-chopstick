package site

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	filingforms "wingman.com/chopstick/internal/edgar/filing/forms"
	news "wingman.com/chopstick/internal/edgar/news/store"
)

// DownloadRequester submits one explicit filing acquisition request.
type DownloadRequester interface {
	RequestDownload(ctx context.Context, item news.Item) error
}

// NewsServer serves the small, stream-backed EDGAR news page.
type NewsServer struct {
	store     *news.Store
	logger    *slog.Logger
	requester DownloadRequester
}

// NewNewsServer creates a news page backed by a disposable read model.
func NewNewsServer(store *news.Store, requester DownloadRequester,
	logger *slog.Logger,
) *NewsServer {
	return &NewsServer{
		store:     store,
		logger:    logger,
		requester: requester,
	}
}

func (s *NewsServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/news", "/news/":
		s.index(w, r)
	default:
		if strings.HasPrefix(r.URL.Path, "/news/actions/download/") {
			s.requestDownload(w, r)
		} else {
			http.NotFound(w, r)
		}
	}
}

func (s *NewsServer) index(w http.ResponseWriter, r *http.Request) {
	filter := news.Filter{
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
		http.Error(w, "could not read news", http.StatusInternalServerError)

		if s.logger != nil {
			s.logger.Error("read news", "error", err)
		}

		return
	}

	data := newsPageData{
		Page: pageChrome{
			Title: "EDGAR news", BodyClass: "news-page",
			ActiveSection: "news", UseHTMX: true,
			Styles: []string{"/assets/news.css"},
		},
		Items: items, Filter: filter,
		SupportedForms: filingforms.SupportedFormTypes(),
	}

	ctx := r.Context()

	component := newsPage(ctx, data)
	if isWorkspaceRequest(r) {
		component = newsPageBody(ctx, data)
	} else if strings.EqualFold(r.Header.Get("Hx-Request"), "true") {
		component = newsFeed(ctx, data)
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	if err := component.Render(ctx, w); err != nil &&
		s.logger != nil {
		s.logger.Error("render news", "error", err)
	}
}

func (s *NewsServer) requestDownload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)

		return
	}

	if s.requester == nil {
		http.Error(w, "event publisher unavailable",
			http.StatusServiceUnavailable)

		return
	}

	accession := strings.TrimPrefix(r.URL.Path, "/news/actions/download/")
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
		http.Error(w, "could not read filing", http.StatusInternalServerError)

		return
	}

	if err := s.requester.RequestDownload(
		context.WithoutCancel(r.Context()), item,
	); err != nil {
		http.Error(w, "could not queue filing", http.StatusServiceUnavailable)

		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte("<span class=\"selection selected\">queued</span>"))
}

func shortAccession(accession string) string {
	if len(accession) <= 10 {
		return accession
	}

	return accession[len(accession)-10:]
}
