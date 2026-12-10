// Package process consumes EDGAR work and maintains the local read models.
package process

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"sync"
	"wingmans/chopstick/internal/config"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/ingest"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/platform/ctxlog"
	"wingmans/chopstick/internal/platform/sqlite"
	"wingmans/chopstick/internal/platform/workers"
	"wingmans/chopstick/internal/platform/xerr"
	"wingmans/chopstick/internal/process/internal/edgar"

	filingstore "wingmans/chopstick/internal/edgar/filing/store"
	ownershipstore "wingmans/chopstick/internal/edgar/ownership/store"
)

// Run processes retained filings and selection decisions until canceled.
func Run(ctx context.Context, cfg config.Config, logger *slog.Logger) error {
	if cfg.MaxAttempts <= 0 {
		return errors.New("maximum attempts must be positive")
	}

	lock, err := appdata.AcquireLock(appdata.Path("chop-process.lock"))
	if err != nil {
		return fmt.Errorf("start chop-process: %w", err)
	}
	defer func() { _ = lock.Close() }()

	for _, store := range []struct {
		label, path, flags string
		inspect            func(context.Context, string) error
	}{
		{"Polling", cfg.PollingDB, "--polling --polling-db", ingest.InspectPolling},
		{"Analysis", cfg.AnalysisDB, "--analysis --analysis-db", filingstore.InspectSchema},
		{"Ownership", cfg.OwnershipDB, "--ownership --ownership-db", ownershipstore.InspectSchema},
	} {
		if err := store.inspect(ctx, store.path); err != nil {
			return sqlite.SetupError(err, store.label, store.path, "./bin/chop setup "+store.flags+" "+xerr.ShellArg(store.path))
		}
	}

	bus, err := events.Connect(ctx, cfg.NATSURL)
	if err != nil {
		return err
	}

	err = bus.CheckResources(ctx, events.ExtractionDurable,
		events.OwnershipProcessDurable)
	bus.CloseImmediately()

	if err != nil {
		return fmt.Errorf("processing JetStream resources: %w; inspect with ./bin/chop doctor", err)
	}

	logger.Info("starting processing", "filings", cfg.FilingsDirectory)

	var running sync.WaitGroup
	for _, role := range []string{"process", "ownership"} {
		running.Go(func() {
			workers.Supervise(ctx, role, logger, func() error {
				return runRole(ctx, role, cfg, logger.With("role", role))
			})
		})
	}

	running.Wait()

	return nil
}

func runRole(ctx context.Context, role string, cfg config.Config, logger *slog.Logger) error {
	ctx = ctxlog.WithLogger(ctx, logger)

	bus, err := events.Connect(ctx, cfg.NATSURL)
	if err != nil {
		return err
	}

	defer func() { _ = bus.Close() }()

	failures, err := ingest.OpenFailureStore(ctx, cfg.PollingDB)
	if err != nil {
		return err
	}
	defer closeStore(failures)

	extraction := extractionConfig(cfg, failures)

	if role == "ownership" {
		return edgar.RunOwnership(ctx, bus, extraction, cfg.OwnershipDB, logger)
	}

	return edgar.RunExtraction(ctx, bus, extraction, logger)
}

func closeStore(store io.Closer) {
	_ = store.Close()
}
