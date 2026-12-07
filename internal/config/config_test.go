package config

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	filingforms "wingman.com/chopstick/internal/edgar/filing/forms"
	"wingman.com/chopstick/internal/edgar/sec"
	"wingman.com/chopstick/internal/ingest/daemon"
	"wingman.com/chopstick/internal/platform/appdata"
)

func TestConfigFromEnvironment(t *testing.T) {
	root := t.TempDir()
	t.Setenv(appdata.EnvName, root)
	t.Setenv("EDGAR_SET", "")
	t.Setenv("EDGAR_FORM_TYPES", "10-K,10-Q")
	t.Setenv("EDGAR_FROM_YEAR", "2022")
	t.Setenv("EDGAR_HTTP_ADDRESS", "127.0.0.1:9090")

	config, err := FromEnvironment()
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

	config, err := FromEnvironment()
	if err != nil {
		t.Fatal(err)
	}

	want := filingforms.SupportedFormTypes()
	if !slices.Equal(config.FormTypes, want) {
		t.Fatalf("form types = %v, want %v", config.FormTypes, want)
	}
}

func TestConfigRejectsInvalidServiceValues(t *testing.T) {
	config := validConfig(t)
	config.FromYear = sec.EarliestPipelineYear - 1

	if err := config.Validate(); err == nil {
		t.Fatal("Validate accepted an invalid from year")
	}
}

func validConfig(t *testing.T) Config {
	t.Helper()

	root := t.TempDir()

	return Config{
		NATSURL:           "nats://127.0.0.1:4222",
		CommandAddress:    daemon.DefaultAddress,
		PollingDB:         filepath.Join(root, "polling.db"),
		NewsDB:            filepath.Join(root, "feed.db"),
		FilingsDirectory:  filepath.Join(root, "filings"),
		ParsedDirectory:   filepath.Join(root, "parsed"),
		AnalysisDB:        filepath.Join(root, "analysis.db"),
		OwnershipDB:       filepath.Join(root, "ownership.db"),
		MasterPath:        filepath.Join(root, "master.tsv"),
		IndexDirectory:    filepath.Join(root, "indexes"),
		IndexZipDirectory: filepath.Join(root, "index-zips"),
		UserAgent:         "test test@example.com",
		HTTPAddress:       "127.0.0.1:8083",
		Interval:          1,
		FormTypes:         []string{"10-K"},
		FromYear:          sec.EarliestPipelineYear,
		MaxAttempts:       5,
	}
}

func TestConfigurationReportsMissingSet(t *testing.T) {
	t.Setenv(appdata.EnvName, t.TempDir())
	t.Setenv("EDGAR_SET", "missing")

	if _, err := FromEnvironment(); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("resolve configuration: got %v, want missing set error", err)
	}
}
