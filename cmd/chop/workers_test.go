package main

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/platform/buildinfo"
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

	if code, _, diag := captureCommand(t, "setup", "--polling"); code != 0 {
		t.Fatal(diag)
	}

	path := filepath.Join(root, "custom analysis.db")

	diag := failedCommand(t, "process", "run", "-parsed-dir", "local", "--analysis-db", path, "--verbose")
	if !strings.Contains(diag, path) || !strings.Contains(diag, "chop setup --analysis") {
		t.Fatalf("missing analysis database should identify the path and setup command: %s", diag)
	}

	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("analysis database should still be absent: %v", err)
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
	t.Setenv("CHOP_NATS_URL", "nats://local:4222")

	var model cli

	parser, err := newParser(&model, environmentDefaults())
	if err != nil {
		t.Fatal(err)
	}

	if _, err := parser.Parse([]string{"ingest", "run", "--from-date=2024-06-15", "--ownership-db=own.db", "--polling-db=poll.db"}); err != nil {
		t.Fatal(err)
	}

	cfg, err := model.Ingest.Run.config(environmentDefaults())
	if err != nil {
		t.Fatal(err)
	}

	if cfg.OwnershipFrom.Format(time.DateOnly) != "2024-06-15" || cfg.PollingDB != "poll.db" || cfg.OwnershipDB != "own.db" {
		t.Fatalf("date %v, stores %q and %q", cfg.OwnershipFrom, cfg.PollingDB, cfg.OwnershipDB)
	}

	if !slices.Equal(cfg.FormTypes, []string{"8-K"}) || cfg.NATSURL != "nats://local:4222" {
		t.Fatalf("forms %v, NATS %q", cfg.FormTypes, cfg.NATSURL)
	}

	unsetSettings(t, "CHOP_OWNERSHIP_FROM_DATE")

	model.Ingest.Run.FromDate = nil

	cfg, err = model.Ingest.Run.config(environmentDefaults())
	if err != nil || cfg.FromYear != 2023 || !cfg.OwnershipFrom.IsZero() {
		t.Fatalf("financial year %d, ownership date %v: %v", cfg.FromYear, cfg.OwnershipFrom, err)
	}

	model.Ingest.Run.Interval = 0
	if _, err := model.Ingest.Run.config(environmentDefaults()); err == nil || !strings.Contains(err.Error(), "poll interval") {
		t.Fatalf("zero interval: %v", err)
	}
}

func TestWorkerHelpVersionAndInvalidFlags(t *testing.T) {
	t.Setenv(appdata.EnvName, t.TempDir())
	t.Setenv("CHOP_EDGAR_FROM_YEAR", "invalid")

	for _, test := range []struct {
		args []string
		want string
	}{
		{nil, "Usage: chop <command>"},
		{[]string{"forex"}, "Usage: chop forex <command>"},
		{[]string{"forex", "-?"}, "Usage: chop forex <command>"},
		{[]string{"constituents"}, "Usage: chop constituents <command>"},
		{[]string{"--log", "info", "ingest", "run", "-help"}, "Usage: chop ingest run"},
		{[]string{"--log", "info", "process", "run", "-help"}, "Usage: chop process run"},
		{[]string{"--log=error", "--verbose", "process", "run", "-help"}, "Usage: chop process run"},
		{[]string{"--verbose", "ingest", "run", "-help"}, "Usage: chop ingest run"},
		{[]string{"process", "run", "-v"}, buildinfo.Version},
		{[]string{"ingest", "run", "--version"}, buildinfo.Version},
	} {
		code, out, diag := captureCommand(t, test.args...)
		if code != 0 || !strings.Contains(out, test.want) {
			t.Errorf("%v: exit %d, %q, %s", test.args, code, out, diag)
		}
	}

	for _, test := range []struct {
		args []string
		want string
	}{
		{[]string{"process", "run", "--user-agent", "test"}, "--user-agent"},
		{[]string{"ingest", "run", "--analysis-db", "test"}, "--analysis-db"},
		{[]string{"process", "run", "--max-attempts", "0"}, "maximum attempts must be positive"},
	} {
		code, out, diag := captureCommand(t, test.args...)
		if code != 1 || !strings.Contains(out+diag, test.want) {
			t.Errorf("%v: exit %d, %q, %s", test.args, code, out, diag)
		}
	}
}
