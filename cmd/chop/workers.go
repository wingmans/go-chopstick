package main

import (
	"context"
	"time"
	"wingmans/chopstick/internal/ingest"
	"wingmans/chopstick/internal/process"

	appconfig "wingmans/chopstick/internal/config"
)

type workerCLI struct {
	NATSURL     string `default:"${nats_url}"     help:"NATS event broker URL."                             name:"nats-url" placeholder:"url"`
	PollingDB   string `default:"${polling_db}"   help:"Polling database and failure ledger."`
	OwnershipDB string `default:"${ownership_db}" help:"Ownership database."`
	FilingsDir  string `default:"${filings_dir}"  help:"Retained filing directory."`
	MaxAttempts int    `default:"5"               help:"Attempts before recording a terminal work failure."`
}

type ingestRunCLI struct {
	workerCLI `embed:""`

	CommandAddress string        `default:"${command_address}" help:"Local command address."`
	UserAgent      string        `default:"${user_agent}"      help:"SEC request user agent."`
	BaseURL        string        `default:"${base_url}"        help:"SEC Archives base URL."  name:"base-url"`
	Interval       time.Duration `default:"1m"                 help:"Atom polling interval."`
}

func (c *ingestRunCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	cfg, err := c.config()
	if err != nil {
		return err
	}

	return ingest.Run(ctx, cfg, runtime.Logger)
}

func (c *ingestRunCLI) config() (appconfig.Config, error) {
	cfg, err := configForSet(nil)
	if err != nil {
		return cfg, err
	}

	cfg.NATSURL = c.NATSURL
	cfg.CommandAddress = c.CommandAddress
	cfg.PollingDB = c.PollingDB
	cfg.OwnershipDB = c.OwnershipDB
	cfg.FilingsDirectory = c.FilingsDir
	cfg.UserAgent = c.UserAgent
	cfg.BaseURL = c.BaseURL
	cfg.Interval = c.Interval
	cfg.MaxAttempts = c.MaxAttempts

	return cfg, cfg.ValidateIngest()
}

type processCLI struct {
	Run processRunCLI `cmd:"" help:"Consume retained financial and ownership filings."`
}

type processRunCLI struct {
	workerCLI `embed:""`

	AnalysisDB string `default:"${analysis_db}" help:"Analysis database."`
	ParsedDir  string `default:"${parsed_dir}"  help:"Parsed filing directory."`
}

func (c *processRunCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	return process.Run(ctx, c.config(), runtime.Logger)
}

func (c *processRunCLI) config() process.Config {
	return process.Config{
		NATSURL: c.NATSURL, PollingDB: c.PollingDB, OwnershipDB: c.OwnershipDB,
		AnalysisDB: c.AnalysisDB, FilingsDirectory: c.FilingsDir,
		ParsedDirectory: c.ParsedDir, MaxAttempts: c.MaxAttempts,
	}
}
