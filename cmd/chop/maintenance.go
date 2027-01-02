package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
	"wingmans/chopstick/internal/operator"
	"wingmans/chopstick/internal/operator/maintenance"

	appconfig "wingmans/chopstick/internal/config"
)

type backfillCLI struct {
	historicalOptions `embed:""`
}

type historicalOptions struct {
	Noop             bool `short:"n" help:"Show the selected scope without changing queues or data"`
	ownershipDateCLI `embed:""`

	Set      string `default:"${set}"       help:"Constituent set to process"   placeholder:"name"`
	FromYear string `default:"${from_year}" help:"First filing year to include" placeholder:"year"`
	NATSURL  string `default:"${nats_url}"  help:"NATS server URL"              name:"nats-url"    placeholder:"url"`
}

type rebuildCLI struct {
	Edgar rebuildEdgarCLI `cmd:"" help:"Replay EDGAR history into existing databases"`
}

type rebuildEdgarCLI struct {
	historicalOptions `embed:""`

	Confirm bool `help:"Confirm resetting EDGAR queues and failure records"`
}

type setupCLI struct {
	Noop                  bool `short:"n" help:"Show setup targets without creating resources"`
	infrastructureOptions `embed:""`

	Polling   bool    `help:"Initialize only the polling database"                    xor:"setup-target"`
	Analysis  bool    `help:"Initialize only the analysis database"                   xor:"setup-target"`
	Ownership bool    `help:"Initialize only the ownership database"                  xor:"setup-target"`
	Market    bool    `help:"Initialize only the market database and batch directory" xor:"setup-target"`
	Forex     bool    `help:"Initialize only the forex database"                      xor:"setup-target"`
	Register  bool    `help:"Initialize only the securities register"                 xor:"setup-target"`
	Database  *string `help:"SQLite database path for --market or --forex"            placeholder:"path"`
	BatchDir  string  `default:"${market_batch_dir}"                                  help:"Market CSV batch directory" placeholder:"path"`
}

func (c *backfillCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	config, err := runtime.historicalConfig(c.Set, c.FromYear, c.NATSURL, c.FromDate)
	if err != nil {
		return err
	}

	if c.Noop {
		_, err := fmt.Printf("Would backfill %s from %d (%s), %d selected CIKs\n",
			config.SetName, config.FromYear, ownershipPreview(config.OwnershipFrom), len(config.CIKs))

		return err
	}

	client, err := runtime.secClient()
	if err != nil {
		return err
	}
	defer client.CloseIdleConnections()

	if err := maintenance.Backfill(ctx, config, client, runtime.Logger); err != nil {
		return err
	}

	_, err = fmt.Printf("Backfill complete for %s, %d selected CIKs\n", config.SetName, len(config.CIKs))

	return err
}

func (c *rebuildEdgarCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	if !c.Noop && !c.Confirm {
		return errors.New("--confirm is required")
	}

	config, err := runtime.historicalConfig(c.Set, c.FromYear, c.NATSURL, c.FromDate)
	if err != nil {
		return err
	}

	if c.Noop {
		_, err := fmt.Printf("Would reset EDGAR queues and failure records, then backfill %s from %d (%s), %d selected CIKs\n",
			config.SetName, config.FromYear, ownershipPreview(config.OwnershipFrom), len(config.CIKs))

		return err
	}

	client, err := runtime.secClient()
	if err != nil {
		return err
	}
	defer client.CloseIdleConnections()

	if err := maintenance.Rebuild(ctx, config, client, runtime.Logger); err != nil {
		return err
	}

	_, err = fmt.Printf("Rebuild complete for %s, %d selected CIKs\n", config.SetName, len(config.CIKs))

	return err
}

func ownershipPreview(from time.Time) string {
	if from.IsZero() {
		return "historical ownership discovery off"
	}

	return "ownership from " + from.Format(time.DateOnly)
}

func (defaults commandDefaults) historicalConfig(setName, fromYear, natsURL string, fromDate *string) (appconfig.Config, error) {
	if strings.TrimSpace(setName) == "" {
		return appconfig.Config{}, errors.New("--set is required")
	}

	defaults.Set = strings.TrimSpace(setName)
	defaults.FromYear = fromYear
	defaults.NATSURL = natsURL

	cfg, err := defaults.edgarConfig()
	if err != nil {
		return cfg, err
	}

	cfg.OwnershipFrom, err = defaults.ownershipFrom(fromDate)
	if err != nil {
		return cfg, err
	}

	return cfg, cfg.Validate()
}

func (c *setupCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	var target, database string

	switch {
	case c.Polling:
		target, database = "polling", c.PollingDB
	case c.Analysis:
		target, database = "analysis", c.AnalysisDB
	case c.Ownership:
		target, database = "ownership", c.OwnershipDB
	case c.Register:
		target, database = "register", runtime.localRegister().Database
	case c.Forex:
		target, database = "forex", runtime.DataDir.Path("forex.db")
	case c.Market:
		target, database = "market", runtime.DataDir.Path("market.db")
	}

	if c.Database != nil {
		if !c.Market && !c.Forex {
			return errors.New("--database requires --market or --forex")
		}

		database = *c.Database
	}

	if target != "" {
		if strings.TrimSpace(database) == "" {
			return errors.New("database path is required")
		}

		if c.Noop {
			_, err := fmt.Printf("Would set up 1 %s database at %s\n", target, database)

			return err
		}

		if err := operator.SetupLocal(ctx, target, database, c.BatchDir); err != nil {
			return err
		}

		_, err := fmt.Printf("%s storage is ready. Databases checked: 1\n", target)

		return err
	}

	config, err := c.config(runtime.commandDefaults)
	if err != nil {
		return err
	}

	return operator.Setup(ctx, config, c.BatchDir, c.Noop, os.Stdout)
}

func (options infrastructureOptions) config(defaults commandDefaults) (appconfig.Config, error) {
	config, err := defaults.configForSet(nil)
	if err != nil {
		return appconfig.Config{}, maintenance.ConfigurationError(err)
	}

	options.applyInfrastructure(&config)

	return config, config.Validate()
}

func (options infrastructureOptions) applyInfrastructure(config *appconfig.Config) {
	config.NATSURL = options.NATSURL
	config.PollingDB = options.PollingDB
	config.AnalysisDB = options.AnalysisDB
	config.OwnershipDB = options.OwnershipDB
	config.FilingsDirectory = options.FilingsDir
	config.ParsedDirectory = options.ParsedDir
}
