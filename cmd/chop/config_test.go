package main

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
	"wingmans/chopstick/cmd/internal/startup"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/platform/outbound"
)

func TestServiceFlagsAfterGlobalOptions(t *testing.T) {
	for _, worker := range []string{"ingest", "process"} {
		for _, prefix := range [][]string{{"--verbose"}, {"--log", "info"}, {"--log=error", "--verbose"}} {
			args := slices.Concat(prefix, []string{worker, "run", "-help"})
			if code, out, diag := captureCommand(t, args...); code != 0 || !strings.Contains(out, worker+" run") {
				t.Errorf("%v: %d %s", args, code, diag)
			}
		}
	}

	for _, args := range [][]string{{"--log", "ingest", "run", "-help"}, {"--", "ingest", "run", "-help"}, {"constituents", "import", "-help"}} {
		if !slices.Equal(args, argsWithDefaultHelp(args)) {
			t.Errorf("rewrote %v", args)
		}
	}
}

func TestInvalidSyncChoicesBeforeGateway(t *testing.T) {
	t.Setenv(outbound.GatewayURLEnv, "invalid")

	for _, test := range []struct {
		args []string
		want string
	}{
		{[]string{"register", "sync", "--source=unknown"}, "--source"},
		{[]string{"constituents", "sync", "--index=unknown"}, "index"},
		{[]string{"constituents", "sync", "--index=nasdaq100"}, "import"},
	} {
		if got := failedCommand(t, test.args...); !strings.Contains(got, test.want) || strings.Contains(got, outbound.GatewayURLEnv) {
			t.Errorf("%v: %s", test.args, got)
		}
	}
}

func TestViewerAndPriceDefaults(t *testing.T) {
	defaults := testDefaults()
	defaults.DataDir = appdata.Dir(t.TempDir())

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
		if got.MaxSymbols != test.limit || got.SyncTimeout != test.timeout || got.BatchDir != defaults.DataDir.Path("market", "yahoo", "batches") {
			t.Errorf("sync %+v", got)
		}
	}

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

