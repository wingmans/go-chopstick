package site

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	uitest "github.com/wingmans/htmx-linter"

	"wingman.com/chopstick/internal/constituents"
	filingview "wingman.com/chopstick/internal/edgar/filing"
	dividendview "wingman.com/chopstick/internal/edgar/filing/dividend"
	filingnormalize "wingman.com/chopstick/internal/edgar/filing/normalize"
	filingstore "wingman.com/chopstick/internal/edgar/filing/store"
	news "wingman.com/chopstick/internal/edgar/news/store"
	"wingman.com/chopstick/internal/edgar/parser"
)

func newEmptyTestServer(t *testing.T) *Server {
	t.Helper()

	root := t.TempDir()
	initializeAnalysis(t, root)

	server := NewServer(filepath.Join(root, "parsed"), nil)

	t.Cleanup(func() { _ = server.Close() })

	return server
}

func initializeAnalysis(t *testing.T, root string) {
	t.Helper()

	db, err := filingstore.Initialize(t.Context(), filepath.Join(root, "analysis.db"))
	if err != nil {
		t.Fatal(err)
	}

	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
}

type goldenDetailResults struct {
	Accession string                                  `json:"accession"`
	FormType  string                                  `json:"form_type"`
	Company   string                                  `json:"company"`
	Groups    map[string]map[string]map[string]string `json:"groups"`
}

func TestGoldenDetailPagePreservesSummaryValues(t *testing.T) {
	filingPath := filepath.Join(
		"..", "..", "..", "..", "golden", "formtypes", "sample_10-K.txt",
	)

	filing, err := parser.ParseSubmission(t.Context(), filingPath)
	if err != nil {
		t.Fatal(err)
	}

	resultsFile := filepath.Join(
		"..", "..", "..", "..", "golden", "golden-results.json",
	)

	resultsData, err := os.ReadFile(resultsFile)
	if err != nil {
		t.Fatal(err)
	}

	var expected goldenDetailResults
	if err := json.Unmarshal(resultsData, &expected); err != nil {
		t.Fatal(err)
	}

	requireGoldenIdentity(t, filing, expected)

	view, err := filingnormalize.Build(filing)
	if err != nil {
		t.Fatal(err)
	}

	requireGoldenGroups(t, view, expected.Groups)

	parsedDir := t.TempDir()
	if _, err := parser.SaveParsedFiling(parsedDir, filing); err != nil {
		t.Fatal(err)
	}

	if _, err := filingview.Save(parsedDir, view); err != nil {
		t.Fatal(err)
	}

	analysis, err := filingstore.Initialize(context.Background(), filepath.Join(filepath.Dir(parsedDir), "analysis.db"))
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = analysis.Close() }()

	if err := analysis.SaveFilingView(t.Context(), view); err != nil {
		t.Fatal(err)
	}

	dividendPath := filepath.Join(parsedDir, "0000789019", "dividend-view.json")
	dividends := dividendview.View{
		SchemaVersion: dividendview.SchemaVersion, CIK: "0000789019",
		Company: expected.Company,
		Events: []dividendview.Event{{
			ID: "test-dividend", DeclarationDate: "20260401",
			AmountPerShare: "0.83", Currency: "USD", Type: "cash_common",
			Status: "announced", Confidence: "medium",
		}},
		Observations: []dividendview.Observation{{
			Kind: "cash_paid", Period: "2026-06-30", Value: "1234000000",
		}},
	}

	data, err := json.MarshalIndent(dividends, "", "  ")
	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(dividendPath, data, 0o600); err != nil {
		t.Fatal(err)
	}

	if err := analysis.SaveDividendView(t.Context(), dividends); err != nil {
		t.Fatal(err)
	}

	server := NewServer(parsedDir, nil)
	record := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(context.Background(),
		http.MethodGet, "/filings/789019/"+expected.Accession+
			"?return_to=%2F%3Fq%3DMSFT", nil)
	server.ServeHTTP(record, request)

	if record.Code != http.StatusOK {
		t.Fatalf("details page status=%d body=%s", record.Code,
			record.Body.String())
	}

	body := record.Body.String()
	requireMarkers(t, body,
		"<title>10-K 0001193125-26-323660</title>",
		"<th scope=\"col\">Line item</th>",
		"data-statement=\"Income statement\"",
		"data-statement=\"Balance sheet\"",
		"data-statement=\"Cash flow\"",
		"id=\"key-ratios\"",
		"id=\"filing-documents\"",
		"Raw Filing Inspector",
		"/debug/raw/filings/0000789019/0001193125-26-323660",
		"id=\"financial-summary\"",
		"id=\"dividend-register\"",
		"data-dividend-id=\"test-dividend\"",
		"USD 0.83",
		"<link rel=\"stylesheet\" href=\"/assets/chopstick.css\">",
		"<link rel=\"icon\" href=\"/assets/chopstick.svg\" type=\"image/svg+xml\">",
		"href=\"/?q=MSFT\"",
		"hx-get=\"/?q=MSFT\"",
		"hx-target=\"#workspace\"",
		"data-testid=\"metric-RevenueFromContractWithCustomerExcludingAssessedTax-FY2026\"",
		"Revenue",
		"$331.8B",
		"331839000000",
		"133749000000",
		"758376000000",
		"data-ratio=\"gross_margin\"",
		"67.94%",
	)

	record = httptest.NewRecorder()
	request = httptest.NewRequestWithContext(context.Background(),
		http.MethodGet, "/companies/789019", nil)
	server.ServeHTTP(record, request)

	if record.Code != http.StatusOK {
		t.Fatalf("company page status=%d body=%s", record.Code,
			record.Body.String())
	}

	requireMarkers(t, record.Body.String(),
		"id=\"dividend-register\"", "$0.83/share", "$1.2B")

	body = record.Body.String()
	requireMarkers(t, body,
		"data-statement=\"Income statement\"",
		"data-statement=\"Balance sheet\"",
		"data-statement=\"Cash flow\"",
		"class=\"data-table history-table\"",
		"--value-column-count:",
	)
}

