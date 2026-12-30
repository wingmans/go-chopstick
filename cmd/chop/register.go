package main

import (
	"context"
	"fmt"
	"os"
	"strings"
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

type registerStatusCLI registerSource

type registerSyncCLI struct {
	Noop           bool `short:"n" help:"Show selected SEC sources without downloading them"`
	registerSource `embed:""`
}

type registerReprocessCLI struct {
	Noop   bool   `short:"n" help:"Show replay sources without writing to Register"`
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
	sources, err := register.SECSources(c.Source)
	if err != nil {
		return err
	}

	if c.Noop {
		_, err = fmt.Printf("Would sync %d SEC sources (%s)\n", len(sources), strings.Join(sources, ", "))

		return err
	}

	cache := runtime.DataDir.Path("cache", "register", "sec")
	userAgent := runtime.UserAgent

	client, err := runtime.secClient()
	if err != nil {
		return err
	}
	defer client.CloseIdleConnections()

	if err := runtime.localRegister().Sync(ctx, client, cache, userAgent, c.Source, os.Stdout); err != nil {
		return err
	}

	_, err = fmt.Printf("Checked %d SEC sources\n", len(sources))

	return err
}

func (c *registerReprocessCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	sources, err := register.SECSources(c.Source)
	if err != nil {
		return err
	}

	if c.Source == "" {
		sources = append(sources, "filing profiles", "calendar", "indexes")
	}

	action := "Would check"

	if !c.Noop {
		if err := runtime.localRegister().Reprocess(ctx, runtime.DataDir.Path("cache", "register", "sec"),
			runtime.DataDir.Path("cache", "filings"), c.Source, os.Stdout); err != nil {
			return err
		}

		action = "Checked"
	}

	_, err = fmt.Printf("%s %d replay sources (%s)\n", action, len(sources), strings.Join(sources, ", "))

	return err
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
	Noop  bool `short:"n" xor:"mapping" help:"Preview identifier mappings without saving"`
	Apply bool `xor:"mapping" help:"Save verified mappings to Register. Defaults to preview"`
}

func (c *registerMapOwnershipCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	return runtime.localRegister().MapOwnership(ctx, runtime.DataDir.Path("cache"),
		runtime.DataDir.Path("ownership.db"), c.Apply, runtime.Verbose, os.Stdout)
}
