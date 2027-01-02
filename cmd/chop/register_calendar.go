package main

import (
	"context"
	"os"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/register"
)

type registerCalendarCLI struct {
	Sync      calendarSyncCLI      `cmd:"" help:"Download and extract pending calendar filings"`
	Reprocess calendarReprocessCLI `cmd:"" help:"Extract pending calendar filings from retained raw files"`
	Status    calendarStatusCLI    `cmd:"" help:"Show filing coverage and calendar extraction outcomes"`
}

type calendarSyncCLI struct {
	calendarScopeCLI `embed:""`
	Noop             bool `short:"n" help:"Count pending calendar filings without downloading them"`
}

type calendarReprocessCLI struct {
	calendarScopeCLI `embed:""`
	Noop             bool `short:"n" help:"Count cached pending calendar filings without importing them"`
}

type calendarStatusCLI calendarScopeCLI

type calendarScopeCLI struct {
	From string   `help:"First filing date to include in YYYY-MM-DD format" required:""`
	Set  string   `default:"us-gaap"                                        help:"Constituent set to include"`
	CIKs []string `help:"Include this CIK alongside set members. Repeatable" name:"cik"`
}

func (c *calendarSyncCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	scope, err := register.NewCalendarScope(runtime.DataDir, c.From, c.Set, c.CIKs)
	if err != nil {
		return err
	}

	if c.Noop {
		return runtime.localRegister().CalendarStatus(ctx, scope, os.Stdout)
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
	scope, err := register.NewCalendarScope(runtime.DataDir, c.From, c.Set, c.CIKs)
	if err != nil {
		return err
	}

	if c.Noop {
		return runtime.localRegister().CalendarStatus(ctx, scope, os.Stdout)
	}

	return runtime.localRegister().ImportCalendar(ctx, scope, nil, os.Stdout)
}

func (c *calendarStatusCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	scope, err := register.NewCalendarScope(runtime.DataDir, c.From, c.Set, c.CIKs)
	if err != nil {
		return err
	}

	return runtime.localRegister().CalendarStatus(ctx, scope, os.Stdout)
}
