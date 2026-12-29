package main

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"wingmans/chopstick/cmd/internal/startup"
	"wingmans/chopstick/internal/platform/appdata"
)

func TestWebSettings(t *testing.T) {
	root := t.TempDir()
	t.Setenv(appdata.EnvName, root)
	t.Setenv("CHOP_WEB_ADDRESS", "127.0.0.1:9001")
	t.Setenv("CHOP_INGEST_COMMAND_ADDRESS", "127.0.0.1:9003")
	t.Setenv("CHOP_EDGAR_FROM_YEAR", "invalid")
	t.Setenv("CHOP_EDGAR_SET", "local")

	for _, address := range []string{"", "127.0.0.1:9004"} {
		var model cli

		parser, err := newParser(&model, startup.Environment{})
		if err != nil {
			t.Fatal(err)
		}

		args := []string{"--parsed-dir", "parsed", "--verbose"}
		want := "127.0.0.1:9001"

		if address != "" {
			args = append(args, "-address", address)
			want = address
		}

		if _, err := parser.Parse(startup.ServiceArgs(args)); err != nil {
			t.Fatal(err)
		}

		cfg := model.config(startup.Environment{})
		if cfg.HTTPAddress != want || cfg.CommandAddress != "127.0.0.1:9003" ||
			cfg.ParsedDirectory != "parsed" || cfg.SetName != "local" || cfg.AnalysisDB != filepath.Join(root, "analysis.db") ||
			!model.Verbose {
			t.Fatalf("web config = %+v", cfg)
		}
	}
}

func TestWebHelpVersionAndInvalidFlags(t *testing.T) {
	for _, flag := range []string{"-h", "--help", "--version", "-v"} {
		if code := run([]string{flag}); code != 0 {
			t.Errorf("%s returned %d", flag, code)
		}
	}

	if code := run([]string{"--nats-url", "invalid"}); code != 1 {
		t.Errorf("unexpected exit code %d", code)
	}
}

func TestWebCancellationWithCloseFailure(t *testing.T) {
	wrapped := fmt.Errorf("serve: %w", context.Canceled)
	if serveExitCode(context.Canceled) != 0 || serveExitCode(wrapped) != 0 {
		t.Fatal("graceful shutdown reported as failure")
	}

	if serveExitCode(errors.Join(wrapped, errors.New("close database"))) != 1 {
		t.Fatal("cancellation hid the close failure")
	}
}
