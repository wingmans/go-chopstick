package main

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
	"wingmans/chopstick/cmd/internal/startup"
	"wingmans/chopstick/internal/platform/appdata"

	filingforms "wingmans/chopstick/internal/edgar/filing/forms"
)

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

func TestConfigDefaultFinancialFormsIncludeAmendments(t *testing.T) {
	t.Setenv(appdata.EnvName, t.TempDir())
	t.Setenv("CHOP_EDGAR_SET", "")
	unsetSettings(t, "CHOP_EDGAR_FORM_TYPES")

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
