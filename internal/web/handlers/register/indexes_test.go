package register

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"wingmans/chopstick/internal/constituents"
	"wingmans/chopstick/internal/register"
)

func TestIndexBrowser(t *testing.T) {
	root := t.TempDir()
	server := http.NewServeMux()
	Register(server, root, nil)
	requireResponse(t, requestServer(t, server, "/register"), `href="/register/indexes">Indexes</a>`)
	requireResponse(t, requestServer(t, server, "/register/indexes"), "S&amp;P 500", "Nasdaq-100",
		`href="/register/indexes/russell1000"`, "Russell 1000", `href="/register/indexes/russell2500"`, "Russell 2500")
	requireResponse(t, requestServer(t, server, "/register/indexes/russell1000"),
		"iShares IWB ETF holdings", "chop constituents sync --index russell1000")
	requireResponse(t, requestServer(t, server, "/register/indexes/russell2500"),
		"iShares SMMD ETF holdings", "chop constituents sync --index russell2500")

	if response := requestServer(t, server, "/register/indexes/sp500"); response.Code != http.StatusServiceUnavailable {
		t.Fatalf("missing Register database status %d", response.Code)
	}

	store := register.At(root)
	if err := store.Setup(t.Context()); err != nil {
		t.Fatal(err)
	}

	requireResponse(t, requestServer(t, server, "/register/indexes/sp500"), "No snapshots imported")

	ndx, err := constituents.LoadJSON("../../../../golden/nasdaq100-2026-11-02.json")
	if err != nil {
		t.Fatal(err)
	}

	if err := store.ImportIndex(t.Context(), *ndx, "", io.Discard); err != nil {
		t.Fatal(err)
	}

	ndx.AsOf = "2026-12-02"
	for i := range ndx.Members {
		if ndx.Members[i].Ticker == "GOOG" {
			ndx.Members[i] = constituents.Member{Ticker: "JOIN", CIK: "911", Name: "New member"}
		}
	}

	if err := store.ImportIndex(t.Context(), *ndx, "", io.Discard); err != nil {
		t.Fatal(err)
	}

	logosDir := filepath.Join(root, "logos")
	if err := os.Mkdir(logosDir, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(logosDir, "0001652044.svg"), []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`), 0o644); err != nil {
		t.Fatal(err)
	}

	latest := requestServer(t, server, "/register/indexes/nasdaq100?q=alphabet")
	requireResponse(t, latest, "2026-12-02", "Changes since 2026-11-02", "Added JOIN", "Removed GOOG", "GOOGL",
		`href="/register?cik=0001652044"`, `href="/filings?cik=0001652044"`,
		`src="/register/logos/0001652044.svg" width="24" height="24" loading="lazy" alt=""`)
	requireResponse(t, requestServer(t, server, "/register/indexes/nasdaq100?q=join"),
		`<span class="register-logo-spacer" aria-hidden="true"></span>`, "New member")
	historic := requestServer(t, server, "/register/indexes/nasdaq100?date=2026-11-02&q=googl")
	requireResponse(t, historic, "GOOG, GOOGL", "First retained snapshot.")

	if strings.Count(historic.Body.String(), `src="/register/logos/0001652044.svg"`) != 1 {
		t.Fatal("expected one Alphabet issuer row")
	}

	if response := requestServer(t, server, "/register/indexes/nasdaq100?date=2026-01-01"); response.Code != http.StatusNotFound {
		t.Fatalf("unknown snapshot status %d", response.Code)
	}
}

func TestIndexSearchMatchesPrefixesOnly(t *testing.T) {
	members := []constituents.Member{
		{Ticker: "ATEN", Name: "A10 NETWORKS"},
		{Ticker: "ABC-K", Name: "Alpha"},
		{Ticker: "KEX", Name: "Example"},
		{Ticker: "XYZ", Name: "King"},
	}

	for _, query := range []string{"K", "k"} {
		rows := indexCompanies(members, query)
		if len(rows) != 2 || rows[0].Name != "Example" || rows[1].Name != "King" {
			t.Fatalf("unexpected prefix matches for %q: %+v", query, rows)
		}
	}
}

func TestUnresolvedIndexRows(t *testing.T) {
	members := []constituents.Member{
		{Ticker: "ADRO", Name: "Chinook"},
		{Ticker: "ADRO", Name: "Chinook CVR"},
		{Ticker: "-", Name: "Other right"},
	}
	if rows := indexCompanies(members, "adro"); len(rows) != 2 || rows[0].Name != "Chinook" || rows[1].Name != "Chinook CVR" {
		t.Fatalf("expected two distinct holdings, got %+v", rows)
	}
}

func TestIndexPaginationAndClear(t *testing.T) {
	root := t.TempDir()
	server := http.NewServeMux()
	Register(server, root, nil)

	store := register.At(root)
	if err := store.Setup(t.Context()); err != nil {
		t.Fatal(err)
	}

	set := constituents.Set{Name: "sp500", AsOf: "2026-12-17", Source: "https://example.com/sp500"}

	for i := 500; i > 0; i-- {
		name := "Other"
		if i <= 201 {
			name = "A & B"
		}

		set.Members = append(set.Members, constituents.Member{
			CIK: strconv.Itoa(i), Ticker: fmt.Sprintf("T%03d", i), Name: fmt.Sprintf("%s %03d", name, i),
		})
	}

	if err := store.ImportIndex(t.Context(), set, "", io.Discard); err != nil {
		t.Fatal(err)
	}

	const path = "/register/indexes/sp500"

	first := requestServer(t, server, path+"?q=A+%26+B")
	requireResponse(t, first, `class="button register-index-clear" href="/register/indexes">Clear</a>`,
		"1–100 of 201", "T001", "T100", `href="/register/indexes/sp500?date=2026-12-17&amp;page=2&amp;q=A+%26+B">Next</a>`)

	if strings.Contains(first.Body.String(), ">Previous</a>") || strings.Count(first.Body.String(), `href="/filings?cik=`) != 100 {
		t.Fatal("unexpected first page")
	}

	second := requestServer(t, server, path+"?date=2026-12-17&page=2&q=A+%26+B")
	requireResponse(t, second, "101–200 of 201", "T101", "T200",
		`href="/register/indexes/sp500?date=2026-12-17&amp;q=A+%26+B">Previous</a>`,
		`href="/register/indexes/sp500?date=2026-12-17&amp;page=3&amp;q=A+%26+B">Next</a>`)

	last := requestServer(t, server, path+"?date=2026-12-17&page=3&q=A+%26+B")
	requireResponse(t, last, "201–201 of 201", "T201", ">Previous</a>")

	if strings.Contains(last.Body.String(), ">Next</a>") || strings.Count(last.Body.String(), `href="/filings?cik=`) != 1 {
		t.Fatal("unexpected last page")
	}

	requireResponse(t, requestServer(t, server, path+"?page=9223372036854775807"), "1–100 of 500")
	requireResponse(t, requestServer(t, server, path+"?q=absent&page=2"), "No matching constituents.")

	cleared := requestServer(t, server, "/register/indexes")
	requireResponse(t, cleared, "Stock indexes", "Russell 1000")

	if strings.Contains(cleared.Body.String(), "<table") || strings.Contains(cleared.Body.String(), "Index results pages") {
		t.Fatal("Clear should remove the grid and paging controls")
	}
}
