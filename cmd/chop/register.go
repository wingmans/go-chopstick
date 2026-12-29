package main

import (
	"context"
	"fmt"
	"os"
	"wingmans/chopstick/internal/operator"
	"wingmans/chopstick/internal/register"
)

type registerCLI struct {
	MapOwnership registerMapOwnershipCLI `cmd:"" help:"Match 13F identifiers against cached OpenFIGI and SEC evidence offline"`
	Status       registerStatusCLI       `cmd:"" help:"Show stored SEC sources, import progress, and errors"`
	Sync         registerSyncCLI         `cmd:"" help:"Synchronize enabled SEC sources or a selected source"`
	Reprocess    registerReprocessCLI    `cmd:"" help:"Replay cached SEC snapshots, filing profiles, calendar events, and index constituents offline"`
	Report       registerReportCLI       `cmd:"" help:"Show CIK coverage for distinct securities"`
	Calendar     registerCalendarCLI     `cmd:"" help:"Acquire and replay EDGAR calendar filings"`
}

type (
	registerStatusCLI registerSource
	registerSyncCLI   registerSource
)

type registerReprocessCLI struct {
	Source string `help:"Replay only the selected SEC source (sic-codes or submissions)"`
}

type registerSource struct {
	Source string `help:"SEC source (sic-codes or submissions). Defaults to both"`
}

type registerReportCLI struct {
	AsOf string `help:"As-of date in YYYY-MM-DD format. Defaults to today in UTC"`
}

func (d commandDefaults) localRegister() register.Register {
	return register.At(d.DataDir.Root())
}

func (c *registerStatusCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	return operator.RegisterStatus(ctx, os.Stdout, runtime.localRegister(), c.Source)
}

func (c *registerSyncCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	if err := register.ValidateSource(c.Source); err != nil {
		return err
	}

	cache := runtime.DataDir.Path("cache", "register", "sec")
	userAgent := runtime.UserAgent

	client, err := runtime.secClient()
	if err != nil {
		return err
	}
	defer client.CloseIdleConnections()

	return runtime.localRegister().Sync(ctx, client, cache, userAgent, c.Source, os.Stdout)
}

func (c *registerReprocessCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	return runtime.localRegister().Reprocess(ctx, runtime.DataDir.Path("cache", "register", "sec"),
		runtime.DataDir.Path("cache", "filings"), c.Source, os.Stdout)
}

func (c *registerReportCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	securities, err := runtime.localRegister().LoadSecurities(ctx, c.AsOf)
	if err != nil {
		return err
	}

	result := securities.Coverage()
	_, err = fmt.Fprintf(os.Stdout, "As of %s: %d securities, %d confirmed, %d candidate-only, "+
		"%d conflicting candidates, %d unresolved\n", securities.AsOf,
		result.Total, result.Confirmed, result.Candidates, result.Conflicts, result.Unresolved)

	return err
}

type registerMapOwnershipCLI struct {
	Apply bool `help:"Save verified mappings to Register. Defaults to preview"`
}

func (c *registerMapOwnershipCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	return runtime.localRegister().MapOwnership(ctx, runtime.DataDir.Path("cache"),
		runtime.DataDir.Path("ownership.db"), c.Apply, runtime.Verbose, os.Stdout)
}
