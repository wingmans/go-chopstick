package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"wingmans/chopstick/internal/operator"
	"wingmans/chopstick/internal/operator/maintenance"

	appconfig "wingmans/chopstick/internal/config"
)

func (c *backfillCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	config, err := runtime.historicalConfig(c.Set, c.FromYear, c.NATSURL, c.FromDate)
	if err != nil {
		return err
	}

	client, err := runtime.secClient()
	if err != nil {
		return err
	}
	defer client.CloseIdleConnections()

	return maintenance.Backfill(ctx, config, client, runtime.Logger)
}

func (c *rebuildEdgarCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	if !c.Confirm {
		return errors.New("--confirm is required")
	}

	config, err := runtime.historicalConfig(c.Set, c.FromYear, c.NATSURL, c.FromDate)
	if err != nil {
		return err
	}

	client, err := runtime.secClient()
	if err != nil {
		return err
	}
	defer client.CloseIdleConnections()

	return maintenance.Rebuild(ctx, config, client, runtime.Logger)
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
		target = "register"
	case c.Forex:
		target = "forex"
	case c.Market:
		target = "market"
	}

	if c.Database != nil {
		if !c.Market && !c.Forex {
			return errors.New("--database requires --market or --forex")
		}

		database = *c.Database
	}

	if target != "" {
		if err := operator.SetupLocal(ctx, runtime.DataDir, target, database, c.BatchDir); err != nil {
			return err
		}

		fmt.Printf("%s storage is ready.\n", target)

		return nil
	}

	config, err := c.config(runtime.commandDefaults)
	if err != nil {
		return err
	}

	if err := operator.Setup(ctx, config, c.BatchDir); err != nil {
		return err
	}

	fmt.Println("Chopstick infrastructure is ready. Start chop ingest run, chop process run, and chop-web.")

	return nil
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
