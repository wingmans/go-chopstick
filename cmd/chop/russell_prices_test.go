package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"wingmans/chopstick/internal/ingest/membership"
	"wingmans/chopstick/internal/ingest/prices"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/platform/outbound"
	"wingmans/chopstick/internal/testhelper"
)

func TestRussellPriceCommands(t *testing.T) {
	var sources, charts atomic.Int32

	day := time.Date(2026, 12, 16, 15, 0, 0, 0, time.UTC).Unix()
	root := t.TempDir()
	t.Setenv(appdata.EnvName, root)

	gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/healthz":
			w.WriteHeader(http.StatusOK)
		case "/":
			http.Error(w, "denied", http.StatusForbidden)
		case "/files/company_tickers.json":
			sources.Add(1)
			fmt.Fprint(w, strings.TrimSuffix(testhelper.RussellTickers, "}")+`,"5":{"ticker":"SYY","cik_str":2134688}}`)
		case testhelper.IWBPath:
			sources.Add(1)
			fmt.Fprint(w, strings.ReplaceAll(testhelper.RussellCSV(false), "Dec 16", "Dec 15"))
			fmt.Fprintln(w, "SYY,SYSCO HOLDINGS CORP,Consumer Staples,Equity,26726471.04,NYSE,352406,0.06")
			fmt.Fprintln(w, "SYY,SYSCO HOLDINGS,Consumer Staples,Equity,174343.68,NYSE,2304,-")
		case testhelper.SMMDPath:
			sources.Add(1)
			fmt.Fprint(w, testhelper.RussellCSV(true))
		case "/v8/finance/chart/SMMD":
			charts.Add(1)
			http.Error(w, "unexpected second chart", http.StatusBadRequest)
		case "/v8/finance/chart/IWB":
			if r.Host != "query1.finance.yahoo.com" {
				t.Errorf("unexpected upstream %s", r.Host)
			}

			charts.Add(1)
			fmt.Fprintf(w, `{"chart":{"result":[{"meta":{"currency":"USD","symbol":"IWB"},
				"timestamp":[%d],"indicators":{"quote":[{"open":[20],"close":[22],"volume":[500]}],
				"adjclose":[{"adjclose":[21]}]},"events":{"dividends":{"one":{"date":%d,"amount":1}}}}]}}`, day, day)
		default:
			t.Errorf("unexpected gateway request %s %s", r.Host, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(gateway.Close)
	t.Setenv(outbound.GatewayURLEnv, gateway.URL)
	t.Setenv(outbound.GatewayUserEnv, "test")
	t.Setenv(outbound.GatewayPassEnv, "test")

	if code := Run([]string{"constituents", "sync", "--index", "russell1000", "--index", "russell2500"}); code != 0 {
		t.Fatalf("holdings sync exit code %d", code)
	}

	files, err := membership.RussellSnapshots(root, "russell1000")
	if err != nil || len(files) != 1 {
		t.Fatalf("snapshots=%v err=%v", files, err)
	}

	raw, err := files[0].Holdings()
	if err != nil || len(raw.Members) != 1002 || raw.Members[3].Name != "SYSCO HOLDINGS" ||
		raw.Members[4].Name != "SYSCO HOLDINGS CORP" {
		t.Fatalf("expected both Sysco positions in Register, err=%v", err)
	}

	selected, count, err := membership.RussellMembers(appdata.Dir(root), "russell1000")
	if err != nil || count != 1002 || len(selected.Members) != 3 ||
		selected.Members[2].Ticker != "SYY" || selected.Members[2].Name != "SYSCO HOLDINGS CORP" {
		t.Fatalf("expected one SYY listing for prices, got %+v err=%v", selected.Members, err)
	}

	db := filepath.Join(root, "market.db")
	if err := prices.Setup(t.Context(), db, filepath.Join(root, "market", "yahoo", "batches")); err != nil {
		t.Fatal(err)
	}

	sets := filepath.Join(root, "sets")
	if err := os.MkdirAll(sets, 0o750); err != nil {
		t.Fatal(err)
	}

	const sp500 = `{"name":"sp500","source":"test","as_of":"2026-12-16","benchmark":"^GSPC",
		"members":[{"ticker":"BF.B","name":"Issuer","cik":"0000000042"}]}`
	if err := os.WriteFile(filepath.Join(sets, "sp500.json"), []byte(sp500), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, flags := range [][]string{
		{"--set", "russell1000", "--ticker", "IWB", "--ticker", "SYY"},
		{"--set", "russell2500", "--ticker", "SMMD"},
		{"--set", "sp500", "--set", "russell1000", "--ticker", "^GSPC", "--ticker", "BF-B", "--ticker", "IWB"},
	} {
		if code := Run(append([]string{"prices", "status"}, flags...)); code != 0 {
			t.Fatalf("status %v exit code %d", flags, code)
		}
	}

	got := failedCommand(t, "prices", "fetch", "--set=sp500", "--manifest=custom.json")
	if !strings.Contains(got, "--set and --manifest") || charts.Load() != 0 {
		t.Fatalf("conflicting price sources: %s, %d requests", got, charts.Load())
	}

	scope := []string{"--set=russell1000", "--set=russell2500", "--from=2026-12-16", "--to=2026-12-16"}
	args := append([]string{"prices", "status", "-t", "IWB", "-t", "SMMD"}, scope...)

	code, out, diag := captureCommand(t, args...)
	if code != 0 || !strings.Contains(out, "selected 2 symbols") {
		t.Fatalf("two sets: exit %d, %s, %s", code, out, diag)
	}

	args = append([]string{"prices", "fetch", "--ticker=IWB", "--ticker=SMMD", "--max-symbols=1", "--max-duration=30s"}, scope...)

	code, out, diag = captureCommand(t, args...)
	if code != 0 || !strings.Contains(out, "selected 2 symbols") || charts.Load() != 1 {
		t.Fatalf("capped fetch: exit %d, %d charts, %s, %s", code, charts.Load(), out, diag)
	}

	t.Setenv(outbound.GatewayURLEnv, "invalid")

	for _, command := range []string{"sync", "reprocess", "repair"} {
		args := append([]string{"prices", command, "--ticker=IWB"}, scope...)
		if code := Run(args); code != 0 {
			t.Fatalf("%s exit code %d", command, code)
		}
	}

	if charts.Load() != 1 || sources.Load() != 3 {
		t.Fatalf("unexpected gateway requests: %d charts, %d sources", charts.Load(), sources.Load())
	}

	history, err := prices.OpenHistory(t.Context(), db, prices.Provider)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = history.Close() }()

	rows, err := history.DailyPrices(t.Context(), "IWB", "", "", 0)
	if err != nil || len(rows) != 1 || rows[0].AdjustedClose != 21 || rows[0].Volume == nil || *rows[0].Volume != 500 {
		t.Fatalf("ETF prices %+v, err=%v", rows, err)
	}

	actions, err := history.ChartActions(t.Context(), "IWB", "2026-12-16", "2026-12-16")
	if err != nil || len(actions) != 1 || actions[0].Type != "dividend" || actions[0].Amount != 1 {
		t.Fatalf("ETF actions %+v, err=%v", actions, err)
	}
}