func requireGoldenIdentity(t *testing.T, filing *parser.ParsedFiling,
	expected goldenDetailResults,
) {
	t.Helper()

	if filing.Metadata.Accession != expected.Accession ||
		filing.Metadata.FormType != expected.FormType {
		t.Fatalf("golden identity changed: accession=%s form=%s",
			filing.Metadata.Accession, filing.Metadata.FormType)
	}

	if len(filing.Metadata.Filers) == 0 ||
		filing.Metadata.Filers[0].Name != expected.Company {
		t.Fatalf("golden company changed: got %q", filing.Metadata.Filers)
	}
}

func requireGoldenGroups(t *testing.T, view filingview.View,
	expected map[string]map[string]map[string]string,
) {
	t.Helper()

	for groupName, expectedRows := range expected {
		group := summaryGroupByTitle(view.Summary, groupName)
		if group == nil {
			t.Fatalf("summary group %q is missing", groupName)
		}

		for concept, expectedValues := range expectedRows {
			row := summaryRowByConcept(group.Rows, concept)
			if row == nil {
				t.Fatalf("summary concept %q is missing from %q", concept,
					groupName)
			}

			for period, expectedValue := range expectedValues {
				actual, ok := row.Values[period]
				if !ok || actual.Nil || actual.Value != expectedValue {
					t.Fatalf("%s %s %s: got %+v, want %q", groupName,
						concept, period, actual, expectedValue)
				}
			}
		}
	}
}

func requireMarkers(t *testing.T, body string, markers ...string) {
	t.Helper()

	for _, marker := range markers {
		if !strings.Contains(body, marker) {
			t.Errorf("page is missing %q", marker)
		}
	}
}

func TestIndexPageIncludesSearchBreadcrumb(t *testing.T) {
	t.Parallel()

	server := newEmptyTestServer(t)
	record := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)

	server.ServeHTTP(record, request)

	if record.Code != http.StatusOK {
		t.Fatalf("index status=%d body=%s", record.Code, record.Body.String())
	}

	body := record.Body.String()
	for _, marker := range []string{
		"class=\"application-shell\"",
		"class=\"module-sidebar\"",
		"aria-label=\"Web modules\"",
		"href=\"/ownership\"",
		"href=\"/news\"",
		"href=\"/status\"",
		"id=\"search-breadcrumb\"",
		"aria-label=\"Search breadcrumb\"",
		"All filings",
		"hx-get=\"/\"",
		"hx-target=\"#dashboard\"",
		"class=\"search-button\" type=\"submit\"",
		"<table class=\"data-table\">",
		"<th scope=\"col\">Ticker</th>",
		"<link rel=\"icon\" href=\"/assets/chopstick.svg\" type=\"image/svg+xml\">",
		"<link rel=\"stylesheet\" href=\"/assets/chopstick.css\">",
		"<script src=\"/assets/htmx.min.js\"></script>",
		"<script src=\"/assets/dashboard.js\"></script>",
	} {
		if !strings.Contains(body, marker) {
			t.Errorf("index page is missing %q", marker)
		}
	}

	if count := strings.Count(body, `rel="stylesheet"`); count != 1 {
		t.Errorf("index stylesheets = %d, want 1", count)
	}
}

