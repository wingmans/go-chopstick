package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"wingmans/chopstick/internal/constituents"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/register"
)

type registerCalendarCLI struct {
	Sync      calendarSyncCLI      `cmd:"" help:"Download and extract pending calendar filings."`
	Reprocess calendarReprocessCLI `cmd:"" help:"Extract pending calendar filings from retained raw files."`
	Status    calendarStatusCLI    `cmd:"" help:"Show filing coverage and calendar extraction outcomes."`
}

type (
	calendarSyncCLI      calendarScopeCLI
	calendarReprocessCLI calendarScopeCLI
	calendarStatusCLI    calendarScopeCLI
)

type calendarScopeCLI struct {
	From string   `help:"First filing date to include in YYYY-MM-DD format." required:""`
	Set  string   `default:"us-gaap"                                         help:"Constituent set to include."`
	CIKs []string `help:"Include another issuer CIK. Repeatable."            name:"cik"`
}

func (c calendarScopeCLI) scope(dir appdata.Dir) (register.CalendarScope, error) {
	name := strings.TrimSpace(c.Set)
	if filepath.Base(name) != name || filepath.Ext(name) != "" {
		return register.CalendarScope{}, errors.New("--set must be a set name")
	}

	set, err := constituents.LoadJSON(dir.Path("sets", name+".json"))
	if err != nil {
		return register.CalendarScope{}, err
	}

	ciks := set.CIKs()
	for _, item := range c.CIKs {
		cik, err := constituents.NormalizeCIK(item)
		if err != nil {
			return register.CalendarScope{}, err
		}

		ciks = append(ciks, cik)
	}

	return register.CalendarScope{
		From: c.From, CIKs: ciks, CacheDir: dir.Path("cache", "filings"),
		MasterPath: dir.Path("cache", "indexes", "master.tsv"),
		PollingDB:  dir.Path("polling.db"),
	}, nil
}

func (c *calendarSyncCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	scope, err := calendarScopeCLI(*c).scope(runtime.DataDir)
	if err != nil {
		return err
	}

	client, err := runtime.secClient()
	if err != nil {
		return err
	}
	defer client.CloseIdleConnections()

	downloader, err := sec.NewFilingDownloader(client, sec.FilingDownloadConfig{
		Directory: scope.CacheDir,
		UserAgent: runtime.UserAgent,
		BaseURL:   runtime.BaseURL,
	})
	if err != nil {
		return err
	}

	return runtime.localRegister().ImportCalendar(ctx, scope, downloader, os.Stdout)
}

func (c *calendarReprocessCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	scope, err := calendarScopeCLI(*c).scope(runtime.DataDir)
	if err != nil {
		return err
	}

	return runtime.localRegister().ImportCalendar(ctx, scope, nil, os.Stdout)
}

func (c *calendarStatusCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	scope, err := calendarScopeCLI(*c).scope(runtime.DataDir)
	if err != nil {
		return err
	}

	return runtime.localRegister().CalendarStatus(ctx, scope, os.Stdout)
}
