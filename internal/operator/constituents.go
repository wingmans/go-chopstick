package operator

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"text/tabwriter"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/ingest/membership"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/register"
)

func ConstituentSources(out io.Writer) error {
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "INDEX\tSOURCE\tOPERATIONS\tDESTINATION")

	sources := membership.Sources()
	for _, source := range sources {
		if _, err := fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", source.Index, source.Name, source.Operations, source.Destination); err != nil {
			return err
		}
	}

	fmt.Fprintf(w, "%d indexes supported\n", len(sources))

	return w.Flush()
}

func SyncConstituents(ctx context.Context, client *http.Client, dir appdata.Dir, c membership.SyncOptions, userAgent string, out io.Writer) error {
	if err := c.Resolve(); err != nil {
		return err
	}

	tickerURL := c.TickerURL
	if tickerURL == "" {
		tickerURL = sec.DefaultCompanyTickersURL
	}

	if c.Russell() {
		return membership.SyncRussell(ctx, client, dir, c.Indexes, tickerURL, userAgent, out)
	}

	wikipediaURL := membership.DefaultWikipediaURL
	if c.WikipediaURL != nil {
		wikipediaURL = *c.WikipediaURL
	}

	store := register.At(dir.Root())

	history, err := store.IndexHistory(ctx, c.Indexes[0], "")
	if err != nil {
		return fmt.Errorf("load latest S&P 500 snapshot: %w", err)
	}

	set, err := membership.FetchSP500(ctx, client, wikipediaURL, tickerURL, userAgent, history.Snapshot)
	if err != nil {
		return err
	}

	if err := store.FillIndexIdentifiers(ctx, &set); err != nil {
		return fmt.Errorf("resolve Register identifiers: %w", err)
	}

	var output string
	if c.Output != nil {
		output = *c.Output
	}

	return store.ImportIndex(ctx, set, output, out)
}
