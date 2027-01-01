package operator

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
	"wingmans/chopstick/internal/constituents"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/ingest/membership"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/platform/outbound"
	"wingmans/chopstick/internal/register"
)

func TestConstituentsSyncPublishesRegisterSnapshot(t *testing.T) {
	root := t.TempDir()
	dir := appdata.Dir(root)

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

	client := outbound.NewClient(outbound.Config{GatewayURL: gateway.URL}, 5*time.Second)
	defer client.CloseIdleConnections()

	opts := membership.SyncOptions{
		TickerURL:    "https://sec.example/missing",
		WikipediaURL: new("https://wiki.example/index"),
	}

	if err := SyncConstituents(t.Context(), client, dir, opts, "test", io.Discard); err == nil {
		t.Fatal("accepted missing identity without a previous snapshot")
	}

	opts.TickerURL = "https://sec.example/tickers"

	for range 2 {
		if err := SyncConstituents(t.Context(), client, dir, opts, "test", io.Discard); err != nil {
			t.Fatal(err)
		}
	}

	export := filepath.Join(root, "export.json")
	opts.Indexes = []string{"sp500"}
	opts.Output = &export
	opts.TickerURL = "https://sec.example/missing"

	if err := SyncConstituents(t.Context(), client, dir, opts, "test", io.Discard); err != nil {
		t.Fatal(err)
	}

	published := filepath.Join(root, "sets", "sp500.json")

	before, err := os.ReadFile(published)
	if err != nil {
		t.Fatal(err)
	}

	opts.TickerURL = "https://sec.example/conflict"
	opts.Output = nil

	if err := SyncConstituents(t.Context(), client, dir, opts, "test", io.Discard); err == nil {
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
