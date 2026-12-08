package news

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/web/templates/base"

	uitest "github.com/wingmans/htmx-linter"

	pollingstore "wingmans/chopstick/internal/ingest/edgar/polling/store"
	newspages "wingmans/chopstick/internal/web/templates/pages/news"
)

const testAccession = "0001193125-26-027207"

func TestNewsPageAndFeed(t *testing.T) {
	t.Parallel()

	mux := newsRoutes(t, nil, true)
	page := httptest.NewRecorder()
	mux.ServeHTTP(page, httptest.NewRequestWithContext(t.Context(), http.MethodGet, base.NewsPath, nil))

	requireHTML(t, page,
		`action="/news"`, `href="/ownership"`, `href="/status"`, `/assets/css/chopstick.css`,
		`hx-target="#feed"`, `hx-swap="outerHTML"`,
		`href="https://www.sec.gov/Archives/0001193125-26-027207.txt"`,
		`href="/viewer/0000789019/`+testAccession+`/"`,
		`class="button button-compact"`,
	)

	if count := strings.Count(page.Body.String(), `rel="stylesheet"`); count != 1 {
		t.Errorf("news stylesheets = %d, want 1 from the shell", count)
	}

	uitest.ParsePage(t, page.Code, page.Header(), page.Body.String()).Lint(uitest.DefaultLintConfig())

	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, base.NewsPath+"?q=Microsoft", nil)
	request.Header.Set("Hx-Request", "true")
	request.Header.Set("Hx-Target", "feed")

	fragment := httptest.NewRecorder()
	mux.ServeHTTP(fragment, request)
	requireHTML(t, fragment, `<section id="feed"`, "Microsoft Corporation")

	if fragment.Header().Get("Vary") != "HX-Request, HX-Target" {
		t.Fatalf("news Vary header = %q", fragment.Header().Get("Vary"))
	}

	if strings.Count(fragment.Body.String(), `id="feed"`) != 1 ||
		strings.Contains(fragment.Body.String(), "<!doctype html>") {
		t.Fatal("news filter must return one feed section for the outer swap")
	}
}

func TestDownloadAction(t *testing.T) {
	t.Parallel()

	var requested []string

	requester := downloadFunc(func(_ context.Context, accession string) error {
		requested = append(requested, accession)

		return nil
	})
	mux := newsRoutes(t, requester, false)
	path := newspages.DownloadPrefix + testAccession

	wrongMethod := httptest.NewRecorder()
	mux.ServeHTTP(wrongMethod, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))

	if wrongMethod.Code != http.StatusMethodNotAllowed || wrongMethod.Header().Get("Allow") != http.MethodPost {
		t.Fatalf("GET download status = %d, Allow = %q", wrongMethod.Code, wrongMethod.Header().Get("Allow"))
	}

	redirect := httptest.NewRecorder()
	mux.ServeHTTP(redirect, httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, nil))

	if redirect.Code != http.StatusSeeOther || redirect.Header().Get("Location") != base.NewsPath {
		t.Fatalf("POST download status = %d, Location = %q", redirect.Code, redirect.Header().Get("Location"))
	}

	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, nil)
	request.Header.Set("Hx-Request", "true")

	queued := httptest.NewRecorder()
	mux.ServeHTTP(queued, request)
	requireHTML(t, queued, `role="status">queued</span>`)

	if len(requested) != 2 || requested[0] != testAccession || requested[1] != testAccession {
		t.Fatalf("download requests = %v, want two requests for %s", requested, testAccession)
	}
}

type downloadFunc func(context.Context, string) error

func (fn downloadFunc) RequestDownload(ctx context.Context, accession string) error {
	return fn(ctx, accession)
}

func newsRoutes(t *testing.T, requester DownloadRequester, cached bool) *http.ServeMux {
	t.Helper()

	root := t.TempDir()

	store, err := pollingstore.Initialize(t.Context(), filepath.Join(root, "polling.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = store.Close() })

	if _, err := store.SaveDiscoveries(t.Context(), []events.Event{{
		EventID:         "filing.discovered:" + testAccession,
		AccessionNumber: testAccession, CIK: "789019",
		CompanyName: "Microsoft Corporation", FormType: "10-K",
		FilingDate: "2026-01-01", FilingURL: "https://www.sec.gov/Archives/0001193125-26-027207.txt",
		SourceFeed: "ATOM", FilingPath: "edgar/data/789019/" + testAccession + ".txt",
	}}); err != nil {
		t.Fatal(err)
	}

	if cached {
		if err := os.WriteFile(filepath.Join(root, testAccession+".txt"), []byte("filing"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	mux := http.NewServeMux()
	NewHandler(store, root, requester, nil).Register(mux)

	return mux
}

func requireHTML(t *testing.T, response *httptest.ResponseRecorder, markers ...string) {
	t.Helper()

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}

	for _, marker := range markers {
		if !strings.Contains(response.Body.String(), marker) {
			t.Errorf("response does not contain %q: %s", marker, response.Body.String())
		}
	}
}
