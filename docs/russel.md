# Russell 1000 and Russell 2500 holdings and price ingestion

`chop constituents` lists sources, syncs holdings and
handles reviewed Register snapshots. Russell sync saves one immutable
JSON file per change in each fund's enriched holdings. It compares
SHA-256 with the last accepted version. An unchanged run writes nothing.

[Russell price ingestion](#russell-price-ingestion)
reads those snapshots directly. Repeat `--set` to combine funds with each
other or with published sets. Yahoo supplies stock and ETF prices.

## Source and coverage

Use iShares fund holdings as **proxies** for index membership. Label the
fund, source URL and observation date in every snapshot. These files cannot
establish official FTSE Russell membership or effective dates.

| CLI index | Fund | Input | Table to use |
| --- | --- | --- | --- |
| `russell1000` | [IWB][iwb] | [Holdings CSV][iwb-csv] | Equity holdings |
| `russell2500` | [SMMD][smmd] | [Holdings CSV][smmd-csv] | Expanded equities |

The December 16, 2026 [SMMD download][smmd-csv] has two tables for the
same date. The first holds IWM as an equity position. The second lists
underlying securities and repeats direct holdings. Taking the first table
alone misses securities. Combining them double-counts holdings.

## Constituents CLI

Use [`chop constituents`][cli] under Market data. Running it without a
subcommand shows help. Use `list` to see all available sources offline,
even before setting up Register or starting the gateway.

```sh
./bin/chop constituents list
./bin/chop constituents sync --index russell1000
./bin/chop constituents sync --index russell2500
./bin/chop constituents sync --index russell1000 --index russell2500
```

| Index | Source | Operations | Destination |
| --- | --- | --- | --- |
| `sp500` | Wikipedia and SEC | sync, import, reprocess | Register and sets |
| `nasdaq100` | Reviewed JSON | import, reprocess | Register and sets |
| `russell1000` | iShares IWB and SEC | sync | Raw JSON |
| `russell2500` | iShares SMMD and SEC | sync | Raw JSON |

For Register workflows, use the following commands.

```sh
./bin/chop constituents sync
./bin/chop constituents import golden/nasdaq100-2026-11-02.json
./bin/chop constituents reprocess --index nasdaq100
```

## Acquisition and storage

1. Sync defaults to `sp500`. Run it separately from Russell sync. Repeat
   `--index` for both Russell funds. Reject unknown or repeated indexes
   and incompatible Wikipedia or output overrides before requests.
   Import and replay apply only to Register indexes.

2. Both funds use the [gateway][gateway] with a 30-second timeout
   and share the one-request-per-second limit for iShares.
3. The command loads the SEC directory once. A directory failure stops
   the run before writes. Each fund is processed separately. A failed
   fund keeps its prior history and the command exits nonzero.
4. Each summary gives the index, fund, observation date, equity and
   resolution counts, digest prefix, path and outcome. For unchanged
   data it distinguishes the retained version from the observation date.

## Parsing and identity

The reader checks the fund, date, table headers and row widths.

- Recognize each table by its headers. In the inspected [IWB file][iwb-csv],
  use `Market Weight` for the percentage. In [SMMD][smmd-csv], use
  `Weight (%)` and identify the expanded section by `Shares` in place of
  `Quantity`, matching fund and date, and absence of the IWM fund position.
  Reject missing or ambiguous sections. Never concatenate tables.
- Keep equities with zero or undisclosed weights. A reported zero becomes
  `"weight_pct": "0"`. A dash in the weight column leaves the field
  absent. Exclude cash, collateral and derivatives. Validate columns,
  row widths, date, identity and duplicate securities. Accept 900–1,150
  IWB equities and 2,250–2,750 expanded SMMD equities as a check against
  incomplete downloads.
- Distinct unlisted positions can share a ticker. For example, SMMD
  reports ADRO for both a position and its contingent value right.
  Preserve both names. Reject repeated nonempty ISINs or CUSIPs.
  Reject duplicate listed tickers except for
  [paired IWB positions][holdings-guide].
- Share classes stay separate. A ticker gets a CIK only when the
  normalized ticker uniquely identifies an issuer. Ambiguous and
  unresolved holdings stay in the snapshot without a CIK.

## Raw JSON and versioning

With the default data root, snapshots use these paths.

```text
data/raw/constituents/russell1000/<as-of>_<fetched-utc>_<sha256>.json
data/raw/constituents/russell2500/<as-of>_<fetched-utc>_<sha256>.json
```

A version records the source, dates, counts, digest and enriched
holdings. An unchanged digest leaves the previous file intact.
Corrections on the same day can create new versions. A market value
change alone can produce a new file without a membership change.
The [Register browser][register] shows the latest version per date.
Unresolved rows have no company link. See the [Russell backlog][backlog]
for outstanding membership and effective-date questions.

## Russell price ingestion

For each fund the newest observation and then UTC fetch time determine
which local version to use. Dates can differ across funds. Missing,
damaged or empty selections stop the run before downloads. Refresh
the snapshots explicitly with `chop constituents sync`.

Prices include listed securities with valid tickers, names and unique
SEC matches.
Select paired IWB positions once using the name with a reported weight.
Preserve separate share classes. Count and report excluded rows once
per fund, including missing or ambiguous CIKs, invalid ticker spellings
and unlisted positions. Keep the raw files intact.

After [saving the holdings][holdings-guide], check the combined selection
offline, then sync the desired sets.

```sh
./bin/chop prices status --set russell1000 --set russell2500
./bin/chop prices sync --set russell1000 --set russell2500
./bin/chop prices sync --set sp500 --set nasdaq100 \
  --set russell1000 --set russell2500
```

One symbol is scheduled once across sets. Sync warns and skips a
conflicting issuer while other symbols continue. See the [market
guide][market-guide] for status, replay and repair behavior.

Benchmarks are price-only instruments. ETF returns can differ from
official index returns. Use `--ticker` to select just the benchmarks.

| Set | Benchmark | Instrument |
| --- | --- | --- |
| `sp500` | `^GSPC` | Index |
| `nasdaq100` | `^NDX` | Index |
| `russell1000` | `IWB` | ETF |
| `russell2500` | `SMMD` | ETF |

To sync just the two funds, run

```sh
./bin/chop prices sync --set russell1000 --set russell2500 \
  --ticker IWB --ticker SMMD
```

The [integration review][review] includes the source checks and tests.

[review]: ../engineering/audits/russell-integration.md
[backlog]: ../TODO.md#russell-constituents
[holdings-guide]: register.md#russell-holdings
[market-guide]: market-inspection.md
[cli]: ../cmd/chop/constituents.go
[gateway]: outbound-gateway.md
[register]: register.md#comparing-snapshots
[iwb]: https://www.ishares.com/us/products/239707/ishares-russell-1000-etf-iwb
[smmd]: https://www.ishares.com/us/products/288024/ishares-russell-2500-etf
[iwb-csv]: https://www.ishares.com/us/products/239707/ishares-russell-1000-etf/latest-holdings.csv
[smmd-csv]: https://www.ishares.com/us/products/288024/ishares-russell-2500-etf/latest-holdings.csv