func TestPublicModulesArePrimaryNavigation(t *testing.T) {
	t.Parallel()

	record := requestServer(t, newEmptyTestServer(t), "/")
	body := record.Body.String()

	for _, route := range publicModuleRoutes() {
		if !strings.Contains(body, `href="`+route+`"`) {
			t.Errorf("public module %q is not linked", route)
		}
	}

	start := strings.Index(body, `<aside class="module-sidebar"`)
	if start < 0 {
		t.Fatal("page has no module sidebar")
	}

	end := strings.Index(body[start:], `</aside>`)
	if end < 0 {
		t.Fatal("page has no module sidebar")
	}

	sidebar := body[start : start+end]
	if strings.Contains(sidebar, "hx-") {
		t.Error("top-level module navigation must load complete pages")
	}

	for _, route := range []string{"/api/", "/debug/"} {
		if strings.Contains(sidebar, route) {
			t.Errorf("non-navigation route %q appears in sidebar", route)
		}
	}
}

func TestContextualPagesAreLinkedFromParents(t *testing.T) {
	server := newCIKTestServer(t)

	dashboard := requestServer(t, server, "/?q=MSFT").Body.String()
	requireMarkers(t, dashboard,
		`href="/companies/0000789019"`,
		`href="/filings/0000789019/0001193125-26-027207`,
	)

	ownership := requestServer(t, server, "/ownership").Body.String()
	requireMarkers(t, ownership, `href="/ownership/companies/0000789019"`)

	detail := requestServer(t, server, "/filings/789019/0001193125-26-027207").Body.String()
	requireMarkers(t, detail, `href="/debug/raw/filings/0000789019/0001193125-26-027207"`)
}

func TestApplicationRoutesModulesOnOneHandler(t *testing.T) {
	t.Parallel()

	server := newEmptyTestServer(t)
	server.MountNews(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/news" {
			t.Errorf("news path = %q", r.URL.Path)
		}

		_, _ = w.Write([]byte("news module"))
	}))

	for path, marker := range map[string]string{
		"/":       "EDGAR / local filings",
		"/news":   "news module",
		"/status": "Operational status",
	} {
		record := httptest.NewRecorder()
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
		server.ServeHTTP(record, request)

		if record.Code != http.StatusOK {
			t.Errorf("GET %s status = %d", path, record.Code)
		}

		if !strings.Contains(record.Body.String(), marker) {
			t.Errorf("GET %s is missing %q", path, marker)
		}
	}
}

func TestNewsPageUsesConsolidatedRoutes(t *testing.T) {
	t.Parallel()

	store, _, err := news.Initialize(t.Context(),
		filepath.Join(t.TempDir(), "news.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()

	if err := store.Apply(t.Context(), 1, "filing.news:test",
		news.Item{
			AccessionNumber: "0001193125-26-027207", CIK: "789019",
			CompanyName: "Microsoft Corporation", FormType: "10-K",
			FilingDate: "2026-01-01",
			FilingURL:  "https://www.sec.gov/Archives/test.txt",
			SourceFeed: "test", Selected: true,
		}); err != nil {
		t.Fatal(err)
	}

	server := newEmptyTestServer(t)
	server.MountNews(NewNewsServer(store, nil, nil))

	record := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet,
		"/news", nil)
	server.ServeHTTP(record, request)

	if record.Code != http.StatusOK {
		t.Fatalf("news status = %d body=%s", record.Code,
			record.Body.String())
	}

	requireMarkers(t, record.Body.String(),
		"action=\"/news\"", "href=\"/ownership\"",
		"href=\"/status\"", "/assets/chopstick.css",
		`href="https://www.sec.gov/Archives/test.txt"`,
		`href="/viewer/0000789019/0001193125-26-027207/"`,
		`class="viewer-button"`)

	if count := strings.Count(record.Body.String(), `rel="stylesheet"`); count != 1 {
		t.Errorf("news stylesheets = %d, want 1", count)
	}

	uitest.ParsePage(t, record.Code, record.Header(), record.Body.String()).Lint(uitest.DefaultLintConfig())
}

func TestIndexPageWithoutFiltersDoesNotLoadFilings(t *testing.T) {
	t.Parallel()

	parsedDir := t.TempDir()

	brokenDir := filepath.Join(parsedDir, "0000789019", "0001193125-26-000001")
	if err := os.MkdirAll(brokenDir, 0o750); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(brokenDir, "filing.json"),
		[]byte("{not-json"), 0o600); err != nil {
		t.Fatal(err)
	}

	initializeAnalysis(t, filepath.Dir(parsedDir))

	server := NewServer(parsedDir, nil)
	record := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)

	server.ServeHTTP(record, request)

	if record.Code != http.StatusOK {
		t.Fatalf("index status=%d body=%s", record.Code, record.Body.String())
	}
}

