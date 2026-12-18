package site

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/web/components/chart"
	"wingmans/chopstick/internal/web/templates/base"

	filingstore "wingmans/chopstick/internal/edgar/filing/store"
	pollingstore "wingmans/chopstick/internal/ingest/edgar/polling/store"
)

func newEmptyTestServer(t *testing.T) *Server {
	t.Helper()

	root := t.TempDir()
	initializeAnalysis(t, root)

	return openFixtureServer(t, Config{ParsedDir: filepath.Join(root, "parsed")})
}

func openFixtureServer(t *testing.T, cfg Config) *Server {
	t.Helper()

	if cfg.AnalysisDB == "" {
		cfg.AnalysisDB = filepath.Join(filepath.Dir(cfg.ParsedDir), "analysis.db")
	}

	if cfg.DataDir == "" {
		cfg.DataDir = filepath.Dir(cfg.ParsedDir)
	}

	server, err := Open(t.Context(), cfg, nil, nil)
	if err != nil {
		t.Fatal(err)
	}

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

func requireMarkers(t *testing.T, body string, markers ...string) {
	t.Helper()

	for _, marker := range markers {
		if !strings.Contains(body, marker) {
			t.Errorf("page is missing %q", marker)
		}
	}
}

func TestRootRedirectsToFilings(t *testing.T) {
	t.Parallel()

	server := newEmptyTestServer(t)

	for _, query := range []string{"", "?q=Microsoft%20Corp&form_type=10-K"} {
		record := httptest.NewRecorder()
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/"+query, nil)
		server.ServeHTTP(record, request)

		if location := record.Header().Get("Location"); record.Code != http.StatusFound || location != "/filings"+query {
			t.Errorf("GET %s: status=%d location=%q", request.URL, record.Code, location)
		}
	}
}

func TestIndexPageIncludesSearchBreadcrumb(t *testing.T) {
	t.Parallel()

	server := newEmptyTestServer(t)
	record := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/filings", nil)

	server.ServeHTTP(record, request)

	if record.Code != http.StatusOK {
		t.Fatalf("index status=%d body=%s", record.Code, record.Body.String())
	}

	body := record.Body.String()
	for _, marker := range []string{
		"class=\"application-shell\"",
		"class=\"module-sidebar\"",
		"aria-label=\"Web modules\"",
		"href=\"/filings\"",
		"href=\"/register\"",
		"href=\"/news\"",
		"href=\"/status\"",
		"id=\"search-breadcrumb\"",
		`aria-label="Recent searches" hidden`,
		`id="clear-search-history" type="button">Clear history</button>`,
		"hx-get=\"/filings\"",
		"hx-target=\"#dashboard\"",
		"class=\"button button-primary\" type=\"submit\"",
		"<table class=\"data-table\">",
		"<th scope=\"col\">Ticker</th>",
		"<link rel=\"icon\" href=\"/assets/image/chopstick.svg\" type=\"image/svg+xml\">",
		"<link rel=\"stylesheet\" href=\"/assets/css/chopstick.css\">",
		"<script src=\"/assets/js/htmx.min.js\"></script>",
		"<script type=\"module\" src=\"/assets/js/dashboard.js\"></script>",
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

	record := requestServer(t, newEmptyTestServer(t), base.FilingsPath)
	body := record.Body.String()

	start := strings.Index(body, `<aside class="module-sidebar"`)
	if start < 0 {
		t.Fatal("page has no module sidebar")
	}

	end := strings.Index(body[start:], `</aside>`)
	if end < 0 {
		t.Fatal("page has no module sidebar")
	}

	sidebar := body[start : start+end]

	paths := []string{base.RegisterPath, base.NewsPath, base.FilingsPath, base.OwnershipPath, base.ChartsPath, base.StatusPath}
	if count := strings.Count(sidebar, `class="module-link"`); count != len(paths) {
		t.Errorf("sidebar has %d links, want %d", count, len(paths))
	}

	previous := -1

	for _, path := range paths {
		index := strings.Index(sidebar, `href="`+path+`"`)
		if index <= previous {
			t.Errorf("sidebar link %q is missing or out of order", path)
		}

		previous = index
	}

	if strings.Contains(sidebar, "<strong>Applications</strong>") {
		t.Error("sidebar renders the Applications heading")
	}

	if strings.Contains(sidebar, "hx-") {
		t.Error("top-level module navigation must load complete pages")
	}

	for _, route := range []string{"/api/", "/debug/"} {
		if strings.Contains(sidebar, route) {
			t.Errorf("non-navigation route %q appears in sidebar", route)
		}
	}
}

func TestApplicationRoutesModulesOnOneHandler(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	initializeAnalysis(t, root)

	pollingPath := filepath.Join(root, "polling.db")

	store, err := pollingstore.Initialize(t.Context(), pollingPath)
	if err != nil {
		t.Fatal(err)
	}

	const registrationURL = "https://www.sec.gov/Archives/edgar/data/123/0000000123-26-000001.txt"
	if _, err := store.SaveDiscoveries(t.Context(), []events.Event{{
		EventID: "filing.discovered:0000000123-26-000001", AccessionNumber: "0000000123-26-000001",
		CIK: "123", CompanyName: "Prospective Issuer", FormType: "S-1", FilingDate: "2026-11-01",
		FilingPath: "edgar/data/123/0000000123-26-000001.txt", FilingURL: registrationURL,
	}}); err != nil {
		t.Fatal(err)
	}

	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	server := openFixtureServer(t, Config{DataDir: root, ParsedDir: filepath.Join(root, "parsed"), PollingDB: pollingPath})
	for _, path := range base.ModulePaths() {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
		if _, pattern := server.mux.Handler(request); pattern == "" {
			t.Errorf("public module %q has no GET route", path)
		}

		body := requestServer(t, server, path).Body.String()
		for _, asset := range []string{
			`href="/assets/css/chopstick.css"`, `src="/assets/js/htmx.min.js"`,
		} {
			if count := strings.Count(body, asset); count != 1 {
				t.Errorf("GET %s declares %s %d times, want one", path, asset, count)
			}
		}

		for _, asset := range []string{`href="` + chart.Stylesheet + `"`, `src="` + chart.Script + `"`} {
			want := 0
			if path == base.ChartsPath {
				want = 1
			}

			if count := strings.Count(body, asset); count != want {
				t.Errorf("GET %s declares %s %d times, want %d", path, asset, count, want)
			}
		}

		requireMarkers(t, body, `<header class="app-header">`, `class="module-sidebar"`, `class="module-content"`)

		if hasScript := strings.Contains(body, `src="/assets/js/dashboard.js"`); hasScript != (path == base.FilingsPath) {
			t.Errorf("GET %s loads the filings dashboard script: %t", path, hasScript)
		}
	}

	for path, marker := range map[string]string{
		base.FilingsPath: "EDGAR / local filings",
		base.NewsPath:    "EDGAR / filing news",
		base.StatusPath:  "Operational status",
	} {
		requireResponse(t, requestServer(t, server, path), marker)
	}

	requireResponse(t, requestServer(t, server, "/status"), "News is available.")
	requireResponse(t, requestServer(t, server, "/filings?form_type=S-1&q=Prospective&year=2026"),
		`<option value="S-1" selected`, "SEC filing catalog", "Prospective Issuer", `href="`+registrationURL+`"`)
	requireResponse(t, requestServer(t, server, "/filings?form_type=S-1&year=2025"),
		"No registration statements match these filters.")

	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/charts/plot?symbol=AAPL", nil)
	request.Header.Set("Hx-Request", "true")
	request.Header.Set("Hx-Target", "chart-panel")

	fragment := httptest.NewRecorder()
	server.ServeHTTP(fragment, request)
	requireResponse(t, fragment, "Set up the market database")

	if body := fragment.Body.String(); strings.Contains(body, chart.Script) || strings.Contains(body, chart.Stylesheet) ||
		strings.Contains(body, "<!doctype html>") {
		t.Fatalf("chart fragment declared page assets: %s", body)
	}
}

func TestServerServesAssets(t *testing.T) {
	server := newEmptyTestServer(t)
	for _, test := range []struct{ path, contentType, marker string }{
		{"/assets/js/htmx.min.js", "text/javascript", `version="4.0.0"`},
		{
			"/assets/js/dashboard.js", "text/javascript",
			`const searchTrailKey = "edgar.search-trail.v1"`,
		},
		{"/assets/css/chopstick.css", "text/css", ".filter-form"},
		{"/assets/image/chopstick.svg", "image/svg+xml", "<svg"},
		{chart.Stylesheet, "text/css", "var(--price-chart-primary,"},
		{chart.Script, "text/javascript", `customElements.define("price-chart"`},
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

	stylesheet := requestServer(t, server, chart.Stylesheet)
	if strings.Contains(stylesheet.Body.String(), ".application-shell") {
		t.Fatal("chart stylesheet includes the host application's layout")
	}
}

// requestServer sends an HTTP request to the given server and returns the response recorder.
func requestServer(t *testing.T, server http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()

	record := httptest.NewRecorder()
	server.ServeHTTP(record, httptest.NewRequestWithContext(
		t.Context(), http.MethodGet, path, nil))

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
