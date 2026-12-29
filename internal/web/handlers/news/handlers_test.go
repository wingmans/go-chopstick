package news

import (
	"context"
	"fmt"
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

	mux := newsRoutes(t, t.TempDir(), nil, true)
	page := httptest.NewRecorder()
	mux.ServeHTTP(page, httptest.NewRequestWithContext(t.Context(), http.MethodGet, base.NewsPath, nil))

	requireHTML(t, page,
		`action="/news"`, `href="/ownership"`, `href="/status"`, `/assets/css/chopstick.css`,
		`id="news-filters"`, `hx-target="#feed"`, `hx-swap="outerHTML"`,
		`<a class="button" href="/news?clear=1" aria-label="Clear filters">Clear</a>`,
		`href="https://www.sec.gov/Archives/0001193125-26-027207.txt"`,
		`href="/viewer/0000789019/`+testAccession+`/"`,
		`class="button button-compact"`,
	)

	if count := strings.Count(page.Body.String(), `rel="stylesheet"`); count != 1 {
		t.Errorf("news stylesheets = %d, want 1 from the shell", count)
	}

	uitest.ParsePage(t, page.Code, page.Header(), page.Body.String()).Lint(uitest.DefaultLintConfig())

	cleared := httptest.NewRecorder()
	mux.ServeHTTP(cleared, httptest.NewRequestWithContext(t.Context(), http.MethodGet, base.NewsPath+"?clear=1&q=Microsoft&form=10-K", nil))
	requireHTML(t, cleared, `name="q" value=""`, `name="form" value=""`, `aria-live="polite" hidden`)

	for _, unwanted := range []string{"Microsoft", testAccession, `hx-trigger="every 60s"`} {
		if strings.Contains(cleared.Body.String(), unwanted) {
			t.Errorf("cleared news contains %q", unwanted)
		}
	}

	for _, target := range []string{"section#feed", "feed"} {
		t.Run(target, func(t *testing.T) {
			request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, base.NewsPath+"?q=Microsoft", nil)
			request.Header.Set("Hx-Request", "true")
			request.Header.Set("Hx-Target", target)

			fragment := httptest.NewRecorder()
			mux.ServeHTTP(fragment, request)
			requireHTML(t, fragment, `<section id="feed"`, `hx-trigger="every 60s"`,
				`hx-include="#news-filters"`, "Microsoft Corporation")

			if fragment.Header().Get("Vary") != "HX-Request, HX-Target" {
				t.Fatalf("news Vary header = %q", fragment.Header().Get("Vary"))
			}

			body := strings.TrimSpace(fragment.Body.String())
			if !strings.HasPrefix(body, `<section id="feed"`) || strings.Count(body, `id="feed"`) != 1 {
				t.Fatal("news filter must return one feed section for the outer swap")
			}
		})
	}
}

