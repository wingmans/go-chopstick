// Package main acquires and replays dated index constituent snapshots.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"wingmans/chopstick/internal/constituents"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/ingest/membership"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/register"
)

const (
	defaultWikipediaURL = membership.DefaultWikipediaURL
	defaultTickerURL    = sec.DefaultCompanyTickersURL
	userAgent           = "wingman paul@wingmen.io"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}

		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	ctx := context.Background()
	store := register.At(appdata.Root())

	if len(args) > 0 {
		switch args[0] {
		case "sync":
			args = args[1:]
		case "import":
			if len(args) != 2 {
				return errors.New("usage: constituents import <snapshot.json>")
			}

			set, err := constituents.LoadJSON(args[1])
			if err != nil {
				return err
			}

			return store.ImportIndex(ctx, *set, "", os.Stdout)
		case "reprocess":
			flags := flag.NewFlagSet("constituents reprocess", flag.ContinueOnError)

			index := flags.String("index", "", "index to replay (sp500 or nasdaq100)")
			if err := flags.Parse(args[1:]); err != nil {
				return err
			}

			if flags.NArg() != 0 {
				return errors.New("usage: constituents reprocess [--index sp500|nasdaq100]")
			}

			return store.ReprocessIndexes(ctx, *index, os.Stdout)
		}
	}

	return syncSP500(ctx, store, args)
}

func syncSP500(ctx context.Context, store register.Register, args []string) error {
	var output, wikipediaURL, tickerURL string

	defaultOutput := defaultConstituentOutput()

	flags := flag.NewFlagSet("constituents", flag.ContinueOnError)
	flags.SetOutput(os.Stdout)
	flags.Usage = func() {
		fmt.Fprintln(os.Stdout, "Usage: constituents [sync] [options]")
		fmt.Fprintln(os.Stdout, "       constituents import <snapshot.json>")
		fmt.Fprintln(os.Stdout, "       constituents reprocess [--index sp500|nasdaq100]")
		fmt.Fprintln(os.Stdout)
		fmt.Fprintln(os.Stdout, "Fetch S&P 500, or import and replay dated snapshots into Register.")
		fmt.Fprintln(os.Stdout)
		fmt.Fprintln(os.Stdout, "Options:")
		fmt.Fprintln(os.Stdout, "  -o, --output <path>       Output JSON path.")
		fmt.Fprintf(os.Stdout, "                             Default: %s.\n", defaultOutput)
		fmt.Fprintln(os.Stdout, "  -w, --wikipedia-url <url> Current Wikipedia constituent page.")
		fmt.Fprintln(os.Stdout, "  -t, --ticker-url <url>    SEC ticker/CIK JSON URL.")
	}
	flags.StringVar(&output, "o", defaultOutput, "output JSON path")
	flags.StringVar(&output, "output", defaultOutput, "output JSON path")
	flags.StringVar(&wikipediaURL, "w", defaultWikipediaURL, "current Wikipedia constituent page")
	flags.StringVar(&wikipediaURL, "wikipedia-url", defaultWikipediaURL, "current Wikipedia constituent page")
	flags.StringVar(&tickerURL, "t", defaultTickerURL, "SEC ticker/CIK JSON URL")
	flags.StringVar(&tickerURL, "ticker-url", defaultTickerURL, "SEC ticker/CIK JSON URL")

	if err := flags.Parse(args); err != nil {
		return err
	}

	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected argument %q; see constituents --help", flags.Arg(0))
	}

	set, err := membership.FetchSP500(ctx, wikipediaURL, tickerURL, userAgent)
	if err != nil {
		return err
	}

	if err := store.FillIndexIdentifiers(ctx, &set); err != nil {
		return fmt.Errorf("resolve Register identifiers: %w", err)
	}

	return store.ImportIndex(ctx, set, output, os.Stdout)
}

func defaultConstituentOutput() string {
	return appdata.Path("sets", "sp500.json")
}
