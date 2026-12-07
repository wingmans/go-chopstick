# Inspect market data

Initialize a new market database and batch directory before running the
normal Yahoo price workflow:

```bash
./bin/chop setup --market
./bin/chop prices status
./bin/chop prices fetch
./bin/chop prices sync
```

Use the same `--database` and `--batch-dir` flags for setup and sync when you
keep a separate database or batch directory. Market setup requires no NATS
connection.

Use `--set` to select one named set for any `prices` command:

```bash
./bin/chop prices status --set sp500
./bin/chop prices sync --set sp500
```

`--set sp500` reads `sets/sp500.json` under the data root (`data` by default).
Use `--manifest PATH` for a custom file. Choose one of these flags per run.
The default remains `golden/us-gaap.json`. Each command prints its selected
manifest and ticker count.

`sync` works through eligible symbols and normally resumes from each ticker's
last observed close. It checks for retained batches before requesting missing
work through the gateway. `--bootstrap-from` sets the history start for
bootstrapping and reconciliation. The previous `--from` spelling still works
for `fetch`, `sync`, and `status`. Use `--to` to set the target date.

The summary reports requests, failures, and symbols that remain pending. Both
`fetch` and `sync` exit with an error when a ticker fails. A ticker awaiting
a close or a scheduled retry remains pending for a later run.

Run `chop ingest status` for a read-only overview of Yahoo price freshness and
current-quarter EDGAR filing coverage. It works from local data with the
services, NATS, and the gateway stopped. The price section estimates missing
symbol-days over the latest 10 weekdays. Exchange holidays and closures
can appear as gaps. Use `chop --log debug prices sync` for per-ticker logs.

Downloaded price series fail closed when Yahoo returns duplicate, unordered,
stale, or suspiciously discontinuous observations. Failed coverage validation
does not advance the synchronization watermark; the work remains pending for
retry and inspection with `chop prices status`.

A missing close on the final observation for the latest market date
is logged as a warning and counted as awaiting a close. That work remains
pending until Yahoo supplies the value and a later run retries it.

CSV batches contain two record types. All `price` rows are written first,
followed by `action` rows for dividends and splits. Inspect the first column
before interpreting adjacent dates as price continuity.

Import retained CSV files offline with the same `--set`, `--manifest`, and
`--ticker` selectors used by `sync`:

```bash
./bin/chop prices reprocess --set sp500
./bin/chop prices reprocess --set sp500 --ticker AAPL --from 2025-01-01
```

`reprocess` adds or updates price and action rows represented in the retained
files. `--from` and `--to` limit which rows are imported. It preserves other
rows and leaves the sync coverage markers alone. `--verbose` reports progress
for each selected ticker. A subsequent `sync` can
advance coverage from a validated retained batch, even with the gateway down.

New price batches retain daily high, low, and volume when Yahoo provides
them. The Charts page draws candles and volume for dates with those fields
and can show the stored close for older observations. To fill in a specific
range, queue a repair for the symbol and then sync it:

```bash
chop prices repair --ticker AAPL --from 2026-11-02 --to 2026-11-25
chop prices sync --ticker AAPL
```

Yahoo series are identified by provider and symbol. CIK and company name are
current manifest metadata, so an issuer transition updates them without
creating a second price series.

`fetch` attempts at most 25 symbols by default. Use repeated `--ticker` flags
to limit any command to specific manifest members:

```bash
chop prices fetch --ticker MSFT --ticker AAPL
```

Queue a known range for another attempt with `repair`:

```bash
chop prices repair --ticker MSFT --from 2026-10-01 --to 2026-10-31
```

Run `chop prices <command> --help` for paths, limits, and date options.

Open the market database with column headings:

```bash
sqlite3 -header -column data/market.db
```

Inspect overall coverage:

```sql
SELECT
    MIN(observation_date) AS earliest,
    MAX(observation_date) AS latest,
    COUNT(*) AS prices,
    COUNT(DISTINCT symbol) AS securities
FROM market_prices
WHERE provider = 'yahoo';
```

Inspect Microsoft coverage:

```sql
SELECT
    s.symbol,
    MIN(p.observation_date) AS earliest,
    MAX(p.observation_date) AS latest,
    COUNT(*) AS prices
FROM market_securities AS s
JOIN market_prices AS p
  ON p.provider = s.provider
 AND p.symbol = s.symbol
WHERE s.provider = 'yahoo'
  AND s.symbol = 'MSFT'
GROUP BY s.symbol;
```

Inspect stored watermarks:

```sql
SELECT
    s.symbol,
    w.covered_through,
    w.observed_from,
    w.observed_through
FROM market_sync_state AS w
JOIN market_securities AS s
  ON s.provider = w.provider
 AND s.symbol = w.symbol
WHERE w.provider = 'yahoo'
ORDER BY s.symbol
LIMIT 20;
```

Count securities lacking history from 2020:

```sql
SELECT COUNT(*) AS missing_2020_history
FROM market_sync_state
WHERE provider = 'yahoo'
  AND (observed_from IS NULL OR observed_from > '2020-01-01');
```

## Future pricing pipeline work

Add trusted exchange calendars so the pricing pipeline can validate individual
expected trading sessions, not only suspicious multi-day gaps. Associate each
security with its listing exchange and retain a versioned local calendar with
its source and retrieval date.

After each synchronization, compare observations with the expected sessions.
Queue missing sessions for repair. If a second fetch still has no observation,
record a visible exception for legitimate trading halts, suspensions, or other
security-specific no-trade events instead of silently treating the date as
covered.
