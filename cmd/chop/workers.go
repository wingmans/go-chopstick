package main

import (
	"context"
	"errors"
	"fmt"
	"time"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/ingest"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/process"
)

type workerCLI struct {
	NATSURL     string `default:"${nats_url}"     help:"NATS event broker URL"                             name:"nats-url" placeholder:"url"`
	PollingDB   string `default:"${polling_db}"   help:"Polling database and failure ledger"`
	OwnershipDB string `default:"${ownership_db}" help:"Ownership database"`
	FilingsDir  string `default:"${filings_dir}"  help:"Retained filing directory"`
	MaxAttempts int    `default:"5"               help:"Attempts before recording a terminal work failure"`
}

type ingestRunCLI struct {
	ownershipDateCLI `embed:""`
	workerCLI        `embed:""`

	CommandAddress string        `default:"${command_address}" help:"Local command address"`
	UserAgent      string        `default:"${user_agent}"      help:"SEC request user agent"`
	BaseURL        string        `default:"${base_url}"        help:"SEC Archives base URL"  name:"base-url"`
	Interval       time.Duration `default:"1m"                 help:"Atom polling interval"`
}

type ownershipResumeCLI struct {
	Noop      bool `short:"n" help:"Show pending ownership downloads without consuming them"`
	workerCLI `embed:""`
}

func (c *ownershipResumeCLI) Run(ctx context.Context, runtime *commandRuntime) (err error) {
	if c.MaxAttempts <= 0 {
		return errors.New("maximum attempts must be positive")
	}

	bus, err := events.Connect(ctx, c.NATSURL)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, bus.Close()) }()

	if err := bus.CheckResources(ctx, events.OwnershipHistoryDurable, events.OwnershipProcessDurable); err != nil {
		return fmt.Errorf("check ownership queues (run chop setup): %w", err)
	}

	if c.Noop {
		info, err := bus.JetStream().ConsumerInfo(events.StreamName, events.OwnershipHistoryDurable)
		if err != nil {
			return err
		}

		_, err = fmt.Printf("Ownership history preview: %d pending, %d in flight\n", info.NumPending, info.NumAckPending)

		return err
	}

	client, err := runtime.secClient()
	if err != nil {
		return err
	}
	defer client.CloseIdleConnections()

	var cfg ingest.Config

	cfg.PollingDB, cfg.OwnershipDB = c.PollingDB, c.OwnershipDB
	cfg.FilingsDirectory, cfg.MaxAttempts = c.FilingsDir, c.MaxAttempts
	cfg.UserAgent, cfg.BaseURL = runtime.UserAgent, runtime.BaseURL

	acquisition, err := ingest.OpenBackfill(ctx, bus, cfg, sec.NewRequestGate())
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, acquisition.Close()) }()

	if err := acquisition.DownloadOwnershipHistory(ctx, client, runtime.Logger.With("role", "ownership-history")); err != nil {
		return err
	}

	runtime.Logger.Info("ownership history queue drained", "processing", "chop process run")

	_, err = fmt.Println("Ownership history queue drained. 0 downloads remaining.")

	return err
}

func (c *ingestRunCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	cfg, err := c.config(runtime.commandDefaults)
	if err != nil {
		return err
	}

	gateway, err := runtime.Env.Gateway(runtime.DataDir)
	if err != nil {
		return err
	}

	return runIngest(ctx, cfg, gateway, runtime.Logger)
}

func (c *ingestRunCLI) config(defaults commandDefaults) (ingest.Config, error) {
	settings, err := defaults.configForSet(nil)
	if err != nil {
		return ingest.Config{}, err
	}

	cfg := settings.Ingest()

	cfg.OwnershipFrom, err = defaults.ownershipFrom(c.FromDate)
	if err != nil {
		return ingest.Config{}, err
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

	return cfg, cfg.Validate()
}

type processCLI struct {
	Run processRunCLI `cmd:"" help:"Consume retained financial and ownership filings"`
}

type processRunCLI struct {
	workerCLI `embed:""`

	AnalysisDB string `default:"${analysis_db}" help:"Analysis database"`
	ParsedDir  string `default:"${parsed_dir}"  help:"Parsed filing directory"`
}

func (c *processRunCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	return runProcess(ctx, c.config(runtime.DataDir), runtime.Logger)
}

func (c *processRunCLI) config(dir appdata.Dir) process.Config {
	return process.Config{
		DataDir: dir,
		NATSURL: c.NATSURL, PollingDB: c.PollingDB, OwnershipDB: c.OwnershipDB,
		AnalysisDB: c.AnalysisDB, FilingsDirectory: c.FilingsDir,
		ParsedDirectory: c.ParsedDir, MaxAttempts: c.MaxAttempts,
	}
}
