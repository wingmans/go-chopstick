package operator

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
	"wingmans/chopstick/internal/ingest/forex"
)

func ForexStatus(ctx context.Context, output io.Writer, path string, filter forex.Config, now time.Time, verbose bool) error {
	out := bufio.NewWriter(output)

	report, err := forex.CheckPairs(ctx, path, filter, now)
	if report.From == "" {
		return err
	}

	fmt.Fprintf(out, "ECB forex\n  weekday gaps checked %s through %s\n", report.From, report.Through)

	for index, series := range report.Series {
		if index > 0 {
			fmt.Fprintln(out)
		}

		fmt.Fprintf(out, "  %s/%s\n    %s through %s\n    stored %d\n    possible gaps %d\n",
			series.Currency, series.Denomination, series.First, series.Latest, series.Observations, len(series.Coverage.Missing))

		if verbose {
			fmt.Fprintf(out, "    Observations in window %d\n", series.Coverage.Stored)

			for _, date := range series.Coverage.Missing {
				fmt.Fprintf(out, "      Missing %s\n", date)
			}
		}
	}

	if err == nil && len(report.Series) == 0 {
		fmt.Fprintln(out, "  No matching currency pairs stored")
	}

	fmt.Fprintf(out, "%d currency pairs shown\n", len(report.Series))

	return errors.Join(err, out.Flush())
}

func ForexSync(ctx context.Context, client *http.Client, output io.Writer, path, cache string, filter forex.Config, verbose bool) error {
	out := bufio.NewWriter(output)

	var storedTotal int

	selected, err := forex.SyncPairs(ctx, client, path, cache, filter, time.Now(),
		func(result forex.SyncResult) {
			config := result.Config
			if filter.Noop {
				fmt.Fprintf(out, "Would sync %s/%s from %s through %s\n", config.Currency, config.CurrencyDenom, config.StartPeriod, config.EndPeriod)

				return
			}

			storedTotal += result.Stored

			fmt.Fprintf(out, "ECB sync %s/%s stored %d observations\n", config.Currency, config.CurrencyDenom, result.Stored)
			printForexCoverage(out, config, result.Coverage, verbose)

			if result.History != nil {
				history := result.History
				fmt.Fprintf(out, "  Full history %s through %s (%d observations)\n",
					history.First, history.Latest, history.Observations)
			}
		})
	if err == nil && selected == 0 {
		fmt.Fprintln(out, "No matching ECB pairs stored. Use --currency to start a new pair.")
	}

	if filter.Noop {
		fmt.Fprintf(out, "Preview: currency pairs selected for sync = %d\n", selected)
	} else {
		fmt.Fprintf(out, "ECB sync: %d observations stored, %d currency pairs selected\n", storedTotal, selected)
	}

	return errors.Join(err, out.Flush())
}

func ForexReprocess(ctx context.Context, output io.Writer, path, cache string, filter forex.Config) error {
	out := bufio.NewWriter(output)

	var storedTotal int

	selected, err := forex.ReprocessPairs(ctx, path, cache, filter,
		func(pair forex.Pair, stored int) {
			if filter.Noop {
				fmt.Fprintf(out, "Would reprocess %s/%s\n", pair.Currency, pair.Denomination)

				return
			}

			storedTotal += stored

			fmt.Fprintf(out, "ECB reprocess %s/%s stored %d observations from retained XML\n", pair.Currency, pair.Denomination, stored)
		})
	if err == nil && selected == 0 {
		fmt.Fprintln(out, "No matching ECB pairs in the retained cache.")
	}

	if filter.Noop {
		fmt.Fprintf(out, "Preview: currency pairs selected for replay = %d\n", selected)
	} else {
		fmt.Fprintf(out, "ECB reprocess: %d observations stored, %d currency pairs selected\n", storedTotal, selected)
	}

	return errors.Join(err, out.Flush())
}

func printForexCoverage(out io.Writer, config forex.Config, coverage forex.Coverage, verbose bool) {
	latest := coverage.Latest
	if latest == "" {
		latest = "none"
	}

	fmt.Fprintf(out, "ECB forex (%s/%s):\n  Checked %s through %s\n  Latest through target %s\n",
		config.Currency, config.CurrencyDenom, config.StartPeriod, config.EndPeriod, latest)
	fmt.Fprintf(out, "  Observations in checked window %d\n  Possible missing dates in window %d\n",
		coverage.Stored, len(coverage.Missing))

	if verbose {
		for _, date := range coverage.Missing {
			fmt.Fprintf(out, "    %s\n", date)
		}
	}
}
