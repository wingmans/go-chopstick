# Chopstick

The repository builds three independently started EDGAR services and an
operator CLI:

- `chop-ingest` discovers, selects, and downloads filings.
- `chop-process` consumes filing and selection events and builds SQLite views.
- `chop-web` serves those views and local filing artifacts.
- `chop` runs operator commands and one-shot data workflows.

Future options for accelerating large index scans are recorded in the
[master index performance note](master-index-performance.md).
All external HTTP requests use the mandatory local
[outbound gateway](outbound-gateway.md).
Package ownership and dependency direction are described in the
[architecture guide](architecture.md). The `chop forex` commands are
documented in the [ECB ingest guide](ecb-ingest.md).

NATS remains a separate local service and carries durable filing events. Live
control requests use the local TCP transport between `chop` and `chop-ingest`.
NATS disconnects and reconnects are logged. Outbox publication uses a bounded
acknowledgement wait; a timeout fails the current stage and leaves unpublished
rows pending for the next run.

## Development

Provision the local dependencies:

```bash
make setup
```

Start each service in its own terminal:

```bash
./bin/chop-ingest
./bin/chop-process
./bin/chop-web
```

For web development, install Air and run `make serve-dev` in place of
`./bin/chop-web`. Air regenerates Templ output and restarts the site when
Go, template, or asset files change. Open `http://127.0.0.1:8083/` with the
default web settings.

Use `make nats-status`, `make nats-stop`, and `make nats-reset` to inspect or
manage the project-local development instance. Reset requires NATS to be
stopped.

`make setup` starts local NATS, runs `./bin/chop setup` to create all
application databases and JetStream resources, and tries to start the
outbound gateway. Repeat setup after a local reset. With externally managed
NATS, run `./bin/chop setup` against the configured server. Use
`chop setup --market`, `--forex`, or `--register` for local-only setup.

Ingest and processing require JetStream and the provisioned SQLite stores.
Web requires the analysis, ownership, news, market, forex, and Register
databases. If a required database is missing or uninitialized, the service
exits and prints the setup command. Run that command, then restart the
service. `./bin/chop doctor` reports infrastructure and gateway health
separately.

For an existing installation, preview the repair before applying it.

```bash
./bin/chop doctor repair --dry-run
./bin/chop doctor repair
```

Both forms show infrastructure actions separately from settings. An optional
`--set` overrides the constituent set for the invocation. Repair creates
missing databases, directories, and JetStream resources. It reports
incompatible resources for manual action and preserves existing events and
consumer progress.

The default automatic financial scope is `10-K`, `10-K/A`, `10-Q`,
`10-Q/A`, `8-K`, and `8-K/A` for the configured constituent set. Startup
index reconciliation includes Form 4/4A and structured `SCHEDULE 13D/G`
for that set. Live ownership acquisition retains its existing recognized
form rules. `S-1` and `S-1/A` are available through on-demand download.

Use another terminal for application commands:

```bash
go run ./cmd/chop doctor
go run ./cmd/chop status
go run ./cmd/chop failures list
go run ./cmd/chop failures retry --stage download
go run ./cmd/chop failures retry --stage ownership
```

Historical backfill and rebuild acquire exclusive access to the data root.
Stop the live services before running either command:

```bash
go run ./cmd/chop backfill
go run ./cmd/chop rebuild edgar --confirm
```

Backfill reports each sequential stage, elapsed time, quarterly-index progress,
master-index discovery counts, and consumer backlog. It drains the shared
download queue once, then processes the financial and ownership queues.

Rebuild preserves the polling catalog, downloaded filings, quarterly indexes,
index ZIP files, constituent sets, ownership data, and market data. It clears
the EDGAR work queue and failure records, removes filing-analysis state, and
replays discovery for the configured historical scope. Keep NATS running and
stop the live services for the rebuild.

Atom and quarterly-index ingestion are application operations. The continuous
Atom poller belongs to `chop-ingest`. Submit a quarterly-index import to
ingest through the control CLI:

```bash
go run ./cmd/chop index import --latest --dry-run
go run ./cmd/chop index import --year 2025
go run ./cmd/chop index status
```

The command returns after ingest accepts the import. Use `chop status`
to inspect the active import and pipeline backlog. `--latest` selects the
latest local quarterly file; it does not fetch from SEC.

`chop index status` is the operator view of index storage. It reports the
quarterly cache and master paths, locally available quarters, gaps, master
freshness, durably imported quarters, the last committed import, and an active
import. Inspecting files directly is a troubleshooting technique, not the
normal management interface.

Use `chop ingest status` to check how many raw filings are present or missing
for the current quarter, configured set, and automatic forms. Add `--verbose`
for details and choose `--filings missing`, `--filings downloaded`, or
`--filings all` to list individual filings. Use `--set sp500` to select that
set for both EDGAR and Yahoo prices. Check the latest indexed filing date
before interpreting a zero missing count.

The full local master contains every quarterly TSV currently present in the
local cache. It does not require the complete SEC history. A development
instance can deliberately retain only three or four years:

```bash
go run ./cmd/chop index refresh --from-year 2023
go run ./cmd/chop index import --from-year 2023 --to-year 2026
```

Year selectors bound source history. `EDGAR_SET` and `EDGAR_FORM_TYPES` remain
downstream selection policy, so changing a constituent set does not require
downloading the source indexes again.

