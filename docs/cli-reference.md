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

Running `chop` alone shows help. Log levels are `critical`, `error`, `warn`,
`info` (default), `debug`, `trace` and `off`. The `--verbose` flag expands
operator reports and enables debug logging on services.

## Commands and parameters

| Command | Parameters |
| --- | --- |
| `chop artifacts clean` | **`--accession=number`** `--artifacts-dir=path` **`--cik=cik`** **`--confirm`** `--filings-dir=path` `--parsed-dir=path` |
| `chop artifacts extract` | **`--accession=number`** `--all` `--artifacts-dir=path` **`--cik=cik`** `--document=name…` `--filings-dir=path` `--parsed-dir=path` `--type=type…` |
| `chop artifacts list` | **`--accession=number`** `--artifacts-dir=path` **`--cik=cik`** `--filings-dir=path` `--parsed-dir=path` |
| `chop artifacts serve` | **`--accession=number`** `--address=host:port` `--artifacts-dir=path` **`--cik=cik`** `--filings-dir=path` `--parsed-dir=path` |
| `chop backfill` | `--from-date=date` `--from-year=year` `--nats-url=url` `--set=name` |
| `chop constituents import` | **`<snapshot>`** |
| `chop constituents list` | Global flags only |
| `chop constituents reprocess` | `--index=name` |
| `chop constituents sync` | `--index=name…` `--output=path (-o)` `--ticker-url=url (-t)` `--wikipedia-url=url (-w)` |
| `chop coverage` | `--analysis-db=path` `--cik=cik (-c)` `--filings-dir=path` `--form-type=type (-f)…` `--from-year=year` `--indexes-dir=path` `--master=path (-m)` `--out=path (-o)` `--parsed-dir=path (-d)` `--set=name (-s)` `--to-year=year` |
| `chop doctor check` | `--analysis-db=path` `--filings-dir=path` `--master=path` `--nats-url=url` `--ownership-db=path` `--parsed-dir=path` `--polling-db=path` `--set=name` `--upstream=url…` |
| `chop doctor repair` | `--analysis-db=path` `--dry-run` `--filings-dir=path` `--nats-url=url` `--ownership-db=path` `--parsed-dir=path` `--polling-db=path` `--set=name` |
| `chop failures list` | `--command-address=host:port` `--limit=count` `--stage=stage` |
| `chop failures retry` | `--command-address=host:port` **`--stage=stage`** |
| `chop filings` | `--accessions-file=path` `--analysis-db=path` `--cik=cik (-c)` `--form-type=type (-f)…` `--from-year=year` `--noop (-n)` `--reprocess (-r)` `--set=name` `--to-year=year` `--year=year (-y)` |
| `chop forex export` | `--currency=code (-c)` `--currency-denom=code (-n)` `--from=date (-s, --start, -d)` `--output=format (-o)` `--to=date (-e, --end)` |
| `chop forex reprocess` | `--cache-dir=path` `--currency=code` `--currency-denom=code` `--database=path` `--from=date` `--to=date` |
| `chop forex status` | `--currency=code` `--currency-denom=code` `--database=path` `--from=date` `--to=date` |
| `chop forex sync` | `--cache-dir=path` `--currency=code` `--currency-denom=code` `--database=path` `--from=date` `--to=date` |
| `chop index import` | `--command-address=host:port` `--dry-run` `--file=path` `--from-year=year` `--latest` `--to-year=year` `--year=year` |
| `chop index refresh` | `--from-year=year (-y)` `--latest (-r)` `--noop (-n)` |
| `chop index status` | `--command-address=host:port` |
| `chop ingest run` | `--base-url=url` `--command-address=host:port` `--filings-dir=path` `--from-date=date` `--interval=duration` `--max-attempts=count` `--nats-url=url` `--ownership-db=path` `--polling-db=path` `--user-agent=text` |
| `chop ingest status` | `--filings=state` `--manifest=path` `--market-db=path` `--set=name` |
| `chop ownership backfill` | `--cache-dir=path` `--cik=cik` `--database=path` `--form-type=type (-f)…` `--from-date=date` `--from-year=year` `--master=path` `--noop (-n)` `--reprocess (-r)` `--to-year=year` |
| `chop ownership holders` | **`--cik=cik`** `--database=path` `--quarter=date` |
| `chop ownership quality` | `--cik=cik` `--csv` `--database=path` `--issue=issue` `--quarter=date` |
| `chop ownership replay` | `--cache-dir=path` `--database=path` |
| `chop ownership resume` | `--filings-dir=path` `--max-attempts=count` `--nats-url=url` `--ownership-db=path` `--polling-db=path` |
| `chop ownership status` | `--database=path` `--from-date=date` |
| `chop parse` | `--analysis-db=path` `--cik=cik (-c)` `--file=path…` `--form-type=type (-f)…` `--from-year=year` `--noop (-n)` `--reprocess (-r)` `--set=name` `--to-year=year` `--year=year (-y)` |
| `chop prices fetch` | `--batch-dir=path` `--bootstrap-from=date (--from)` `--database=path` `--manifest=path` `--max-duration=duration` `--max-symbols=count` `--set=name…` `--ticker=symbol (-t)…` `--to=date` |
| `chop prices repair` | `--batch-dir=path` `--database=path` **`--from=date`** `--manifest=path` `--set=name…` **`--ticker=symbol (-t)…`** **`--to=date`** |
| `chop prices reprocess` | `--batch-dir=path` `--database=path` `--from=date` `--manifest=path` `--set=name…` `--ticker=symbol (-t)…` `--to=date` |
| `chop prices status` | `--batch-dir=path` `--bootstrap-from=date (--from)` `--database=path` `--manifest=path` `--set=name…` `--ticker=symbol (-t)…` `--to=date` |
| `chop prices sync` | `--batch-dir=path` `--bootstrap-from=date (--from)` `--database=path` `--manifest=path` `--max-duration=duration` `--max-symbols=count` `--set=name…` `--sync-timeout=duration` `--ticker=symbol (-t)…` `--to=date` |
| `chop process run` | `--analysis-db=path` `--filings-dir=path` `--max-attempts=count` `--nats-url=url` `--ownership-db=path` `--parsed-dir=path` `--polling-db=path` |
| `chop rebuild edgar` | **`--confirm`** `--from-date=date` `--from-year=year` `--nats-url=url` `--set=name` |
| `chop register calendar reprocess` | `--cik=cik…` **`--from=date`** `--set=name` |
| `chop register calendar status` | `--cik=cik…` **`--from=date`** `--set=name` |
| `chop register calendar sync` | `--cik=cik…` **`--from=date`** `--set=name` |
| `chop register map-ownership` | `--apply` |
| `chop register report` | `--as-of=date` |
| `chop register reprocess` | `--source=name` |
| `chop register status` | `--source=name` |
| `chop register sync` | `--source=name` |
| `chop setup` | `--analysis` `--analysis-db=path` `--batch-dir=path` `--database=path` `--filings-dir=path` `--forex` `--market` `--nats-url=url` `--ownership` `--ownership-db=path` `--parsed-dir=path` `--polling` `--polling-db=path` `--register` |
| `chop status` | `--command-address=host:port` |
| `chop taxonomy coverage` | `--cik=cik (-c)` `--file=path (-i)` `--form-type=type (-f)…` `--format=format` `--from-year=year` `--out=path (-o)` `--parsed-dir=path (-d)` `--set=name (-s)` `--taxonomy=path (-t)` `--to-year=year` `--year=year (-y)` |
| `chop taxonomy lint` | `--cik=cik (-c)` `--file=path (-i)` `--form-type=type (-f)…` `--format=format` `--from-year=year` `--out=path (-o)` `--parsed-dir=path (-d)` `--set=name (-s)` `--taxonomy=path (-t)` `--to-year=year` `--year=year (-y)` |
| `chop-web` | `--address=host:port` `--analysis-db=path` `--command-address=host:port` `--help (-h)` `--log=level` `--ownership-db=path` `--parsed-dir=path` `--polling-db=path` `--verbose` `--version (-v)` |

