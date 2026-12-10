package cli

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"wingmans/chopstick/internal/operator"
	"wingmans/chopstick/internal/operator/internal/maintenance"

	appconfig "wingmans/chopstick/internal/config"
)

func (c *backfillCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	config, err := historicalConfig(c.Set, c.FromYear, c.NATSURL)
	if err != nil {
		return err
	}

	return maintenance.Backfill(ctx, config, runtime.Logger)
}

func (c *rebuildEdgarCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	if !c.Confirm {
		return errors.New("--confirm is required")
	}

	config, err := historicalConfig(c.Set, c.FromYear, c.NATSURL)
	if err != nil {
		return err
	}

	return maintenance.Rebuild(ctx, config, runtime.Logger)
}

func historicalConfig(setName string, fromYear int, natsURL string) (appconfig.Config, error) {
	if strings.TrimSpace(setName) == "" {
		return appconfig.Config{}, errors.New("--set is required")
	}

	if err := validatePipelineYear(fromYear); err != nil {
		return appconfig.Config{}, err
	}

	config, err := appconfig.FromEnvironment()
	if err != nil {
		return appconfig.Config{}, err
	}

	config.NATSURL = natsURL
	config.FromYear = fromYear

	if err := config.LoadConstituentSet(setName); err != nil {
		return appconfig.Config{}, err
	}

	return config, nil
}

func (c *setupCLI) Run(ctx context.Context) error {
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
		if err := operator.SetupLocal(ctx, target, database, c.BatchDir); err != nil {
			return err
		}

		fmt.Printf("%s storage is ready.\n", target)

		return nil
	}

	config, err := c.config()
	if err != nil {
		return err
	}

	if err := operator.Setup(ctx, config, c.BatchDir); err != nil {
		return err
	}

	fmt.Println("Chopstick infrastructure is ready. Start chop-ingest, chop-process, and chop-web.")

	return nil
}

func (options infrastructureOptions) config() (appconfig.Config, error) {
	config, err := appconfig.FromEnvironment()
	if err != nil {
		return appconfig.Config{}, maintenance.ConfigurationError(err)
	}

	options.applyInfrastructure(&config)

	return config, nil
}

func (options infrastructureOptions) applyInfrastructure(config *appconfig.Config) {
	config.NATSURL = options.NATSURL
	config.PollingDB = options.PollingDB
	config.AnalysisDB = options.AnalysisDB
	config.OwnershipDB = options.OwnershipDB
	config.FilingsDirectory = options.FilingsDir
	config.ParsedDirectory = options.ParsedDir
}
