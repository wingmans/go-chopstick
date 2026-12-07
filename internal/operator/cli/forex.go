package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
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
	filter, err := c.pairConfig()
	if err != nil {
		return err
	}

	series, err := forex.Inventory(ctx, c.Database)
	if err != nil {
		return err
	}

	storedPairs := make([]forex.Pair, 0, len(series))
	for _, pair := range series {
		storedPairs = append(storedPairs, forex.Pair{Currency: pair.Currency, Denomination: pair.Denomination})
	}

	pairs := selectForexPairs(filter, storedPairs)
	if len(pairs) == 0 {
		fmt.Println("No matching ECB pairs stored. Use --currency to start a new pair.")

		return nil
	}

	client := outbound.NewClient(forex.RequestTimeout)
	defer client.CloseIdleConnections()

	now := time.Now()

	var failures error

	for _, pair := range pairs {
		selected := *c
		selected.Currency, selected.CurrencyDenom = pair.Currency, pair.Denomination

		if err := selected.syncPair(ctx, client, now, runtime.Verbose); err != nil {
			if ctx.Err() != nil {
				return errors.Join(failures, ctx.Err())
			}

			failures = errors.Join(failures, fmt.Errorf("sync %s/%s: %w", pair.Currency, pair.Denomination, err))
		}
	}

	return failures
}

func (c *forexSyncCLI) syncPair(ctx context.Context, client *http.Client, now time.Time, verbose bool) error {
	config, err := c.syncConfig(ctx, now)
	if err != nil {
		return err
	}

	coverage, stored, err := forex.Sync(ctx, client, c.Database, c.CacheDir, config)
	if err != nil {
		return err
	}

	fmt.Fprintf(os.Stdout, "ECB sync %s/%s stored %d observations\n", config.Currency, config.CurrencyDenom, stored)
	forex.PrintCoverage(os.Stdout, config, coverage, verbose)

	series, err := forex.Inventory(ctx, c.Database)
	if err != nil {
		return err
	}

	for _, pair := range series {
		if pair.Currency == config.Currency && pair.Denomination == config.CurrencyDenom {
			fmt.Fprintf(os.Stdout, "  Full history %s through %s (%d observations)\n",
				pair.First, pair.Latest, pair.Observations)

			break
		}
	}

	return nil
}

func (c *forexSyncCLI) syncConfig(ctx context.Context, now time.Time) (forex.Config, error) {
	options := c.forexOptions
	options.From = firstForexValue(options.From, "ECB_START_PERIOD", "")
	options.To = firstForexValue(options.To, "ECB_END_PERIOD", "")

	config, err := options.config(now)
	if err != nil || options.From != "" {
		return config, err
	}

	coverage, err := forex.Status(ctx, c.Database, config)
	if err != nil {
		return forex.Config{}, err
	}

	if coverage.Latest != "" {
		config.StartPeriod = coverage.Latest
	}

	return config, nil
}

func (c *forexReprocessCLI) Run(ctx context.Context) error {
	config, err := c.pairConfig()
	if err != nil {
		return err
	}

	config.StartPeriod = strings.TrimSpace(c.From)

	config.EndPeriod = strings.TrimSpace(c.To)
	if err := config.ValidateRange(); err != nil {
		return xerr.Wrap(xerr.InvalidInput, "INVALID_FOREX_RANGE", err.Error(), err)
	}

	available, err := forex.RetainedPairs(c.CacheDir)
	if err != nil {
		return err
	}

	pairs := selectForexPairs(config, available)
	if len(pairs) == 0 {
		fmt.Println("No matching ECB pairs in the retained cache.")
	}

	var failures error

	for _, pair := range pairs {
		config.Currency, config.CurrencyDenom = pair.Currency, pair.Denomination

		stored, err := forex.Reprocess(ctx, c.Database, c.CacheDir, config)
		if err != nil {
			if ctx.Err() != nil {
				return errors.Join(failures, ctx.Err())
			}

			failures = errors.Join(failures, fmt.Errorf("reprocess %s/%s: %w", pair.Currency, pair.Denomination, err))

			continue
		}

		fmt.Printf("ECB reprocess %s/%s stored %d observations from retained XML\n", pair.Currency, pair.Denomination, stored)
	}

	return failures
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
	utc := now.UTC()

	return forex.Config{
		Currency:      strings.ToUpper(flagEnvOrDefault(c.Currency, "ECB_CURRENCY", "USD")),
		CurrencyDenom: strings.ToUpper(flagEnvOrDefault(c.CurrencyDenom, "ECB_CURRENCY_DENOM", "EUR")),
		StartPeriod:   flagEnvOrDefault(c.From, "ECB_START_PERIOD", utc.AddDate(0, -1, 0).Format(time.DateOnly)),
		EndPeriod:     flagEnvOrDefault(c.To, "ECB_END_PERIOD", utc.Format(time.DateOnly)),
		Output:        strings.ToLower(flagEnvOrDefault(c.Output, "ECB_OUTPUT", "text")),
	}
}

func flagEnvOrDefault(flag *string, env, fallback string) string {
	if flag != nil {
		return strings.TrimSpace(*flag)
	}

	return environmentValue(env, fallback)
}

func (o forexOptions) config(now time.Time) (forex.Config, error) {
	through := forex.DefaultTargetDate(now)

	if o.To != "" {
		explicit, err := parseCalendarDate("to", o.To)
		if err != nil {
			return forex.Config{}, err
		}

		through = explicit
	}

	from := through.AddDate(0, -1, 0)

	if o.From != "" {
		explicit, err := parseCalendarDate("from", o.From)
		if err != nil {
			return forex.Config{}, err
		}

		from = explicit
	}

	if from.After(through) {
		return forex.Config{}, xerr.New(xerr.InvalidInput, "INVALID_FOREX_RANGE", "--from must be on or before --to")
	}

	config, err := o.pairConfig()
	if err != nil {
		return forex.Config{}, err
	}

	config.StartPeriod = from.Format(time.DateOnly)
	config.EndPeriod = through.Format(time.DateOnly)

	return config, nil
}

func (o forexOptions) pairConfig() (forex.Config, error) {
	currency := strings.ToUpper(strings.TrimSpace(o.Currency))
	denomination := strings.ToUpper(strings.TrimSpace(o.CurrencyDenom))

	if (currency != "" && !forex.IsCurrencyCode(currency)) || (denomination != "" && !forex.IsCurrencyCode(denomination)) {
		return forex.Config{}, xerr.New(xerr.InvalidInput, "INVALID_CURRENCY", "currency codes must have three letters")
	}

	return forex.Config{Currency: currency, CurrencyDenom: denomination, Output: "text"}, nil
}

func selectForexPairs(filter forex.Config, available []forex.Pair) []forex.Pair {
	var selected []forex.Pair

	for _, pair := range available {
		if (filter.Currency == "" || pair.Currency == filter.Currency) &&
			(filter.CurrencyDenom == "" || pair.Denomination == filter.CurrencyDenom) {
			selected = append(selected, pair)
		}
	}

	if len(selected) == 0 && filter.Currency != "" {
		denomination := filter.CurrencyDenom
		if denomination == "" {
			denomination = "EUR"
		}

		selected = append(selected, forex.Pair{Currency: filter.Currency, Denomination: denomination})
	}

	return selected
}

func firstForexValue(flag, env, fallback string) string {
	if strings.TrimSpace(flag) != "" {
		return flag
	}

	return environmentValue(env, fallback)
}
