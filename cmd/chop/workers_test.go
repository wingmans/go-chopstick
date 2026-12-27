package main

import (
	"log/slog"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/platform/outbound"
)

func TestProcessingSkipsIngestSettings(t *testing.T) {
	root := t.TempDir()
	t.Setenv(appdata.EnvName, root)
	t.Setenv("CHOP_EDGAR_FROM_YEAR", "bad")
	t.Setenv("CHOP_EDGAR_FORM_TYPES", "bad")
	t.Setenv("CHOP_EDGAR_SET", "missing")
	t.Setenv("CHOP_NATS_URL", "nats://test:4222")
	t.Setenv(outbound.GatewayURLEnv, "invalid")
	t.Setenv(outbound.GatewayUserEnv, "")
	t.Setenv(outbound.GatewayPassEnv, "")

	var model cli

	parser, err := newParser(&model, environmentDefaults())
	if err != nil {
		t.Fatal(err)
	}

	args := []string{"process", "run", "-parsed-dir", "local", "--analysis-db", "custom.db", "--verbose"}

	parsed, err := parser.Parse(argsWithDefaultHelp(args))
	if err != nil {
		t.Fatal(err)
	}

	cfg := model.Process.Run.config(environmentDefaults().DataDir)
	if cfg.ParsedDirectory != "local" || cfg.AnalysisDB != "custom.db" || cfg.PollingDB != filepath.Join(root, "polling.db") ||
		cfg.NATSURL != "nats://test:4222" || !model.Verbose {
		t.Fatalf("processing config = %+v", cfg)
	}

	err = runCommand(parsed, t.Context(), &commandRuntime{commandDefaults: environmentDefaults(), Logger: slog.New(slog.DiscardHandler)})
	if err == nil || !strings.Contains(err.Error(), cfg.PollingDB) {
		t.Fatalf("expected missing local polling database, got %v", err)
	}

	if _, err := environmentDefaults().configForSet(nil); err == nil || !strings.Contains(err.Error(), "CHOP_EDGAR_FROM_YEAR") {
		t.Fatalf("missing ingest validation: %v", err)
	}
}

func TestIngestRunFlags(t *testing.T) {
	t.Setenv(appdata.EnvName, t.TempDir())
	t.Setenv("CHOP_EDGAR_FROM_YEAR", "2023")
	t.Setenv("CHOP_OWNERSHIP_FROM_DATE", "invalid")
	t.Setenv("CHOP_EDGAR_SET", "")
	t.Setenv("CHOP_EDGAR_FORM_TYPES", "8-K")
	t.Setenv("CHOP_INGEST_COMMAND_ADDRESS", "127.0.0.1:1234")
	t.Setenv("CHOP_SEC_USER_AGENT", "environment")
	t.Setenv("CHOP_NATS_URL", "nats://unused:4222")

	var model cli

	parser, err := newParser(&model, environmentDefaults())
	if err != nil {
		t.Fatal(err)
	}

	args := []string{
		"ingest", "run", "--from-date", "2024-06-15", "--nats-url", "nats://local:4222", "--max-attempts", "3",
		"--user-agent", "agent", "--interval", "2m", "--filings-dir", "raw", "--ownership-db", "own.db",
		"--polling-db", "poll.db", "--base-url", "https://example.test",
	}
	if _, err := parser.Parse(args); err != nil {
		t.Fatal(err)
	}

	cfg, err := model.Ingest.Run.config(environmentDefaults())
	if err != nil {
		t.Fatal(err)
	}

	if cfg.OwnershipFrom.Format(time.DateOnly) != "2024-06-15" ||
		cfg.FromYear != 2023 || cfg.CommandAddress != "127.0.0.1:1234" || cfg.UserAgent != "agent" ||
		cfg.NATSURL != "nats://local:4222" || cfg.Interval != 2*time.Minute || cfg.MaxAttempts != 3 ||
		cfg.FilingsDirectory != "raw" || cfg.PollingDB != "poll.db" || cfg.OwnershipDB != "own.db" ||
		cfg.BaseURL != "https://example.test" {
		t.Fatalf("ingest config = %+v", cfg)
	}

	model.Ingest.Run.Interval = 0
	if _, err := model.Ingest.Run.config(environmentDefaults()); err == nil {
		t.Fatal("accepted zero poll interval")
	}
}

func TestWorkerHelpVersionAndInvalidFlags(t *testing.T) {
	t.Setenv(appdata.EnvName, t.TempDir())
	t.Setenv("CHOP_EDGAR_FROM_YEAR", "invalid")

	for _, role := range []string{"ingest", "process"} {
		for _, flag := range []string{"--help", "--version", "-v"} {
			if code := Run([]string{role, "run", flag}); code != 0 {
				t.Errorf("%s run %s returned %d", role, flag, code)
			}
		}
	}

	for _, args := range [][]string{
		{"process", "run", "--user-agent", "test"},
		{"ingest", "run", "--analysis-db", "test"},
		{"process", "run", "--max-attempts", "0"},
	} {
		if code := Run(args); code != 1 {
			t.Errorf("Run(%v) = %d", args, code)
		}
	}
}
