package main

import (
	"context"
	"net/http"
	"os"
	"time"

	"wingmans/chopstick/internal/operator"
)

type ownershipCLI struct {
	Quality  ownershipQualityCLI  `cmd:"" help:"Review local 13F disclosures and supporting evidence"`
	Holders  ownershipHoldersCLI  `cmd:"" help:"Rank institutional holders by issuer and reporting quarter"`
	Backfill ownershipBackfillCLI `cmd:"" default:"withargs"                                                help:"Import historical ownership filings"`
	Replay   ownershipReplayCLI   `cmd:"" help:"Process cached ownership filings offline across all dates"`
	Resume   ownershipResumeCLI   `cmd:"" help:"Drain queued ownership downloads and exit"`
	Status   ownershipStatusCLI   `cmd:"" help:"Show ownership status"`
}

type ownershipPathsCLI struct {
	Database string `default:"${ownership_db}" help:"Ownership SQLite database"  placeholder:"path"`
	CacheDir string `default:"${filings_dir}"  help:"Raw filing cache directory" placeholder:"path"`
}

type ownershipBackfillCLI struct {
	ownershipPathsCLI `embed:""`

	FromDate  *string  `help:"First ownership filing date (CHOP_OWNERSHIP_FROM_DATE)" placeholder:"YYYY-MM-DD"     xor:"ownership-start"`
	CIK       *string  `help:"Limit to one master-index CIK"                          placeholder:"cik"`
	Master    string   `default:"${master}"                                           help:"Local master.tsv path" placeholder:"path"`
	FormTypes []string `help:"Select a form type; repeatable"                         name:"form-type"             placeholder:"type"    short:"f"`
	FromYear  *int     `help:"First filing year (default 2022 without a date)"        placeholder:"year"           xor:"ownership-start"`
	ToYear    int      `help:"Last filing year; default is present"                   placeholder:"year"`
	Reprocess bool     `help:"Reparse already terminal accessions"                    short:"r"`
	Noop      bool     `help:"Count selected accessions without writing"              short:"n"`
}

type ownershipReplayCLI struct {
	Noop              bool `short:"n" help:"Count cached ownership filings without importing them"`
	ownershipPathsCLI `embed:""`
}

type ownershipStatusCLI struct {
	ownershipDateCLI `embed:""`

	Database string `default:"${ownership_db}" help:"Ownership SQLite database" placeholder:"path"`
}

func (c *ownershipBackfillCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	var from time.Time

	year := 2022

	if c.FromYear != nil {
		year = *c.FromYear
	} else {
		date, err := runtime.ownershipFrom(c.FromDate)
		if err != nil {
			return err
		}

		if !date.IsZero() {
			from, year = date, date.Year()
		}
	}

	var client *http.Client

	if !c.Noop {
		var err error

		client, err = runtime.secClient()
		if err != nil {
			return err
		}
		defer client.CloseIdleConnections()
	}

	return operator.Ownership(ctx, client, os.Stdout,
		operator.OwnershipConfig{
			Operation: "backfill", MasterPath: c.Master, CIK: c.CIK,
			DatabasePath: c.Database, CacheDir: c.CacheDir,
			UserAgent: runtime.UserAgent,
			BaseURL:   runtime.BaseURL,
			FormTypes: c.FormTypes, FromYear: year, FromDate: from,
			ToYear: c.ToYear, Reprocess: c.Reprocess, Noop: c.Noop,
		})
}

func (c *ownershipReplayCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	return operator.ReplayOwnership(ctx, os.Stdout, runtime.Logger, c.Database, c.CacheDir, c.Noop)
}

func (c *ownershipStatusCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	from, err := runtime.ownershipFrom(c.FromDate)
	if err != nil {
		return err
	}

	cfg := operator.OwnershipConfig{
		Operation: "status", DatabasePath: c.Database, FromDate: from, Verbose: runtime.Verbose,
		MasterPath: runtime.DataDir.Path("cache", "indexes", "master.tsv"),
		CacheDir:   runtime.DataDir.Path("cache", "filings"),
	}

	return operator.Ownership(ctx, nil, os.Stdout, cfg)
}
