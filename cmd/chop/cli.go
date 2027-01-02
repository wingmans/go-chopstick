package main

import (
	"errors"

	"github.com/alecthomas/kong"
)

type cli struct {
	loggingCLI `embed:""`

	Version kong.VersionFlag `group:"diag" help:"Print version"                                        short:"v"`
	Verbose bool             `group:"diag" help:"Enable worker debug logs or detailed command reports"`

	Backfill  backfillCLI  `cmd:"" group:"data" help:"Run a finite historical pipeline"`
	Filings   filingsCLI   `cmd:"" group:"data" help:"Download and process filings"`
	Parse     parseCLI     `cmd:"" group:"data" help:"Parse local submissions"`
	Coverage  coverageCLI  `cmd:"" group:"data" help:"Report local filing coverage"`
	Index     indexCLI     `cmd:"" group:"data" help:"Manage SEC indexes"`
	Ownership ownershipCLI `cmd:"" group:"data" help:"Import and inspect ownership filings"`
	Artifacts artifactsCLI `cmd:"" group:"data" help:"Inspect filing artifacts"`
	Taxonomy  taxonomyCLI  `cmd:"" group:"data" help:"Inspect taxonomy coverage"`

	Prices       pricesCLI       `cmd:"" group:"market" help:"Manage Yahoo market prices"`
	Constituents constituentsCLI `cmd:"" group:"market" help:"List sources and manage index constituents"`
	Register     registerCLI     `cmd:"" group:"market" help:"Manage the securities register"`
	Forex        forexCLI        `cmd:"" group:"market" help:"Manage ECB exchange rates"`

	Doctor   doctorCLI   `cmd:"" group:"operations" help:"Validate local dependencies"`
	Ingest   ingestCLI   `cmd:"" group:"operations" help:"Run acquisition or inspect local coverage"`
	Process  processCLI  `cmd:"" group:"operations" help:"Process retained filings"`
	Setup    setupCLI    `cmd:"" group:"operations" help:"Initialize application infrastructure"`
	Status   statusCLI   `cmd:"" group:"operations" help:"Show live application status"`
	Rebuild  rebuildCLI  `cmd:"" group:"operations" help:"Replay historical data"`
	Failures failuresCLI `cmd:"" group:"operations" help:"Inspect and retry failures"`
}

func (*cli) Validate(ctx *kong.Context) error {
	var sets int

	for _, arg := range ctx.Path {
		if arg.Flag != nil && arg.Flag.Name == "set" && !arg.Flag.IsCumulative() {
			sets++
		}
	}

	if sets > 1 {
		return errors.New("--set can only be used once with this command")
	}

	return nil
}

type loggingCLI struct {
	Log *string `enum:"critical,error,warn,info,debug,trace,off" group:"diag" help:"Log level (default: info)" placeholder:"level"`
}

type ownershipDateCLI struct {
	FromDate *string `help:"First ownership filing date (CHOP_OWNERSHIP_FROM_DATE)" placeholder:"YYYY-MM-DD"`
}

type infrastructureOptions struct {
	NATSURL     string `default:"${nats_url}"     help:"NATS server URL"             name:"nats-url"    placeholder:"url"`
	PollingDB   string `default:"${polling_db}"   help:"Pipeline state database"     placeholder:"path"`
	AnalysisDB  string `default:"${analysis_db}"  help:"Analysis database"           placeholder:"path"`
	OwnershipDB string `default:"${ownership_db}" help:"Ownership database"          placeholder:"path"`
	FilingsDir  string `default:"${filings_dir}"  help:"Downloaded filing directory" placeholder:"path"`
	ParsedDir   string `default:"${parsed_dir}"   help:"Parsed filing directory"     placeholder:"path"`
}
