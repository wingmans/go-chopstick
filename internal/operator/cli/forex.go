package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"wingman.com/chopstick/internal/ingest/forex"
	"wingman.com/chopstick/internal/platform/ctxlog"
	"wingman.com/chopstick/internal/platform/outbound"
	"wingman.com/chopstick/internal/platform/xerr"
)

type forexCLI struct {
	Status    forexStatusCLI    `cmd:"" help:"List stored currency pairs, date ranges, and possible gaps."`
	Sync      forexSyncCLI      `cmd:"" help:"Synchronize stored ECB pairs or a selected pair."`
	Reprocess forexReprocessCLI `cmd:"" help:"Import retained ECB XML offline."`
	Export    forexExportCLI    `cmd:"" help:"Export ECB rates as text, JSON, or CSV."`
}

type forexOptions struct {
	Database string `default:"${forex_db}" help:"Forex SQLite database." placeholder:"path"`

	Currency      string `help:"Currency code, such as USD."     placeholder:"code"`
	CurrencyDenom string `help:"Denomination code, such as EUR." placeholder:"code"`

	From string `help:"First date to check or sync." placeholder:"YYYY-MM-DD"`
	To   string `help:"Last date to check or sync."  placeholder:"YYYY-MM-DD"`
}

type forexStatusCLI struct {
	forexOptions `embed:""`
}

type forexSyncCLI struct {
	forexCacheOptions `embed:""`
}

type forexReprocessCLI struct {
	forexCacheOptions `embed:""`
}

type forexExportCLI struct {
	Currency      *string `help:"Currency code, such as USD."        placeholder:"code"           short:"c"`
	CurrencyDenom *string `help:"Denomination code, such as EUR."    placeholder:"code"           short:"n"`
	From          *string `aliases:"start,d"                         help:"First date to export." placeholder:"YYYY-MM-DD" short:"s"`
	To            *string `aliases:"end"                             help:"Last date to export."  placeholder:"YYYY-MM-DD" short:"e"`
	Output        *string `help:"Output format: text, json, or csv." placeholder:"format"         short:"o"`
}

type forexCacheOptions struct {
	forexOptions `embed:""`

	CacheDir string `default:"${forex_cache_dir}" help:"Retained ECB XML directory." placeholder:"path"`
}

func (c *forexStatusCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	return c.printStatus(ctx, os.Stdout, time.Now(), runtime.Verbose)
}

func (c *forexStatusCLI) printStatus(ctx context.Context, out io.Writer, now time.Time, verbose bool) error {
	report, err := forex.CheckPairs(ctx, c.Database, c.filter(), now)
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

	return err
}

func (c *forexSyncCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	filter := c.filter()
	filter.StartPeriod = firstForexValue(c.From, "ECB_START_PERIOD", "")
	filter.EndPeriod = firstForexValue(c.To, "ECB_END_PERIOD", "")

	client := outbound.NewClient(forex.RequestTimeout)
	defer client.CloseIdleConnections()

	selected, err := forex.SyncPairs(ctx, client, c.Database, c.CacheDir, filter, time.Now(),
		func(result forex.SyncResult) {
			config := result.Config
			fmt.Printf("ECB sync %s/%s stored %d observations\n", config.Currency, config.CurrencyDenom, result.Stored)
			printForexCoverage(os.Stdout, config, result.Coverage, runtime.Verbose)

			if result.History != nil {
				history := result.History
				fmt.Printf("  Full history %s through %s (%d observations)\n",
					history.First, history.Latest, history.Observations)
			}
		})
	if err == nil && selected == 0 {
		fmt.Println("No matching ECB pairs stored. Use --currency to start a new pair.")
	}

	return err
}

func (c *forexReprocessCLI) Run(ctx context.Context) error {
	selected, err := forex.ReprocessPairs(ctx, c.Database, c.CacheDir, c.filter(),
		func(pair forex.Pair, stored int) {
			fmt.Printf("ECB reprocess %s/%s stored %d observations from retained XML\n", pair.Currency, pair.Denomination, stored)
		})
	if err == nil && selected == 0 {
		fmt.Println("No matching ECB pairs in the retained cache.")
	}

	return err
}

func (c *forexExportCLI) Run(ctx context.Context) error {
	config := c.config(time.Now())
	if err := config.Validate(); err != nil {
		return xerr.Wrap(xerr.InvalidInput, "INVALID_FOREX_EXPORT", err.Error(), err)
	}

	client := outbound.NewClient(forex.RequestTimeout)
	defer client.CloseIdleConnections()

	ctxlog.FromContext(ctx).DebugContext(ctx, "exporting ECB rates", "currency", config.Currency,
		"denomination", config.CurrencyDenom, "from", config.StartPeriod, "through", config.EndPeriod)

	return forex.Export(ctx, client, config, os.Stdout)
}

func (c *forexExportCLI) config(now time.Time) forex.Config {
	defaults := forex.ExportDefaults(now)

	return forex.Config{
		Currency:      strings.ToUpper(flagEnvOrDefault(c.Currency, "ECB_CURRENCY", defaults.Currency)),
		CurrencyDenom: strings.ToUpper(flagEnvOrDefault(c.CurrencyDenom, "ECB_CURRENCY_DENOM", defaults.CurrencyDenom)),
		StartPeriod:   flagEnvOrDefault(c.From, "ECB_START_PERIOD", defaults.StartPeriod),
		EndPeriod:     flagEnvOrDefault(c.To, "ECB_END_PERIOD", defaults.EndPeriod),
		Output:        strings.ToLower(flagEnvOrDefault(c.Output, "ECB_OUTPUT", defaults.Output)),
	}
}

func flagEnvOrDefault(flag *string, env, fallback string) string {
	if flag != nil {
		return strings.TrimSpace(*flag)
	}

	return environmentValue(env, fallback)
}

func (o forexOptions) filter() forex.Config {
	return forex.Config{
		Currency: o.Currency, CurrencyDenom: o.CurrencyDenom,
		StartPeriod: o.From, EndPeriod: o.To, Output: "text",
	}
}

func firstForexValue(flag, env, fallback string) string {
	if strings.TrimSpace(flag) != "" {
		return flag
	}

	return environmentValue(env, fallback)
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
