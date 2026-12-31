package filings_test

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
	"wingmans/chopstick/internal/constituents"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/edgar/parser"
	"wingmans/chopstick/internal/web/handlers/filings"
	"wingmans/chopstick/internal/web/site"

	uitest "github.com/wingmans/htmx-linter"

	filingview "wingmans/chopstick/internal/edgar/filing"
	dividendview "wingmans/chopstick/internal/edgar/filing/dividend"
	filingnormalize "wingmans/chopstick/internal/edgar/filing/normalize"
	filingstore "wingmans/chopstick/internal/edgar/filing/store"
	pollingstore "wingmans/chopstick/internal/ingest/edgar/polling/store"
)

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

	analysis, err := filingstore.Initialize(t.Context(), filepath.Join(filepath.Dir(parsedDir), "analysis.db"))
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

	server := openFixtureServer(t, parsedDir, "", "")
	record := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(context.Background(),
		http.MethodGet, "/filings/789019/"+expected.Accession+
			"?return_to=%2Ffilings%3Fq%3DMSFT", nil)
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
		"<link rel=\"stylesheet\" href=\"/assets/css/chopstick.css\">",
		"<link rel=\"icon\" href=\"/assets/image/chopstick.svg\" type=\"image/svg+xml\">",
		"href=\"/filings?q=MSFT\"",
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
		"class=\"data-table financial-table history-table\"",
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

