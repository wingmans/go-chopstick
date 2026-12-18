package operator

import (
	"context"
	"fmt"
	"wingmans/chopstick/internal/config"
	"wingmans/chopstick/internal/ingest/forex"
	"wingmans/chopstick/internal/ingest/prices"
	"wingmans/chopstick/internal/operator/maintenance"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/register"
)

// Setup provisions the application databases and JetStream resources.
func Setup(ctx context.Context, cfg config.Config, batchDir string) error {
	if err := maintenance.Setup(ctx, cfg); err != nil {
		return err
	}

	for _, target := range []string{"register", "market", "forex"} {
		if err := SetupLocal(ctx, cfg.DataDir, target, "", batchDir); err != nil {
			return fmt.Errorf("set up %s: %w", target, err)
		}
	}

	return nil
}

// SetupLocal provisions one database that is independent of JetStream.
func SetupLocal(ctx context.Context, dir appdata.Dir, target, database, batchDir string) error {
	switch target {
	case "polling", "analysis", "ownership":
		return maintenance.SetupDatabase(ctx, target, database)
	case "register":
		return register.At(dir.Root()).Setup(ctx)
	case "market":
		if database == "" {
			database = dir.Path("market.db")
		}

		return prices.Setup(ctx, database, batchDir)
	case "forex":
		if database == "" {
			database = dir.Path("forex.db")
		}

		return forex.Setup(ctx, database)
	default:
		return fmt.Errorf("unknown setup target %q", target)
	}
}
