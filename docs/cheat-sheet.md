# Chopstick daily cheat sheet

Run commands from the root after [first-time setup](../README.md#development).
Use the same `CHOP_DATA_DIR` in every terminal. The default is `./data`.

## 1. Start services

Start the gateway for downloads. Start NATS only for the EDGAR workers.

```bash
make gateway-start
make nats-start
```

### Daily SEC workers

Run each worker in its own terminal. Skip both for forex and prices.
Normal ingest keeps Atom and scheduled index checks running while
historical ownership downloads stay paused.

**Terminal 1** downloads SEC filings.

```bash
./bin/chop ingest run
```

**Terminal 2** processes queued financial and ownership filings.

```bash
./bin/chop process run
```

### Optional ownership history

For new history, start terminal 1 with a filing date, for example
`./bin/chop ingest run --from-date 2026-06-30`. Existing queued work
survives a restart. Leave the date unset for daily ingest only.

In **terminal 3**, check the queues and local ownership coverage.
Use the ingest start date for the coverage check, or set
`CHOP_OWNERSHIP_FROM_DATE` in `.env`. Queue status takes no date.

```bash
./bin/chop status
./bin/chop ownership status --from-date 2026-06-30 --verbose
```

Let Selection finish before checking the Ownership history queue.
Historical downloads stay paused until you resume them.

When ready to download history, run this in terminal 3.

```bash
./bin/chop ownership resume
```

Press `Ctrl+C` to pause history alone. Rerun the command to continue.
It exits when the download queue drains. Processing may still be running.
See [ownership acquisition](ownership-scope.md#resume-queued-history).

### Replay cached ownership filings

If the database is missing, run `./bin/chop setup --ownership` first.
Replay scans all cached dates offline. Rerun the same command to resume.
No gateway or workers are required.

```bash
./bin/chop ownership replay
```

See [offline replay](ownership-scope.md#replay-cached-filings)
and [disclosure checks](#13f-disclosure-quality).

### Institutional holders by company

In **Ownership**, select the ticker or open a quarter directly, for
example `/ownership/companies/0001018724?quarter=2026-09-30` for Amazon.

Use the issuer CIK. These offline examples show Amazon and Alphabet.
Omit `--quarter` for the last completed quarter. Add `--verbose` for
manager and filing links.

```bash
./bin/chop ownership holders --cik 1018724 --quarter 2026-09-30
./bin/chop ownership holders --cik 1652044 --quarter 2026-06-30 --verbose
```

See [stale holdings](ownership-scope.md#institutional-holders) and
[% Out estimates](ownership-scope.md#percentage-of-shares-outstanding).

### 13F disclosure quality

Review [local issues](ownership-scope.md#disclosure-quality) by
quarter or use a manager CIK to inspect the filings and peer evidence.

```bash
./bin/chop ownership quality
./bin/chop ownership quality --issue scale
./bin/chop ownership quality --cik 1536411 --quarter 2026-09-30
./bin/chop ownership quality --cik 1536411 --verbose --csv > duquesne.csv
```

### Targeted quarterly filings

Preview the [59 ownership candidates][candidates] locally.
Keep the S&P 500 filter so joint filings use the intended issuer.

```bash
go run ./cmd/chop filings \
  --accessions-file engineering/audits/ownership/ownership-11d.txt \
  --set sp500 --year 2026 --form-type 10-Q --noop
```

[candidates]: ../engineering/audits/ownership/ownership-11d.txt

For step 11d.3, start the gateway and rerun without `--noop` when ready
to download and process the list. The command exits after the batch.
Rerunning reuses cached submissions and current parsed results. It
doesn't resume the ownership backlog or require NATS.

### Offline ownership matching

Preview matches in the cached OpenFIGI and SEC data. Add `--verbose` to
inspect each 13F identifier.

```bash
./bin/chop register map-ownership
```

Before saving verified matches, check the
[Register upgrade guide](register.md#map-ownership-securities-offline).

```bash
./bin/chop register map-ownership --apply
./bin/chop register report
```

## 2. Import ECB forex rates

For a new pair, specify the currencies. This example imports USD per EUR.
Add `--from 2022-01-01` for older rates. A new pair defaults to one month.

```bash
./bin/chop forex sync --currency USD --currency-denom EUR
```

For daily updates, sync all stored pairs and check coverage.

```bash
./bin/chop forex sync
./bin/chop forex status
```

## 3. Import Yahoo prices

Before the first sync or when membership changes, refresh the sets you use.

```bash
./bin/chop constituents sync --index sp500
./bin/chop constituents sync --index russell1000 --index russell2500
```

Nasdaq-100 uses reviewed JSON. Import the bundled baseline only if you
have no local Nasdaq-100 set yet.

```bash
./bin/chop constituents import golden/nasdaq100-2026-11-02.json
```

Run one command per index. Each includes its stocks and benchmark.
The Russell sets use the IWB and SMMD ETFs as index proxies.

```bash
./bin/chop prices sync --set sp500
./bin/chop prices sync --set nasdaq100
./bin/chop prices sync --set russell1000
./bin/chop prices sync --set russell2500
```

Check pending work across the sets you imported. Omit any unused sets here
and during replay. Rerun the corresponding sync to resume.

```bash
./bin/chop prices status --set sp500 --set nasdaq100 \
  --set russell1000 --set russell2500
```

If two sets disagree on a stock's CIK, status warns and counts the symbol
once. Sync skips the conflicting symbol and continues. Resolve the
conflict before replaying the combined sets.

## 4. Process local data

**SEC filings.** The [processing worker](#daily-sec-workers) needs NATS and
the retained files. It can continue with ingest stopped and no internet
connection.

**Forex and prices.** Daily syncs already write to `forex.db` and `market.db`.
Use these commands only to replay cached ECB XML and Yahoo CSV files offline.

```bash
./bin/chop forex reprocess
./bin/chop prices reprocess --set sp500 --set nasdaq100 \
  --set russell1000 --set russell2500
```

## 5. Run the web viewer

Start the viewer in its own terminal. Browsing local data works offline
with the workers, NATS and gateway stopped.

```bash
./bin/chop-web
```

Open [Charts](http://127.0.0.1:8083/charts) or
[Filings](http://127.0.0.1:8083/filings).

To shut down, press Ctrl+C in each foreground terminal, then run
`make nats-stop` and `make gateway-stop`.
