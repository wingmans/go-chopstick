package prices

import (
	"context"
	"fmt"
	"os"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/platform/sqlite"
	"wingmans/chopstick/internal/platform/xerr"

	pricestore "wingmans/chopstick/internal/ingest/prices/internal/store"
)

// Setup creates local market storage without contacting NATS or Yahoo.
func Setup(ctx context.Context, database, directory string) error {
	batches, err := newCSVBatchStore(directory)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(batches.root, 0o750); err != nil {
		return fmt.Errorf("create batch directory %s: %w", batches.root, err)
	}

	store, err := pricestore.Initialize(ctx, database)
	if err != nil {
		return sqlite.SetupError(err, "Market", database, setupCommand(database, directory))
	}

	return store.Close()
}

func setupCommand(database, batchDir string) string {
	command := "./bin/chop setup --market"
	if database != appdata.Dir("").Path("market.db") {
		command += " --database " + xerr.ShellArg(database)
	}

	if batchDir != appdata.Dir("").Path("market", "yahoo", "batches") {
		command += " --batch-dir " + xerr.ShellArg(batchDir)
	}

	return command
}

func storageError(cfg config, problem string) error {
	return &xerr.PreflightError{
		Title: "Market storage is unavailable", Problems: []string{problem},
		Hints: []string{"Initialize the configured market storage:", "  " + setupCommand(cfg.databasePath, cfg.batchDir)},
	}
}
