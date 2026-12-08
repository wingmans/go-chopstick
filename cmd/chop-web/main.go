// Command chop-web serves the local Chopstick views.
package main

import (
	"context"
	"flag"
	"log/slog"
	"os"

	"wingmans/chopstick/internal/platform/servicecli"
	"wingmans/chopstick/internal/web"
)

func main() {
	os.Exit(servicecli.Run("chop-web", configure))
}

func configure(flags *flag.FlagSet) servicecli.Runner {
	cfg := web.Defaults()
	flags.StringVar(&cfg.HTTPAddress, "address", cfg.HTTPAddress, "HTTP listen address")
	flags.StringVar(&cfg.CommandAddress, "command-address", cfg.CommandAddress, "ingest command address")
	flags.StringVar(&cfg.PollingDB, "polling-db", cfg.PollingDB, "polling database")
	flags.StringVar(&cfg.AnalysisDB, "analysis-db", cfg.AnalysisDB, "analysis database")
	flags.StringVar(&cfg.OwnershipDB, "ownership-db", cfg.OwnershipDB, "ownership database")
	flags.StringVar(&cfg.ParsedDirectory, "parsed-dir", cfg.ParsedDirectory, "parsed filing directory")

	return func(ctx context.Context, logger *slog.Logger) error {
		return web.Run(ctx, cfg, logger)
	}
}
