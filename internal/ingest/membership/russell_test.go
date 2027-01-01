package membership

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/platform/outbound"
)

const (
	userAgent      = "constituents-test"
	iwbPath        = "/us/products/239707/ishares-russell-1000-etf/latest-holdings.csv"
	smmdPath       = "/us/products/288024/ishares-russell-2500-etf/latest-holdings.csv"
	russellTickers = `{"1":{"ticker":"BF-A","cik_str":42},"2":{"ticker":"BF.B","cik_str":42},
		"3":{"ticker":"DUP","cik_str":555},"4":{"ticker":"DUP","cik_str":333}}`
)

func russellClient(t *testing.T, handler http.HandlerFunc) *http.Client {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	client := outbound.NewClient(outbound.Config{GatewayURL: server.URL}, 5*time.Second)
	t.Cleanup(client.CloseIdleConnections)

	return client
}

func TestRussellSync(t *testing.T) {
	var secCalls, iwbCalls, smmdCalls atomic.Int32

	root := t.TempDir()
	client := russellClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.UserAgent() != userAgent {
			t.Errorf("unexpected agent %q", r.UserAgent())
		}

		switch r.URL.Path {
		case "/tickers":
			secCalls.Add(1)
			fmt.Fprint(w, russellTickers)
		case iwbPath:
			iwbCalls.Add(1)
			fmt.Fprint(w, russellCSV(false))
		case smmdPath:
			smmdCalls.Add(1)
			fmt.Fprint(w, russellCSV(true))
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
		}
	})

	indexes := []string{"russell1000", "russell2500"}
	if err := SyncRussell(t.Context(), client, appdata.Dir(root), indexes, "https://sec.example/tickers", userAgent, io.Discard); err != nil {
		t.Fatal(err)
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

	if err := SyncRussell(t.Context(), client, appdata.Dir(root), indexes[:1], "https://sec.example/tickers", userAgent, io.Discard); err != nil {
		t.Fatal(err)
	}

	if secCalls.Load() != 2 || iwbCalls.Load() != 2 || smmdCalls.Load() != 1 {
		t.Fatal("single selection fetched wrong funds")
	}

	if entries, err := os.ReadDir(root); err != nil || len(entries) != 1 || entries[0].Name() != "raw" {
		t.Fatalf("expected only raw output, got %v err=%v", entries, err)
	}
}

func TestRussellFailureIsolation(t *testing.T) {
	indexes := []string{"russell1000", "russell2500"}

	t.Run("directory", func(t *testing.T) {
		root := t.TempDir()
		client := russellClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Host != "www.sec.gov" {
				t.Errorf("unexpected request %s", r.Host)
			}

			fmt.Fprint(w, "{}")
		})

		if err := SyncRussell(t.Context(), client, appdata.Dir(root), indexes, sec.DefaultCompanyTickersURL, userAgent, io.Discard); err == nil {
			t.Fatal("accepted empty directory")
		}

		if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
			t.Fatalf("entries=%v err=%v", entries, err)
		}
	})
	t.Run("first fund", func(t *testing.T) {
		root := t.TempDir()
		client := russellClient(t, func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case iwbPath:
				http.Error(w, "failed", http.StatusForbidden)
			case smmdPath:
				fmt.Fprint(w, russellCSV(true))
			default:
				fmt.Fprint(w, russellTickers)
			}
		})

		if err := SyncRussell(t.Context(), client, appdata.Dir(root), indexes, sec.DefaultCompanyTickersURL, userAgent, io.Discard); err == nil {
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
	base := russellCSV(false)
	first := syncRussellVersion(t, root, base, russellTickers, "written", 1)

	original, err := os.ReadFile(first)
	if err != nil {
		t.Fatal(err)
	}

	before, err := os.Stat(first)
	if err != nil {
		t.Fatal(err)
	}

	syncRussellVersion(t, root, base, russellTickers, "unchanged", 1)
	lines := strings.Split(base, "\n")
	lines[3], lines[4] = lines[4], lines[3]
	reordered := strings.ReplaceAll(strings.Join(lines, "\n"), "1.00", "1.0000")
	syncRussellVersion(t, root, reordered, russellTickers, "unchanged", 1)
	syncRussellVersion(t, root, strings.Replace(base, "Dec 16", "Dec 17", 1), russellTickers, "unchanged", 1)

	after, err := os.Stat(first)
	if err != nil || !before.ModTime().Equal(after.ModTime()) {
		t.Fatalf("unchanged file modified: %v", err)
	}

	changed := strings.Replace(base, "1.00", "1.01", 1)
	syncRussellVersion(t, root, changed, russellTickers, "written", 2)

	third := syncRussellVersion(t, root, base, russellTickers, "written", 3)
	if !strings.HasSuffix(third, first[strings.LastIndex(first, "_"):]) {
		t.Fatal("reversion must reproduce the first digest")
	}

	resolved := strings.Replace(russellTickers, "DUP", "OTHER", 1)
	latest := syncRussellVersion(t, root, base, resolved, "written", 4)
	syncRussellVersion(t, root, strings.Replace(base, "Dec 16", "Dec 15", 1), resolved, "failed", 4)
	syncRussellVersion(t, root, "<html>error</html>", resolved, "failed", 4)

	data, err := os.ReadFile(latest)
	if err != nil {
		t.Fatal(err)
	}

	history, err := os.OpenRoot(filepath.Dir(first))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = history.Close() }()

	tampered := bytes.Replace(data, []byte("Issuer"), []byte("Tampered"), 1)
	if err := history.WriteFile(filepath.Base(latest), tampered, 0o600); err != nil {
		t.Fatal(err)
	}

	syncRussellVersion(t, root, base, resolved, "failed", 4)

	if data, err := os.ReadFile(first); err != nil || !bytes.Equal(data, original) {
		t.Fatalf("original version changed: %v", err)
	}
}

func syncRussellVersion(t *testing.T, root, csv, directory, outcome string, count int) string {
	t.Helper()

	dir := filepath.Join(root, "raw", "constituents", "russell1000")

	client := russellClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == iwbPath {
			fmt.Fprint(w, csv)

			return
		}

		fmt.Fprint(w, directory)
	})

	var output strings.Builder

	err := SyncRussell(t.Context(), client, appdata.Dir(root), []string{"russell1000"}, sec.DefaultCompanyTickersURL, userAgent, &output)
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

func russellCSV(smmd bool) string {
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
