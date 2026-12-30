package maintenance

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/ingest"
	"wingmans/chopstick/internal/process"

	appconfig "wingmans/chopstick/internal/config"
)

// Backfill downloads the historical index, publishes discoveries, and drains
// the finite selection, download, and processing workload.
func Backfill(ctx context.Context, config appconfig.Config, client *http.Client, logger *slog.Logger) error {
	if err := CheckInfrastructure(ctx, config); err != nil {
		return err
	}

	return backfill(ctx, config, client, logger, false)
}

func backfill(ctx context.Context, config appconfig.Config, client *http.Client, logger *slog.Logger, rebuild bool) (err error) {
	if err := config.Validate(); err != nil {
		return err
	}

	if config.SetName == "" || len(config.CIKs) == 0 {
		return errors.New("a constituent set is required")
	}

	started := time.Now()

	logger.Info("starting backfill", "set", config.SetName,
		"from_year", config.FromYear, "through", "current available data")

	requestGate := sec.NewRequestGate()

	if err := runBackfillStage(logger, "index", func() error {
		return sec.DownloadIndex(ctx, client, sec.Config{
			Directory:     config.IndexDirectory,
			ZipDirectory:  config.IndexZipDirectory,
			MasterPath:    config.MasterPath,
			SinceYear:     config.Ingest().IndexStartYear(),
			UserAgent:     config.UserAgent,
			RefreshLatest: false,
			Stitch:        true,
			BaseURL:       config.BaseURL,
			RequestGate:   requestGate,
		})
	}); err != nil {
		return fmt.Errorf("index stage: %w", err)
	}

	bus, err := events.Connect(ctx, config.NATSURL)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, bus.Close()) }()

	acquisition, err := ingest.OpenBackfill(ctx, bus, config.Ingest(), requestGate)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, acquisition.Close()) }()

	failures := acquisition.Failures()

	if err := runBackfillStage(logger, "discovery", func() error {
		if rebuild {
			return acquisition.Replay(ctx, logger.With("role", "discover"))
		}

		return acquisition.Discover(ctx, logger.With("role", "discover"))
	}); err != nil {
		return fmt.Errorf("discover stage: %w", err)
	}

	if err := runBackfillStage(logger, "selection", func() error {
		return acquisition.Select(ctx, logger.With("role", "select"))
	}); err != nil {
		return fmt.Errorf("select stage: %w", err)
	}

	if err := runBackfillStage(logger, "download", func() error {
		return acquisition.Download(ctx, client, logger.With("role", "download"))
	}); err != nil {
		return fmt.Errorf("download stage: %w", err)
	}

	if err := runBackfillStage(logger, "processing", func() error {
		processing := config.Processing()
		processing.Reprocess = rebuild

		return process.DrainExtraction(ctx, bus, processing, failures, logger.With("role", "process"))
	}); err != nil {
		return fmt.Errorf("process stage: %w", err)
	}

	if err := runBackfillStage(logger, "ownership", func() error {
		return process.DrainOwnership(ctx, bus, config.Processing(), failures, logger.With("role", "ownership"))
	}); err != nil {
		return fmt.Errorf("ownership stage: %w", err)
	}

	unresolved, err := acquisition.UnresolvedFailures(ctx)
	if err != nil {
		return err
	}

	if unresolved > 0 {
		return fmt.Errorf("backfill completed with %d unresolved failure(s); "+
			"run 'chop failures list'", unresolved)
	}

	logger.Info("backfill complete", "set", config.SetName,
		"from_year", config.FromYear,
		"duration_ms", time.Since(started).Milliseconds())

	return nil
}

func runBackfillStage(logger *slog.Logger, stage string, run func() error) error {
	started := time.Now()

	logger.Info("backfill stage started", "stage", stage)

	if err := run(); err != nil {
		return err
	}

	logger.Info("backfill stage completed", "stage", stage,
		"duration_ms", time.Since(started).Milliseconds())

	return nil
}

// Rebuild resets the EDGAR queue and replays the configured history into
// existing databases. Only setup may provision SQLite stores.
func Rebuild(ctx context.Context, config appconfig.Config, client *http.Client, logger *slog.Logger) error {
	if config.SetName == "" || len(config.CIKs) == 0 {
		return errors.New("a constituent set is required")
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	if err := CheckInfrastructure(ctx, config); err != nil {
		return err
	}

	if err := events.ResetStream(ctx, config.NATSURL); err != nil {
		return err
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	if err := provisionResources(ctx, config); err != nil {
		return err
	}

	return backfill(ctx, config, client, logger, true)
}
