package prices

import (
	"context"
	"fmt"
	"os"
	"strings"

	pricestore "wingman.com/chopstick/internal/ingest/prices/internal/store"
	"wingman.com/chopstick/internal/platform/appdata"
	"wingman.com/chopstick/internal/platform/outbound"
	"wingman.com/chopstick/internal/platform/sqlite"
	"wingman.com/chopstick/internal/platform/xerr"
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

// InspectSchema checks that the market database can be opened for chart reads.
func InspectSchema(ctx context.Context, database string) error {
	store, err := pricestore.OpenReadOnly(ctx, database)
	if err != nil {
		return sqlite.SetupError(err, "Market", database, setupCommand(database, appdata.Path("market", "yahoo", "batches")))
	}

	return store.Close()
}

func setupCommand(database, batchDir string) string {
	command := "./bin/chop setup --market"
	if database != appdata.Path("market.db") {
		command += " --database " + xerr.ShellArg(database)
	}

	if batchDir != appdata.Path("market", "yahoo", "batches") {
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

func gatewayError(err error) error {
	report := &xerr.PreflightError{
		Title: "Outbound gateway is unavailable", Problems: []string{err.Error()},
	}

	address := strings.TrimSpace(os.Getenv(outbound.GatewayURLEnv))
	if address == "" || address == outbound.DefaultGatewayURL {
		report.Hints = []string{"Start the local gateway:", "  make gateway-start"}
	} else {
		report.Hints = []string{"Check " + outbound.GatewayURLEnv + " and its credentials."}
	}

	return report
}
