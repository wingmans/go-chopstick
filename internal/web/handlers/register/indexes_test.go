package register

import (
	"io"
	"net/http"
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
	requireResponse(t, requestServer(t, server, "/register/indexes"), "S&amp;P 500", "Nasdaq-100")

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

	latest := requestServer(t, server, "/register/indexes/nasdaq100?q=alphabet")
	requireResponse(t, latest, "2026-12-02", "Changes since 2026-11-02", "Added JOIN", "Removed GOOG", "GOOGL",
		`href="/register?cik=0001652044"`, `href="/filings?cik=0001652044"`)
	historic := requestServer(t, server, "/register/indexes/nasdaq100?date=2026-11-02&q=googl")
	requireResponse(t, historic, "GOOG, GOOGL", "First retained snapshot.")

	if strings.Count(historic.Body.String(), ">Alphabet Inc.</a>") != 1 {
		t.Fatal("expected one Alphabet issuer row")
	}

	if response := requestServer(t, server, "/register/indexes/nasdaq100?date=2026-01-01"); response.Code != http.StatusNotFound {
		t.Fatalf("unknown snapshot status %d", response.Code)
	}
}
