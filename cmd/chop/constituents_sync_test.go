package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"wingmans/chopstick/internal/constituents"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/platform/outbound"
	"wingmans/chopstick/internal/register"
)

func TestConstituentsSyncPublishesRegisterSnapshot(t *testing.T) {
	root := t.TempDir()
	t.Setenv("CHOPSTICK_DATA_DIR", root)

	store := register.At(root)
	if err := store.Setup(t.Context()); err != nil {
		t.Fatal(err)
	}

	companies := make(map[string]sec.Company)

	var table strings.Builder
	table.WriteString(`<table id="constituents"><tr><th>Symbol</th><th>Security</th><th>CIK</th></tr>`)

	for i := range 500 {
		id := strconv.Itoa(i + 1)
		ticker := "TEST" + id
		companies[id] = sec.Company{CIK: json.Number(id), Ticker: ticker, Title: "Company " + id}
		fmt.Fprintf(&table, "<tr><td>%s</td><td>Company %s</td><td>%s</td></tr>", ticker, id, id)
	}

	table.WriteString("</table>")

	gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/tickers":
			if err := json.NewEncoder(w).Encode(companies); err != nil {
				t.Error(err)
			}
		case "/index":
			fmt.Fprint(w, table.String())
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(gateway.Close)
	t.Setenv(outbound.GatewayURLEnv, gateway.URL)
	t.Setenv(outbound.GatewayUserEnv, "test")
	t.Setenv(outbound.GatewayPassEnv, "test")

	args := []string{"sync", "--ticker-url", "https://sec.example/tickers", "--wikipedia-url", "https://wiki.example/index"}
	if code := runConstituents(args); code != 0 {
		t.Fatalf("sync exit code %d", code)
	}

	if code := runConstituents(args); code != 0 {
		t.Fatalf("repeat sync: exit code %d", code)
	}

	export := filepath.Join(root, "export.json")
	if code := runConstituents([]string{
		"sync", "--index", "sp500", "-o", export,
		"-t", "https://sec.example/tickers", "-w", "https://wiki.example/index",
	}); code != 0 {
		t.Fatalf("explicit S&P 500 selection: exit code %d", code)
	}

	history, err := store.IndexHistory(t.Context(), "sp500", "")
	if err != nil || len(history.Dates) != 1 || len(history.Snapshot.Members) != 500 {
		t.Fatalf("stored dates=%v members=%d err=%v", history.Dates, len(history.Snapshot.Members), err)
	}

	for _, path := range []string{
		export,
		filepath.Join(root, "sets", "sp500.json"),
		filepath.Join(root, "cache", "constituents", "sp500", history.Snapshot.AsOf+".json"),
	} {
		set, err := constituents.LoadJSON(path)
		if err != nil || set.AsOf != history.Snapshot.AsOf || len(set.Members) != 500 {
			t.Fatalf("invalid published snapshot %s: %v", path, err)
		}
	}
}

func runConstituents(args []string) int {
	return Run(append([]string{"constituents"}, args...))
}