func TestContextualPagesAreLinkedFromParents(t *testing.T) {
	server := newCIKTestServer(t)

	dashboard := requestServer(t, server, "/filings?q=MSFT").Body.String()
	requireMarkers(t, dashboard,
		`href="/companies/0000789019"`,
		`href="/filings/0000789019/0001193125-26-027207`,
	)

	ownership := requestServer(t, server, "/ownership").Body.String()
	requireMarkers(t, ownership, `href="/ownership/companies/0000789019"`)

	detail := requestServer(t, server, "/filings/789019/0001193125-26-027207").Body.String()
	requireMarkers(t, detail, `href="/debug/raw/filings/0000789019/0001193125-26-027207"`)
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

	server := openFixtureServer(t, parsedDir, "", "")
	record := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/filings", nil)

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

	analysis, err := filingstore.OpenReadOnly(t.Context(), filepath.Join(filepath.Dir(parsedDir), "analysis.db"))
	if err != nil {
		t.Skip("local NVIDIA analysis database cannot be opened")
	}

	views, err := analysis.ListAnnualFilingViews(t.Context(), "0001045810")
	_ = analysis.Close()

	if err != nil {
		t.Skip("local NVIDIA analysis database cannot be read")
	}

	history, err := filingview.BuildCompanyHistory(views, "0001045810")
	if err != nil || len(history.Years) == 0 {
		t.Skip("local NVIDIA annual history is not available")
	}

	server, err := site.Open(t.Context(), site.Config{
		ParsedDir: parsedDir, AnalysisDB: filepath.Join(filepath.Dir(parsedDir), "analysis.db"),
	}, nil, nil)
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

func newCIKTestServer(t *testing.T, additional ...constituents.Member) *site.Server {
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

	analysis, err := filingstore.Initialize(t.Context(), filepath.Join(filepath.Dir(parsedDir), "analysis.db"))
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

	set.Members = append(set.Members, additional...)
	if err := set.WriteJSON(&setData); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(setDir, "golden.json"),
		setData.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}

	server := openFixtureServer(t, parsedDir, setDir, "golden")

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

func TestMultiClassTickerSelection(t *testing.T) {
	server := newCIKTestServer(t, constituents.Member{CIK: "789019", Ticker: "ZZZ", Name: "Microsoft Corporation"})
	for _, test := range []struct{ query, ticker string }{
		{"q=msft", "MSFT"}, {"q=ZZZ", "ZZZ"}, {"q=Microsoft", ""}, {"cik=789019", ""},
	} {
		requireResponse(t, requestServer(t, server, "/api/filings?"+test.query),
			`"ticker":"`+test.ticker+`"`, "0001193125-26-027207")
	}

	requireResponse(t, requestServer(t, server, "/filings?q=msft"), "<td>MSFT</td>")
	requireResponse(t, requestServer(t, server, "/ownership/companies/789019"), "<h1>Microsoft Corporation</h1>")
}

func TestFilingDetailWithholdsCalculationsWithUnresolvedUnits(t *testing.T) {
	root := t.TempDir()

	db, err := filingstore.Initialize(t.Context(), filepath.Join(root, "analysis.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	parsed := filepath.Join(root, "parsed")
	mux := openFixtureServer(t, parsed, "", "")

	for _, unit := range []string{"usd", "missing", ""} {
		fact := func(concept, context, value string) parser.Fact {
			return parser.Fact{
				Concept:    parser.QName{Namespace: "http://fasb.org/us-gaap/2024", Local: concept},
				ContextRef: context, Value: value, UnitRef: unit,
			}
		}

		source := &parser.ParsedFiling{
			Metadata: parser.FilingMetadata{
				CIK: "123", Accession: "0000000123-25-000001", FormType: "10-K",
				ReportDate: "2024-12-31", FilingDate: "2025-01-31",
			},
			Status: parser.ParseComplete,
			Instances: []parser.XBRLInstance{{
				Contexts: []parser.FactContext{
					{ID: "fy", Entity: "123", Scheme: "http://www.sec.gov/CIK", StartDate: "2024-01-01", EndDate: "2024-12-31"},
					{ID: "end", Entity: "123", Scheme: "http://www.sec.gov/CIK", Instant: "2024-12-31"},
				},
				Units: []parser.FactUnit{{ID: "usd", Measures: []parser.QName{{Local: "USD", Namespace: "http://www.xbrl.org/2003/iso4217"}}}},
				Facts: []parser.Fact{
					fact("Revenues", "fy", "100"),
					fact("GrossProfit", "fy", "40"),
					fact("LiabilitiesAndStockholdersEquity", "end", "150"),
					fact("StockholdersEquity", "end", "90"),
				},
			}},
		}
		// Gross profit has an independent, known unit even if revenue does not.
		source.Instances[0].Facts[1].UnitRef = "usd"

		if unit != "usd" {
			source.Status = parser.ParsePartial
			source.Diagnostics = []parser.ParseDiagnostic{{Code: "xbrl_reference", Message: "Unresolved unit for revenue"}}
		}

		view, err := filingnormalize.Build(source)
		if err != nil {
			t.Fatal(err)
		}

		if err := db.SaveFilingView(t.Context(), view); err != nil {
			t.Fatal(err)
		}

		list := requestServer(t, mux, "/filings?cik=123").Body.String()
		if strings.Contains(list, "Needs review") != (unit != "usd") {
			t.Errorf("unexpected review state for %q", unit)
		}

		page := requestServer(t, mux, "/filings/123/"+source.Metadata.Accession).Body.String()
		requireMarkers(t, page, "Revenue", "Gross profit")

		if unit == "usd" {
			requireMarkers(t, page, "40.00%", "DerivedLiabilities")
		} else {
			if strings.Contains(page, "40.00%") || strings.Contains(page, "DerivedLiabilities") {
				t.Errorf("calculated with unresolved unit %q", unit)
			}

			requireMarkers(t, page, "Unresolved unit for revenue", "Needs review", "Dismiss")

			if unit == "" {
				checkDismissal(t, mux, db, parsed, view, page)
			}
		}
	}
}

func checkDismissal(t *testing.T, server http.Handler, db *filingstore.Store,
	parsed string, view filingview.View, page string,
) {
	t.Helper()

	_, rest, ok := strings.Cut(page, `name="review" value="`)
	if !ok {
		t.Fatal("no dismissal control")
	}

	key, _, _ := strings.Cut(rest, `"`)
	path := "/filings/123/" + view.Metadata.Accession + "?return_to=%2Ffilings%3Freview%3D1"
	post := func(server http.Handler, origin string) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, strings.NewReader("review="+key))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Origin", origin)

		w := httptest.NewRecorder()
		server.ServeHTTP(w, req)

		return w
	}

	if denied := post(server, "https://unrelated.example"); denied.Code != http.StatusForbidden {
		t.Fatalf("cross-origin dismissal returned %d", denied.Code)
	}

	response := post(server, "http://example.com")
	if response.Code != http.StatusSeeOther || response.Header().Get("Location") != path {
		t.Fatalf("dismissal returned %d, %s", response.Code, response.Body)
	}

	if err := db.SaveFilingView(t.Context(), view); err != nil {
		t.Fatal(err)
	}

	reopened := openFixtureServer(t, parsed, "", "")
	detail := requestServer(t, reopened, path)
	requireResponse(t, detail, "Unresolved unit for revenue", "Gross profit", `title="40"`)

	for _, marker := range []string{"Dismiss", "40.00%", "DerivedLiabilities"} {
		if strings.Contains(detail.Body.String(), marker) {
			t.Errorf("unexpected %q after dismissal", marker)
		}
	}

	if strings.Contains(requestServer(t, reopened, "/filings?review=1").Body.String(), view.Metadata.Accession) {
		t.Error("dismissed filing still listed for review after restart and reuse")
	}

	view.Diagnostics[0].Message = "Another broken reference"
	if err := db.SaveFilingView(t.Context(), view); err != nil {
		t.Fatal(err)
	}

	if stale := post(reopened, "http://example.com"); stale.Code != http.StatusConflict {
		t.Errorf("stale dismissal returned %d", stale.Code)
	}

	requireResponse(t, requestServer(t, reopened, "/filings?review=1"), view.Metadata.Accession, "Needs review")
	requireResponse(t, requestServer(t, reopened, path), "Another broken reference", "Dismiss")
}

func TestCompanyHistoryShowsVerifiedComparativeAndConflictingSource(t *testing.T) {
	ctx := t.Context()
	root := t.TempDir()

	db, err := filingstore.Initialize(ctx, filepath.Join(root, "analysis.db"))
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = db.Close() }()

	catalog, err := pollingstore.Initialize(ctx, filepath.Join(root, "polling.db"))
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = catalog.Close() }()

	const original = "0000000123-25-000001"

	path := "edgar/data/123/" + original + ".txt"
	if _, err := catalog.SaveDiscoveries(ctx, []events.Event{{
		EventID: "filing.discovered:" + original, AccessionNumber: original,
		CIK: "123", CompanyName: "Test", FormType: "10-K", FilingDate: "2025-01-31",
		FilingPath: path, FilingURL: "https://www.sec.gov/Archives/" + path,
	}}); err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	filings.Register(mux, db, "", catalog, constituents.Set{}, nil)

	const annual = "0000000123-26-000001"

	revenue := filingview.FactSeries{
		Key: "revenue", Unit: "USD", Concept: "Revenues",
		Values: map[string]filingview.FactValue{
			"FY2024": {Value: "100", ContextRef: "prior", UnitRef: "u"},
			"FY2025": {Value: "125", ContextRef: "current", UnitRef: "u"},
		},
	}

	view := filingview.View{
		Metadata: filingview.Metadata{
			CIK: "123", Accession: annual, FormType: "10-K",
			FilingDate: "2026-01-31", ReportDate: "2025-12-31",
		},
		Counts: filingview.Counts{Status: parser.ParseComplete},
		Statements: filingview.Statements{Income: filingview.StatementView{
			Title:  "Income statement",
			Groups: []filingview.SummaryGroup{{Title: "Fiscal year", Rows: []filingview.FactSeries{revenue}}},
		}},
	}
	if err := db.SaveFilingView(ctx, view); err != nil {
		t.Fatal(err)
	}

	const pending = "Risk disclosure comparison pending"

	body := requestServer(t, mux, "/companies/123").Body.String()
	requireMarkers(t, body, "$100", "$125", annual, original, "Missing", "Comparative", "Revenue growth", "25.00%", pending)

	if strings.Count(body, `href="/filings/123/`+annual+`"`) != 2 {
		t.Error("expected both revenue figures to link to the 2025 filing")
	}

	view.Metadata.Accession = "0000000123-26-000002"
	view.Metadata.FilingDate = "2026-02-01"
	view.Counts.Status = parser.ParsePartial

	for _, period := range []string{"FY2024", "FY2025"} {
		view.Statements.Income.Groups[0].Rows[0].Values = map[string]filingview.FactValue{
			period: {Value: "110", ContextRef: "c"},
		}
		if err := db.SaveFilingView(ctx, view); err != nil {
			t.Fatal(err)
		}

		body := requestServer(t, mux, "/companies/123").Body.String()
		requireMarkers(t, body, "$100", "$125", annual, view.Metadata.Accession, "Unverified", "unit", original, "Missing", "Comparative")

		if strings.Contains(body, "Revenue growth") {
			t.Errorf("growth shown with disputed %s revenue", period)
		}
	}

	view.Metadata = filingview.Metadata{
		CIK: "123", Accession: original, FormType: "10-K",
		FilingDate: "2025-01-31", ReportDate: "2024-12-31",
	}
	view.Counts.Status = parser.ParseComplete
	view.Statements.Income.Groups[0].Rows[0].Values = map[string]filingview.FactValue{
		"FY2024": revenue.Values["FY2024"],
	}

	if err := db.SaveFilingView(ctx, view); err != nil {
		t.Fatal(err)
	}

	body = requestServer(t, mux, "/companies/123").Body.String()
	requireMarkers(t, body, "$100", "$125", annual)

	if strings.Contains(body, pending) || strings.Contains(body, "Missing local view") {
		t.Error("missing original warning remained after the original 10-K was added")
	}
}

