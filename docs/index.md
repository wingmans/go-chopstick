# Chopstick

The repository builds two executables, `chop` and `chop-web`. The CLI
runs operator commands and starts either worker as a foreground process.

- `chop ingest run` discovers and downloads filings and handles live commands.
- `chop process run` builds financial and ownership views from retained files.
- `chop-web` serves local views and filing artifacts over HTTP.

Future options for accelerating large index scans are recorded in the
[master index performance note](master-index-performance.md).
All external HTTP requests use the mandatory local
[outbound gateway](outbound-gateway.md).
Package ownership and dependency direction are described in the
[architecture guide](architecture.md). The `chop forex` commands are
documented in the [ECB ingest guide](ecb-ingest.md).
See the [database conventions](../engineering/database-conventions.md)
for key names, missing values, and numeric units.

NATS remains a separate local service and carries durable filing events. Live
control requests go to the ingest worker over local TCP.
NATS disconnects and reconnects are logged. Outbox publication uses a bounded
acknowledgement wait; a timeout fails the current stage and leaves unpublished
rows pending for the next run.

## Guides

- [CLI commands and parameters](cli-reference.md)
- [Development, reset and replay](development.md) and
  [Templ diagnostics](templ-vscode.md)
- [EDGAR ingestion, parsing and validation](edgar/index.md)
- [Ownership](ownership-scope.md) and [News](news.md)
- [Register and stock indexes](register.md) and [Calendar](calendar.md)
- [Market data](market-inspection.md) and [exchange rates](ecb-ingest.md)
- [Remaining work](../TODO.md)

## Configuration

Both executables read an optional `.env` in the working directory.
See the [CLI specification][settings] for settings precedence and
[gateway setup](outbound-gateway.md) for credential configuration.

[settings]: ../engineering/cli-rules.md#5-settings-and-defaults

Use [`.env.example`](../.env.example) as a starting point for local settings.

For a custom root, export `CHOP_DATA_DIR` before using Make or development
scripts. Those scripts read the shell environment and default to `data/`.
Check the target directory with `bash reset-dev.sh --noop` before a reset.

### Retired environment variables

Both executables and the development scripts ignore retired names.
When upgrading, replace them in your shell, service definitions and local
`.env`, then restart the workers and viewer. If only a retired name is set,
the application silently uses the next available source or compiled default.

| Current name | Retired names (ignored) |
| --- | --- |
| `CHOP_DATA_DIR` | `CHOPSTICK_DATA_DIR` |
| `CHOP_LOG_LEVEL` | `LOG_LEVEL`, `LOGLEVEL` |
| `CHOP_NATS_URL` | `EDGAR_NATS_URL` |
| `CHOP_INGEST_COMMAND_ADDRESS` | `CHOP_COMMAND_ADDRESS` |
| `CHOP_WEB_ADDRESS` | `EDGAR_HTTP_ADDRESS`, `EDGAR_FILINGS_ADDRESS`, `EDGAR_NEWS_ADDRESS` |
| `CHOP_EDGAR_SET` | `EDGAR_SET` |
| `CHOP_EDGAR_FROM_YEAR` | `EDGAR_FROM_YEAR` |
| `CHOP_EDGAR_FORM_TYPES` | `EDGAR_FORM_TYPES` |
| `CHOP_SEC_USER_AGENT` | `EDGAR_USER_AGENT` |
| `CHOP_SEC_BASE_URL` | `EDGAR_BASE_URL` |
| `CHOP_FOREX_CURRENCY` | `ECB_CURRENCY` |
| `CHOP_FOREX_CURRENCY_DENOM` | `ECB_CURRENCY_DENOM` |
| `CHOP_FOREX_START_PERIOD` | `ECB_START_PERIOD` |
| `CHOP_FOREX_END_PERIOD` | `ECB_END_PERIOD` |
| `CHOP_FOREX_OUTPUT` | `ECB_OUTPUT` |

## Development

