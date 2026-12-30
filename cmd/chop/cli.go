package main

import "github.com/alecthomas/kong"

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

type loggingCLI struct {
	Log *string `enum:"critical,error,warn,info,debug,trace,off" group:"diag" help:"Log level (default: info)" placeholder:"level"`
}

type ownershipDateCLI struct {
	FromDate *string `help:"First ownership filing date (CHOP_OWNERSHIP_FROM_DATE)" placeholder:"YYYY-MM-DD"`
}

type backfillCLI struct {
	historicalOptions `embed:""`
}

type historicalOptions struct {
	Noop             bool `short:"n" help:"Show the selected scope without changing queues or data"`
	ownershipDateCLI `embed:""`

	Set      string `default:"${set}"       help:"Constituent set to process"   placeholder:"name"`
	FromYear string `default:"${from_year}" help:"First filing year to include" placeholder:"year"`
	NATSURL  string `default:"${nats_url}"  help:"NATS server URL"              name:"nats-url"    placeholder:"url"`
}

type rebuildCLI struct {
	Edgar rebuildEdgarCLI `cmd:"" help:"Replay EDGAR history into existing databases"`
}

type rebuildEdgarCLI struct {
	historicalOptions `embed:""`

	Confirm bool `help:"Confirm resetting EDGAR queues and failure records"`
}

type indexCLI struct {
	Refresh indexRefreshCLI `cmd:"" default:"withargs"                              help:"Refresh local SEC indexes"`
	Import  indexImportCLI  `cmd:"" help:"Import local indexes"`
	Status  indexStatusCLI  `cmd:"" help:"Show index inventory and import coverage"`
}

type indexRefreshCLI struct {
	FromYear string `default:"${from_year}"                                       help:"First year to refresh" short:"y"`
	Latest   bool   `help:"Refresh only the latest quarter and reuse older files" short:"r"`
	Noop     bool   `help:"Show actions without writing files"                    short:"n"`
}

type indexImportCLI struct {
	CommandAddress string `default:"${command_address}"                 help:"Ingest command address" placeholder:"host:port"`
	File           string `help:"Import one quarterly TSV file"         placeholder:"path"`
	Latest         bool   `help:"Import the newest local quarterly TSV"`
	Year           int    `help:"Import all quarters for one year"      placeholder:"year"`
	FromYear       int    `help:"First year to import"                  placeholder:"year"`
	ToYear         int    `help:"Last year to import"                   placeholder:"year"`
	DryRun         bool   `name:"noop" aliases:"dry-run" short:"n" help:"Read and report without writing"`
}

type indexStatusCLI struct {
	CommandAddress string `default:"${command_address}" help:"Ingest command address" placeholder:"host:port"`
}

type selectionCLI struct {
	CIK       string   `help:"Select filings for this CIK"       placeholder:"cik"  short:"c"`
	Set       string   `help:"Select a constituent set"          placeholder:"name"`
	FormTypes []string `help:"Select this form type; repeatable" name:"form-type"   placeholder:"type" short:"f"`
	Year      string   `help:"Select filings filed in this year" placeholder:"year" short:"y"`
	FromYear  int      `help:"First filing year to include"      placeholder:"year"`
	ToYear    int      `help:"Last filing year to include"       placeholder:"year"`
}

type filingsCLI struct {
	selectionCLI `embed:""`

	AccessionsFile *string `help:"Read SEC accession numbers, one per line"              placeholder:"path"`
	AnalysisDB     string  `default:"${analysis_db}"                                     help:"SQLite analysis database" placeholder:"path"`
	Reprocess      bool    `help:"Rebuild parsed results without forcing a new download" short:"r"`
	Noop           bool    `help:"Show planned work without changing files"              short:"n"`
}

type parseCLI struct {
	selectionCLI `embed:""`

	AnalysisDB string   `default:"${analysis_db}"                                help:"SQLite analysis database" placeholder:"path"`
	Files      []string `help:"Process this local submission; repeatable"        name:"file"                     placeholder:"path"`
	Reprocess  bool     `help:"Reparse explicit files or scan cached financial filings without the master index" short:"r"`
	Noop       bool     `help:"Show processing decisions without changing files" short:"n"`
}

