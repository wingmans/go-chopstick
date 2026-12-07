// Package process consumes EDGAR work and maintains the local read models.
package process

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"sync"

	"wingman.com/chopstick/internal/config"
	"wingman.com/chopstick/internal/edgar/events"
	filingstore "wingman.com/chopstick/internal/edgar/filing/store"
	news "wingman.com/chopstick/internal/edgar/news/store"
	ownershipstore "wingman.com/chopstick/internal/edgar/ownership/store"
	"wingman.com/chopstick/internal/ingest"
	"wingman.com/chopstick/internal/platform/appdata"
	"wingman.com/chopstick/internal/platform/ctxlog"
	"wingman.com/chopstick/internal/platform/sqlite"
	"wingman.com/chopstick/internal/platform/workers"
	"wingman.com/chopstick/internal/platform/xerr"
	"wingman.com/chopstick/internal/process/internal/edgar"
)

// Run processes retained filings and selection decisions until canceled.
func Run(ctx context.Context, cfg config.Config, logger *slog.Logger) error {
	if cfg.MaxAttempts <= 0 {
		return errors.New("maximum attempts must be positive")
	}

	unlock, err := appdata.AcquireServiceLocks("chop-process")
	if err != nil {
		return err
	}
	defer func() { _ = unlock() }()

	for _, store := range []struct {
		label, path, flag string
		inspect           func(context.Context, string) error
	}{
		{"Polling", cfg.PollingDB, "--polling-db", ingest.InspectPolling},
		{"Analysis", cfg.AnalysisDB, "--analysis-db", filingstore.InspectSchema},
		{"Ownership", cfg.OwnershipDB, "--ownership-db", ownershipstore.InspectSchema},
		{"News", cfg.NewsDB, "--news-db", news.InspectSchema},
	} {
		if err := store.inspect(ctx, store.path); err != nil {
			return sqlite.SetupError(err, store.label, store.path, "./bin/chop setup "+store.flag+" "+xerr.ShellArg(store.path))
		}
	}

	bus, err := events.Connect(ctx, cfg.NATSURL)
	if err != nil {
		return err
	}

	err = bus.CheckResources(ctx, events.ExtractionDurable,
		events.OwnershipProcessDurable, events.NewsDurable)
	bus.CloseImmediately()

	if err != nil {
		return fmt.Errorf("processing JetStream resources: %w; inspect with ./bin/chop doctor", err)
	}

	logger.Info("starting processing", "filings", cfg.FilingsDirectory)

	var running sync.WaitGroup
	for _, role := range []string{"process", "ownership", "news"} {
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

	if role == "news" {
		store, err := news.OpenExisting(ctx, cfg.NewsDB)
		if err != nil {
			return err
		}
		defer closeStore(store)

		return edgar.RunNewsProjection(ctx, bus, store, logger)
	}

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
