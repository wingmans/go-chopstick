package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"wingmans/chopstick/internal/constituents"
	"wingmans/chopstick/internal/ingest/membership"
	"wingmans/chopstick/internal/operator"
	"wingmans/chopstick/internal/register"
)

type constituentsCLI struct {
	List      constituentsListCLI      `cmd:"" help:"List supported indexes, sources and operations offline"`
	Sync      constituentsSyncCLI      `cmd:"" help:"Fetch S&P 500 constituents or Russell ETF holdings"`
	Import    constituentsImportCLI    `cmd:"" help:"Import a reviewed S&P 500 or Nasdaq-100 snapshot into Register"`
	Reprocess constituentsReprocessCLI `cmd:"" help:"Replay retained Register index snapshots offline"`
}

type constituentsListCLI struct{}

type constituentsSyncCLI struct {
	Noop         bool     `short:"n" help:"Show selected indexes without downloading snapshots"`
	Indexes      []string `help:"Use sp500 (default), russell1000 or russell2500. Repeat for both Russell funds" name:"index"       placeholder:"name"`
	Output       *string  `help:"Also export the S&P 500 set to this path"                                       placeholder:"path" short:"o"`
	WikipediaURL *string  `help:"Override the S&P 500 Wikipedia URL"                                             placeholder:"url"  short:"w"`
	TickerURL    string   `help:"Override the SEC ticker directory URL"                                          placeholder:"url"  short:"t"`
}

type constituentsImportCLI struct {
	Noop     bool   `short:"n" help:"Validate and count members without saving the snapshot"`
	Snapshot string `arg:"" help:"Path to a constituent set JSON file"`
}

type constituentsReprocessCLI struct {
	Noop  bool   `short:"n" help:"Count retained snapshots without updating Register or sets"`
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

	indexes := options.Indexes
	if len(indexes) == 0 {
		indexes = []string{"sp500"}
	}

	if c.Noop {
		_, err := fmt.Printf("Indexes selected for sync: %d (%s)\n", len(indexes), strings.Join(indexes, ", "))

		return err
	}

	client, err := runtime.secClient()
	if err != nil {
		return err
	}
	defer client.CloseIdleConnections()

	if err := operator.SyncConstituents(ctx, client, runtime.DataDir, options, runtime.UserAgent, os.Stdout); err != nil {
		return err
	}

	_, err = fmt.Printf("Indexes synced: %d (%s)\n", len(indexes), strings.Join(indexes, ", "))

	return err
}

func (c *constituentsImportCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	set, err := constituents.LoadJSON(c.Snapshot)
	if err != nil {
		return err
	}

	if c.Noop {
		if err := register.ValidateIndexSet(set); err != nil {
			return err
		}

		_, err = fmt.Printf("Would import %d members of %s as of %s\n", len(set.Members), set.Name, set.AsOf)

		return err
	}

	if err := runtime.localRegister().ImportIndex(ctx, *set, "", os.Stdout); err != nil {
		return err
	}

	_, err = fmt.Printf("Imported %d members of %s as of %s\n", len(set.Members), set.Name, set.AsOf)

	return err
}

func (c *constituentsReprocessCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	return runtime.localRegister().ReprocessIndexes(ctx, c.Index, c.Noop, os.Stdout)
}