Use `Ctrl-C` to stop each foreground service.

## Securities register

`chop setup` provisions the register. To set up only the register and import
the reviewed pilot without running the other services:

```sh
./bin/chop setup --register
./bin/chop register import golden/register.json
./bin/chop register report
./bin/chop register lookup --cik 1652044 --as-of 2026-12-04
```

Running `chop setup --register` upgrades an existing register in place. With
the outbound gateway running, synchronize SEC filer profiles and SIC titles.

```sh
./bin/chop register status
./bin/chop register sync
./bin/chop register sync --source sic-codes
./bin/chop register export --sic 7370 --output csv > sic-7370.csv
```

`register sync` imports retained SEC files before checking for today's files
under `register/raw/sec`. It stores one submissions ZIP and one SIC HTML file
per UTC date. `register reprocess` reads retained files offline, including
curated JSON imports. Use `--source` with `status`, `sync`, or `reprocess` to
select just `submissions` or `sic-codes`.

`register export` accepts a company name or identifier, `--sic`, and
`--as-of`. Set CIK and SIC columns to Text when importing into Excel to keep
leading zeros.

Use **Register** in the `chop-web` sidebar for the same lookups.
`register import <file>` accepts reviewed version 1 JSON and retains it in
`register/raw`. A `closures` entry names a listing or association by ID and
supplies an exclusive `to` date and a source. Setup preserves existing batch
IDs and moves legacy curated batches into the flat archive.


## Charts

In `chop-web`, select **Charts** in the sidebar. Choose a stock or currency
pair to populate the chart. Search the local `market.db` by ticker or
company name, then select a range and choose **Close**, **Adjusted close**,
or **Candles**. Candles shows available OHLCV
and draws volume below the price plot. Sessions with open and close prices
but missing highs or lows use a left tick for the open and a right tick for
the close. Hover over a dividend or split marker for its details. The header
shows the latest stored close and its
change from the previous observation. The **5D** range shows the
latest five stored observations. Use the currency selector to plot daily
ECB rates from `forex.db`.

Enter a ticker in **Compare** to plot it alongside the selected stock.
Any benchmark with daily prices in `market.db` can be used by ticker. Both
series start at 100 on the first shared trading date in the selected
range. Hover to see each return since that date. Choose **Adjusted close**
to use adjusted prices for both series. Comparisons use lines.
**Clear comparison** returns to one series and restores **Candles** if
that was the prior view.

Click **Apply** under **Moving averages** to plot the prefilled 20-, 50-,
and 200-session averages. You can enter up to four comma-separated
periods. Periods count stored trading sessions. The chart uses earlier
closes when available and displays a value once the full period is
available. **Adjusted close** uses adjusted prices for the averages.
When comparing, the primary stock's averages use the same baseline as
its indexed price line. **Hide averages** and **Show averages** keep
the periods while toggling the lines. Changing the range or reloading
the page keeps the selected averages. Apply an empty field to clear them.

Use **+** and **−** to zoom within the selected range, then drag the plot
sideways to pan. Hold Alt (Option on Mac) while scrolling over the plot to
zoom around the pointer. With the plot focused, use the arrow keys to pan,
**+** or **−** to zoom, and **Home** to reset. **Reset view** fits the full
selected range. After zooming or panning, the readout returns to the latest
visible bar when you move the pointer away.

The plot uses half the height available below the chart controls and
keeps its zoom and pan when the window changes size. On short screens the
page scrolls so the plot stays readable.

See the [market data guide](market-inspection.md) for setup and sync.
The reusable control in `internal/web/components/chart` accepts ordered OHLCV
bars, daily prices, daily rates, or a pair of aligned series for comparison. It
renders the time-range picker from the ranges and URLs supplied by the host
page. Each `<price-chart>` element initializes when added to the page and
cleans up when removed.

Set `--price-chart-primary`, `--price-chart-reference`, or
`--price-chart-height` on an ancestor in the host stylesheet to theme the
chart. The artifact viewer has its own stylesheet and uses
`--viewer-text`, `--viewer-surface`, and `--viewer-accent` for theming.

Run the chart interaction test with Chrome or Chromium installed locally:

```bash
CHOP_CHART_BROWSER=1 go test ./internal/web/components/chart -run TestChartInBrowser
```

## Boundaries

The control CLI does not mutate a running application's SQLite files. Live
status and failure operations use the command contract in
`internal/ingest/daemon` over local TCP and are handled by `chop-ingest`. The
default command address is `127.0.0.1:8084` and can be changed with
`CHOP_COMMAND_ADDRESS` or `--command-address`.

NATS remains separate and carries pipeline events. It is not the CLI command
transport.

`doctor` performs direct dependency checks so it remains useful when NATS or
`chop-ingest` is unavailable. Backfill and rebuild remain offline operations and
require the application lock instead of contacting ingest. Index import uses
the local command transport and ingest-owned storage paths. Index status uses
the same transport and does not inspect daemon storage from the CLI process.

JetStream retains selection decisions and acquisition outcomes for
processing. Processing reads raw filings from disk and builds the SQLite
views served by web. The news download action uses the local ingest command
endpoint.

Make targets cover source-code lifecycle operations and the local NATS and
outbound-gateway infrastructure. Application administration and data
workflows belong to the executables rather than Make.
