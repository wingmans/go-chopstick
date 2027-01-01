package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"wingmans/chopstick/cmd/internal/startup"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/platform/outbound"
)

func TestInvalidInputBeforeGateway(t *testing.T) {
	t.Setenv(appdata.EnvName, t.TempDir())
	t.Setenv("CHOP_FOREX_CURRENCY_DENOM", "EU1")
	t.Setenv(outbound.GatewayURLEnv, "invalid")

	for _, test := range []struct {
		args []string
		want string
	}{
		{[]string{"register", "sync", "--source=unknown"}, "--source"},
		{[]string{"constituents", "sync", "--index=unknown"}, "index"},
		{[]string{"constituents", "sync", "--index=nasdaq100"}, "import"},
		{[]string{"constituents", "sync", "--index=sp500", "--index=russell1000"}, "separately"},
		{[]string{"constituents", "sync", "--index=russell1000", "--index=russell1000"}, "repeated index"},
		{[]string{"constituents", "sync", "--index=russell1000", "--index=unknown"}, "unknown Russell index"},
		{[]string{"constituents", "sync", "--index=russell1000", "-o", "file"}, "only to S&P 500"},
		{[]string{"constituents", "sync", "--index=russell1000", "--wikipedia-url=https://example.org"}, "only to S&P 500"},
		{[]string{"constituents", "reprocess", "--index=russell2500"}, "unknown index"},
		{[]string{"forex", "export", "--currency=USA123"}, "currency must be"},
		{[]string{"forex", "export", "--currency=usd"}, "denomination must be"},
		{[]string{"ownership", "resume", "--max-attempts=0"}, "attempts must be positive"},
		{[]string{"ownership", "resume", "--max-attempts=-1"}, "attempts must be positive"},
	} {
		if got := failedCommand(t, test.args...); !strings.Contains(got, test.want) || strings.Contains(got, outbound.GatewayURLEnv) {
			t.Errorf("%v: %s", test.args, got)
		}
	}
}

func TestPriceSyncLimits(t *testing.T) {
	defaults := testDefaults()

	for _, test := range []struct {
		flags   []string
		limit   int
		timeout time.Duration
	}{
		{nil, 25, 2 * time.Hour},
		{[]string{"--max-symbols=0", "--sync-timeout=0"}, 0, 0},
		{[]string{"--max-symbols=7", "--sync-timeout=1m"}, 7, time.Minute},
	} {
		var model cli

		parser, err := newParser(&model, defaults)
		if err != nil {
			t.Fatal(err)
		}

		if _, err := parser.Parse(append([]string{"prices", "sync"}, test.flags...)); err != nil {
			t.Fatal(err)
		}

		got := model.Prices.Sync
		if got.MaxSymbols != test.limit || got.SyncTimeout != test.timeout {
			t.Errorf("sync %+v", got)
		}
	}
}

func TestArtifactViewerAvoidsGatewayPort(t *testing.T) {
	defaults := testDefaults()

	for _, address := range []string{"", "127.0.0.1:17999"} {
		var model cli

		parser, err := newParser(&model, defaults)
		if err != nil {
			t.Fatal(err)
		}

		args := []string{"artifacts", "serve", "--cik=123", "--accession=a"}
		if address != "" {
			args = append(args, "--address="+address)
		}

		if _, err := parser.Parse(args); err != nil {
			t.Fatal(err)
		}

		got := model.Artifacts.Serve.Address
		if "http://"+got == outbound.DefaultGatewayURL || (address != "" && address != got) || (address == "" && got != "127.0.0.1:8091") {
			t.Errorf("viewer address %s", got)
		}
	}
}

func TestConfigurationReportsMissingSet(t *testing.T) {
	t.Setenv(appdata.EnvName, t.TempDir())
	t.Setenv("CHOP_EDGAR_SET", "missing")

	if _, err := environmentDefaults().configForSet(nil); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("resolve configuration: got %v, want missing set error", err)
	}
}

