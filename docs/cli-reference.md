# Chopstick command reference

Commands are sorted by full path and flags by long name. **Bold** means
required. Parentheses show alternate spellings. An ellipsis means the flag
can be repeated. Dates use `YYYY-MM-DD`.

Append `--help` to any command for details, for example
`chop prices sync --help`. See [settings precedence][settings] for how flags
and environment variables override defaults.

[settings]: ../engineering/cli-rules.md#5-settings-and-defaults

## Shared flags and default commands

| Invocation | Available flags or default action |
| --- | --- |
| `chop` (all commands) | `--help (-h)` `--log=level` `--verbose` `--version (-v)` |
| `chop doctor` | `chop doctor check` |
| `chop failures` | `chop failures list` |
| `chop index` | `chop index refresh` |
| `chop ownership` | `chop ownership backfill` |

Use `--help` to inspect a group. Bare `index` and `ownership` can download
and write data. Bare `chop`, `chop forex` and `chop constituents` show
help. The remaining groups require a subcommand.

The four defaults above apply with no flags or only global flags. Name
the action before its own flags, as in `chop doctor check --set sp500`,
`chop failures list --limit 10`, `chop index refresh --latest` and
`chop ownership backfill --from-year 2025`.

Log levels are `critical`, `error`, `warn`, `info` (default), `debug`,
`trace` and `off`. The `--verbose` flag expands operator reports and
enables debug logging on services.

## Previews and counts

Use `--noop` to see the selected work without applying it. Use `-n` where
listed. For `artifacts clean` and `rebuild edgar`, a real run requires
`--confirm`. A preview takes precedence even if confirmation is present.
`register map-ownership` previews by default. Choose either `--noop` or
`--apply`.

Finite text commands end with a count and its unit, even with `--log=off`.
JSON, CSV and TSV keep their formats. Taxonomy reports sent to a file
include the summary there. With `--noop`, the report goes to stdout.

- Setup, backfill, rebuild, Register and network previews can count
  targets before any download. These counts describe the selection.
  They cannot predict how many new records a remote source will return.
- Calendar previews show both pending syncs and cached files ready for
  replay. Price previews list pending symbols before batch and time limits.
- Doctor repair and ownership resume inspect JetStream. Failure retry
  asks ingest for up to 500 unresolved failures in the chosen stage.
  The preview says `at least 500` when it reaches that limit.
- Index import submits one request to ingest. Use `chop index status`
  for the resulting counts, including the last preview.

## Commands and parameters

