package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"text/tabwriter"
	"wingmans/chopstick/internal/constituents"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/ingest/membership"
	"wingmans/chopstick/internal/register"
)

type constituentsCLI struct {
	List      constituentsListCLI      `cmd:"" help:"List supported indexes, sources and operations offline."`
	Sync      constituentsSyncCLI      `cmd:"" help:"Fetch S&P 500 constituents or Russell ETF holdings."`
	Import    constituentsImportCLI    `cmd:"" help:"Import a reviewed S&P 500 or Nasdaq-100 snapshot into Register."`
	Reprocess constituentsReprocessCLI `cmd:"" help:"Replay retained Register index snapshots offline."`
}

type constituentsListCLI struct{}

type constituentsSyncCLI struct {
	Indexes      []string `help:"sp500 (default), russell1000 or russell2500. Repeat for both Russell funds." name:"index"       placeholder:"name"`
	Output       *string  `help:"Also export the S&P 500 set to this path."                                   placeholder:"path" short:"o"`
	WikipediaURL *string  `help:"Override the S&P 500 Wikipedia URL."                                         placeholder:"url"  short:"w"`
	TickerURL    string   `help:"Override the SEC ticker directory URL."                                      placeholder:"url"  short:"t"`
}

type constituentsImportCLI struct {
	Snapshot string `arg:"" help:"Path to a constituent set JSON file."`
}

type constituentsReprocessCLI struct {
	Index string `help:"Replay sp500 or nasdaq100. Defaults to both." placeholder:"name"`
}

func (c *constituentsListCLI) Run() error {
	return printConstituentSources(os.Stdout)
}

func printConstituentSources(out io.Writer) error {
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "INDEX\tSOURCE\tOPERATIONS\tDESTINATION")

	for _, index := range register.Indexes() {
		if index.ETF {
			fmt.Fprintf(w, "%s\t%s %s + SEC\tsync\traw/constituents/\n", index.ID, index.Provider, index.YahooTicker)

			continue
		}

		source, operations := "Reviewed JSON", "import, reprocess"
		if index.ID == "sp500" {
			source, operations = "Wikipedia + SEC", "sync, import, reprocess"
		}

		fmt.Fprintf(w, "%s\t%s\t%s\tRegister + sets\n", index.ID, source, operations)
	}

	return w.Flush()
}

func (c *constituentsSyncCLI) Run(ctx context.Context) error {
	userAgent := environmentValue("EDGAR_USER_AGENT", defaultUserAgent)

	tickerURL := c.TickerURL
	if tickerURL == "" {
		tickerURL = sec.DefaultCompanyTickersURL
	}

	if slices.Contains(c.Indexes, "nasdaq100") {
		return errors.New("use chop constituents import <snapshot> for nasdaq100")
	}

	if len(c.Indexes) > 0 && !slices.Contains(c.Indexes, "sp500") {
		if c.Output != nil || c.WikipediaURL != nil {
			return errors.New("--output and --wikipedia-url apply only to S&P 500 sync")
		}

		return membership.SyncRussell(ctx, c.Indexes, tickerURL, userAgent, os.Stdout)
	}

	if len(c.Indexes) > 1 {
		return errors.New("select sp500 once, separately from Russell indexes")
	}

	wikipediaURL := membership.DefaultWikipediaURL
	if c.WikipediaURL != nil {
		wikipediaURL = *c.WikipediaURL
	}

	set, err := membership.FetchSP500(ctx, wikipediaURL, tickerURL, userAgent)
	if err != nil {
		return err
	}

	store := localRegister()
	if err := store.FillIndexIdentifiers(ctx, &set); err != nil {
		return fmt.Errorf("resolve Register identifiers: %w", err)
	}

	var output string
	if c.Output != nil {
		output = *c.Output
	}

	return store.ImportIndex(ctx, set, output, os.Stdout)
}

func (c *constituentsImportCLI) Run(ctx context.Context) error {
	set, err := constituents.LoadJSON(c.Snapshot)
	if err != nil {
		return err
	}

	return localRegister().ImportIndex(ctx, *set, "", os.Stdout)
}

func (c *constituentsReprocessCLI) Run(ctx context.Context) error {
	return localRegister().ReprocessIndexes(ctx, c.Index, os.Stdout)
}