type coverageCLI struct {
	Noop       bool     `short:"n" help:"Count coverage without writing the report"`
	Set        string   `help:"Select a constituent set"          placeholder:"name"                        short:"s"`
	CIK        string   `help:"Select filings for this CIK"       placeholder:"cik"                         short:"c"`
	FormTypes  []string `help:"Select this form type; repeatable" name:"form-type"                          placeholder:"type" short:"f"`
	FromYear   int      `help:"First filing year to include"      placeholder:"year"`
	ToYear     int      `help:"Last filing year to include"       placeholder:"year"`
	Master     string   `default:"${master}"                      help:"Master TSV path"                    placeholder:"path" short:"m"`
	IndexesDir string   `default:"${indexes_dir}"                 help:"Quarterly indexes directory"        placeholder:"path"`
	FilingsDir string   `default:"${filings_dir}"                 help:"Downloaded filings directory"       placeholder:"path"`
	ParsedDir  string   `default:"${parsed_dir}"                  help:"Optional parser artifact directory" placeholder:"path" short:"d"`
	AnalysisDB string   `default:"${analysis_db}"                 help:"Analysis database path"             placeholder:"path"`
	Output     string   `default:"${coverage_output}"             help:"JSON report path"                   name:"out"         short:"o"`
}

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

type artifactOptions struct {
	CIK          string `help:"Filing CIK"              placeholder:"cik"                 required:""`
	Accession    string `help:"Filing accession number" placeholder:"number"              required:""`
	ArtifactsDir string `default:"${artifacts_dir}"     help:"Disposable artifact root"   placeholder:"path"`
	ParsedDir    string `default:"${parsed_dir}"        help:"Parsed filing directory"    placeholder:"path"`
	FilingsDir   string `default:"${filings_dir}"       help:"Raw filing cache directory" placeholder:"path"`
}

type artifactsCLI struct {
	List    artifactListCLI    `cmd:"" help:"List source documents"`
	Extract artifactExtractCLI `cmd:"" help:"Extract source documents"`
	Serve   artifactServeCLI   `cmd:"" help:"Serve extracted documents"`
	Clean   artifactCleanCLI   `cmd:"" help:"Clean extracted documents"`
}

type artifactListCLI struct {
	artifactOptions `embed:""`
}
type artifactCleanCLI struct {
	Noop            bool `short:"n" help:"Check the bundle without removing it"`
	artifactOptions `embed:""`

	Confirm bool `help:"Confirm removal of the extracted document bundle"`
}
type artifactExtractCLI struct {
	Noop            bool `short:"n" help:"Show matched documents without extracting them"`
	artifactOptions `embed:""`

	Types     []string `help:"Extract a document type; repeatable" name:"type"     placeholder:"type"`
	Documents []string `help:"Extract one filename; repeatable"    name:"document" placeholder:"name"`
	All       bool     `help:"Extract every document"`
}
type artifactServeCLI struct {
	artifactOptions `embed:""`

	Address string `default:"127.0.0.1:8091" help:"Viewer listen address; loopback only" placeholder:"host:port"`
}

type taxonomyOptions struct {
	Noop      bool     `short:"n" help:"Preview the report without writing files"`
	File      string   `help:"Inspect one filing-view.json or filing.json" placeholder:"path"             short:"i"`
	CIK       string   `help:"Select locally parsed filings for this CIK"  placeholder:"cik"              short:"c"`
	Set       string   `help:"Select a constituent set"                    placeholder:"name"             short:"s"`
	FormTypes []string `help:"Select this form type; repeatable"           name:"form-type"               placeholder:"type"   short:"f"`
	Year      string   `help:"Select filings filed in this year"           placeholder:"year"             short:"y"`
	FromYear  int      `help:"First filing year to include"                placeholder:"year"`
	ToYear    int      `help:"Last filing year to include"                 placeholder:"year"`
	ParsedDir string   `default:"${parsed_dir}"                            help:"Parsed filing directory" placeholder:"path"   short:"d"`
	Taxonomy  string   `help:"Use a taxonomy JSON file"                    placeholder:"path"             short:"t"`
	Format    string   `default:"text"                                     enum:"text,json"               help:"Output format"`
	Output    string   `help:"Write output to this file"                   name:"out"                     placeholder:"path"   short:"o"`
}

