package cli

import (
	"context"
	"fmt"
	"os"

	"wingman.com/chopstick/internal/platform/appdata"
	"wingman.com/chopstick/internal/register"
)

type registerCLI struct {
	Import  registerImportCLI  `cmd:"" help:"Retain and apply a curated JSON batch."`
	Refresh registerRefreshCLI `cmd:"" help:"Apply pending batches from retained files."`
	Replay  registerReplayCLI  `cmd:"" help:"Rebuild the register from accepted batch files."`
	Status  registerStatusCLI  `cmd:"" help:"Show retained batches, progress and errors."`
	Lookup  registerLookupCLI  `cmd:"" help:"Look up a security or registrant."`
	Report  registerReportCLI  `cmd:"" help:"Show CIK coverage for distinct securities."`
}

type registerImportCLI struct {
	File string `arg:"" help:"Path to a curated JSON batch." required:""`
}

type (
	registerRefreshCLI struct{}
	registerReplayCLI  struct{}
	registerStatusCLI  struct{}
)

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

func (*registerStatusCLI) Run(ctx context.Context) error {
	batches, err := localRegister().BatchStatus(ctx)
	if err != nil {
		return err
	}

	if len(batches) == 0 {
		fmt.Println("No retained register batches.")
	}

	for _, batch := range batches {
		fmt.Printf("%s %s %d/%d records, %d attempts", batch.ID, batch.State,
			batch.Processed, batch.Total, batch.Attempts)

		if batch.StartedAt != "" {
			fmt.Printf(", started %s", batch.StartedAt)
		}

		if batch.FinishedAt != "" {
			fmt.Printf(", finished %s", batch.FinishedAt)
		}

		if batch.LastError != "" {
			fmt.Printf(", %s", batch.LastError)
		}

		fmt.Println()
	}

	return nil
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