## Choices and defaults

| Command or group | Selection rules and common defaults |
| --- | --- |
| `artifacts` | `extract` needs `--all`, `--document` or `--type`. The viewer listens on `127.0.0.1:8091`. |
| `doctor repair` | Creates missing directories and JetStream resources. Missing databases require explicit `setup`. |
| `rebuild edgar` | Resets EDGAR queues and failure records, then replays history into existing databases. |
| `backfill`, `rebuild edgar` | Supply `--set` or configure `CHOP_EDGAR_SET`. Financial history starts in 2016 by default. Use `--from-date` for ownership history. |
| `constituents` | `sync` defaults to `sp500`. Use `russell1000` and/or `russell2500` separately from `sp500`. Only `sp500` accepts `--output` and `--wikipedia-url`. Replay accepts `sp500` and `nasdaq100`. |
| `failures` | Stages are `download`, `process` and `ownership`. The list limit defaults to 50. |
| `filings`, `parse`, `taxonomy` | Choose `--year` or a year range. For `parse` and `taxonomy`, a local `--file` excludes filing filters. |
| `parse --reprocess` | Scans all cached financial submissions across issuers and years without a master index. Filters narrow the scan. Explicit `--file` inputs bypass it. |
| `forex` | Export defaults to `USD` against `EUR` for the past month in UTC. Choose `text` (default), `json` or `csv`. |
| `index` | Import requires one selection among `--file`, `--latest`, `--year` or a range with either or both bounds. Refresh starts in 2016 by default. |
| `ingest run`, `process run`, `ownership resume` | Workers use 5 attempts by default. Ingest polls every `1m`. The command endpoint defaults to `127.0.0.1:8084` and NATS to `nats://127.0.0.1:4222`. |
| `ingest status` | Use `--set` or `--manifest`. With `--verbose`, choose `missing`, `downloaded` or `all` for `--filings`. |
| `ownership` | For direct backfill, either `--from-date` or `--from-year` overrides `CHOP_OWNERSHIP_FROM_DATE`. Without any of these, backfill starts in 2022. The `holders` command defaults to the last completed quarter. |
| `ownership replay` | Reads cached submissions across all dates offline. Rerun to resume. See [offline replay](ownership-scope.md#replay-cached-filings). |
| `prices` | Choose repeated `--set` or one `--manifest`. Fetch, status and sync start at `1900-01-01` by default. Fetch and sync default to 25 symbols per batch. Sync has a `2h` timeout. |
| `register` | Sources are `sic-codes` and `submissions`. Calendar commands default to the `us-gaap` set. Ownership mapping previews changes unless given `--apply`. |
| `setup` | Choose at most one target among `--analysis`, `--forex`, `--market`, `--ownership`, `--polling` and `--register`. Only `--forex` and `--market` accept `--database`. |
| `taxonomy` | Choose `text` (default) or `json` for `--format`. |
| `chop-web` | The listener defaults to `127.0.0.1:8083`. The ingest command endpoint defaults to `127.0.0.1:8084`. |

## Naming differences

| Purpose | Spellings in use |
| --- | --- |
| Database | `--database` for prices, forex and ownership, `--market-db` for ingest status, and `--ownership-db` for workers and web. |
| Output | `--out` selects a path for coverage and taxonomy. `--output` selects a path for constituents and a format for forex. Taxonomy uses `--format`. |
| Preview | `--noop` (`-n`) for filings, index refresh, ownership backfill and parse. `--dry-run` for doctor repair and index import. |
| Short flags | `-n` means `--currency-denom` for forex export and `--noop` elsewhere. `-r` means `--latest` for index refresh and `--reprocess` elsewhere. |
| Start date | Forex and calendar use `--from`. Ownership history uses `--from-date`. For prices, fetch, status and sync accept `--bootstrap-from` or `--from`. Repair and reprocess accept only `--from`. |
