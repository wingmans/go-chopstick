package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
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
	t.Setenv("CHOP_DATA_DIR", root)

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

	missing := maps.Clone(companies)
	delete(missing, "1")
	conflict := maps.Clone(missing)
	conflict["501"] = sec.Company{CIK: "501", Ticker: "TEST1", Title: "Other company"}
	directories := map[string]map[string]sec.Company{
		"/tickers": companies, "/missing": missing, "/conflict": conflict,
	}

	gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/tickers", "/missing", "/conflict":
			if err := json.NewEncoder(w).Encode(directories[r.URL.Path]); err != nil {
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

	syncDirectory := func(path string) int {
		return runConstituents([]string{
			"sync", "--ticker-url", "https://sec.example" + path, "--wikipedia-url", "https://wiki.example/index",
		})
	}
	if code := syncDirectory("/missing"); code == 0 {
		t.Fatal("accepted missing identity without a previous snapshot")
	}

	if code := syncDirectory("/tickers"); code != 0 {
		t.Fatalf("sync exit code %d", code)
	}

	if code := syncDirectory("/tickers"); code != 0 {
		t.Fatalf("repeat sync: exit code %d", code)
	}

	export := filepath.Join(root, "export.json")
	if code := runConstituents([]string{
		"sync", "--index", "sp500", "-o", export,
		"-t", "https://sec.example/missing", "-w", "https://wiki.example/index",
	}); code != 0 {
		t.Fatalf("explicit S&P 500 selection: exit code %d", code)
	}

	published := filepath.Join(root, "sets", "sp500.json")

	before, err := os.ReadFile(published)
	if err != nil {
		t.Fatal(err)
	}

	if code := syncDirectory("/conflict"); code == 0 {
		t.Fatal("accepted a conflicting SEC identity")
	}

	after, err := os.ReadFile(published)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatalf("published snapshot changed after conflict: %v", err)
	}

	history, err := store.IndexHistory(t.Context(), "sp500", "")
	if err != nil || len(history.Dates) != 1 || len(history.Snapshot.Members) != 500 {
		t.Fatalf("stored dates=%v members=%d err=%v", history.Dates, len(history.Snapshot.Members), err)
	}

	for _, path := range []string{
		export,
		published,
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