func TestHistoricalFlagsOverrideInvalidEnvironment(t *testing.T) {
	root := t.TempDir()
	t.Setenv(appdata.EnvName, root)
	t.Setenv("CHOP_EDGAR_FROM_YEAR", "invalid")
	t.Setenv("CHOP_EDGAR_SET", "missing")
	t.Setenv("CHOP_EDGAR_FORM_TYPES", "10-K")

	if got := failedCommand(t, "rebuild", "edgar", "--set", "missing"); !strings.Contains(got, "--confirm is required") {
		t.Fatalf("unconfirmed rebuild: %s", got)
	}

	writeIngestFixture(t, filepath.Join(root, "sets", "valid.json"), `{
  "name":"valid","as_of":"2026-10-01","source":"fixture",
  "members":[{"cik":"0000000001","ticker":"AAA","name":"Example"}]
 }`)

	code, out, diag := captureCommand(t, "backfill", "--noop", "--set=valid", "--from-year=2024")
	if code != 0 || !strings.Contains(out, "backfill valid from 2024") || !strings.Contains(out, "1 selected CIK") {
		t.Fatalf("explicit backfill: exit %d, %q, %s", code, out, diag)
	}

	t.Setenv("CHOP_EDGAR_FROM_YEAR", "2022")
	t.Setenv("CHOP_EDGAR_SET", "valid")

	code, out, diag = captureCommand(t, "backfill", "--noop")
	if code != 0 || !strings.Contains(out, "backfill valid from 2022") || !strings.Contains(out, "1 selected CIK") {
		t.Fatalf("environment backfill: exit %d, %q, %s", code, out, diag)
	}
}

func environmentDefaults() commandDefaults {
	return commandDefaultsFromEnvironment(startup.Environment{})
}

