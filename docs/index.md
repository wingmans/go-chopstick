# Chopstick

The repository builds two executables, `chop` and `chop-web`. The CLI
runs operator commands and starts either worker as a foreground process.

- `chop ingest run` discovers and downloads filings and handles live commands.
- `chop process run` builds financial and ownership views from retained files.
- `chop-web` serves local views and filing artifacts over HTTP.

Future options for accelerating large index scans are recorded in the
[master index performance note][master-index-performance].
All external HTTP requests use the mandatory local
[outbound gateway](outbound-gateway.md).
Package ownership and dependency direction are described in the
[architecture guide][architecture]. The `chop forex` commands are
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
- [Quick start](cheat-sheet.md) and [local setup][local]
- [EDGAR ingestion, parsing and validation](edgar/index.md)
- [Ownership](ownership-scope.md), [portfolios](ownership-portfolios.md),
  [corporate actions](ownership-corporate-actions.md) and [News](news.md)
- [Russell holdings](russel.md) and [gateway policy](outbound-gateway.md)
- [Register and stock indexes](register.md) and [Calendar](calendar.md)
- [Market data](market-inspection.md) and [exchange rates](ecb-ingest.md)
- [Remaining work](../TODO.md)

## Configuration

Both executables read an optional `.env` in the working directory.
See the [CLI specification][settings] for settings precedence and
[gateway setup](outbound-gateway.md) for credential configuration.

[settings]: ../engineering/cli-rules.md#5-settings-and-defaults

Use [`.env.example`](../.env.example) as a starting point for local settings.

Set `CHOP_DATA_DIR` in the shell to use a custom root consistently
across commands and development scripts.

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

## Services and prerequisites

Before starting workers, install the [pilot set and dependencies][local].
Run `chop setup` against the configured NATS server. Start the ingest
worker, processing worker and web application separately. Each runs in
the foreground. The default web address is `http://127.0.0.1:8083/`.

[local]: ../engineering/development.md#local-services

To initialize one database without NATS, run `chop setup` with one of
`--polling`, `--analysis`, `--ownership`, `--market`, `--forex`, or
`--register`. Use `--polling-db`, `--analysis-db`, or `--ownership-db` to
set a custom path for the corresponding EDGAR database.

Ingest requires polling and ownership. Processing and web also require
analysis. If a required database is missing, the service exits with status 1
and prints the missing path and the `chop setup` command to run. Both
workers require JetStream. Web opens the Market, Forex, and Register
databases when a request needs them. `./bin/chop doctor check` reports
infrastructure and gateway health separately.

The ingest worker needs the `edgar-requested-v1` JetStream consumer for
[News downloads](news.md). On an existing installation, use the updated
binary to preview and apply the repair before starting ingest.

```bash
./bin/chop doctor repair --noop
./bin/chop doctor repair
```

Both forms show infrastructure actions separately from settings. An optional
`--set` overrides the constituent set for the invocation. Repair creates
only missing directories and JetStream resources. It preserves existing
events and consumer progress. Missing databases block repair. Run the
reported `chop setup` command for each missing database before retrying.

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
./bin/chop doctor check
./bin/chop status
./bin/chop failures list
./bin/chop failures retry --stage download --noop
./bin/chop failures retry --stage ownership --noop
```

Omit `--noop` to retry **all unresolved failures in the chosen stage**.
The list limit and the 500-item preview cap only affect what you see.
Use `ownership resume` to drain pending historical downloads. If a
download failed, it belongs to the `download` stage.

Backfill and rebuild drain the pipeline queues directly. Stop both workers
before either command. Keep NATS running. `chop-web` can continue serving
committed data.

```bash
./bin/chop backfill
./bin/chop rebuild edgar --confirm
```

Backfill reports each sequential stage, elapsed time, quarterly-index progress,
master-index discovery counts, and consumer backlog. It drains News and
automatic downloads, then ownership history, then processes both filing
families.

Rebuild requires existing polling, analysis, and ownership databases. It
checks them before clearing the EDGAR work queue and failure records.
It replays discovery and refreshes financial results in place for the
selected history. It reuses retained files and can fetch missing inputs
from the SEC. It never deletes or creates a database.

Atom and quarterly-index ingestion are application operations. The continuous
Atom poller belongs to `chop ingest run`. Submit a quarterly-index import to
ingest through the control CLI:

```bash
./bin/chop index import --latest --noop
./bin/chop index import --year 2025
./bin/chop index status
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
./bin/chop index refresh --from-year 2023
./bin/chop index import --from-year 2023 --to-year 2026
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
## Boundaries

Live status and failure operations use local TCP. The ingest worker
listens at
`127.0.0.1:8084` by default. Override the address with
`CHOP_INGEST_COMMAND_ADDRESS` or `--command-address`.

NATS remains separate and carries pipeline events. It is not the CLI command
transport.

`doctor` performs direct dependency checks so it remains useful when NATS or
`chop ingest run` is unavailable. Backfill and rebuild use the databases and
JetStream directly. Index import uses the local command transport and
ingest-owned storage paths. Index status uses the same transport to query
the ingest service without opening its storage from the CLI.

JetStream carries selected filings to the downloader and acquisition
outcomes to processing. Processing reads raw filings from disk and builds
the SQLite views served by web. News requests downloads through the
local ingest command endpoint.

[master-index-performance]: ../engineering/audits/master-index-performance.md
[architecture]: ../engineering/architecture.md
