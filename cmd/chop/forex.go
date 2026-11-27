package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"wingman.com/chopstick/internal/forex"
	"wingman.com/chopstick/internal/ingest/ecb"
	"wingman.com/chopstick/internal/platform/ctxlog"
	"wingman.com/chopstick/internal/platform/outbound"
	"wingman.com/chopstick/internal/platform/xerr"
)

type forexCLI struct {
	Status    forexStatusCLI    `cmd:"" help:"List stored currency pairs, date ranges, and possible gaps."`
	Sync      forexSyncCLI      `cmd:"" help:"Synchronize one ECB currency pair."`
	Reprocess forexReprocessCLI `cmd:"" help:"Import retained ECB XML for one currency pair offline."`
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
	config, err := c.config(now)
	if err != nil {
		return err
	}

	series, err := forex.Inventory(ctx, c.Database)
	if err != nil {
		return err
	}

	fmt.Fprintf(out, "ECB forex\n  weekday gaps checked %s through %s\n", config.StartPeriod, config.EndPeriod)

	shown := false

	for _, pair := range series {
		if (config.Currency != "" && config.Currency != pair.Currency) ||
			(config.CurrencyDenom != "" && config.CurrencyDenom != pair.Denomination) {
			continue
		}

		selected := config
		selected.Currency = pair.Currency
		selected.CurrencyDenom = pair.Denomination

		coverage, err := forex.Status(ctx, c.Database, selected)
		if err != nil {
			return err
		}

		if shown {
			fmt.Fprintln(out)
		}

		fmt.Fprintf(out, "  %s/%s\n    %s through %s\n    stored %d\n    possible gaps %d\n",
			pair.Currency, pair.Denomination, pair.First, pair.Latest, pair.Observations, len(coverage.Missing))

		if verbose {
			fmt.Fprintf(out, "    Observations in window %d\n", coverage.Stored)

			for _, date := range coverage.Missing {
				fmt.Fprintf(out, "      Missing %s\n", date)
			}
		}

		shown = true
	}

	if !shown {
		fmt.Fprintln(out, "  No matching currency pairs stored")
	}

	return nil
}

func (c *forexSyncCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	options := c.withDefaultPair()
	options.From = firstForexValue(options.From, "ECB_START_PERIOD", "")
	options.To = firstForexValue(options.To, "ECB_END_PERIOD", "")

	config, err := options.config(time.Now())
	if err != nil {
		return err
	}

	client := outbound.NewClient(ecb.RequestTimeout)
	defer client.CloseIdleConnections()

	coverage, stored, err := forex.Sync(ctx, client, options.Database, c.CacheDir, config)
	if err != nil {
		return err
	}

	fmt.Fprintf(os.Stdout, "ECB sync stored %d observations\n", stored)
	forex.PrintCoverage(os.Stdout, config, coverage, runtime.Verbose)

	return nil
}

func (c *forexReprocessCLI) Run(ctx context.Context) error {
	config, err := c.withDefaultPair().pairConfig()
	if err != nil {
		return err
	}

	config.StartPeriod = strings.TrimSpace(c.From)

	config.EndPeriod = strings.TrimSpace(c.To)
	if err := config.Validate(); err != nil {
		return xerr.Wrap(xerr.InvalidInput, "INVALID_FOREX_RANGE", err.Error(), err)
	}

	stored, err := forex.Reprocess(ctx, c.Database, c.CacheDir, config)
	if err != nil {
		return err
	}

	fmt.Printf("ECB reprocess stored %d observations from retained XML\n", stored)

	return nil
}

func (c *forexExportCLI) Run(ctx context.Context) error {
	config := c.config(time.Now())
	if err := config.Validate(); err != nil {
		return xerr.Wrap(xerr.InvalidInput, "INVALID_FOREX_EXPORT", err.Error(), err)
	}

	client := outbound.NewClient(ecb.RequestTimeout)
	defer client.CloseIdleConnections()

	ctxlog.FromContext(ctx).DebugContext(ctx, "exporting ECB rates", "currency", config.Currency,
		"denomination", config.CurrencyDenom, "from", config.StartPeriod, "through", config.EndPeriod)

	return ecb.FetchAndWrite(ctx, client, config, os.Stdout)
}

func (c *forexExportCLI) config(now time.Time) ecb.Config {
	utc := now.UTC()

	return ecb.Config{
		Currency:      strings.ToUpper(exportValue(c.Currency, "ECB_CURRENCY", "USD")),
		CurrencyDenom: strings.ToUpper(exportValue(c.CurrencyDenom, "ECB_CURRENCY_DENOM", "EUR")),
		StartPeriod:   exportValue(c.From, "ECB_START_PERIOD", utc.AddDate(0, -1, 0).Format(time.DateOnly)),
		EndPeriod:     exportValue(c.To, "ECB_END_PERIOD", utc.Format(time.DateOnly)),
		Output:        strings.ToLower(exportValue(c.Output, "ECB_OUTPUT", "text")),
	}
}

func exportValue(flag *string, env, fallback string) string {
	if flag != nil {
		return strings.TrimSpace(*flag)
	}

	return environmentValue(env, fallback)
}

func (o forexOptions) config(now time.Time) (ecb.Config, error) {
	through := forex.DefaultTargetDate(now)

	if o.To != "" {
		explicit, err := parseCalendarDate("to", o.To)
		if err != nil {
			return ecb.Config{}, err
		}

		through = explicit
	}

	from := through.AddDate(0, -1, 0)

	if o.From != "" {
		explicit, err := parseCalendarDate("from", o.From)
		if err != nil {
			return ecb.Config{}, err
		}

		from = explicit
	}

	if from.After(through) {
		return ecb.Config{}, xerr.New(xerr.InvalidInput, "INVALID_FOREX_RANGE", "--from must be on or before --to")
	}

	config, err := o.pairConfig()
	if err != nil {
		return ecb.Config{}, err
	}

	config.StartPeriod = from.Format(time.DateOnly)
	config.EndPeriod = through.Format(time.DateOnly)

	return config, nil
}

func (o forexOptions) pairConfig() (ecb.Config, error) {
	currency := strings.ToUpper(strings.TrimSpace(o.Currency))
	denomination := strings.ToUpper(strings.TrimSpace(o.CurrencyDenom))

	if (currency != "" && !ecb.IsCurrencyCode(currency)) || (denomination != "" && !ecb.IsCurrencyCode(denomination)) {
		return ecb.Config{}, xerr.New(xerr.InvalidInput, "INVALID_CURRENCY", "currency codes must have three letters")
	}

	return ecb.Config{Currency: currency, CurrencyDenom: denomination, Output: "text"}, nil
}

func (o forexOptions) withDefaultPair() forexOptions {
	o.Currency = firstForexValue(o.Currency, "ECB_CURRENCY", "USD")
	o.CurrencyDenom = firstForexValue(o.CurrencyDenom, "ECB_CURRENCY_DENOM", "EUR")

	return o
}

func firstForexValue(flag, env, fallback string) string {
	if strings.TrimSpace(flag) != "" {
		return flag
	}

	return environmentValue(env, fallback)
}