Follow the [checkout instructions](../README.md#development) to install
tools and the pilot set before provisioning local dependencies.

```bash
make setup
```

Start each service in its own terminal:

```bash
./bin/chop ingest run
./bin/chop process run
./bin/chop-web
```

When upgrading, run `make build` and update launch scripts. Replace
`chop-ingest` and `chop-process` with the worker commands above. Replace
the old `constituents` executable with `chop constituents` and include
the operation, for example `chop constituents sync`. Existing worker log
and lock filenames stay the same.

Use `chop status` to query a running ingest worker. Use `chop ingest status`
to inspect local coverage while the worker is stopped.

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
NATS, run `./bin/chop setup` against the configured server.

To initialize one database without NATS, run `chop setup` with one of
`--polling`, `--analysis`, `--ownership`, `--market`, `--forex`, or
`--register`. Use `--polling-db`, `--analysis-db`, or `--ownership-db` to
set a custom path for the corresponding EDGAR database.

Ingest and processing open their SQLite stores at startup and require
JetStream. Web opens the analysis, ownership, and polling stores at startup.
When a startup database is missing, the service prints its setup command and
exits. Web opens the Market, Forex, and Register databases when a request
needs them. `./bin/chop doctor` reports infrastructure and gateway health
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
index reconciliation queues historical ownership filings only when
`--from-date` or `CHOP_OWNERSHIP_FROM_DATE` supplies a start date.
Atom and scheduled reconciliation continue downloading new filings.
Run `chop ownership resume` to drain the history queue in another terminal.
Use `chop ownership status --verbose` to check local coverage. News also
discovers IPO and spin-off candidates across issuers for on-demand download.
See [ownership scope](ownership-scope.md) and [News](news.md).

Use another terminal for application commands:

```bash
go run ./cmd/chop doctor
go run ./cmd/chop status
go run ./cmd/chop failures list
go run ./cmd/chop failures retry --stage download
go run ./cmd/chop failures retry --stage ownership
```

Backfill and rebuild drain the pipeline queues directly. Stop both workers
before either command. `chop-web` can keep serving
committed data during backfill.

```bash
go run ./cmd/chop backfill
go run ./cmd/chop rebuild edgar --confirm
```

Backfill reports each sequential stage, elapsed time, quarterly-index progress,
master-index discovery counts, and consumer backlog. It drains the shared
download queue and ownership history, then processes both filing families.

Rebuild preserves the polling catalog, downloaded filings, quarterly indexes,
index ZIP files, constituent sets, ownership data, and market data. It clears
the EDGAR work queue and failure records, removes filing-analysis state, and
replays discovery for the configured historical scope. Keep NATS running.
Stop `chop-web` before rebuild replaces `analysis.db`. Start it again when
rebuild logs `starting backfill`.

Atom and quarterly-index ingestion are application operations. The continuous
Atom poller belongs to `chop ingest run`. Submit a quarterly-index import to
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

Year selectors bound source history. `CHOP_EDGAR_SET` and
`CHOP_EDGAR_FORM_TYPES` control downstream selection. Changing the set
does not require downloading the source indexes again.

Use `Ctrl-C` to stop each foreground service.

## Securities register

Use [Register](register.md) to sync filer profiles and SIC codes, replay
retained inputs, and browse dated S&P 500 and Nasdaq-100 membership.
[Calendar](calendar.md) covers filing acquisition, event evidence, and
historical cutoffs. [News](news.md) explains how to review a filing
candidate before treating it as a dated event.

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
latest five stored observations. Choose a pair under **Currency** and
select **Forex** to plot daily ECB rates from `forex.db`. **Clear** opens
`/charts` with no search, selection, or chart settings.

Enter a ticker in **Compare** to plot it alongside the selected stock.
Any benchmark with daily prices in `market.db` can be used by ticker. Both
series start at 100 on the first shared trading date in the selected
range. Hover to see each return since that date. Choose **Adjusted close**
to use adjusted prices for both series. **Close**, **Adjusted close**, and
**Candles** all show the first stock's trading volume on shared dates.
**Candles** shows the first stock's candles alongside the second ticker's
dashed closing-price line. Hover to see the first stock's original prices.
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
`internal/ingest/daemon` over local TCP. The ingest worker listens at
`127.0.0.1:8084` by default. Override the address with
`CHOP_INGEST_COMMAND_ADDRESS` or `--command-address`.

NATS remains separate and carries pipeline events. It is not the CLI command
transport.

`doctor` performs direct dependency checks so it remains useful when NATS or
`chop ingest run` is unavailable. Backfill and rebuild use the databases and
JetStream directly. Index import uses the local command transport and
ingest-owned storage paths. Index status uses the same transport and does
not inspect daemon storage from the CLI process.

JetStream carries selected filings to the downloader and acquisition
outcomes to processing. Processing reads raw filings from disk and builds
the SQLite views served by web. News requests downloads through the
local ingest command endpoint.

Make targets cover source-code lifecycle operations and the local NATS and
outbound-gateway infrastructure. Application administration and data
workflows belong to the executables rather than Make.
