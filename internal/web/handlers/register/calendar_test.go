package register

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"wingmans/chopstick/internal/register"
)

func TestCalendarReportAndEvidence(t *testing.T) {
	root := t.TempDir()

	store := register.At(root)
	if err := store.Setup(t.Context()); err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	Register(mux, root, nil)

	requireResponse(t, requestServer(t, mux, "/register"), `href="/register/calendar">Calendar`)
	requireResponse(t, requestServer(t, mux, "/register/calendar"), "No calendar data imported yet.")

	master := filepath.Join(root, "master.tsv")
	if err := os.WriteFile(master, []byte("123|Example Issuer|DEF 14A|2026-01-13|edgar/data/123/0000000123-26-000003.txt\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	submission := `<SEC-DOCUMENT>0000000123-26-000003.txt
<SEC-HEADER>header
ACCESSION NUMBER: 0000000123-26-000003
CONFORMED SUBMISSION TYPE: DEF 14A
CENTRAL INDEX KEY: 0000000123
FILED AS OF DATE: 20260113
</SEC-HEADER>
<DOCUMENT>
<TYPE>DEF 14A
<SEQUENCE>1
<FILENAME>proxy.htm
<TEXT>
<p>The annual meeting will be held on January 19, 2026 at 9:00 a.m. Eastern Time.</p>
<p>The voting record date for the meeting is January 16, 2026.</p>
</TEXT>
</DOCUMENT>
</SEC-DOCUMENT>
`
	if err := os.WriteFile(filepath.Join(root, "0000000123-26-000003.txt"), []byte(submission), 0o600); err != nil {
		t.Fatal(err)
	}

	scope := register.CalendarScope{
		From: "2026-01-01", CIKs: []string{"0000000123"}, MasterPath: master,
		PollingDB: filepath.Join(root, "polling.db"), CacheDir: root,
	}
	if err := store.ImportCalendar(t.Context(), scope, nil, io.Discard); err != nil {
		t.Fatal(err)
	}

	calendarPage := requestServer(t, mux, "/register/calendar")
	latestDate, earlierDate := `datetime="2026-01-19"`, `datetime="2026-01-16"`
	requireResponse(t, calendarPage, latestDate, earlierDate)

	body := calendarPage.Body.String()
	if strings.Index(body, latestDate) >= strings.Index(body, earlierDate) {
		t.Fatal("the calendar must open with the latest milestone date first")
	}

	path := "/register/calendar?company=exam&event=shareholder_meeting&from=2026-01-19"
	page := requestServer(t, mux, path)
	requireResponse(t, page, `id="workspace"`, `name="company"`,
		`hx-target="#calendar-results"`, `hx-select="#calendar-results"`,
		`href="/register/calendar?clear=1" aria-label="Clear filters"`,
		"Example Issuer", "2026-01-19", "09:00 Eastern Time")

	cleared := requestServer(t, mux, "/register/calendar?clear=1")
	requireResponse(t, cleared, `name="company" value=""`, `name="from" value=""`, `aria-live="polite" hidden`)

	for _, unwanted := range []string{"Example Issuer", latestDate, earlierDate, "No calendar data imported yet."} {
		if strings.Contains(cleared.Body.String(), unwanted) {
			t.Errorf("cleared calendar contains %q", unwanted)
		}
	}

	requireResponse(t, requestServer(t, mux, "/register/calendar?company=&event=&from="), latestDate, earlierDate)

	if strings.Contains(page.Body.String(), `name="as_of"`) || strings.Contains(page.Body.String(), `name="known_at"`) {
		t.Fatal("the default report includes a historical cutoff field")
	}

	requireResponse(t, requestServer(t, mux, path+"&as_of=2026-01-12"),
		"No events match these filters.", `type="hidden" name="as_of" value="2026-01-12"`)
	requireResponse(t, requestServer(t, mux, path+"&known_at=2000-01-01T00:00:00Z"),
		"No events match these filters.", `type="hidden" name="known_at" value="2000-01-01T00:00:00Z"`)
	requireResponse(t, requestServer(t, mux, "/register/calendar?company=unrelated"), "No events match these filters.")
	requireResponse(t, requestServer(t, mux, "/register/calendar?event=ipo"),
		"No dated IPO events match these filters.", `href="/news?topic=ipo"`)

	for _, target := range []string{"section#calendar-results", "calendar-results"} {
		t.Run(target, func(t *testing.T) {
			request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
			request.Header.Set("Hx-Request", "true")
			request.Header.Set("Hx-Target", target)

			fragment := httptest.NewRecorder()
			mux.ServeHTTP(fragment, request)

			requireResponse(t, fragment, `id="calendar-results"`, "Example Issuer")

			if vary := fragment.Header().Get("Vary"); vary != "HX-Request, HX-Target" {
				t.Fatalf("Vary = %q", vary)
			}

			body := fragment.Body.String()
			if !strings.HasPrefix(body, `<section id="calendar-results"`) ||
				strings.Count(body, `id="calendar-results"`) != 1 || strings.Contains(body, `id="workspace"`) {
				t.Fatal("filter request must return exactly one results section")
			}
		})
	}

	report, err := store.CalendarReport(t.Context(), register.CalendarFilter{}, 0, 1)
	if err != nil || len(report.Entries) != 1 || !report.HasNextPage || report.Entries[0].Date != "2026-01-19" {
		t.Fatalf("report = %+v, %v", report, err)
	}

	detail := "/register/calendar/" + report.Entries[0].EventID + "?company=exam"
	requireResponse(t, requestServer(t, mux, detail), "annual meeting will be held", "proxy.htm",
		`href="/register/calendar?company=exam">Back to calendar`)
}

func TestCalendarErrorResponses(t *testing.T) {
	root := t.TempDir()
	mux := http.NewServeMux()
	Register(mux, root, nil)

	check := func(path string, fragment bool, status int, notice string) {
		t.Helper()

		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/register/calendar"+path, nil)
		if fragment {
			request.Header.Set("Hx-Request", "true")
			request.Header.Set("Hx-Target", "calendar-results")
		}

		record := httptest.NewRecorder()
		mux.ServeHTTP(record, request)

		if record.Code != status || !strings.Contains(record.Body.String(), notice) {
			t.Errorf("path=%q fragment=%t status=%d want %d with %q", path, fragment, record.Code, status, notice)
		}
	}

	check("", false, http.StatusServiceUnavailable, "chop setup --register")
	check("", true, http.StatusServiceUnavailable, "chop setup --register")
	check("/missing", false, http.StatusServiceUnavailable, "chop setup --register")

	if err := register.At(root).Setup(t.Context()); err != nil {
		t.Fatal(err)
	}

	check("", false, http.StatusOK, "No calendar data imported yet.")
	check("", true, http.StatusOK, "No calendar data imported yet.")
	check("/missing", false, http.StatusNotFound, "No matching event")
	check("?from=invalid", false, http.StatusBadRequest, "enter dates")
	check("?from=invalid", true, http.StatusOK, "enter dates")
}