func TestCompanyPageRealNVIDIASmoke(t *testing.T) {
	t.Parallel()

	parsedDir := filepath.Join("..", "..", "..", "..", "data", "parsed")
	if _, err := os.Stat(filepath.Join(parsedDir, "0001045810")); err != nil {
		t.Skip("local NVIDIA parsed data is not available")
	}

	if _, err := os.Stat(filepath.Join(filepath.Dir(parsedDir), "analysis.db")); err != nil {
		t.Skip("local NVIDIA analysis database is not available")
	}

	analysis, err := filingstore.Initialize(context.Background(), filepath.Join(filepath.Dir(parsedDir), "analysis.db"))
	if err != nil {
		t.Skip("local NVIDIA analysis database cannot be opened")
	}

	views, err := analysis.ListFilingViews(t.Context())
	_ = analysis.Close()

	if err != nil {
		t.Skip("local NVIDIA analysis database cannot be read")
	}

	history, err := filingview.BuildCompanyHistory(views, "0001045810")
	if err != nil || len(history.Years) == 0 {
		t.Skip("local NVIDIA annual history is not available")
	}

	server, err := NewConfiguredServer(parsedDir, "", "", nil)
	if err != nil {
		t.Skipf("local web databases cannot be opened: %v", err)
	}

	t.Cleanup(func() { _ = server.Close() })

	record := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(
		context.Background(), http.MethodGet, "/companies/0001045810", nil)

	server.ServeHTTP(record, request)

	if record.Code != http.StatusOK {
		t.Fatalf("company status=%d body=%s", record.Code, record.Body.String())
	}
}

func summaryGroupByTitle(groups []filingview.SummaryGroup, title string) *filingview.SummaryGroup {
	for index := range groups {
		if groups[index].Title == title {
			return &groups[index]
		}
	}

	return nil
}

func summaryRowByConcept(rows []filingview.FactSeries, concept string) *filingview.FactSeries {
	for index := range rows {
		if rows[index].Concept == concept {
			return &rows[index]
		}
	}

	return nil
}

func newCIKTestServer(t *testing.T) *Server {
	t.Helper()

	parsedDir := t.TempDir()

	filing := &parser.ParsedFiling{
		SchemaVersion: parser.ParsedSchemaVersion,
		ParserVersion: parser.ParserVersion,
		Metadata: parser.FilingMetadata{
			CIK: "789019", Accession: "0001193125-26-027207", FormType: "10-Q", FilingDate: "20260913",
			ReportDate: "20260912", Items: []string{}, Header: []string{},
			Filers: []parser.SubmissionFiler{
				{CIK: "789019", Name: "Example Corp.", Header: []string{}},
			},
		},
		SourcePath: "", SourceBase: "", SourceSHA256: "",
		Documents:   []parser.SubmissionDocument{},
		Instances:   []parser.XBRLInstance{},
		Diagnostics: []parser.ParseDiagnostic{},
		Status:      parser.ParseComplete,
	}
	if _, err := parser.SaveParsedFiling(parsedDir, filing); err != nil {
		t.Fatalf("SaveParsedFiling returned error: %v", err)
	}

	view, err := filingnormalize.Build(filing)
	if err != nil {
		t.Fatalf("filingnormalize.Build returned error: %v", err)
	}

	if _, err := filingview.Save(parsedDir, view); err != nil {
		t.Fatalf("filingview.Save returned error: %v", err)
	}

	analysis, err := filingstore.Initialize(context.Background(), filepath.Join(filepath.Dir(parsedDir), "analysis.db"))
	if err != nil {
		t.Fatalf("filingstore.Open returned error: %v", err)
	}

	if err := analysis.SaveFilingView(t.Context(), view); err != nil {
		t.Fatalf("SaveFilingView returned error: %v", err)
	}

	if err := analysis.Close(); err != nil {
		t.Fatalf("filingstore.Close returned error: %v", err)
	}

	setDir := t.TempDir()

	var setData bytes.Buffer

	set := constituents.Set{
		Name: "golden", AsOf: "2026-09-14", Source: "test",
		Members: []constituents.Member{{
			CIK: "0000789019", Ticker: "MSFT", Name: "Microsoft Corporation",
		}},
	}
	if err := set.WriteJSON(&setData); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(setDir, "golden.json"),
		setData.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}

	server, err := NewConfiguredServer(parsedDir, setDir, "golden", nil)
	if err != nil {
		t.Fatal(err)
	}

	return server
}