func TestNewsFiltersFilingCandidates(t *testing.T) {
	t.Parallel()

	root := t.TempDir()

	store, err := pollingstore.Initialize(t.Context(), filepath.Join(root, "polling.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = store.Close() })

	forms := []string{"S-1", "S-1/A", "F-1", "F-1/A", "10-12B", "10-12B/A", "424B4", "8-K"}
	filings := make([]events.Event, 0, 108)

	for i, form := range forms {
		accession := fmt.Sprintf("0000000001-26-%06d", i+1)
		filings = append(filings, events.Event{
			EventID: "filing.discovered:" + accession, AccessionNumber: accession, CIK: "101",
			FormType: form, CompanyName: form + " sample", FilingDate: "2026-10-01",
		})
	}

	// Put 100 unrelated filings ahead of the candidates in the unfiltered feed.
	for i := range 100 {
		accession := fmt.Sprintf("0000000002-26-%06d", i+1)
		filings = append(filings, events.Event{
			EventID: "filing.discovered:" + accession, AccessionNumber: accession, CIK: "201",
			FormType: []string{"424B4", "8-K"}[i%2], CompanyName: "Unrelated sample", FilingDate: "2026-10-02",
		})
	}

	if _, err := store.SaveDiscoveries(t.Context(), filings); err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	NewHandler(store, root, nil, nil).Register(mux)

	for _, test := range []struct {
		name, query, label string
		want, absent       []string
	}{
		{
			name: "IPO", query: "?topic=ipo", label: "IPO candidate",
			want:   []string{"S-1 sample", "S-1/A sample", "F-1 sample", "F-1/A sample"},
			absent: []string{"10-12B", "424B4 sample", "8-K sample", "Unrelated sample", "Spin-off candidate"},
		},
		{
			name: "spin-off", query: "?topic=spinoff", label: "Spin-off candidate",
			want:   []string{"10-12B sample", "10-12B/A sample"},
			absent: []string{"S-1 sample", "F-1 sample", "424B4 sample", "8-K sample", "Unrelated sample"},
		},
		{
			name: "combined", query: "?topic=ipo&form=f-1/a&q=sample&cik=101&from=2026-10-01&to=2026-10-01",
			label: "IPO candidate", want: []string{"F-1/A sample"},
			absent: []string{"F-1 sample", "S-1 sample", "10-12B sample", "Unrelated sample"},
		},
		{
			name: "no topic", label: "Unrelated sample",
			absent: []string{"IPO candidate", "Spin-off candidate"},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, base.NewsPath+test.query, nil)
			request.Header.Set("Hx-Request", "true")
			request.Header.Set("Hx-Target", "section#feed")

			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)
			requireHTML(t, response, append([]string{`<section id="feed"`, test.label}, test.want...)...)

			for _, marker := range test.absent {
				if strings.Contains(response.Body.String(), marker) {
					t.Errorf("filtered feed unexpectedly contains %q", marker)
				}
			}
		})
	}
}

func TestNewsCacheState(t *testing.T) {
	root := t.TempDir()
	mux := newsRoutes(t, root, nil, false)

	check := func(action string) {
		t.Helper()

		record := httptest.NewRecorder()
		mux.ServeHTTP(record, httptest.NewRequestWithContext(t.Context(), http.MethodGet, base.NewsPath, nil))
		requireHTML(t, record, "Microsoft Corporation", ">"+action+"<")
	}

	check("Download")

	path := filepath.Join(root, testAccession+".txt")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	check("Download")

	if err := os.WriteFile(path, []byte("filing"), 0o600); err != nil {
		t.Fatal(err)
	}

	check("View")

	if err := os.Rename(path, path+".original"); err != nil {
		t.Fatal(err)
	}

	if err := os.Symlink(path+".original", path); err != nil {
		t.Fatal(err)
	}

	check("Cache unavailable")
}

func TestDownloadAction(t *testing.T) {
	t.Parallel()

	var requested []string

	requester := downloadFunc(func(_ context.Context, accession string) error {
		requested = append(requested, accession)

		return nil
	})
	mux := newsRoutes(t, t.TempDir(), requester, false)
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

func TestDownloadLookupFailuresNeverQueue(t *testing.T) {
	root := t.TempDir()

	store, err := pollingstore.Initialize(t.Context(), filepath.Join(root, "polling.db"))
	if err != nil {
		t.Fatal(err)
	}

	requester := downloadFunc(func(context.Context, string) error {
		t.Fatal("queued an unknown filing")

		return nil
	})
	check := func(requester DownloadRequester, want int) {
		t.Helper()

		mux := http.NewServeMux()
		NewHandler(store, root, requester, nil).Register(mux)

		for _, hx := range []string{"", "true"} {
			request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, newspages.DownloadPrefix+testAccession, nil)
			request.Header.Set("Hx-Request", hx)

			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)

			if response.Code != want {
				t.Errorf("HX-Request %q: status %d, want %d", hx, response.Code, want)
			}
		}
	}
	check(requester, http.StatusNotFound)
	check(nil, http.StatusServiceUnavailable)

	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	check(requester, http.StatusInternalServerError)
}

type downloadFunc func(context.Context, string) error

func (fn downloadFunc) RequestDownload(ctx context.Context, accession string) error {
	return fn(ctx, accession)
}

func newsRoutes(t *testing.T, root string, requester DownloadRequester, cached bool) *http.ServeMux {
	t.Helper()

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
