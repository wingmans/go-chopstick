package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/ingest/daemon"
	"wingmans/chopstick/internal/platform/appdata"
)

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
	cfg := Defaults(appdata.Dir(t.TempDir()))
	if err := cfg.LoadConstituentSet("missing"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("load missing set: %v", err)
	}
}
