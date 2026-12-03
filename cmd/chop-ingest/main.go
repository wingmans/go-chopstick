// Command chop-ingest runs the EDGAR acquisition service.
package main

import (
	"context"
	"flag"
	"log/slog"
	"os"

	"wingman.com/chopstick/internal/config"
	"wingman.com/chopstick/internal/ingest"
	"wingman.com/chopstick/internal/platform/servicecli"
)

func main() {
	os.Exit(servicecli.Run("chop-ingest", configure))
}

func configure(flags *flag.FlagSet) servicecli.Runner {
	cfg, configErr := config.ConfigFromEnvironment()
	flags.StringVar(&cfg.CommandAddress, "command-address", cfg.CommandAddress, "local command address")
	flags.StringVar(&cfg.NATSURL, "nats-url", cfg.NATSURL, "NATS event broker URL")
	flags.StringVar(&cfg.PollingDB, "polling-db", cfg.PollingDB, "polling database")
	flags.StringVar(&cfg.NewsDB, "news-db", cfg.NewsDB, "news read model for download requests")
	flags.StringVar(&cfg.OwnershipDB, "ownership-db", cfg.OwnershipDB, "ownership completion lookup")
	flags.StringVar(&cfg.FilingsDirectory, "filings-dir", cfg.FilingsDirectory, "retained filing directory")
	flags.StringVar(&cfg.UserAgent, "user-agent", cfg.UserAgent, "SEC request user agent")
	flags.StringVar(&cfg.BaseURL, "base-url", cfg.BaseURL, "SEC Archives base URL")
	flags.DurationVar(&cfg.Interval, "interval", cfg.Interval, "Atom polling interval")
	flags.IntVar(&cfg.MaxAttempts, "max-attempts", cfg.MaxAttempts, "attempts before recording a terminal work failure")

	return func(ctx context.Context, logger *slog.Logger) error {
		if configErr != nil {
			return configErr
		}

		return ingest.Run(ctx, cfg, logger)
	}
}