| Command | Parameters |
| --- | --- |
| `chop artifacts clean` | **`--accession=number`** `--artifacts-dir=path` **`--cik=cik`** `--confirm` `--filings-dir=path` `--noop (-n)` `--parsed-dir=path` |
| `chop artifacts extract` | **`--accession=number`** `--all` `--artifacts-dir=path` **`--cik=cik`** `--document=name…` `--filings-dir=path` `--noop (-n)` `--parsed-dir=path` `--type=type…` |
| `chop artifacts list` | **`--accession=number`** `--artifacts-dir=path` **`--cik=cik`** `--filings-dir=path` `--parsed-dir=path` |
| `chop artifacts serve` | **`--accession=number`** `--address=host:port` `--artifacts-dir=path` **`--cik=cik`** `--filings-dir=path` `--parsed-dir=path` |
| `chop backfill` | `--from-date=date` `--from-year=year` `--nats-url=url` `--noop (-n)` `--set=name` |
| `chop constituents import` | **`<snapshot>`** `--noop (-n)` |
| `chop constituents list` | Global flags only |
| `chop constituents reprocess` | `--index=name` `--noop (-n)` |
| `chop constituents sync` | `--index=name…` `--noop (-n)` `--output=path (-o)` `--ticker-url=url (-t)` `--wikipedia-url=url (-w)` |
| `chop coverage` | `--analysis-db=path` `--cik=cik (-c)` `--filings-dir=path` `--form-type=type (-f)…` `--from-year=year` `--indexes-dir=path` `--master=path (-m)` `--noop (-n)` `--out=path (-o)` `--parsed-dir=path (-d)` `--set=name (-s)` `--to-year=year` |
| `chop doctor check` | `--analysis-db=path` `--filings-dir=path` `--master=path` `--nats-url=url` `--ownership-db=path` `--parsed-dir=path` `--polling-db=path` `--set=name` `--upstream=url…` |
| `chop doctor repair` | `--analysis-db=path` `--filings-dir=path` `--nats-url=url` `--noop (-n, --dry-run)` `--ownership-db=path` `--parsed-dir=path` `--polling-db=path` `--set=name` |
| `chop failures list` | `--command-address=host:port` `--limit=count` `--stage=stage` |
| `chop failures retry` | `--command-address=host:port` `--noop (-n)` **`--stage=stage`** |
| `chop filings` | `--accessions-file=path` `--analysis-db=path` `--cik=cik (-c)` `--form-type=type (-f)…` `--from-year=year` `--noop (-n)` `--reprocess (-r)` `--set=name` `--to-year=year` `--year=year (-y)` |
| `chop forex export` | `--currency=code (-c)` `--currency-denom=code (-n)` `--from=date (-s, --start, -d)` `--noop` `--output=format (-o)` `--to=date (-e, --end)` |
| `chop forex reprocess` | `--cache-dir=path` `--currency=code` `--currency-denom=code` `--database=path` `--from=date` `--noop (-n)` `--to=date` |
| `chop forex status` | `--currency=code` `--currency-denom=code` `--database=path` `--from=date` `--to=date` |
| `chop forex sync` | `--cache-dir=path` `--currency=code` `--currency-denom=code` `--database=path` `--from=date` `--noop (-n)` `--to=date` |
| `chop index import` | `--command-address=host:port` `--file=path` `--from-year=year` `--latest` `--noop (-n, --dry-run)` `--to-year=year` `--year=year` |
| `chop index refresh` | `--from-year=year (-y)` `--latest (-r)` `--noop (-n)` |
| `chop index status` | `--command-address=host:port` |
| `chop ingest run` | `--base-url=url` `--command-address=host:port` `--filings-dir=path` `--from-date=date` `--interval=duration` `--max-attempts=count` `--nats-url=url` `--ownership-db=path` `--polling-db=path` `--user-agent=text` |
| `chop ingest status` | `--filings=state` `--manifest=path` `--market-db=path` `--set=name` |
| `chop ownership backfill` | `--cache-dir=path` `--cik=cik` `--database=path` `--form-type=type (-f)…` `--from-date=date` `--from-year=year` `--master=path` `--noop (-n)` `--reprocess (-r)` `--to-year=year` |
| `chop ownership holders` | **`--cik=cik`** `--database=path` `--quarter=date` |
| `chop ownership quality` | `--cik=cik` `--csv` `--database=path` `--issue=issue` `--quarter=date` |
| `chop ownership replay` | `--cache-dir=path` `--database=path` `--noop (-n)` |
| `chop ownership resume` | `--filings-dir=path` `--max-attempts=count` `--nats-url=url` `--noop (-n)` `--ownership-db=path` `--polling-db=path` |
| `chop ownership status` | `--database=path` `--from-date=date` |
| `chop parse` | `--analysis-db=path` `--cik=cik (-c)` `--file=path…` `--form-type=type (-f)…` `--from-year=year` `--noop (-n)` `--reprocess (-r)` `--set=name` `--to-year=year` `--year=year (-y)` |
| `chop prices fetch` | `--batch-dir=path` `--bootstrap-from=date (--from)` `--database=path` `--manifest=path` `--max-duration=duration` `--max-symbols=count` `--noop (-n)` `--set=name…` `--ticker=symbol (-t)…` `--to=date` |
| `chop prices repair` | `--batch-dir=path` `--database=path` **`--from=date`** `--manifest=path` `--noop (-n)` `--set=name…` **`--ticker=symbol (-t)…`** **`--to=date`** |
| `chop prices reprocess` | `--batch-dir=path` `--database=path` `--from=date` `--manifest=path` `--noop (-n)` `--set=name…` `--ticker=symbol (-t)…` `--to=date` |
| `chop prices status` | `--batch-dir=path` `--bootstrap-from=date (--from)` `--database=path` `--manifest=path` `--set=name…` `--ticker=symbol (-t)…` `--to=date` |
| `chop prices sync` | `--batch-dir=path` `--bootstrap-from=date (--from)` `--database=path` `--manifest=path` `--max-duration=duration` `--max-symbols=count` `--noop (-n)` `--set=name…` `--sync-timeout=duration` `--ticker=symbol (-t)…` `--to=date` |
| `chop process run` | `--analysis-db=path` `--filings-dir=path` `--max-attempts=count` `--nats-url=url` `--ownership-db=path` `--parsed-dir=path` `--polling-db=path` |
| `chop rebuild edgar` | `--confirm` `--from-date=date` `--from-year=year` `--nats-url=url` `--noop (-n)` `--set=name` |
| `chop register calendar reprocess` | `--cik=cik…` **`--from=date`** `--noop (-n)` `--set=name` |
| `chop register calendar status` | `--cik=cik…` **`--from=date`** `--set=name` |
| `chop register calendar sync` | `--cik=cik…` **`--from=date`** `--noop (-n)` `--set=name` |
| `chop register map-ownership` | `--apply` `--noop (-n)` |
| `chop register report` | `--as-of=date` |
| `chop register reprocess` | `--noop (-n)` `--source=name` |
| `chop register status` | `--source=name` |
| `chop register sync` | `--noop (-n)` `--source=name` |
| `chop setup` | `--analysis` `--analysis-db=path` `--batch-dir=path` `--database=path` `--filings-dir=path` `--forex` `--market` `--nats-url=url` `--noop (-n)` `--ownership` `--ownership-db=path` `--parsed-dir=path` `--polling` `--polling-db=path` `--register` |
| `chop status` | `--command-address=host:port` |
| `chop taxonomy coverage` | `--cik=cik (-c)` `--file=path (-i)` `--form-type=type (-f)…` `--format=format` `--from-year=year` `--noop (-n)` `--out=path (-o)` `--parsed-dir=path (-d)` `--set=name (-s)` `--taxonomy=path (-t)` `--to-year=year` `--year=year (-y)` |
| `chop taxonomy lint` | `--cik=cik (-c)` `--file=path (-i)` `--form-type=type (-f)…` `--format=format` `--from-year=year` `--noop (-n)` `--out=path (-o)` `--parsed-dir=path (-d)` `--set=name (-s)` `--taxonomy=path (-t)` `--to-year=year` `--year=year (-y)` |
| `chop-web` | `--address=host:port` `--analysis-db=path` `--command-address=host:port` `--help (-h)` `--log=level` `--ownership-db=path` `--parsed-dir=path` `--polling-db=path` `--verbose` `--version (-v)` |

