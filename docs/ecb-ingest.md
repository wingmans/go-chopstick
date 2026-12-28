# ECB forex ingest

`chop forex` synchronizes daily rates from the European Central Bank (ECB)
Data API to `data/forex.db`. `chop forex export` downloads rates as text,
JSON, or CSV.

## Requirements

- Go 1.27.5 or newer
- A running outbound gateway for synchronization and exports

## Synchronization and freshness

```bash
./bin/chop setup --forex
make gateway-start
./bin/chop forex status
./bin/chop forex sync --currency USD
./bin/chop forex status --currency USD --verbose
```

`sync` updates every pair already stored in SQLite by default. Select a pair
with `--currency USD --currency-denom EUR`. To start a new pair, pass its
currency. EUR is the fallback denomination for a new pair.

`sync` restores rates from retained ECB XML, then requests only spans still
missing from SQLite. It saves the original XML by pair and request range
under `data/cache/forex/ecb` before committing rates. Requests span at most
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

For a schema change, recreate `forex.db` at v1 after stopping users
of that file, then run `chop setup --forex` and `chop forex reprocess`
with retained XML. See the
[database conventions](../engineering/database-conventions.md).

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
Use `--database` to select another file, or `CHOP_DATA_DIR` to change the
default data root.

## Export

Run with the default daily series in USD per EUR:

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
| `-c`, `--currency` | `CHOP_FOREX_CURRENCY` | `USD` | Currency to convert |
| `-n`, `--currency-denom` | `CHOP_FOREX_CURRENCY_DENOM` | `EUR` | Denomination currency |
| `-s`, `--from` | `CHOP_FOREX_START_PERIOD` | One month ago | First observation date, `YYYY-MM-DD` |
| `-e`, `--to` | `CHOP_FOREX_END_PERIOD` | Today | Last observation date, `YYYY-MM-DD` |
| `-o`, `--output` | `CHOP_FOREX_OUTPUT` | `text` | Output format: `text`, `json`, or `csv` |

The ECB dataset is fixed to `EXR`, and requests use a 30-second timeout.

Use `-h` or `--help` to print the command syntax and available options.

The exchange-rate series key is built from the two currency inputs as
`D.<currency>.<currency-denom>.SP00.A`. The default is daily (`D`) USD/EUR
data.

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
export CHOP_FOREX_CURRENCY="GBP"
export CHOP_FOREX_CURRENCY_DENOM="EUR"
export CHOP_FOREX_START_PERIOD="2025-01-01"
export CHOP_FOREX_END_PERIOD="2025-01-31"
export CHOP_FOREX_OUTPUT="json"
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

See the [operator guide](index.md) for development and service startup.