func TestCatalogIssuerFilters(t *testing.T) {
	store, err := pollingstore.Initialize(t.Context(), filepath.Join(t.TempDir(), "polling.db"))
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = store.Close() }()

	mux := http.NewServeMux()
	filings.Register(mux, nil, "", store, constituents.Set{Members: []constituents.Member{{
		Ticker: "ABC", CIK: "0000000123", Name: "Prospective Issuer",
	}}}, nil)

	for form, accession := range map[string]string{
		"S-1": "0000000123-26-000001", "S-1/A": "0000000123-26-000002",
	} {
		path := "edgar/data/123/" + accession + ".txt"

		if _, err := store.SaveDiscoveries(t.Context(), []events.Event{{
			EventID: "filing.discovered:" + accession, AccessionNumber: accession,
			CIK: "123", CompanyName: "Prospective Issuer", FormType: form, FilingDate: "2026-11-01",
			FilingPath: path, FilingURL: "https://www.sec.gov/Archives/" + path,
		}}); err != nil {
			t.Fatal(err)
		}

		for _, tc := range []struct {
			query string
			match bool
		}{
			{"q=abc", true},
			{"q=ABC&cik=123", true},
			{"q=ABC&cik=456", false},
			{"q=123&cik=0000000123", true},
			{"q=12&cik=123", false},
			{"q=Prospective&cik=123", true},
			{"q=Another&cik=123", false},
			{"q=ABC&cik=invalid", false},
		} {
			query := "?form_type=" + form + "&" + tc.query

			for _, route := range []string{"/filings", "/api/filings"} {
				record := requestServer(t, mux, route+query)
				if record.Code != http.StatusOK || strings.Contains(record.Body.String(), accession) != tc.match {
					t.Errorf("%s%s status=%d want match=%t", route, query, record.Code, tc.match)
				}
			}
		}
	}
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
	root := t.TempDir()
	initializeAnalysis(t, root)

	server := openFixtureServer(t, filepath.Join(root, "parsed"), "", "")

	record := requestServer(t, server,
		"/debug/raw/filings/789019/0001193125-26-027207")
	if record.Code != http.StatusNotFound ||
		!strings.Contains(record.Body.String(), "raw filing unavailable") {
		t.Fatalf("missing raw filing: status=%d body=%s", record.Code,
			record.Body.String())
	}
}

