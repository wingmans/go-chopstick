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

Repeat `--set` to combine named sets for `prices status`, `fetch`, `sync`,
`repair` or `reprocess`.

```bash
./bin/chop prices status --set sp500
./bin/chop prices sync --set sp500 --set nasdaq100
```

`--set sp500` reads `sets/sp500.json` under the data root (`data` by default).
Use `--manifest PATH` alone for a custom file. The default remains
`golden/us-gaap.json`. Named sets share one selection per normalized ticker.
Different share classes remain separate. Repeat `--ticker` to filter the
combined selection.

When two sets disagree on a stock's CIK, `prices status` warns with both
sets and CIKs, then checks the Yahoo symbol once. This read-only check
leaves issuer metadata unchanged. `sync` reports the count and names of
conflicting symbols, skips them and continues with the other selections.
The final sync line includes skipped tickers from both combined sets and
stored CIK conflicts. Use `prices sync --noop` to check pending symbols
and skips before changing mappings or requesting prices.
Combined `fetch`, `repair` and `reprocess` commands reject the conflict
before writes or downloads.

The manifest reader includes the optional `benchmark` field alongside the
company members. Register writes `"benchmark": "^GSPC"` for the S&P 500
and `"benchmark": "^NDX"` for the Nasdaq-100 when publishing the current
sets. These indexes have no CIK and leave EDGAR selection unchanged.
The default selection and `--set us-gaap` include both indexes.

To sync just the two indexes, run

```bash
./bin/chop prices sync --ticker '^GSPC' --ticker '^NDX'
```

After sync, search for either symbol in Charts or enter it in the comparison
field. These price indexes exclude reinvested dividends.

## Russell holdings

First save the [iShares holdings](register.md#russell-holdings) for each
fund you need. Run the first command again to refresh the snapshots.

```bash
./bin/chop constituents sync --index russell1000 --index russell2500
./bin/chop prices status --set russell1000 --set russell2500
./bin/chop prices sync --set russell1000 --set russell2500
```

ETF holdings are a proxy for index membership. The snapshot date records
an observation. It cannot establish an official index change date.

Each Russell set reads its latest local snapshot independently. The price
command reports each date and excludes unlisted holdings, unresolved CIKs
and invalid entries. A missing, corrupt or empty selection stops the run.
You can combine either Russell set with `--set sp500` or `--set nasdaq100`.

Yahoo supplies prices for the selected stocks and the corresponding ETF.
IWB tracks the Russell 1000 and SMMD tracks the Russell 2500. Their returns
can differ from the official indexes. To sync only the ETFs, run

```bash
./bin/chop prices sync --set russell1000 --set russell2500 \
  --ticker IWB --ticker SMMD
```

## Synchronization and coverage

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

The gap check allows up to seven calendar days between observations.
For `^GSPC`, it also accepts consecutive closes on March 3 and March 15,
1933. The [New York Fed's account of the bank holiday][bank-holiday]
confirms that the exchange was closed between those sessions.

[bank-holiday]: https://www.newyorkfed.org/medialibrary/media/research/epr/09v15n1/0907silb.html#page=10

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

Yahoo series are identified by provider and symbol. A manifest can update
the name for the same CIK. If the stored CIK differs, `sync` warns and
skips that symbol. Fetch, repair and reprocessing reject the change.
Issuer transitions require separate verification and approval.

`fetch` runs one batch. `sync` continues through batches of eligible work.
Both default to 25 symbols per batch. Use `--max-symbols 0` to disable that
limit. Use repeated `--ticker` flags to select specific symbols.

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
FROM prices
WHERE provider = 'yahoo';
```

Inspect Microsoft coverage:

```sql
SELECT
    s.symbol,
    MIN(p.observation_date) AS earliest,
    MAX(p.observation_date) AS latest,
    COUNT(*) AS prices
FROM securities AS s
JOIN prices AS p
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
FROM sync_states AS w
JOIN securities AS s
  ON s.provider = w.provider
 AND s.symbol = w.symbol
WHERE w.provider = 'yahoo'
ORDER BY s.symbol
LIMIT 20;
```

Count securities lacking history from 2020:

```sql
SELECT COUNT(*) AS missing_2020_history
FROM sync_states
WHERE provider = 'yahoo'
  AND (observed_from IS NULL OR observed_from > '2020-01-01');
```

## Coverage limits

Gap checks cannot yet distinguish every missing session from an exchange
holiday, trading halt, or security-specific suspension. See the
[exchange calendar task](../TODO.md#database-and-market).
