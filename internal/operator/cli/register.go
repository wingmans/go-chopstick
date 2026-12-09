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
	Reprocess registerReprocessCLI `cmd:"" help:"Import retained register files offline."`
	Import    registerImportCLI    `cmd:"" help:"Retain and apply a curated JSON batch."`
	Refresh   registerRefreshCLI   `cmd:"" help:"Apply pending batches from retained files."`
	Replay    registerReplayCLI    `cmd:"" help:"Rebuild the register from accepted batch files."`
	Lookup    registerLookupCLI    `cmd:"" help:"Look up a security or registrant."`
	Report    registerReportCLI    `cmd:"" help:"Show CIK coverage for distinct securities."`
}

type registerImportCLI struct {
	File string `arg:"" help:"Path to a curated JSON batch." required:""`
}

type (
	registerRefreshCLI   struct{}
	registerReplayCLI    struct{}
	registerStatusCLI    registerSource
	registerSyncCLI      registerSource
	registerReprocessCLI registerSource
)

type registerSource struct {
	Source string `help:"SEC source (sic-codes or submissions). Defaults to both."`
}

type registerLookupCLI struct {
	ISIN string `help:"International securities identifier."                           required:"" xor:"identifier"`
	CIK  string `help:"SEC registrant CIK."                                            required:"" xor:"identifier"`
	AsOf string `help:"Effective date in YYYY-MM-DD format. Defaults to today in UTC."`
}

type registerReportCLI struct {
	AsOf string `help:"Effective date in YYYY-MM-DD format. Defaults to today in UTC."`
}

func localRegister() register.Register {
	return register.At(appdata.Root())
}

func (c *registerImportCLI) Run(ctx context.Context) error {
	return localRegister().Import(ctx, c.File, os.Stdout)
}

func (*registerRefreshCLI) Run(ctx context.Context) error {
	return localRegister().Refresh(ctx, os.Stdout)
}

func (*registerReplayCLI) Run(ctx context.Context) error {
	return localRegister().Replay(ctx, os.Stdout)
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
	return localRegister().Reprocess(ctx, appdata.Path("cache", "register", "sec"), c.Source, os.Stdout)
}

func (c *registerLookupCLI) Run(ctx context.Context) error {
	snapshot, err := localRegister().Snapshot(ctx, c.AsOf)
	if err != nil {
		return err
	}

	references, err := snapshot.Lookup(c.ISIN, c.CIK)
	if err != nil {
		return err
	}

	fmt.Printf("Register as of %s\n", snapshot.Date)

	if len(references) == 0 {
		fmt.Println("No matching securities.")
	}

	for _, reference := range references {
		printReference(reference)
	}

	return nil
}

func printReference(reference register.Reference) {
	fmt.Printf("%s %s %s (%s)\n", reference.ISIN, reference.Kind, reference.ShareClass, reference.Status())
	fmt.Printf("  Security source %s\n", reference.Source)

	if reference.CUSIP != "" {
		fmt.Printf("  CUSIP %s\n", reference.CUSIP)
	}

	if reference.FIGI != "" {
		fmt.Printf("  FIGI %s\n", reference.FIGI)
	}

	if underlying := reference.Underlying; underlying != nil {
		fmt.Printf("  %d depositary units represent %d units of %s (%s)\n",
			underlying.DepositaryUnits, underlying.UnderlyingUnits, reference.UnderlyingISIN, underlying.Source)
	}

	for _, item := range reference.Associations {
		fmt.Printf("  %s %s %s", item.Role, item.EntityName, item.Status)

		if item.CIK != "" {
			fmt.Printf(" CIK %s", item.CIK)
		}

		if item.LEI != "" {
			fmt.Printf(" LEI %s (%s)", item.LEI, item.EntitySource)
		}

		if item.VerifiedOn != "" {
			fmt.Printf(" verified %s", item.VerifiedOn)
		}

		printPeriod(item.Period)
	}

	for _, listing := range reference.Listings {
		fmt.Printf("  %s on %s", listing.Ticker, listing.MIC)

		if listing.FIGI != "" {
			fmt.Printf(" FIGI %s", listing.FIGI)
		}

		printPeriod(listing.Period)
	}
}

func printPeriod(period register.Period) {
	fmt.Printf(" from %s", period.From)

	if period.To != "" {
		fmt.Printf(" until %s (exclusive)", period.To)
	}

	fmt.Printf(" (%s)", period.Source)

	if period.EndSource != "" {
		fmt.Printf(" end source %s", period.EndSource)
	}

	fmt.Println()
}

func (c *registerReportCLI) Run(ctx context.Context) error {
	snapshot, err := localRegister().Snapshot(ctx, c.AsOf)
	if err != nil {
		return err
	}

	result := snapshot.Coverage()
	fmt.Printf("As of %s: %d securities, %d confirmed, %d candidate-only, "+
		"%d conflicting candidates, %d unresolved\n", snapshot.Date,
		result.Total, result.Confirmed, result.Candidates, result.Conflicts, result.Unresolved)

	return nil
}
