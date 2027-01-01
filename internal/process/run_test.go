package process_test

import (
	"errors"
	"log/slog"
	"os"
	"strings"
	"testing"
	"wingmans/chopstick/internal/config"
	"wingmans/chopstick/internal/operator/maintenance"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/process"
)

func TestMissingAnalysisDatabaseStopsProcessing(t *testing.T) {
	ctx := t.Context()
	cfg := config.Defaults(appdata.Dir(t.TempDir()))
	cfg.NATSURL = "nats://127.0.0.1:0"

	if err := maintenance.SetupDatabase(ctx, "polling", cfg.PollingDB); err != nil {
		t.Fatal(err)
	}

	if err := maintenance.SetupDatabase(ctx, "ownership", cfg.OwnershipDB); err != nil {
		t.Fatal(err)
	}

	err := process.Run(ctx, cfg.Processing(), slog.New(slog.DiscardHandler))
	if !errors.Is(err, os.ErrNotExist) || !strings.Contains(err.Error(), cfg.AnalysisDB) ||
		!strings.Contains(err.Error(), "chop setup --analysis") {
		t.Fatalf("expected the missing analysis path and setup command, got %v", err)
	}

	if _, err := os.Stat(cfg.AnalysisDB); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("analysis database should still be absent: %v", err)
	}
}
