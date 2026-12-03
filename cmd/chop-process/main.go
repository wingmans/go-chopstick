// Command chop-process processes retained filings and projects news.
package main

import (
	"context"
	"flag"
	"log/slog"
	"os"

	"wingman.com/chopstick/internal/config"
	"wingman.com/chopstick/internal/platform/servicecli"
	"wingman.com/chopstick/internal/process"
)

func main() {
	os.Exit(servicecli.Run("chop-process", configure))
}

func configure(flags *flag.FlagSet) servicecli.Runner {
	cfg := config.Defaults()
	flags.StringVar(&cfg.NATSURL, "nats-url", cfg.NATSURL, "NATS event broker URL")
	flags.StringVar(&cfg.PollingDB, "polling-db", cfg.PollingDB, "shared pipeline failure ledger")
	flags.StringVar(&cfg.NewsDB, "news-db", cfg.NewsDB, "news database")
	flags.StringVar(&cfg.AnalysisDB, "analysis-db", cfg.AnalysisDB, "analysis database")
	flags.StringVar(&cfg.OwnershipDB, "ownership-db", cfg.OwnershipDB, "ownership database")
	flags.StringVar(&cfg.FilingsDirectory, "filings-dir", cfg.FilingsDirectory, "retained filing directory")
	flags.StringVar(&cfg.ParsedDirectory, "parsed-dir", cfg.ParsedDirectory, "parsed filing directory")
	flags.IntVar(&cfg.MaxAttempts, "max-attempts", cfg.MaxAttempts, "attempts before recording a terminal work failure")

	return func(ctx context.Context, logger *slog.Logger) error {
		return process.Run(ctx, cfg, logger)
	}
}
