package main

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"wingmans/chopstick/cmd/internal/startup"
	"wingmans/chopstick/internal/platform/appdata"

	filingforms "wingmans/chopstick/internal/edgar/filing/forms"
)

func TestConfigFromEnvironment(t *testing.T) {
	root := t.TempDir()
	t.Setenv(appdata.EnvName, root)
	t.Setenv("EDGAR_SET", "")
	t.Setenv("EDGAR_FORM_TYPES", "10-K,10-Q")
	t.Setenv("EDGAR_FROM_YEAR", "2022")
	t.Setenv("EDGAR_HTTP_ADDRESS", "127.0.0.1:9090")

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

func TestConfigDefaultFinancialFormsIncludeAmendments(t *testing.T) {
	t.Setenv(appdata.EnvName, t.TempDir())
	t.Setenv("EDGAR_SET", "")
	t.Setenv("EDGAR_FORM_TYPES", "")

	config, err := environmentDefaults().configForSet(nil)
	if err != nil {
		t.Fatal(err)
	}

	want := filingforms.SupportedFormTypes()
	if !slices.Equal(config.FormTypes, want) {
		t.Fatalf("form types = %v, want %v", config.FormTypes, want)
	}
}

func TestConfigurationReportsMissingSet(t *testing.T) {
	t.Setenv(appdata.EnvName, t.TempDir())
	t.Setenv("EDGAR_SET", "missing")

	if _, err := environmentDefaults().configForSet(nil); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("resolve configuration: got %v, want missing set error", err)
	}
}

func TestHistoricalFlagsOverrideInvalidEnvironment(t *testing.T) {
	root := t.TempDir()
	t.Setenv(appdata.EnvName, root)
	t.Setenv("EDGAR_FROM_YEAR", "invalid")
	t.Setenv("EDGAR_SET", "missing")
	t.Setenv("EDGAR_FORM_TYPES", "10-K")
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

	cfg, err := environmentDefaults().historicalConfig(c.Set, c.FromYear, c.NATSURL)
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
