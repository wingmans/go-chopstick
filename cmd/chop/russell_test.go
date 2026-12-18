package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/ingest/membership"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/platform/outbound"
)

const (
	userAgent     = "constituents-test"
	iwbPath       = "/us/products/239707/ishares-russell-1000-etf/latest-holdings.csv"
	smmdPath      = "/us/products/288024/ishares-russell-2500-etf/latest-holdings.csv"
	tickerFixture = `{"1":{"ticker":"BF-A","cik_str":42},"2":{"ticker":"BF.B","cik_str":42},
		"3":{"ticker":"DUP","cik_str":555},"4":{"ticker":"DUP","cik_str":333}}`
)

func mockRussell(t *testing.T, handler http.HandlerFunc) string {
	t.Helper()
	root := t.TempDir()
	t.Setenv(appdata.EnvName, root)

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	t.Setenv(outbound.GatewayURLEnv, server.URL)
	t.Setenv(outbound.GatewayUserEnv, "test")
	t.Setenv(outbound.GatewayPassEnv, "test")

	return root
}

func fundCSV(smmd bool) string {
	var b strings.Builder

	count := 1000
	if smmd {
		count = 2500

		fmt.Fprintln(&b, "iShares Russell 2500 ETF\nFund Holdings as of,\"Dec 16, 2026\"")
		fmt.Fprintln(&b, "Ticker,Name,Sector,Asset Class,Market Value,Exchange,Shares,Weight (%)")
	} else {
		fmt.Fprintln(&b, "iShares Russell 1000 ETF\nFund Holdings as of,\"Dec 16, 2026\"")
		fmt.Fprintln(&b, "Ticker,Name,Sector,Asset Class,Market Value,Exchange,Quantity,Market Weight")
	}

	for _, ticker := range []string{"BF B", "BF A", "DUP"} {
		fmt.Fprintf(&b, "%s,Issuer,Goods,Equity,100,NYSE,20,1.00\n", ticker)
	}

	for i := 3; i < count; i++ {
		fmt.Fprintf(&b, "T%d,Issuer,Goods,Equity,100,NYSE,20,0.00\n", i)
	}

	return b.String()
}

func TestRussellSync(t *testing.T) {
	t.Setenv("CHOP_SEC_USER_AGENT", userAgent)

	var secCalls, iwbCalls, smmdCalls atomic.Int32

	root := mockRussell(t, func(w http.ResponseWriter, r *http.Request) {
		if r.UserAgent() != userAgent {
			t.Errorf("unexpected agent %q", r.UserAgent())
		}

		switch r.URL.Path {
		case "/tickers":
			secCalls.Add(1)
			fmt.Fprint(w, tickerFixture)
		case iwbPath:
			iwbCalls.Add(1)
			fmt.Fprint(w, fundCSV(false))
		case smmdPath:
			smmdCalls.Add(1)
			fmt.Fprint(w, fundCSV(true))
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
		}
	})

	args := []string{"sync", "--ticker-url", "https://sec.example/tickers", "--index", "russell1000", "--index", "russell2500"}
	if code := runConstituents(args); code != 0 {
		t.Fatalf("sync exit code %d", code)
	}

	if secCalls.Load() != 1 || iwbCalls.Load() != 1 || smmdCalls.Load() != 1 {
		t.Fatal("expected one SEC request and one request per fund")
	}

	for index, count := range map[string]int{"russell1000": 1000, "russell2500": 2500} {
		dir := filepath.Join(root, "raw", "constituents", index)

		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) != 1 {
			t.Fatalf("%s entries=%v err=%v", index, entries, err)
		}

		data, err := os.ReadFile(filepath.Join(dir, entries[0].Name()))
		if err != nil {
			t.Fatal(err)
		}

		var snapshot struct {
			Holdings   []map[string]string `json:"holdings"`
			Resolved   int                 `json:"resolved"`
			Unresolved int                 `json:"unresolved"`
			Ambiguous  int                 `json:"ambiguous"`
			Unmatched  int                 `json:"unmatched"`
			SHA256     string              `json:"sha256"`
		}
		if err := json.Unmarshal(data, &snapshot); err != nil {
			t.Fatal(err)
		}

		if len(snapshot.Holdings) != count || snapshot.Resolved != 2 || snapshot.Unresolved != count-2 ||
			snapshot.Ambiguous != 1 || snapshot.Unmatched != count-3 || len(snapshot.SHA256) != 64 {
			t.Fatalf("unexpected counts or digest for %s", index)
		}

		for i, ticker := range []string{"BF-A", "BF-B"} {
			h := snapshot.Holdings[i]
			if h["ticker"] != ticker || h["cik"] != "0000000042" {
				t.Errorf("wrong class %+v", h)
			}
		}

		if snapshot.Holdings[2]["ticker"] != "DUP" || bytes.Count(data, []byte(`"cik"`)) != 2 ||
			bytes.Contains(data, []byte(`"isin"`)) || bytes.Contains(data, []byte(`"cusip"`)) {
			t.Errorf("unexpected identifiers in %s", index)
		}
	}

	if code := runConstituents(args[:5]); code != 0 {
		t.Fatalf("single sync exit code %d", code)
	}

	if secCalls.Load() != 2 || iwbCalls.Load() != 2 || smmdCalls.Load() != 1 {
		t.Fatal("single selection fetched wrong funds")
	}

	if entries, err := os.ReadDir(root); err != nil || len(entries) != 1 || entries[0].Name() != "raw" {
		t.Fatalf("expected only raw output, got %v err=%v", entries, err)
	}
}

