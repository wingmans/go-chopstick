package process

import (
	"context"
	"log/slog"
	"wingmans/chopstick/internal/config"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/process/internal/edgar"

	ownershipstore "wingmans/chopstick/internal/edgar/ownership/store"
)

// DrainExtraction processes the retained financial filings queued for backfill.
func DrainExtraction(ctx context.Context, bus *events.NATS, cfg config.Config,
	failures events.FailureStore, logger *slog.Logger,
) error {
	job := extractionConfig(cfg, failures)
	job.Drain = true

	return edgar.RunExtraction(ctx, bus, job, logger)
}

// DrainOwnership processes the retained ownership filings queued for backfill.
func DrainOwnership(ctx context.Context, bus *events.NATS, cfg config.Config,
	failures events.FailureStore, logger *slog.Logger,
) error {
	store, err := ownershipstore.OpenExisting(ctx, cfg.OwnershipDB)
	if err != nil {
		return err
	}
	defer func() { _ = store.Close() }()

	job := extractionConfig(cfg, failures)
	job.Drain = true

	return edgar.RunOwnership(ctx, bus, job, store, logger)
}

func extractionConfig(cfg config.Config, failures events.FailureStore) edgar.ExtractionConfig {
	return edgar.ExtractionConfig{
		FilingsDirectory: cfg.FilingsDirectory, ParsedDirectory: cfg.ParsedDirectory,
		AnalysisDBPath: cfg.AnalysisDB, MaxAttempts: cfg.MaxAttempts, Failures: failures,
	}
}