func TestConfigFromEnvironment(t *testing.T) {
	root := t.TempDir()
	t.Setenv(appdata.EnvName, root)
	t.Setenv("CHOP_EDGAR_SET", "")
	t.Setenv("CHOP_EDGAR_FORM_TYPES", "10-K,10-Q")
	t.Setenv("CHOP_EDGAR_FROM_YEAR", "2022")
	t.Setenv("CHOP_WEB_ADDRESS", "127.0.0.1:9090")

	config, err := environmentDefaults().configForSet(nil)
	if err != nil {
		t.Fatal(err)
	}

	if config.PollingDB != filepath.Join(root, "polling.db") {
		t.Fatalf("polling database = %q", config.PollingDB)
	}

	if config.HTTPAddress != "127.0.0.1:9090" {
		t.Fatalf("HTTP address = %q", config.HTTPAddress)
	}

	if config.FromYear != 2022 {
		t.Fatalf("from year = %d", config.FromYear)
	}

	if len(config.FormTypes) != 2 {
		t.Fatalf("form types = %v", config.FormTypes)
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

	var model cli

	parser, err := newParser(&model, environmentDefaults())
	if err != nil {
		t.Fatal(err)
	}

	if _, err := parser.Parse([]string{"backfill", "--set", "valid", "--from-year", "2024"}); err != nil {
		t.Fatal(err)
	}

	c := model.Backfill

	cfg, err := environmentDefaults().historicalConfig(c.Set, c.FromYear, c.NATSURL, c.FromDate)
	if err != nil {
		t.Fatal(err)
	}

	if cfg.FromYear != 2024 || cfg.SetName != "valid" || !slices.Equal(cfg.CIKs, []string{"0000000001"}) {
		t.Fatalf("year=%d set=%q CIKs=%v", cfg.FromYear, cfg.SetName, cfg.CIKs)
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

func TestOwnershipFilingDate(t *testing.T) {
	const key = "CHOP_OWNERSHIP_FROM_DATE"

	unsetSettings(t, key)
	t.Setenv("CHOP_EDGAR_FROM_YEAR", "2022")

	defaults := environmentDefaults()
	if date, err := defaults.ownershipFrom(nil); err != nil || !date.IsZero() {
		t.Fatalf("financial year enabled ownership history: %v, %v", date, err)
	}

	path := filepath.Join(t.TempDir(), ".env")
	writeIngestFixture(t, path, key+"=2024-04-11\n")

	env, err := startup.Load(path)
	if err != nil {
		t.Fatal(err)
	}

	defaults = commandDefaultsFromEnvironment(env)
	if date, err := defaults.ownershipFrom(nil); err != nil || date.Format(time.DateOnly) != "2024-04-11" {
		t.Fatalf("project date = %v, %v", date, err)
	}

	t.Setenv(key, "2025-05-16")

	if date, err := defaults.ownershipFrom(nil); err != nil || date.Format(time.DateOnly) != "2025-05-16" {
		t.Fatalf("environment date = %v, %v", date, err)
	}

	t.Setenv(key, "invalid")

	if _, err := defaults.ownershipFrom(nil); err == nil {
		t.Fatal("accepted malformed environment date")
	}

	for _, raw := range []string{"", "2024-02-30", "2015-12-31", "9999-12-31"} {
		if _, err := defaults.ownershipFrom(&raw); err == nil {
			t.Errorf("accepted invalid date %q", raw)
		}
	}

	date, err := defaults.ownershipFrom(new("2024-02-29"))
	if err != nil || date.Format(time.DateOnly) != "2024-02-29" {
		t.Fatalf("explicit date = %v, %v", date, err)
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

	const row = "100|Demo|13F-HR|2024-02-14|edgar/data/100/0000000100-24-000001.txt\n"
	if err := os.WriteFile(master, []byte(row), 0o600); err != nil {
		t.Fatal(err)
	}

	args := []string{"ownership", "backfill", "--master", master, "--from-year", "2024", "--noop", "--log", "error"}
	if code := Run(args); code != 0 {
		t.Fatalf("offline preview exited with %d", code)
	}

	if _, err := os.Stat(filepath.Join(root, "ownership.db")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("preview database stat: %v", err)
	}

	if code := Run([]string{"ownership", "backfill", "--master", master, "--from-year", "2024"}); code != 1 {
		t.Fatalf("invalid gateway accepted for download, exit %d", code)
	}
}

func TestOwnershipDateFlags(t *testing.T) {
	t.Parallel()

	for _, args := range [][]string{
		{"ownership", "status", "--from-date", "2024-05-12", "--verbose"},
		{"ownership", "backfill", "--from-date", "2024-05-12", "--noop"},
		{"ownership", "backfill", "--from-date", "2024-05-12", "--from-year", "2024"},
	} {
		var model cli

		parser, err := newParser(&model, testDefaults())
		if err != nil {
			t.Fatal(err)
		}

		_, err = parser.Parse(args)
		if slices.Contains(args, "--from-year") {
			if err == nil {
				t.Error("accepted conflicting date and year flags")
			}

			continue
		}

		if err != nil {
			t.Fatal(err)
		}

		from := model.Ownership.Backfill.FromDate
		if args[1] == "status" {
			from = model.Ownership.Status.FromDate
		}

		if valueOrEmpty(from) != "2024-05-12" {
			t.Fatalf("missing date for %v", args)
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

	if got := failedCommand(t, "parse", "--file", source, "--cik=123"); !strings.Contains(got, "--file cannot be combined") {
		t.Errorf("file with filters: %s", got)
	}

	for _, test := range []struct {
		args []string
		want string
	}{
		{[]string{"index", "refresh", "--from-year=2025"}, "2025-QTR1"},
		{[]string{"filings", "--cik=123"}, "selected=1 planned=1"},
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
