package filings

import (
	"errors"
	"log/slog"
	"net/http"
	"os"
	"strings"

	"wingman.com/chopstick/internal/constituents"
	filingview "wingman.com/chopstick/internal/edgar/filing"
	filingstore "wingman.com/chopstick/internal/edgar/filing/store"
	"wingman.com/chopstick/internal/edgar/parser"
	"wingman.com/chopstick/internal/web/http/htmx"
	"wingman.com/chopstick/internal/web/http/response"
	"wingman.com/chopstick/internal/web/ui"
)

type handler struct {
	store       *filingstore.Store
	set         constituents.Set
	memberByCIK map[string]constituents.Member
	logger      *slog.Logger
}

// Register mounts the filing search, normalized views, and read API.
func Register(mux *http.ServeMux, store *filingstore.Store, set constituents.Set, logger *slog.Logger) {
	page := handler{store: store, set: set, logger: logger, memberByCIK: make(map[string]constituents.Member)}
	for _, member := range set.Members {
		page.memberByCIK[member.CIK] = member
	}

	mux.HandleFunc("GET "+ui.FilingsPath+"{$}", page.index)
	mux.HandleFunc("GET /companies/{cik}", page.company)
	mux.HandleFunc("GET /filings/{cik}/{accession}", page.detail)
	mux.HandleFunc("GET /api/filings", page.apiFilings)

	script := http.StripPrefix("/assets/", http.FileServerFS(dashboardAssets))

	mux.HandleFunc("GET "+dashboardScriptPath, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		script.ServeHTTP(w, r)
	})
}

func (s handler) index(w http.ResponseWriter, r *http.Request) {
	data, err := s.dashboardData(r)
	if err != nil {
		writeError(w, r, s.logger, err)

		return
	}

	ctx := r.Context()

	component := DashboardPage(ctx, data)

	switch htmx.Target(r) {
	case "dashboard", "div#dashboard":
		component = DashboardResults(ctx, data)
	}

	htmx.VaryByTarget(w)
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

	member := s.memberByCIK[cik]

	dividends, dividendErr := s.store.LoadDividendView(r.Context(), cik)
	if dividendErr != nil && !errors.Is(dividendErr, os.ErrNotExist) {
		writeError(w, r, s.logger, dividendErr)

		return
	}

	title := history.Company
	if member.Ticker != "" {
		title = member.Ticker + " - " + title
	}

	data := CompanyView{
		Page: ui.Page{
			Title: title, BodyClass: "company-page",
			ActivePath: ui.FilingsPath,
		},
		History:       history,
		Ticker:        member.Ticker,
		Dividends:     dividends,
		DividendTable: BuildDividendTable(dividends, history.Years),
		HasDividends:  len(dividends.Events) > 0 || len(dividends.Observations) > 0,
	}

	response.HTML(w, r, s.logger, http.StatusOK, CompanyPage(r.Context(), data))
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

	view, err := s.store.LoadFilingView(r.Context(), cik, accession)
	if errors.Is(err, os.ErrNotExist) {
		http.NotFound(w, r)

		return
	}

	if err != nil {
		writeError(w, r, s.logger, err)

		return
	}

	backURL := "/"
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
		Diagnostics: []parser.ParseDiagnostic{}, Status: view.Counts.Status,
	}

	data := DetailView{
		Page: ui.Page{
			Title:     view.Metadata.FormType + " " + view.Metadata.Accession,
			BodyClass: "detail-page", ActivePath: ui.FilingsPath,
		},
		Filing: viewFiling, Summary: view.Summary,
		Statements: []filingview.StatementView{
			view.Statements.Income, view.Statements.Balance, view.Statements.CashFlow,
		},
		Ratios: view.Ratios, Facts: view.Counts.Facts,
		DocumentCount: view.Counts.Documents, InstanceCount: view.Counts.Instances,
		ContextCount: view.Counts.Contexts, Diagnostics: len(view.Diagnostics),
		BackURL: backURL,
	}
	if dividends, dividendErr := s.store.LoadDividendView(r.Context(), cik); dividendErr == nil {
		data.Dividends = dividends
		data.HasDividends = len(dividends.Events) > 0 || len(dividends.Observations) > 0
	} else if !errors.Is(dividendErr, os.ErrNotExist) {
		writeError(w, r, s.logger, dividendErr)

		return
	}

	response.HTML(w, r, s.logger, http.StatusOK, DetailPage(r.Context(), data))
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
