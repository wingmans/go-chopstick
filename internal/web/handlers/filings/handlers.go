package filings

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strings"
	"wingmans/chopstick/internal/constituents"
	"wingmans/chopstick/internal/edgar/parser"
	"wingmans/chopstick/internal/web/response"
	"wingmans/chopstick/internal/web/templates/base"

	filingview "wingmans/chopstick/internal/edgar/filing"
	filingstore "wingmans/chopstick/internal/edgar/filing/store"
	pollingstore "wingmans/chopstick/internal/ingest/edgar/polling/store"
	filingpages "wingmans/chopstick/internal/web/templates/pages/filings"
)

type handler struct {
	store        *filingstore.Store
	analysisPath string
	catalog      *pollingstore.Store
	set          constituents.Set
	logger       *slog.Logger
}

// Register mounts the filing search, normalized views, review action and read API.
func Register(mux *http.ServeMux, store *filingstore.Store, analysisPath string,
	catalog *pollingstore.Store, set constituents.Set, logger *slog.Logger,
) {
	page := handler{store: store, analysisPath: analysisPath, catalog: catalog, set: set, logger: logger}

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		target := url.URL{Path: base.FilingsPath, RawQuery: r.URL.RawQuery}
		http.Redirect(w, r, target.RequestURI(), http.StatusFound)
	})
	mux.HandleFunc("GET "+base.FilingsPath, page.index)
	mux.HandleFunc("GET /companies/{cik}", page.company)
	mux.HandleFunc("GET /filings/{cik}/{accession}", page.detail)
	mux.Handle("POST /filings/{cik}/{accession}", http.NewCrossOriginProtection().Handler(http.HandlerFunc(page.dismiss)))
	mux.HandleFunc("GET /api/filings", page.apiFilings)
}

func (s handler) index(w http.ResponseWriter, r *http.Request) {
	data, err := s.dashboardData(r)
	if err != nil {
		writeError(w, r, s.logger, err)

		return
	}

	ctx := r.Context()

	component := filingpages.DashboardPage(ctx, data)

	switch response.HTMXTarget(r) {
	case "dashboard", "div#dashboard":
		component = filingpages.DashboardResults(ctx, data)
	}

	w.Header().Add("Vary", "HX-Request, HX-Target")
	response.HTML(w, r, s.logger, http.StatusOK, component)
}

// company handles requests to view a specific company's page.
func (s handler) company(w http.ResponseWriter, r *http.Request) {
	cik := canonicalCIK(r.PathValue("cik"))
	if cik == "" {
		http.NotFound(w, r)

		return
	}

	history, err := s.companyHistory(r.Context(), cik)
	if errors.Is(err, os.ErrNotExist) {
		http.NotFound(w, r)

		return
	}

	if err != nil {
		writeError(w, r, s.logger, err)

		return
	}

	if len(history.Years) == 0 {
		http.NotFound(w, r)

		return
	}

	member := s.set.MembersByCIK("")[cik]

	dividends, dividendErr := s.store.LoadDividendView(r.Context(), cik)
	if dividendErr != nil && !errors.Is(dividendErr, os.ErrNotExist) {
		writeError(w, r, s.logger, dividendErr)

		return
	}

	title := history.Company
	if member.Ticker != "" {
		title = member.Ticker + " - " + title
	}

	data := filingpages.CompanyView{
		Title:         title,
		History:       history,
		Ticker:        member.Ticker,
		Dividends:     dividends,
		DividendTable: filingpages.BuildDividendTable(dividends, history.Years),
		HasDividends:  len(dividends.Events) > 0 || len(dividends.Observations) > 0,
	}

	response.HTML(w, r, s.logger, http.StatusOK, filingpages.CompanyPage(r.Context(), data))
}

// apiFilings handles requests to the /api/filings endpoint, returning the filtered filings as JSON.
func (s handler) apiFilings(w http.ResponseWriter, r *http.Request) {
	data, err := s.dashboardData(r)
	if err != nil {
		writeError(w, r, s.logger, err)

		return
	}

	response.JSON(w, r, s.logger, data)
}

