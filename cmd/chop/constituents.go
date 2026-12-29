package main

import (
	"context"
	"os"
	"wingmans/chopstick/internal/constituents"
	"wingmans/chopstick/internal/ingest/membership"
	"wingmans/chopstick/internal/operator"
)

type constituentsCLI struct {
	List      constituentsListCLI      `cmd:"" help:"List supported indexes, sources and operations offline"`
	Sync      constituentsSyncCLI      `cmd:"" help:"Fetch S&P 500 constituents or Russell ETF holdings"`
	Import    constituentsImportCLI    `cmd:"" help:"Import a reviewed S&P 500 or Nasdaq-100 snapshot into Register"`
	Reprocess constituentsReprocessCLI `cmd:"" help:"Replay retained Register index snapshots offline"`
}

type constituentsListCLI struct{}

type constituentsSyncCLI struct {
	Indexes      []string `help:"Use sp500 (default), russell1000 or russell2500. Repeat for both Russell funds" name:"index"       placeholder:"name"`
	Output       *string  `help:"Also export the S&P 500 set to this path"                                       placeholder:"path" short:"o"`
	WikipediaURL *string  `help:"Override the S&P 500 Wikipedia URL"                                             placeholder:"url"  short:"w"`
	TickerURL    string   `help:"Override the SEC ticker directory URL"                                          placeholder:"url"  short:"t"`
}

type constituentsImportCLI struct {
	Snapshot string `arg:"" help:"Path to a constituent set JSON file"`
}

type constituentsReprocessCLI struct {
	Index string `help:"Replay sp500 or nasdaq100. Defaults to both" placeholder:"name"`
}

func (c *constituentsListCLI) Run() error {
	return operator.ConstituentSources(os.Stdout)
}

func (c *constituentsSyncCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	options := membership.SyncOptions{Indexes: c.Indexes, Output: c.Output, WikipediaURL: c.WikipediaURL, TickerURL: c.TickerURL}
	if err := options.Validate(); err != nil {
		return err
	}

	client, err := runtime.secClient()
	if err != nil {
		return err
	}
	defer client.CloseIdleConnections()

	return operator.SyncConstituents(ctx, client, runtime.DataDir, options, runtime.UserAgent, os.Stdout)
}

func (c *constituentsImportCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	set, err := constituents.LoadJSON(c.Snapshot)
	if err != nil {
		return err
	}

	return runtime.localRegister().ImportIndex(ctx, *set, "", os.Stdout)
}

func (c *constituentsReprocessCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	return runtime.localRegister().ReprocessIndexes(ctx, c.Index, os.Stdout)
}
