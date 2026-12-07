package maintenance

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	appconfig "wingman.com/chopstick/internal/config"
	"wingman.com/chopstick/internal/edgar/events"
	"wingman.com/chopstick/internal/edgar/sec"
	"wingman.com/chopstick/internal/ingest"
	"wingman.com/chopstick/internal/platform/appdata"
	"wingman.com/chopstick/internal/platform/outbound"
	"wingman.com/chopstick/internal/process"
)

// Backfill downloads the historical index, publishes discoveries, and drains
// the finite selection, download, and processing workload.
func Backfill(ctx context.Context, config appconfig.Config, logger *slog.Logger) error {
	if err := CheckInfrastructure(ctx, config); err != nil {
		return err
	}

	lock, err := appdata.AcquireLock(appdata.Path(appdata.MaintenanceLock))
	if err != nil {
		return fmt.Errorf("backfill requires the live services to be stopped: %w", err)
	}
	defer func() { _ = lock.Close() }()

	return backfill(ctx, config, logger)
}

func backfill(ctx context.Context, config appconfig.Config, logger *slog.Logger) error {
	if err := config.Validate(); err != nil {
		return err
	}

	if config.SetName == "" || len(config.CIKs) == 0 {
		return errors.New("a constituent set is required")
	}

	started := time.Now()

	logger.Info("starting backfill", "set", config.SetName,
		"from_year", config.FromYear, "through", "current available data")

	client := outbound.NewClient(30 * time.Second)
	requestGate := sec.NewRequestGate()

	if err := runBackfillStage(logger, "index", func() error {
		return sec.DownloadIndex(ctx, client, sec.Config{
			Directory:     config.IndexDirectory,
			ZipDirectory:  config.IndexZipDirectory,
			MasterPath:    config.MasterPath,
			SinceYear:     config.FromYear,
			UserAgent:     config.UserAgent,
			RefreshLatest: false,
			Stitch:        true,
			BaseURL:       config.BaseURL,
			RequestGate:   requestGate,
		})
	}); err != nil {
		return fmt.Errorf("index stage: %w", err)
	}

	bus, err := events.ConnectAndEnsureStream(ctx, config.NATSURL)
	if err != nil {
		return err
	}
	defer func() { _ = bus.Close() }()

	acquisition, err := ingest.OpenBackfill(ctx, bus, config, requestGate)
	if err != nil {
		return err
	}
	defer func() { _ = acquisition.Close() }()

	failures := acquisition.Failures()

	if err := runBackfillStage(logger, "discovery", func() error {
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
		return acquisition.DownloadFinancialFilings(ctx, logger.With("role", "download"))
	}); err != nil {
		return fmt.Errorf("download stage: %w", err)
	}

	if err := runBackfillStage(logger, "processing", func() error {
		return process.DrainExtraction(ctx, bus, config, failures, logger.With("role", "process"))
	}); err != nil {
		return fmt.Errorf("process stage: %w", err)
	}

	if err := runBackfillStage(logger, "ownership acquisition", func() error {
		return acquisition.DownloadOwnershipFilings(ctx, logger.With("role", "ownership-acquisition"))
	}); err != nil {
		return fmt.Errorf("ownership acquisition stage: %w", err)
	}

	if err := runBackfillStage(logger, "ownership", func() error {
		return process.DrainOwnership(ctx, bus, config, failures, logger.With("role", "ownership"))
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

// Rebuild removes rebuildable EDGAR state, resets retained pipeline events,
// and restores the requested historical scope from retained inputs and SEC.
func Rebuild(ctx context.Context, config appconfig.Config, logger *slog.Logger) error {
	if err := config.Validate(); err != nil {
		return err
	}

	if config.SetName == "" || len(config.CIKs) == 0 {
		return errors.New("a constituent set is required")
	}

	lock, err := appdata.AcquireLock(appdata.Path(appdata.MaintenanceLock))
	if err != nil {
		return fmt.Errorf("rebuild requires the live services to be stopped: %w", err)
	}
	defer func() { _ = lock.Close() }()

	if err := resetDerivedState(); err != nil {
		return err
	}

	if err := events.ResetStream(ctx, config.NATSURL); err != nil {
		return err
	}

	if err := initializeInfrastructure(ctx, config, true); err != nil {
		return err
	}

	return backfill(ctx, config, logger)
}

func resetDerivedState() error {
	root, err := filepath.Abs(appdata.Root())
	if err != nil {
		return fmt.Errorf("resolve data root: %w", err)
	}

	workingDirectory, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("resolve working directory: %w", err)
	}

	workingDirectory, err = filepath.Abs(workingDirectory)
	if err != nil {
		return fmt.Errorf("resolve working directory: %w", err)
	}

	if root == string(filepath.Separator) || root == workingDirectory {
		return fmt.Errorf("refusing to rebuild unsafe data root %s", root)
	}

	for _, directory := range []string{"parsed", "validation", "tmp"} {
		if err := os.RemoveAll(filepath.Join(root, directory)); err != nil {
			return fmt.Errorf("remove %s: %w", directory, err)
		}
	}

	files := []string{
		filepath.Join(root, "cache", "indexes", "master.tsv"),
		filepath.Join(root, "cache", "indexes", "import-state.json"),
	}

	for _, name := range []string{"polling.db", "analysis.db", "feed.db"} {
		for _, suffix := range []string{"", "-shm", "-wal", "-journal"} {
			files = append(files, filepath.Join(root, name+suffix))
		}
	}

	for _, path := range files {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("remove %s: %w", path, err)
		}
	}

	return nil
}
