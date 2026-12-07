# ECB forex ingest

`chop forex` synchronizes daily rates from the European Central Bank (ECB)
Data API to `data/forex.db`. `chop forex export` downloads rates as text,
JSON, or CSV.

## Requirements

- Go 1.24 or newer
- A running outbound gateway for synchronization and exports

## Synchronization and freshness

```bash
./bin/chop setup --forex
make gateway-start
./bin/chop forex status
./bin/chop forex sync
./bin/chop forex status --currency USD --verbose
```

`sync` updates every pair already stored in SQLite by default. Select a pair
with `--currency USD --currency-denom EUR`. To start a new pair, pass its
currency. EUR is the fallback denomination for a new pair.

`sync` restores rates from retained ECB XML, then requests only spans still
missing from SQLite. It
keeps the original XML under `data/cache/forex/ecb`, by pair and request
range, before committing the observations to SQLite. Requests span at most
one year. Each successful request is saved, so rerunning a backfill
resumes from the remaining gaps. Use `--cache-dir` to select a different
cache.

Replay retained XML without contacting ECB:

```bash
./bin/chop forex reprocess
```

`reprocess` uses every pair found in the XML cache, even on a fresh database.
Use the currency flags to select pairs and `--from` and `--to` to restrict the
dates. It adds or updates rates represented in the files. Rates stored before
XML retention have no raw file to replay.

`status` lists stored currency pairs, each pair's earliest and latest dates,
and its observation count. Use `--currency` or `--currency-denom` to filter
the list. `status`, `sync`, and `reprocess` require an initialized database.
Use `chop setup --forex --database PATH` to initialize a custom path. Setup
does not contact ECB or use the XML cache.

Unversioned forex databases with the original rate table can be opened by
both the CLI and web viewer. To rebuild an incompatible database, move the
old file aside after stopping forex commands, run setup, and run
`forex reprocess` with the retained XML.

By default, `sync` checks from the latest stored rate for the pair through the
latest expected publication day after 16:00 Frankfurt time. It fetches only
missing dates in that window. A new pair starts with a month. Use `--from` to
backfill older dates and `--to` to set the last date. The sync summary shows
both the checked window and the pair's full history.

`status` checks the past month by default. Use `--from` and `--to` to override
its window.
The `weekday gaps checked` line shows the window used for `possible gaps`.
The dates and `stored` count beneath each pair cover its full history
in the database. Gap checks exclude weekends and TARGET closing days from
1999 onward. `--verbose` lists the gap dates. Use `--log debug` for debug logs.
Use `--database` to select another file, or `CHOPSTICK_DATA_DIR` to change the
default data root.

## Export

Run with the default daily USD-to-EUR series:

```bash
go run ./cmd/chop forex export
```

Build a local executable:

```bash
make build
./bin/chop forex export
```

## Inputs

The defaults below apply to exports. A flag takes precedence over its
environment variable. `--start` and `-d` are aliases for `--from`, and
`--end` is an alias for `--to`.

| Flag | Environment variable | Default | Description |
| --- | --- | --- | --- |
| `-c`, `--currency` | `ECB_CURRENCY` | `USD` | Currency to convert |
| `-n`, `--currency-denom` | `ECB_CURRENCY_DENOM` | `EUR` | Denomination currency |
| `-s`, `--from` | `ECB_START_PERIOD` | One month ago | First observation date, `YYYY-MM-DD` |
| `-e`, `--to` | `ECB_END_PERIOD` | Today | Last observation date, `YYYY-MM-DD` |
| `-o`, `--output` | `ECB_OUTPUT` | `text` | Output format: `text`, `json`, or `csv` |

The ECB dataset is fixed to `EXR`, and requests use a 30-second timeout.

Use `-h` or `--help` to print the command syntax and available options.

The exchange-rate series key is built from the two currency inputs as
`D.<currency>.<currency-denom>.SP00.A`. The default is daily (`D`) USD/EUR
data.

The SEC EDGAR downloader is available as a separate command with independent
subcommands. For the EDGAR architecture, parser behavior, XBRL model,
taxonomy workflow, and data layout, start with the
[EDGAR project guide](index.md).

```bash
go run ./cmd/chop index --from-year 2025
```

