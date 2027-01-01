package operator

import (
	"context"
	"fmt"
	"io"
	"strings"
	"wingmans/chopstick/internal/config"
	"wingmans/chopstick/internal/ingest/forex"
	"wingmans/chopstick/internal/ingest/prices"
	"wingmans/chopstick/internal/operator/maintenance"
	"wingmans/chopstick/internal/register"
)

// Setup provisions the application databases and JetStream resources.
func Setup(ctx context.Context, cfg config.Config, batchDir string, preview bool, out io.Writer) error {
	local := []string{"register", "market", "forex"}
	names := append(maintenance.DatabaseNames(cfg), local...)

	if preview {
		_, err := fmt.Fprintf(out, "Would set up directories, JetStream and %d databases (%s)\n",
			len(names), strings.Join(names, ", "))

		return err
	}

	if err := maintenance.Setup(ctx, cfg); err != nil {
		return err
	}

	for _, target := range local {
		if err := SetupLocal(ctx, target, cfg.DataDir.Path(target+".db"), batchDir); err != nil {
			return fmt.Errorf("set up %s: %w", target, err)
		}
	}

	_, err := fmt.Fprintf(out, "Chopstick infrastructure is ready. "+
		"Start chop ingest run, chop process run, and chop-web.\n%d databases ready.\n", len(names))

	return err
}

// SetupLocal provisions one database that is independent of JetStream.
func SetupLocal(ctx context.Context, target, database, batchDir string) error {
	switch target {
	case "polling", "analysis", "ownership":
		return maintenance.SetupDatabase(ctx, target, database)
	case "register":
		return register.Register{Database: database}.Setup(ctx)
	case "market":
		return prices.Setup(ctx, database, batchDir)
	case "forex":
		return forex.Setup(ctx, database)
	default:
		return fmt.Errorf("unknown setup target %q", target)
	}
}
