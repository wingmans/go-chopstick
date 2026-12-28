package news

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/web/response"
	"wingmans/chopstick/internal/web/templates/base"

	filingforms "wingmans/chopstick/internal/edgar/filing/forms"
	pollingstore "wingmans/chopstick/internal/ingest/edgar/polling/store"
	newspages "wingmans/chopstick/internal/web/templates/pages/news"
)

// DownloadRequester submits one explicit filing acquisition request.
type DownloadRequester interface {
	RequestDownload(ctx context.Context, accession string) error
}

// Handler serves the filing catalog and its download action.
type Handler struct {
	store      *pollingstore.Store
	filingsDir string
	logger     *slog.Logger
	requester  DownloadRequester
}

// NewHandler creates a news page backed by the filing catalog.
func NewHandler(store *pollingstore.Store, filingsDir string, requester DownloadRequester,
	logger *slog.Logger,
) *Handler {
	return &Handler{
		store:      store,
		filingsDir: filingsDir,
		logger:     logger,
		requester:  requester,
	}
}

// Register mounts News and its download action on the application router.
func (s *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET "+base.NewsPath, s.index)
	mux.HandleFunc("GET "+base.NewsPath+"/{$}", s.index)
	mux.HandleFunc("POST "+newspages.DownloadPrefix+"{accession}", s.requestDownload)
}

func (s *Handler) index(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	cleared := query.Get("clear") == "1"
	if cleared {
		query = nil
	}

	topic := strings.TrimSpace(query.Get("topic"))

	topicForms := sec.NewsCandidateForms(topic)
	if len(topicForms) == 0 {
		topic = ""
	}

	filter := pollingstore.FilingFilter{
		Query:      strings.TrimSpace(query.Get("q")),
		CIK:        strings.TrimSpace(query.Get("cik")),
		FormType:   strings.TrimSpace(query.Get("form")),
		TopicForms: topicForms,
		From:       strings.TrimSpace(query.Get("from")),
		To:         strings.TrimSpace(query.Get("to")),
	}

	var filings []pollingstore.Filing

	if !cleared {
		var err error

		filings, err = s.store.ListFilings(r.Context(), filter)
		if err != nil {
			response.Error(w, r, s.logger, http.StatusInternalServerError, "could not read news", err)

			return
		}
	}

	data := newspages.View{
		Items: make([]newspages.Item, 0, len(filings)), Filter: filter,
		Topic: topic, Cleared: cleared,
		SupportedForms: slices.Concat(filingforms.SupportedFormTypes(),
			sec.NewsCandidateForms(sec.IPOCandidates), sec.NewsCandidateForms(sec.SpinoffCandidates)),
	}
	for _, filing := range filings {
		size, err := sec.RawFilingSize(s.filingsDir, filing.AccessionNumber+".txt")
		if err != nil && s.logger != nil {
			s.logger.WarnContext(r.Context(), "inspect news cache", "accession", filing.AccessionNumber, "error", err)
		}

		data.Items = append(data.Items, newspages.Item{
			Filing: filing, Cached: size > 0, CacheUnavailable: err != nil,
			Topic: sec.NewsCandidateTopic(filing.FormType),
		})
	}

	ctx := r.Context()

	component := newspages.Page(ctx, data)

	switch response.HTMXTarget(r) {
	case "feed", "section#feed":
		component = newspages.Feed(ctx, data)
	}

	w.Header().Add("Vary", "HX-Request, HX-Target")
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

	_, err := s.store.GetFiling(r.Context(), accession)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)

		return
	}

	if err != nil {
		response.Error(w, r, s.logger, http.StatusInternalServerError, "could not read filing", err)

		return
	}

	if err := s.requester.RequestDownload(
		context.WithoutCancel(r.Context()), accession,
	); err != nil {
		response.Error(w, r, s.logger, http.StatusServiceUnavailable, "could not queue filing", err)

		return
	}

	if !response.IsHTMX(r) {
		http.Redirect(w, r, base.NewsPath, http.StatusSeeOther)

		return
	}

	response.HTML(w, r, s.logger, http.StatusOK, newspages.Queued())
}
