package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/ingest/daemon"
	"wingmans/chopstick/internal/ingest/edgar"

	"wingmans/chopstick/internal/operator"
)

type indexCLI struct {
	Refresh indexRefreshCLI `cmd:"" default:"withargs"                              help:"Refresh local SEC indexes"`
	Import  indexImportCLI  `cmd:"" help:"Import local indexes"`
	Status  indexStatusCLI  `cmd:"" help:"Show index inventory and import coverage"`
}

type indexRefreshCLI struct {
	FromYear string `default:"${from_year}"                                       help:"First year to refresh" short:"y"`
	Latest   bool   `help:"Refresh only the latest quarter and reuse older files" short:"r"`
	Noop     bool   `help:"Show actions without writing files"                    short:"n"`
}

type indexImportCLI struct {
	CommandAddress string `default:"${command_address}"                 help:"Ingest command address" placeholder:"host:port"`
	File           string `help:"Import one quarterly TSV file"         placeholder:"path"`
	Latest         bool   `help:"Import the newest local quarterly TSV"`
	Year           int    `help:"Import all quarters for one year"      placeholder:"year"`
	FromYear       int    `help:"First year to import"                  placeholder:"year"`
	ToYear         int    `help:"Last year to import"                   placeholder:"year"`
	DryRun         bool   `name:"noop" aliases:"dry-run" short:"n" help:"Read and report without writing"`
}

type indexStatusCLI struct {
	CommandAddress string `default:"${command_address}" help:"Ingest command address" placeholder:"host:port"`
}

func (c *indexRefreshCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	year, err := pipelineYear(c.FromYear)
	if err != nil {
		return err
	}

	var client *http.Client
	if !c.Noop {
		client, err = runtime.secClient()
		if err != nil {
			return err
		}
		defer client.CloseIdleConnections()
	}

	return operator.DownloadIndex(ctx, client, os.Stdout, runtime.Logger, sec.Config{
		Directory:     runtime.DataDir.Path("cache", "indexes", "quarterly"),
		ZipDirectory:  runtime.DataDir.Path("cache", "index-zips"),
		MasterPath:    runtime.DataDir.Path("cache", "indexes", "master.tsv"),
		SinceYear:     year,
		UserAgent:     runtime.UserAgent,
		RefreshLatest: c.Latest, Stitch: true,
		BaseURL: runtime.BaseURL, Noop: c.Noop,
	})
}

func (c *indexImportCLI) Run(ctx context.Context) error {
	selection := edgar.Config{
		File: c.File, Latest: c.Latest, Year: c.Year, FromYear: c.FromYear, ToYear: c.ToYear,
	}
	if err := selection.ValidateSelection(); err != nil {
		return err
	}

	file := c.File
	if file != "" {
		absolute, err := filepath.Abs(file)
		if err != nil {
			return fmt.Errorf("resolve index file: %w", err)
		}

		file = absolute
	}

	err := daemon.ImportIndex(ctx, c.CommandAddress, daemon.IndexImportRequest{
		File: file, Latest: c.Latest, Year: c.Year, FromYear: c.FromYear, ToYear: c.ToYear, DryRun: c.DryRun,
	})
	if err != nil {
		return err
	}

	action := "import"
	if c.DryRun {
		action = "preview"
	}

	_, err = fmt.Fprintf(os.Stdout, "Use 'chop index status' to check progress. 1 index %s request accepted by ingest.\n", action)

	return err
}

func (c *indexStatusCLI) Run(ctx context.Context) error {
	status, err := daemon.IndexStatus(ctx, c.CommandAddress)
	if err != nil {
		return err
	}

	return operator.WriteIndexStatus(os.Stdout, *status)
}
