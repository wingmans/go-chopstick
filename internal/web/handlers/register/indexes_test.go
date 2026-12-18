package register

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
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
