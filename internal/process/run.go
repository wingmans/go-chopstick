// Package process consumes EDGAR work and maintains the local read models.
package process

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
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

// Config contains only the local paths and broker settings used by processing.
type Config struct {
	DataDir          appdata.Dir
	NATSURL          string
	PollingDB        string
	OwnershipDB      string
	AnalysisDB       string
	FilingsDirectory string
	ParsedDirectory  string
	MaxAttempts      int
	Reprocess        bool
}

// Validate checks the broker and retry settings before opening local stores.
func (cfg Config) Validate() error {
	if strings.TrimSpace(cfg.NATSURL) == "" {
		return errors.New("NATS URL is required")
	}

	if cfg.MaxAttempts <= 0 {
		return errors.New("maximum attempts must be positive")
	}

	return nil
}

// Run opens the existing stores and processes retained filings until canceled.
func Run(ctx context.Context, cfg Config, logger *slog.Logger) (err error) {
	if err := cfg.Validate(); err != nil {
		return err
	}

	lock, err := appdata.AcquireLock(cfg.DataDir.Path("chop-process.lock"))
	if err != nil {
		return fmt.Errorf("start chop process run: %w", err)
	}
	defer func() { err = errors.Join(err, lock.Close()) }()

	failures, err := ingest.OpenFailureStore(ctx, cfg.PollingDB)
	if err != nil {
		return sqlite.SetupError(err, "Polling", cfg.PollingDB, "./bin/chop setup --polling --polling-db "+xerr.ShellArg(cfg.PollingDB))
	}
	defer func() { err = errors.Join(err, failures.Close()) }()

	analysis, err := filingstore.OpenExisting(ctx, cfg.AnalysisDB)
	if err != nil {
		return sqlite.SetupError(err, "Analysis", cfg.AnalysisDB, "./bin/chop setup --analysis --analysis-db "+xerr.ShellArg(cfg.AnalysisDB))
	}
	defer func() { err = errors.Join(err, analysis.Close()) }()

	ownership, err := ownershipstore.OpenExisting(ctx, cfg.OwnershipDB)
	if err != nil {
		return sqlite.SetupError(err, "Ownership", cfg.OwnershipDB, "./bin/chop setup --ownership --ownership-db "+xerr.ShellArg(cfg.OwnershipDB))
	}
	defer func() { err = errors.Join(err, ownership.Close()) }()

	if err := events.CheckJetStream(ctx, cfg.NATSURL, "processing", events.ExtractionDurable,
		events.OwnershipProcessDurable); err != nil {
		return err
	}

	logger.Info("starting processing", "filings", cfg.FilingsDirectory)
	extraction := extractionConfig(cfg, failures)
	extraction.AnalysisStore = analysis

	var running sync.WaitGroup
	for _, role := range []string{"process", "ownership"} {
		running.Go(func() {
			workers.Supervise(ctx, role, logger, func() error {
				return runRole(ctx, role, cfg.NATSURL, extraction, ownership, logger.With("role", role))
			})
		})
	}

	running.Wait()

	return nil
}

func runRole(ctx context.Context, role, natsURL string, extraction edgar.ExtractionConfig,
	ownership *ownershipstore.Store, logger *slog.Logger,
) error {
	ctx = ctxlog.WithLogger(ctx, logger)

	bus, err := events.Connect(ctx, natsURL)
	if err != nil {
		return err
	}

	defer func() { _ = bus.Close() }()

	if role == "ownership" {
		return edgar.RunOwnership(ctx, bus, extraction, ownership, logger)
	}

	return edgar.RunExtraction(ctx, bus, extraction, logger)
}