type taxonomyCLI struct {
	Lint     taxonomyLintCLI     `cmd:"" help:"Lint compact filing views"`
	Coverage taxonomyCoverageCLI `cmd:"" help:"Report taxonomy coverage"`
}
type taxonomyLintCLI struct {
	taxonomyOptions `embed:""`
}
type taxonomyCoverageCLI struct {
	taxonomyOptions `embed:""`
}

type infrastructureOptions struct {
	NATSURL     string `default:"${nats_url}"     help:"NATS server URL"             name:"nats-url"    placeholder:"url"`
	PollingDB   string `default:"${polling_db}"   help:"Pipeline state database"     placeholder:"path"`
	AnalysisDB  string `default:"${analysis_db}"  help:"Analysis database"           placeholder:"path"`
	OwnershipDB string `default:"${ownership_db}" help:"Ownership database"          placeholder:"path"`
	FilingsDir  string `default:"${filings_dir}"  help:"Downloaded filing directory" placeholder:"path"`
	ParsedDir   string `default:"${parsed_dir}"   help:"Parsed filing directory"     placeholder:"path"`
}

type doctorCLI struct {
	infrastructureOptions `embed:""`

	Set *string `help:"Override the constituent set for this invocation" placeholder:"name"`

	Check  doctorCheckCLI  `cmd:"" default:"withargs"                         help:"Check local dependencies"`
	Repair doctorRepairCLI `cmd:"" help:"Create missing directories and JetStream resources"`
}

type doctorCheckCLI struct {
	Master   string   `default:"${master}"                                     help:"Stitched master index" placeholder:"path"`
	Upstream []string `help:"Probe this HTTPS URL via the gateway. Repeatable" name:"upstream"              placeholder:"url"`
}

type doctorRepairCLI struct {
	DryRun bool `name:"noop" aliases:"dry-run" short:"n" help:"Show the repair plan without applying it"`
}

type setupCLI struct {
	Noop                  bool `short:"n" help:"Show setup targets without creating resources"`
	infrastructureOptions `embed:""`

	Polling   bool    `help:"Initialize only the polling database"                    xor:"setup-target"`
	Analysis  bool    `help:"Initialize only the analysis database"                   xor:"setup-target"`
	Ownership bool    `help:"Initialize only the ownership database"                  xor:"setup-target"`
	Market    bool    `help:"Initialize only the market database and batch directory" xor:"setup-target"`
	Forex     bool    `help:"Initialize only the forex database"                      xor:"setup-target"`
	Register  bool    `help:"Initialize only the securities register"                 xor:"setup-target"`
	Database  *string `help:"SQLite database path for --market or --forex"            placeholder:"path"`
	BatchDir  string  `default:"${market_batch_dir}"                                  help:"Market CSV batch directory" placeholder:"path"`
}

type statusCLI struct {
	CommandAddress string `default:"${command_address}" help:"Ingest command address" placeholder:"host:port"`
}

type failuresCLI struct {
	List  failuresListCLI  `cmd:"" default:"withargs"               help:"List unresolved failures"`
	Retry failuresRetryCLI `cmd:"" help:"Retry unresolved failures"`
}
type failuresListCLI struct {
	CommandAddress string `default:"${command_address}"       help:"Ingest command address"   placeholder:"host:port"`
	Stage          string `help:"Limit failures to one stage" placeholder:"stage"`
	Limit          int    `default:"50"                       help:"Maximum failures to show" placeholder:"count"`
}
type failuresRetryCLI struct {
	Noop           bool   `short:"n" help:"Count unresolved failures without requeuing them"`
	CommandAddress string `default:"${command_address}"      help:"Ingest command address" placeholder:"host:port"`
	Stage          string `enum:"download,process,ownership" help:"Failure stage to retry" placeholder:"stage"     required:""`
}
