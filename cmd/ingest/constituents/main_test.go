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

func TestDefaultConstituentOutputIsInDataSets(t *testing.T) {
	t.Setenv("CHOPSTICK_DATA_DIR", "")

	want := filepath.Join("data", "sets", "sp500.json")
	if got := defaultConstituentOutput(); got != want {
		t.Fatalf("default constituent output = %q, want %q", got, want)
	}
}

func TestDefaultConstituentOutputUsesConfiguredDataDirectory(t *testing.T) {
	root := t.TempDir()
	t.Setenv("CHOPSTICK_DATA_DIR", root)

	want := filepath.Join(root, "sets", "sp500.json")
	if got := defaultConstituentOutput(); got != want {
		t.Fatalf("configured constituent output = %q, want %q", got, want)
	}
}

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
	if err := run(args); err != nil {
		t.Fatal(err)
	}

	if err := run(args[1:]); err != nil {
		t.Fatalf("repeat with bare flags: %v", err)
	}

	history, err := store.IndexHistory(t.Context(), "sp500", "")
	if err != nil || len(history.Dates) != 1 || len(history.Snapshot.Members) != 500 {
		t.Fatalf("stored dates=%v members=%d err=%v", history.Dates, len(history.Snapshot.Members), err)
	}

	for _, path := range []string{
		defaultConstituentOutput(), filepath.Join(root, "cache", "constituents", "sp500", history.Snapshot.AsOf+".json"),
	} {
		set, err := constituents.LoadJSON(path)
		if err != nil || set.AsOf != history.Snapshot.AsOf || len(set.Members) != 500 {
			t.Fatalf("invalid published snapshot %s: %v", path, err)
		}
	}
}