func (s handler) detail(w http.ResponseWriter, r *http.Request) {
	cik, accession, err := normalizeFilingKey(r.PathValue("cik"), r.PathValue("accession"))
	if err != nil {
		http.NotFound(w, r)

		return
	}

	view, reviewKey, err := s.store.LoadFilingDetail(r.Context(), cik, accession)
	if errors.Is(err, os.ErrNotExist) {
		http.NotFound(w, r)

		return
	}

	if err != nil {
		writeError(w, r, s.logger, err)

		return
	}

	backURL := base.FilingsPath
	if candidate := r.URL.Query().Get("return_to"); validReturnURL(candidate) {
		backURL = candidate
	}

	viewFiling := &parser.ParsedFiling{
		SchemaVersion: parser.ParsedSchemaVersion,
		ParserVersion: view.ParserVersion,
		SourcePath:    view.SourcePath,
		SourceBase:    "",
		SourceSHA256:  view.SourceSHA256,
		Metadata: parser.FilingMetadata{
			Accession: view.Metadata.Accession, CIK: view.Metadata.CIK,
			FormType: view.Metadata.FormType, FilingDate: view.Metadata.FilingDate,
			ReportDate: view.Metadata.ReportDate,
			Filers:     []parser.SubmissionFiler{{CIK: view.Metadata.CIK, Name: view.Metadata.Company, Header: []string{}}},
			Items:      []string{}, Header: []string{},
		},
		Documents: view.Documents, Instances: []parser.XBRLInstance{},
		Diagnostics: view.Diagnostics, Status: view.Counts.Status,
	}

	data := filingpages.DetailView{
		Filing: viewFiling, Summary: view.Summary,
		Statements: []filingview.StatementView{
			view.Statements.Income, view.Statements.Balance, view.Statements.CashFlow,
		},
		Ratios: view.Ratios, Facts: view.Counts.Facts,
		DocumentCount: view.Counts.Documents, InstanceCount: view.Counts.Instances,
		ContextCount: view.Counts.Contexts, Diagnostics: len(view.Diagnostics),
		BackURL: backURL, ReviewKey: reviewKey,
	}
	if dividends, dividendErr := s.store.LoadDividendView(r.Context(), cik); dividendErr == nil {
		data.Dividends = dividends
		data.HasDividends = len(dividends.Events) > 0 || len(dividends.Observations) > 0
	} else if !errors.Is(dividendErr, os.ErrNotExist) {
		writeError(w, r, s.logger, dividendErr)

		return
	}

	response.HTML(w, r, s.logger, http.StatusOK, filingpages.DetailPage(r.Context(), data))
}

func (s handler) dismiss(w http.ResponseWriter, r *http.Request) {
	cik, accession, err := normalizeFilingKey(r.PathValue("cik"), r.PathValue("accession"))
	if err != nil {
		http.NotFound(w, r)

		return
	}

	if err := r.ParseForm(); err != nil || len(r.PostForm["review"]) != 1 || r.PostForm.Get("review") == "" {
		http.Error(w, "missing review", http.StatusBadRequest)

		return
	}

	changed, err := filingstore.DismissReview(r.Context(), s.analysisPath, cik, accession, r.PostForm.Get("review"))
	if err != nil {
		writeError(w, r, s.logger, err)

		return
	}

	if !changed {
		http.Error(w, "Review changed or closed. Reload the filing.", http.StatusConflict)

		return
	}

	http.Redirect(w, r, r.URL.RequestURI(), http.StatusSeeOther)
}

func validReturnURL(value string) bool {
	return strings.HasPrefix(value, "/") && !strings.HasPrefix(value, "//") &&
		!strings.ContainsAny(value, "\r\n")
}

func writeError(w http.ResponseWriter, r *http.Request, logger *slog.Logger, err error) {
	if errors.Is(err, os.ErrNotExist) {
		response.Error(w, r, logger, http.StatusNotFound, "filing not found", err)

		return
	}

	response.Error(w, r, logger, http.StatusInternalServerError, "internal server error", err)
}