func TestRussellRejectsFlagsBeforeFetch(t *testing.T) {
	mockRussell(t, func(_ http.ResponseWriter, r *http.Request) { t.Errorf("unexpected request %s", r.URL) })

	for _, flags := range [][]string{
		{"--index", "unknown"},
		{"--index", "russell1000"},
		{"-o", "file"},
		{"--output", "file"},
		{"-w", membership.DefaultWikipediaURL},
		{"--wikipedia-url", membership.DefaultWikipediaURL},
	} {
		if code := runConstituents(append([]string{"sync", "--index", "russell1000"}, flags...)); code == 0 {
			t.Errorf("accepted %v", flags)
		}
	}
}

func TestRussellFailureIsolation(t *testing.T) {
	args := []string{"sync", "--index", "russell1000", "--index", "russell2500"}

	t.Run("directory", func(t *testing.T) {
		root := mockRussell(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Host != "www.sec.gov" {
				t.Errorf("unexpected request %s", r.Host)
			}

			fmt.Fprint(w, "{}")
		})
		if code := runConstituents(args); code == 0 {
			t.Fatal("accepted empty directory")
		}

		if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
			t.Fatalf("entries=%v err=%v", entries, err)
		}
	})
	t.Run("first fund", func(t *testing.T) {
		root := mockRussell(t, func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case iwbPath:
				http.Error(w, "failed", http.StatusForbidden)
			case smmdPath:
				fmt.Fprint(w, fundCSV(true))
			default:
				fmt.Fprint(w, tickerFixture)
			}
		})
		if code := runConstituents(args); code == 0 {
			t.Fatal("expected failed sync")
		}

		entries, err := os.ReadDir(filepath.Join(root, "raw", "constituents"))
		if err != nil || len(entries) != 1 || entries[0].Name() != "russell2500" {
			t.Fatalf("entries=%v err=%v", entries, err)
		}
	})
}

func TestRussellVersionHistory(t *testing.T) {
	root := t.TempDir()
	t.Setenv(appdata.EnvName, root)
	dir := filepath.Join(root, "raw", "constituents", "russell1000")
	syncOne := func(csv, directory, outcome string, count int) string {
		t.Helper()

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == iwbPath {
				fmt.Fprint(w, csv)

				return
			}

			fmt.Fprint(w, directory)
		}))
		defer server.Close()

		client := outbound.NewClient(outbound.Config{GatewayURL: server.URL}, time.Second)

		var output strings.Builder

		err := membership.SyncRussell(t.Context(), client, appdata.Dir(root), []string{"russell1000"}, sec.DefaultCompanyTickersURL, userAgent, &output)
		if (err != nil) != (outcome == "failed") || !strings.Contains(output.String(), "outcome="+outcome) {
			t.Fatalf("expected %s, got %s err=%v", outcome, output.String(), err)
		}

		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) != count {
			t.Fatalf("expected %d versions, entries=%v err=%v", count, entries, err)
		}

		last := entries[len(entries)-1].Name()
		if outcome != "failed" && !strings.Contains(output.String(), last) {
			t.Errorf("missing retained path in %s", output.String())
		}

		if outcome == "unchanged" && strings.Contains(csv, "Dec 17") && !strings.Contains(output.String(), "observed_as_of=2026-12-17") {
			t.Errorf("missing observation date in %s", output.String())
		}

		return filepath.Join(dir, last)
	}

	base := fundCSV(false)
	first := syncOne(base, tickerFixture, "written", 1)

	original, err := os.ReadFile(first)
	if err != nil {
		t.Fatal(err)
	}

	before, err := os.Stat(first)
	if err != nil {
		t.Fatal(err)
	}

	syncOne(base, tickerFixture, "unchanged", 1)
	lines := strings.Split(base, "\n")
	lines[3], lines[4] = lines[4], lines[3]
	reordered := strings.ReplaceAll(strings.Join(lines, "\n"), "1.00", "1.0000")
	syncOne(reordered, tickerFixture, "unchanged", 1)
	syncOne(strings.Replace(base, "Dec 16", "Dec 17", 1), tickerFixture, "unchanged", 1)

	after, err := os.Stat(first)
	if err != nil || !before.ModTime().Equal(after.ModTime()) {
		t.Fatalf("unchanged file modified: %v", err)
	}

	changed := strings.Replace(base, "1.00", "1.01", 1)
	syncOne(changed, tickerFixture, "written", 2)

	third := syncOne(base, tickerFixture, "written", 3)
	if !strings.HasSuffix(third, first[strings.LastIndex(first, "_"):]) {
		t.Fatal("reversion must reproduce the first digest")
	}

	resolved := strings.Replace(tickerFixture, "DUP", "OTHER", 1)
	latest := syncOne(base, resolved, "written", 4)
	syncOne(strings.Replace(base, "Dec 16", "Dec 15", 1), resolved, "failed", 4)
	syncOne("<html>error</html>", resolved, "failed", 4)

	data, err := os.ReadFile(latest)
	if err != nil {
		t.Fatal(err)
	}

	history, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = history.Close() }()

	tampered := bytes.Replace(data, []byte("Issuer"), []byte("Tampered"), 1)
	if err := history.WriteFile(filepath.Base(latest), tampered, 0o600); err != nil {
		t.Fatal(err)
	}

	syncOne(base, resolved, "failed", 4)

	if data, err := os.ReadFile(first); err != nil || !bytes.Equal(data, original) {
		t.Fatalf("original version changed: %v", err)
	}
}