func unsetSettings(t *testing.T, keys ...string) {
	t.Helper()

	for _, key := range keys {
		t.Setenv(key, "")

		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
}

func TestOwnershipPreviewSkipsGateway(t *testing.T) {
	root := t.TempDir()
	t.Setenv(appdata.EnvName, root)
	t.Setenv("CHOP_OUTBOUND_GATEWAY_URL", "invalid")

	master := filepath.Join(root, "master.tsv")

	if got := failedCommand(t, "ownership", "--form-type=10-K", "--noop"); !strings.Contains(got, "unrecognized ownership form") {
		t.Errorf("invalid form: %s", got)
	}

	const rows = "100|Demo|13F-HR|2024-02-14|edgar/data/100/0000000100-24-000001.txt\n" +
		"100|Demo|13F-HR|2024-02-29|edgar/data/100/0000000100-24-000002.txt\n"
	writeIngestFixture(t, master, rows)
	t.Setenv("CHOP_OWNERSHIP_FROM_DATE", "invalid")

	args := []string{"ownership", "backfill", "--master", master, "--noop", "--log=off"}

	for _, test := range []struct{ flag, want string }{
		{"--from-date=2024-02-29", "planned 1"},
		{"--from-year=2024", "planned 2"},
	} {
		code, out, diag := captureCommand(t, append(args, test.flag)...)
		if code != 0 || !strings.Contains(out, test.want) {
			t.Fatalf("%s: exit %d, %q, %s", test.flag, code, out, diag)
		}
	}

	if _, err := os.Stat(filepath.Join(root, "ownership.db")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("preview database stat: %v", err)
	}

	if got := failedCommand(t, "ownership", "backfill", "--master", master, "--from-year=2024"); !strings.Contains(got, outbound.GatewayURLEnv) {
		t.Errorf("download gateway: %s", got)
	}

	for _, test := range []struct {
		args []string
		want string
	}{
		{[]string{"status", "--verbose", "--from-date=2024-02-30"}, "invalid --from-date"},
		{[]string{"backfill", "--noop", "--from-year=2024", "--from-date=2024-02-29"}, "--from-date and --from-year"},
		{[]string{"backfill", "--noop"}, "invalid CHOP_OWNERSHIP_FROM_DATE"},
		{[]string{"backfill", "--noop", "--from-date=2015-12-31"}, "ownership start must be between"},
		{[]string{"backfill", "--noop", "--from-date=9999-12-31"}, "ownership start must be between"},
	} {
		if got := failedCommand(t, append([]string{"ownership"}, test.args...)...); !strings.Contains(got, test.want) {
			t.Errorf("%v: %s", test.args, got)
		}
	}
}

func TestIndexAndFilingPreviewsSkipGateway(t *testing.T) {
	root := t.TempDir()
	t.Setenv(appdata.EnvName, root)
	t.Setenv("CHOP_OUTBOUND_GATEWAY_URL", "invalid")

	const rows = "123|Demo|10-K|2025-01-31|edgar/data/123/0000000123-24-000001.txt\n" +
		"456|Other|10-K|2025-01-31|edgar/data/456/0000000456-24-000002.txt\n"

	master := filepath.Join(root, "cache", "indexes", "master.tsv")
	writeIngestFixture(t, master, rows)

	source := filepath.Join(root, "preview.txt")

	const header = `<SEC-DOCUMENT>0000000123-24-000001.txt
<SEC-HEADER>
ACCESSION NUMBER: 0000000123-24-000001
CONFORMED SUBMISSION TYPE: 10-K
CENTRAL INDEX KEY: 123
</SEC-HEADER>
`
	writeIngestFixture(t, source, header)

	numbers := filepath.Join(t.TempDir(), "accessions.txt")
	writeIngestFixture(t, numbers, "0000000123-24-000001\nbad")

	got := failedCommand(t, "filings", "--accessions-file", numbers, "--noop")
	if !strings.Contains(got, numbers+":2: invalid SEC accession") {
		t.Fatalf("malformed accession: %s", got)
	}

	writeIngestFixture(t, numbers, " 0000000123-24-000001\r\n\n0000000123-24-000001")

	if got := failedCommand(t, "parse", "--file", source, "--cik=123"); !strings.Contains(got, "--file cannot be combined") {
		t.Errorf("file with filters: %s", got)
	}

	for _, test := range []struct {
		args []string
		want string
	}{
		{[]string{"index", "refresh", "--from-year=2025"}, "2025-QTR1"},
		{[]string{"filings", "--cik=123"}, "selected=1 planned=1"},
		{[]string{"filings", "--accessions-file", numbers}, "selected=1 planned=1"},
		{[]string{"filings", "--accessions-file", numbers, "--cik=123"}, "selected=1 planned=1"},
		{[]string{"filings", "--cik=999"}, "selected=0 planned=0"},
		{[]string{"parse", "--file", source}, "planned=1"},
	} {
		code, out, diag := captureCommand(t, append(test.args, "--noop", "--log=off")...)
		if code != 0 || !strings.Contains(out, test.want) || diag != "" {
			t.Errorf("%v: exit %d out=%q diag=%q", test.args, code, out, diag)
		}
	}

	if entries, err := os.ReadDir(root); err != nil || len(entries) != 2 {
		t.Errorf("preview changed root: %v %v", entries, err)
	}

	if got, err := os.ReadFile(master); err != nil || string(got) != rows {
		t.Errorf("preview changed the master index: %q, %v", got, err)
	}

	for _, args := range [][]string{
		{"index", "refresh", "--from-year=2025", "--log=error"},
		{"filings", "--cik=123", "--log=error"},
	} {
		if code := Run(append(args, "--noop")); code != 0 {
			t.Errorf("preview %v exited with %d", args, code)
		}

		if got := failedCommand(t, args...); !strings.Contains(got, "CHOP_OUTBOUND_GATEWAY_URL") {
			t.Errorf("download %v: %s", args, got)
		}
	}
}
