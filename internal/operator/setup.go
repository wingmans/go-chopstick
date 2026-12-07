package operator

import (
	"context"
	"fmt"

	"wingman.com/chopstick/internal/config"
	"wingman.com/chopstick/internal/ingest/forex"
	"wingman.com/chopstick/internal/ingest/prices"
	"wingman.com/chopstick/internal/operator/internal/maintenance"
	"wingman.com/chopstick/internal/platform/appdata"
	"wingman.com/chopstick/internal/register"
)

// Setup provisions the application databases and JetStream resources.
func Setup(ctx context.Context, cfg config.Config, batchDir string) error {
	if err := maintenance.Setup(ctx, cfg); err != nil {
		return err
	}

	for _, target := range []string{"register", "market", "forex"} {
		if err := SetupLocal(ctx, target, "", batchDir); err != nil {
			return fmt.Errorf("set up %s: %w", target, err)
		}
	}

	return nil
}

// SetupLocal provisions one database that is independent of JetStream.
func SetupLocal(ctx context.Context, target, database, batchDir string) error {
	switch target {
	case "register":
		return register.At(appdata.Root()).Setup(ctx)
	case "market":
		if database == "" {
			database = appdata.Path("market.db")
		}

		return prices.Setup(ctx, database, batchDir)
	case "forex":
		if database == "" {
			database = appdata.Path("forex.db")
		}

		return forex.Setup(ctx, database)
	default:
		return fmt.Errorf("unknown setup target %q", target)
	}
}

// ConfigurationError formats a configuration blocker for the operator.
func ConfigurationError(err error) error {
	return maintenance.ConfigurationError(err)
}
