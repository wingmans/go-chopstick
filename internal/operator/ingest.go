package operator

import (
	"bufio"
	"cmp"
	"context"
	"fmt"
	"io"
	"time"
	"wingmans/chopstick/internal/ingest"
	"wingmans/chopstick/internal/ingest/prices"
)

// IngestStatus keeps the price report available even when EDGAR settings or files fail.
func IngestStatus(ctx context.Context, out io.Writer, cfg ingest.Config, settingsErr error,
	manifest, marketDB string, now time.Time, verbose bool, filings *string,
) error {
	freshness, err := prices.InspectFreshness(ctx, cfg.DataDir, manifest, marketDB, now)
	if err != nil {
		return err
	}

	if err := priceFreshness(out, freshness, now, verbose); err != nil {
		return err
	}

	if settingsErr != nil {
		return fmt.Errorf("EDGAR local index coverage unavailable: %w", settingsErr)
	}

	coverage, err := ingest.InspectIndexCoverage(ctx, cfg, now, verbose && filings != nil)
	if err != nil {
		return fmt.Errorf("EDGAR local index coverage unavailable: %w", err)
	}

	return indexCoverage(out, cfg.SetName, coverage, verbose, filings)
}

func priceFreshness(output io.Writer, freshness prices.Freshness, now time.Time, verbose bool) error {
	out := bufio.NewWriter(output)
	fmt.Fprintf(out, "Ingest status as of %s\n", now.Format(time.DateOnly))

	if verbose {
		fmt.Fprintln(out)
		fmt.Fprintf(out, "Yahoo prices (%s)\n", freshness.Manifest)
		fmt.Fprintf(out, "  Target %s, latest stored %s\n", freshness.Target, cmp.Or(freshness.Latest, "none"))
		fmt.Fprintf(out, "  Symbols: %d current, %d behind, %d without observations\n",
			freshness.Current, freshness.Behind, freshness.NoObservations)
		fmt.Fprintf(out, "  Possible gaps: %d symbol-days (%s through %s, weekday estimate)\n",
			freshness.PossibleGaps, freshness.GapStart, freshness.Target)
	} else {
		fmt.Fprintf(out, "Yahoo prices (%s):\n  Latest %s\n  Weekday target %s\n"+
			"  Current %d\n  Behind %d\n  Without observations %d\n",
			freshness.Manifest, cmp.Or(freshness.Latest, "none"), freshness.Target, freshness.Current, freshness.Behind, freshness.NoObservations)
	}

	fmt.Fprintln(out)

	return out.Flush()
}

func indexCoverage(output io.Writer, set string, coverage ingest.IndexCoverage, verbose bool, filings *string) error {
	out := bufio.NewWriter(output)

	latest := "none"
	if !coverage.LatestFiling.IsZero() {
		latest = coverage.LatestFiling.Format(time.DateOnly)
	}

	missing := coverage.Indexed - coverage.Downloaded
	if !verbose {
		fmt.Fprintf(out, "EDGAR (%s, %s):\n  Missing locally %d\n  Downloaded %d of %d\n  Latest indexed %s\n",
			set, coverage.Quarter, missing, coverage.Downloaded, coverage.Indexed, latest)

		if coverage.MasterState != "current" {
			fmt.Fprintf(out, "  Master index %s\n", coverage.MasterState)
		}

		if !coverage.QuarterCached {
			fmt.Fprintln(out, "  Quarter file missing")
		}

		fmt.Fprintf(out, "%d indexed filings checked\n", coverage.Indexed)

		return out.Flush()
	}

	quarterCache := "missing"
	if coverage.QuarterCached {
		quarterCache = "present"
	}

	fmt.Fprintf(out, "EDGAR local index coverage (%s, %s, automatic forms)\n", set, coverage.Quarter)
	fmt.Fprintf(out, "  Master index %s relative to local cache, quarter file %s, latest filing %s\n",
		coverage.MasterState, quarterCache, latest)
	fmt.Fprintf(out, "  Filings: %d indexed, %d downloaded, %d missing locally\n",
		coverage.Indexed, coverage.Downloaded, missing)

	if filings != nil {
		printIndexFilings(out, coverage.Filings, *filings)
	}

	fmt.Fprintf(out, "%d indexed filings checked\n", coverage.Indexed)

	return out.Flush()
}

func printIndexFilings(out io.Writer, filings []ingest.IndexedFiling, selection string) {
	fmt.Fprintf(out, "\n  Filing list (%s)\n", selection)

	shown := 0

	for _, filing := range filings {
		status := "missing"
		if filing.Downloaded {
			status = "downloaded"
		}

		if selection != "all" && selection != status {
			continue
		}

		fmt.Fprintf(out, "  %-10s %s  %-15s %s  %s\n", status, filing.DateFiled.Format(time.DateOnly),
			filing.FormType, filing.CompanyName, filing.FilingPath)

		shown++
	}

	if shown == 0 {
		fmt.Fprintln(out, "  No matching filings.")
	}
}
