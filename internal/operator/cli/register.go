package cli

import (
	"context"
	"fmt"
	"os"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/register"
)

type registerCLI struct {
	Status    registerStatusCLI    `cmd:"" help:"Show stored SEC sources, import progress, and errors."`
	Sync      registerSyncCLI      `cmd:"" help:"Synchronize enabled SEC sources or a selected source."`
	Reprocess registerReprocessCLI `cmd:"" help:"Replay cached SEC snapshots, filing profiles, calendar events, and index constituents offline."`
	Report    registerReportCLI    `cmd:"" help:"Show CIK coverage for distinct securities."`
	Calendar  registerCalendarCLI  `cmd:"" help:"Acquire and replay EDGAR calendar filings."`
}

type (
	registerStatusCLI registerSource
	registerSyncCLI   registerSource
)

type registerReprocessCLI struct {
	Source string `help:"Replay only the selected SEC source (sic-codes or submissions)."`
}

type registerSource struct {
	Source string `help:"SEC source (sic-codes or submissions). Defaults to both."`
}

type registerReportCLI struct {
	AsOf string `help:"As-of date in YYYY-MM-DD format. Defaults to today in UTC."`
}

func localRegister() register.Register {
	return register.At(appdata.Root())
}

func (c *registerStatusCLI) Run(ctx context.Context) error {
	imports, err := localRegister().SourceStatus(ctx, c.Source)
	if err != nil {
		return err
	}

	if len(imports) == 0 {
		fmt.Println("No SEC snapshots recorded.")
	}

	for _, snapshot := range imports {
		fmt.Printf("%s %s: %d records", snapshot.Source, snapshot.ObservedOn, snapshot.RowCount)

		if snapshot.SyncedAt.Valid {
			fmt.Printf(", downloaded %s", snapshot.SyncedAt.String)
		}

		if snapshot.ImportedAt.Valid {
			fmt.Printf(", imported %s", snapshot.ImportedAt.String)
		}

		if snapshot.LastError.Valid {
			fmt.Printf(", error: %s", snapshot.LastError.String)
		}

		fmt.Println()
	}

	return nil
}

func (c *registerSyncCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	cache := appdata.Path("cache", "register", "sec")
	userAgent := environmentValue("EDGAR_USER_AGENT", defaultUserAgent)

	return localRegister().Sync(ctx, runtime.Client, cache, userAgent, c.Source, os.Stdout)
}

func (c *registerReprocessCLI) Run(ctx context.Context) error {
	return localRegister().Reprocess(ctx, appdata.Path("cache", "register", "sec"), appdata.Path("cache", "filings"), c.Source, os.Stdout)
}

func (c *registerReportCLI) Run(ctx context.Context) error {
	securities, err := localRegister().LoadSecurities(ctx, c.AsOf)
	if err != nil {
		return err
	}

	result := securities.Coverage()
	fmt.Printf("As of %s: %d securities, %d confirmed, %d candidate-only, "+
		"%d conflicting candidates, %d unresolved\n", securities.AsOf,
		result.Total, result.Confirmed, result.Candidates, result.Conflicts, result.Unresolved)

	return nil
}