## Choices and defaults

Use `backfill` for the historical pipeline through JetStream. For
[individual filing workflows](edgar/index.md#filing-downloads), use
`filings` to download missing submissions and process the selection,
`parse` to process local submissions or `coverage` to compare the index
with local results. `index refresh` downloads SEC indexes and builds the
master file. `index import` asks running ingest to read local indexes.

Price commands combine repeated `--set` values. Other commands that accept
`--set` reject a second occurrence, including `-s` where available.

For `filings`, `parse`, `coverage` and `taxonomy`, combining `--cik` and
`--set` selects filings that match both filters. A CIK outside the set
selects nothing. For `register calendar`, each `--cik` includes an extra
issuer alongside the selected set, which defaults to `us-gaap`.

| Command or group | Selection rules and common defaults |
| --- | --- |
| `artifacts` | `extract` needs `--all`, `--document` or `--type`. The viewer listens on `127.0.0.1:8091`. |
| `doctor repair` | Creates missing directories and JetStream resources. Missing databases require explicit `setup`. |
| `rebuild edgar` | Resets EDGAR queues and failure records, then replays history into existing databases. |
| `backfill`, `rebuild edgar` | Supply `--set` or configure `CHOP_EDGAR_SET` for financial filings. Without an ownership start date, `--noop` reports `historical ownership discovery off`. |
| `constituents` | `sync` defaults to `sp500`. Use `russell1000` and/or `russell2500` separately from `sp500`. Only `sp500` accepts `--output` and `--wikipedia-url`. Import and reprocess accept `sp500` and `nasdaq100`. |
| `failures list` | Stages are `download`, `process` and `ownership`. The list shows up to 50 failures by default. `--limit` accepts 1 through 500. |
| `failures retry` | Requeues every unresolved failure in the required stage, regardless of the list or preview count. Failures stay visible until the work succeeds. |
| `ownership resume` | Drains [queued history](ownership-scope.md#resume-queued-history). Historical download failures belong to the `download` stage. |
| `parse`, `taxonomy` | A local `--file` excludes filing filters. |
| `parse --reprocess` | Scans all cached financial submissions across issuers and years without a master index. Filters narrow the scan. Explicit `--file` inputs bypass it. |
| `forex sync` | Defaults to all stored pairs, or none on an empty database. Use `--currency` to start a new pair. The default denomination for a new pair is `EUR`. Invalid dates and reversed ranges fail even when no pairs match. |
| `forex reprocess` | Replays [retained ECB XML](ecb-ingest.md#synchronization-and-freshness) offline. Defaults to all cached pairs, even on an empty database. |
| `forex export` | Defaults to `USD` against `EUR` for the past month in UTC. Choose `text` (default), `json` or `csv`. |
| `index` | Import requires one selection among `--file`, `--latest`, `--year` or a range with either or both bounds. |
| `ingest run`, `process run`, `ownership resume` | Workers use 5 attempts by default. Ingest polls every `1m`. The command endpoint defaults to `127.0.0.1:8084` and NATS to `nats://127.0.0.1:4222`. |
| `ingest status` | Use `--set` or `--manifest`. With `--verbose`, choose `missing`, `downloaded` or `all` for `--filings`. |
| `ownership holders` | Defaults to the last completed quarter. |
| `ownership replay` | Reads cached submissions across all dates offline. Rerun to resume. See [offline replay](ownership-scope.md#replay-cached-filings). |
| `prices` | Choose repeated `--set` or one `--manifest`. Fetch and sync default to 25 symbols per batch. Sync has a `2h` timeout. |
| `register` | Sources are `sic-codes` and `submissions`. Calendar commands default to the `us-gaap` set. Ownership mapping previews changes unless given `--apply`. |
| `setup` | Choose at most one target among `--analysis`, `--forex`, `--market`, `--ownership`, `--polling` and `--register`. Only `--forex` and `--market` accept `--database`. Omit the path to use the default. A blank path fails even in preview. |
| `taxonomy` | Choose `text` (default) or `json` for `--format`. |
| `chop-web` | The listener defaults to `127.0.0.1:8083`. The ingest command endpoint defaults to `127.0.0.1:8084`. |

## Downloads and offline work

| Workflow | What can download | What runs offline |
| --- | --- | --- |
| Prices | `fetch` runs one batch. `sync` repeats batches while work is eligible. Both recover retained data first, save new Yahoo CSVs and update the market database. | `reprocess` imports prices and corporate actions from retained CSVs. |
| Forex | `sync` restores cached rates, requests missing dates from the ECB and saves XML and rates. | `reprocess` imports rates from retained XML. |
| Constituents | `sync` updates Register and the current S&P 500 set. Russell sync archives ETF holdings as raw JSON only. | `import` retains one reviewed JSON file. `reprocess` reads archived snapshots. Both update Register and publish the current set. |
| Register | `sync` imports pending SEC snapshots and downloads today's missing files. | `reprocess` imports retained SEC snapshots. Without `--source` it also processes filing profiles, calendar events and index snapshots. |
| Register calendar | `sync` can download missing filings for extraction. | `reprocess` uses cached filings. Both extract new, failed or outdated filings and skip completed results for the current parser. |
| Ownership | `backfill` selects from the index and can download missing filings. | `replay` reads cached submissions and reuses complete results for the current parser. Both store ownership outcomes. |

The `--reprocess` flag forces processing of the selected filings.
`filings --reprocess` and `ownership backfill --reprocess` can still
download missing files. `parse --reprocess` stays offline.

## Date selection

For `filings`, `parse`, `taxonomy` and `index import`, choose one year
(`--year`) or an inclusive range (`--from-year`, `--to-year`).
Use either bound alone for an open range. For `coverage`, set both
bounds to the same year to select one year.

- `index refresh`, `backfill` and `rebuild edgar` take their starting year
  from `--from-year`, then `CHOP_EDGAR_FROM_YEAR`, then 2016.
- `backfill` and `rebuild edgar` accept both `--from-year` for financial
  filings and `--from-date` for ownership filings. The ownership date
  defaults to `CHOP_OWNERSHIP_FROM_DATE`, as it does for `ingest run`
  and `ownership status`. With no date, status covers the full database.
- `ownership backfill` has one start. Choose either `--from-date` or
  `--from-year`. Either overrides `CHOP_OWNERSHIP_FROM_DATE`. Without a
  start flag or a configured date, backfill starts in 2022.

| Command | What the date selects |
| --- | --- |
| `register calendar` | `--from` is the first filing date to include, like `--from-date` for ownership discovery. |
| `register report` | `--as-of` selects a security snapshot. It defaults to today in UTC. |
| `ownership holders`, `ownership quality` | `--quarter` selects a reporting quarter by its end date. |
| `forex` | `--from` and `--to` bound the observation dates. Only sync and export take missing bounds from `CHOP_FOREX_START_PERIOD` and `CHOP_FOREX_END_PERIOD`. |
| `prices fetch`, `prices sync`, `prices status` | `--bootstrap-from` (alias `--from`) starts bootstrap or reconciliation, defaulting to `1900-01-01`. Incremental work resumes from stored dates. `--to` sets the target date. |
| `prices repair`, `prices reprocess` | Repair requires both `--from` and `--to`. Reprocess accepts either bound and defaults to all retained dates. |

## Naming differences

| Purpose | Spellings in use |
| --- | --- |
| Database | `--database` for prices, forex and ownership, `--market-db` for ingest status, and `--ownership-db` for workers and web. |
| Output | `--out` selects a path for coverage and taxonomy. `--output` selects a path for constituents and a format for forex. Taxonomy uses `--format`. |
| Preview | Use `--noop`. Doctor repair and index import also accept `--dry-run`. |
| Short flags | `-n` means `--currency-denom` for forex export and `--noop` elsewhere. `-r` means `--latest` for index refresh and `--reprocess` elsewhere. |
| Year | `-y` means `--from-year` for index refresh and `--year` for filings, parse and taxonomy. |