`index` writes one `YYYY-QTRn.tsv` file per quarter to
`./data/cache/indexes/quarterly` and stores ZIP files under
`./data/cache/index-zips`. It stitches them into
`./data/cache/indexes/master.tsv` by default. Use `--refresh-latest` to
download the newest quarter again while reusing older files. Stitching is
enabled by default and can be disabled with `--stitch=false`.

After an index has been downloaded, filing files can be downloaded
separately:

```bash
go run ./cmd/chop filings --form-type 10-K
```

This reads `./data/cache/indexes/master.tsv` and stores SEC-relative filing
and HTML index paths under `./data/cache/filings`. Existing files are skipped.
Use `--form-type` more than once to select multiple form types, or use `--cik`
to restrict the
download to one filer. The default SEC user-agent is `wingman paul@wingmen.io`;
set `EDGAR_USER_AGENT` to override it. Set `EDGAR_BASE_URL` to override the SEC
Archives base URL.

Common currency codes:

| Currency | Code |
| --- | --- |
| US dollar | `USD` |
| Canadian dollar | `CAD` |
| Brazilian real | `BRL` |
| Swiss franc | `CHF` |
| Swedish krona | `SEK` |
| Danish krone | `DKK` |

Examples:

```bash
go run ./cmd/chop forex export \
  --currency GBP \
  --currency-denom EUR \
  --from 2025-01-01 \
  --to 2025-01-31
```

Using environment variables:

```bash
export ECB_CURRENCY="GBP"
export ECB_CURRENCY_DENOM="EUR"
export ECB_START_PERIOD="2025-01-01"
export ECB_END_PERIOD="2025-01-31"
export ECB_OUTPUT="json"
go run ./cmd/chop forex export
```

## Outputs

Output is written to standard output, so it can be redirected or piped to
another command. Logs go to standard error. Use `--log debug` for debug logs.

### Text

```bash
go run ./cmd/chop forex export --output text
```

```text
Currency Pair:
  FREQ: D
  CURRENCY: USD
  CURRENCY_DENOM: EUR
  EXR_TYPE: SP00
  EXR_SUFFIX: A
Observations:
  2024-07-01 = 0.9300
```

### JSON

```bash
go run ./cmd/chop forex export --output json > rates.json
```

```json
{
  "dataset": "EXR",
  "series": [
    {
      "series_key": {
        "CURRENCY": "USD",
        "CURRENCY_DENOM": "EUR",
        "EXR_SUFFIX": "A",
        "EXR_TYPE": "SP00",
        "FREQ": "D"
      },
      "observations": [
        {
          "time": "2024-07-01",
          "value": 0.93
        }
      ]
    }
  ]
}
```

### CSV

```bash
go run ./cmd/chop forex export --output csv > rates.csv
```

CSV includes the series index, observation time, value, and series metadata
columns:

```csv
series_index,time,value,CURRENCY,CURRENCY_DENOM,EXR_SUFFIX,EXR_TYPE,FREQ
0,2024-07-01,0.93,USD,EUR,A,SP00,D
```

## ECB Data API

The application requests data from the ECB SDMX REST API using this endpoint
shape:

```text
https://data-api.ecb.europa.eu/service/data/EXR/{series}?startPeriod={start}&endPeriod={end}
```

For the default currencies and a bounded date range, an equivalent request
is:

```text
https://data-api.ecb.europa.eu/service/data/EXR/D.USD.EUR.SP00.A?startPeriod=2025-01-01&endPeriod=2025-01-31
```

See the
[ECB Data API documentation](https://data.ecb.europa.eu/help/api/data) for
dataflow identifiers, series keys, query parameters, and response formats. The
[ECB API examples](https://data.ecb.europa.eu/help/api/data-examples) include
more series and date-range queries.

## Errors

Invalid inputs and failed ECB requests are reported on standard error and
return a non-zero exit status. Requests can be canceled with `Ctrl-C`.

## Development

```bash
make build    # Build command binaries
make test     # Run all tests
make lint     # Run golangci-lint
make clean    # Remove build artifacts
```

The build, test, lint, and run targets generate compiled Templ Go files before
loading Go packages. These `*_templ.go` files are build artifacts and are not
kept in source control.

Run the Chop application in the foreground during development:

```bash
make setup
./bin/chop-ingest
./bin/chop-process
./bin/chop-web
```

The control CLI sends live commands to ingest over local TCP:

```bash
go run ./cmd/chop status
go run ./cmd/chop failures list
```

See the [EDGAR project guide](index.md) for the executable and operational
boundaries.