func TestServerRendersDashboard(t *testing.T) {
	server := newCIKTestServer(t)
	record := requestServer(t, server, "/filings?q=MSFT")
	requireResponse(t, record, "id=\"dashboard\"", "value=\"MSFT\"",
		"0001193125-26-027207",
		`<a class="button" href="/filings?clear=1" aria-label="Clear filters">Clear</a>`)

	cleared := requestServer(t, server, "/filings?clear=1&q=MSFT&form_type=10-K&year=2026")
	requireResponse(t, cleared, `<section class="panel" hidden>`, `name="q" value=""`, `name="year" value=""`)

	if strings.Contains(cleared.Body.String(), "0001193125-26-027207") {
		t.Fatal("clearing the filters left the filing in the results")
	}
}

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

func requireMarkers(t *testing.T, body string, markers ...string) {
	t.Helper()

	for _, marker := range markers {
		if !strings.Contains(body, marker) {
			t.Errorf("response is missing %q", marker)
		}
	}
}

func openFixtureServer(t *testing.T, parsedDir, setDir, setName string) *site.Server {
	t.Helper()

	server, err := site.Open(t.Context(), site.Config{
		ParsedDir: parsedDir, AnalysisDB: filepath.Join(filepath.Dir(parsedDir), "analysis.db"),
		SetDir: setDir, SetName: setName, DataDir: t.TempDir(),
	}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = server.Close() })

	return server
}

func TestServerRendersHTMX(t *testing.T) {
	server := newCIKTestServer(t)
	cfg := uitest.DefaultLintConfig()
	fullPage := uitest.NewHarness(t, server).GetPage("/filings?q=MSFT").AssertStatus(http.StatusOK).Lint(cfg)

	for _, test := range []struct {
		name, target, marker string
		fullPage             bool
	}{
		{"dashboard", "dashboard", `id="dashboard"`, false},
		{"qualified target", "div#dashboard", `id="dashboard"`, false},
		{"unknown workspace", "workspace", `<section id="workspace" class="workspace filings-dashboard">`, true},
		{"body", "body", `class="dashboard-page"`, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			record := httptest.NewRecorder()
			request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/filings?q=MSFT", nil)
			request.Header.Set("Hx-Request", "true")
			request.Header.Set("Hx-Target", test.target)
			server.ServeHTTP(record, request)

			if record.Header().Get("Vary") != "HX-Request, HX-Target" {
				t.Fatalf("dashboard Vary header = %q", record.Header().Get("Vary"))
			}

			page := uitest.ParsePage(t, record.Code, record.Header(), record.Body.String()).Lint(cfg)

			if test.fullPage {
				requireResponse(t, record, "<!doctype html>", test.marker)

				return
			}

			if record.Code != http.StatusOK || strings.Contains(record.Body.String(), "<!doctype html>") {
				t.Fatalf("unexpected dashboard fragment: status=%d body=%s", record.Code, record.Body.String())
			}

			requireResponse(t, record, test.marker, "0001193125-26-027207")
			page.AssertOOBTargetsExistOnFullPage(fullPage)
		})
	}
}
