// Package main builds current constituent-set of sp500 companies defined in wikipedia page
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"

	"wingman.com/chopstick/internal/edgar/sec"
	"wingman.com/chopstick/internal/ingest/constituents"
	"wingman.com/chopstick/internal/platform/appdata"
)

const (
	defaultWikipediaURL = constituents.DefaultWikipediaURL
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
	var output, wikipediaURL, tickerURL string

	defaultOutput := defaultConstituentOutput()

	flags := flag.NewFlagSet("constituents", flag.ContinueOnError)
	flags.SetOutput(os.Stdout)
	flags.Usage = func() {
		fmt.Fprintln(os.Stdout, "Usage: constituents [options]")
		fmt.Fprintln(os.Stdout)
		fmt.Fprintln(os.Stdout, "Build a current constituent-set JSON snapshot.")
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

	count, err := constituents.WriteSP500(context.Background(), output, wikipediaURL, tickerURL, userAgent)
	if err != nil {
		return err
	}

	fmt.Printf("wrote %d current constituents to %s\n", count, output)

	return nil
}

func defaultConstituentOutput() string {
	return appdata.Path("sets", "sp500.json")
}