func TestServerFiltersByCIK(t *testing.T) {
	server := newCIKTestServer(t)
	for _, test := range []struct{ name, cik string }{{"unpadded", "789019"}, {"padded", "0000789019"}} {
		t.Run(test.name, func(t *testing.T) {
			requireResponse(t, requestServer(t, server,
				"/api/filings?cik="+test.cik), "0001193125-26-027207")
		})
	}
}

func TestServerFiltersByTicker(t *testing.T) {
	requireResponse(t, requestServer(t, newCIKTestServer(t),
		"/api/filings?q=MSFT"), `"ticker":"MSFT"`)
}

func TestServerRendersDetails(t *testing.T) {
	requireResponse(t, requestServer(t, newCIKTestServer(t),
		"/filings/789019/0001193125-26-027207"), "XBRL facts")
}

func TestRawFilingInspectorIsolatedFromAnalyticalRoutes(t *testing.T) {
	server := newCIKTestServer(t)

	requireResponse(t, requestServer(t, server,
		"/debug/raw/filings/789019/0001193125-26-027207"),
		"Raw Filing Inspector", "Debug data")

	legacy := requestServer(t, server,
		"/filings/789019/0001193125-26-027207/documents/0")
	if legacy.Code != http.StatusNotFound {
		t.Fatalf("legacy raw route status=%d body=%s", legacy.Code,
			legacy.Body.String())
	}
}

func TestRawFilingInspectorReportsMissingRawData(t *testing.T) {
	server := newEmptyTestServer(t)

	record := requestServer(t, server,
		"/debug/raw/filings/789019/0001193125-26-027207")
	if record.Code != http.StatusNotFound ||
		!strings.Contains(record.Body.String(), "raw filing unavailable") {
		t.Fatalf("missing raw filing: status=%d body=%s", record.Code,
			record.Body.String())
	}
}

func TestServerRendersDashboard(t *testing.T) {
	record := requestServer(t, newCIKTestServer(t), "/?q=MSFT")
	requireResponse(t, record, "id=\"dashboard\"", "value=\"MSFT\"",
		"0001193125-26-027207")
}

func TestServerServesAssets(t *testing.T) {
	server := newCIKTestServer(t)
	for _, test := range []struct{ path, contentType, marker string }{
		{"/assets/htmx.min.js", "text/javascript", `version="4.0.0"`},
		{
			"/assets/dashboard.js", "text/javascript",
			`const searchTrailKey = "edgar.search-trail.v1"`,
		},
		{"/assets/chopstick.css", "text/css", "body.detail-page"},
		{"/assets/chopstick.svg", "image/svg+xml", "<svg"},
	} {
		t.Run(test.path, func(t *testing.T) {
			record := requestServer(t, server, test.path)
			if record.Code != http.StatusOK ||
				!strings.Contains(record.Header().Get("Content-Type"), test.contentType) ||
				!strings.Contains(record.Body.String(), test.marker) {
				t.Fatalf("asset failed: status=%d headers=%v body=%s", record.Code, record.Header(), record.Body.String())
			}
		})
	}
}

// requestServer sends an HTTP request to the given server and returns the response recorder.
func requestServer(t *testing.T, server http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()

	record := httptest.NewRecorder()
	server.ServeHTTP(record, httptest.NewRequestWithContext(
		context.Background(), http.MethodGet, path, nil))

	return record
}

// requireResponse asserts that the HTTP response has the expected status code and contains the specified markers in the body.
func requireResponse(t *testing.T, record *httptest.ResponseRecorder,
	markers ...string,
) {
	t.Helper()

	if record.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", record.Code, record.Body.String())
	}

	for _, marker := range markers {
		if !strings.Contains(record.Body.String(), marker) {
			t.Fatalf("body missing %q: %s", marker, record.Body.String())
		}
	}
}
