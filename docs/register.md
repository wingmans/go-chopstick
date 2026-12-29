# Securities register

`chop setup --register` provisions the register database. With the
outbound gateway running, sync the SEC filer profiles and SIC titles.

```sh
./bin/chop setup --register
./bin/chop register status
./bin/chop register sync
```

`register sync` imports retained SEC files before checking for today's files
in `data/cache/register/sec/`. The filenames are `submissions-YYYY-MM-DD.zip`
and `sic-codes-YYYY-MM-DD.html`, with dates in UTC. `register reprocess` reads
those files offline, then scans `data/cache/filings/` across issuers for
filing profiles and [calendar events](calendar.md). Finally it restores
index snapshots and current sets. With `--source submissions` or
`--source sic-codes`, the command only processes that SEC source. The same
filter applies to `status` and `sync`.

The `codes` table holds the newest SIC list, with a four-digit code and a
label. Earlier SIC lists remain in the cache.

Open **Register** in `chop-web` to search by company name prefix, ticker, or
SEC SIC code. `register report` shows distinct-security coverage.

Company profiles show the active tickers of confirmed securities for the
selected date. If none are available, the profile labels ticker matches
from the latest snapshot of each index on or before that date. These
matches do not create security links.

Filing processing adds website links from annual reports and fiscal year-end
dates from 8-K headers. For a targeted filing replay, use the parse command.

```sh
./bin/chop parse --set sp500 --from-year 2025 --form-type 10-K --form-type 8-K
```

To reset the register during development, stop register writers, remove
`data/register.db` and its SQLite sidecars, and run `chop setup --register`.
Retain the SEC cache to restore it with `chop register reprocess`.

## Identity and history

A filer profile can exist without a security. The SEC importer reads
`CIK##########.json` entries, including former names, SIC, addresses,
contact fields, and fiscal year-end. It skips supplemental history files.
The full ZIP retains tickers, exchanges, and filing histories. Sync does
not turn those fields into security or listing rows. Filing profiles are
stored separately by CIK, date, and accession. Replay checks 8-K, 10-K,
20-F, and 40-F submissions and amendments.

The web profile can display a local SVG from `data/logos/<10-digit-cik>.svg`.
The file is optional. CIK lookup and ISIN reference lookup both accept an
as-of date.

The [Register schema](../internal/register/sql/schema.sql) separates these
records so a name change, new share class, or new venue can be represented
without losing earlier evidence.

| Record | Identity and interpretation |
| --- | --- |
| Filer | CIK and observation date identify a profile snapshot. |
| Entity | Internal ID identifies a legal entity. LEI is a separate identifier. |
| Security | Internal IDs identify securities. Known ISINs are unique. |
| Listing | Ticker and MIC identify a venue listing over a date interval. |
| Association | Links a security, entity, CIK and role to dated evidence with candidate or confirmed status. |

For example, Alphabet's GOOG and GOOGL can share a CIK while representing
distinct share classes. A depositary receipt can reference an underlying
security with a unit ratio. A ticker alone cannot resolve a historical
holding after symbol reuse.

Listings and associations include `valid_from` and exclude `valid_to`.
An empty end date leaves the interval open. A delisting on one venue
does not establish cancellation of the security. An index removal only
establishes a membership change.

Use `chop register report --as-of 2026-12-04` to count distinct securities
by mapping status. Dates default to today in UTC. Candidate-only mappings
can conflict. A snapshot member, a filer and a confirmed security mapping
are different counts. The Register CLI has no curated security batch
import. The `chop constituents import` command below loads index membership.

## Map ownership securities offline

Preview the match counts or inspect individual decisions. Both commands
read the local caches, `ownership.db` and Register without downloading data.

```sh
./bin/chop register map-ownership
./bin/chop register map-ownership --verbose
```

The command uses the newest dated `cache/openfigi/YYYY-MM-DD/` directory
and the most recent SEC submissions ZIP on or before that date. Each
`ID_CUSIP`, `ID_CINS` or `TICKER` request file pairs with its response by
base name and array position. A missing response or unequal batch length
stops the run. Missing lookups and cached misses are counted separately.

Each distinct 13F identifier filed by the lookup date gets one decision.
Confirmation requires all of the following.

- A single share class, one exact SEC listing with a recognized exchange,
  and matching US equity results for the identifier and ticker. The two
  lookups must agree on the composite and share-class FIGIs, ticker,
  security type and name.
- A Schedule 13D/G linking the same identifier and issuer CIK by that
  date, with no competing issuer. The first two normalized words of the
  SEC and OpenFIGI names must match after removing a leading “The”.
- No competing identifier for the class or conflicting Register entry.

**Upgrade once before applying.** Older Register databases require ISINs.
Follow the [Register reset and replay instructions](#securities-register)
before writing to those databases. Keep the ownership database and the
OpenFIGI, SEC, filing and constituent caches. Setup alone leaves an
existing schema unchanged.

```sh
./bin/chop register map-ownership --apply
./bin/chop register report
```

Only confirmed matches enter Register. Rerunning the command leaves
matching rows unchanged. Run it separately after a Register replay.
The security retains its share-class FIGI and instrument type. The listing
retains its US composite FIGI. Source fields identify the cache files,
one-based response rows, SEC profile and Schedule accession.

Links start on the OpenFIGI observation date. They do not establish who
issued a security in an earlier quarter. Keep ETPs separate from direct
company shares. The preview counts identifiers, while `register report`
counts stored securities as of the requested date.

## Browse stock indexes

Run `./bin/chop constituents list` to see the supported indexes, data
sources, operations and destinations. The list works offline without
a Register database. Update older scripts to use `./bin/chop constituents`
with an explicit subcommand such as `sync`.

Open **Register → Indexes** to browse the S&P 500, Nasdaq-100,
Russell 1000 and Russell 2500. Search matches the start of a company name
or ticker, ignoring case. Select a snapshot date to compare it with the
previous retained date. Companies with a CIK link to their profiles and
local filings.

The Russell pages use [saved ETF holdings](#russell-holdings). They show
the latest verified revision for each date, including unlisted holdings
and separate rows for unresolved CIKs. The changes panel compares ETF
holdings. It cannot establish official index membership changes.

With a current Register database, seed the S&P 500 from an existing set file
and import the dated Nasdaq-100 baseline:

```sh
./bin/chop constituents import data/sets/sp500.json
./bin/chop constituents import golden/nasdaq100-2026-11-02.json
```

The baseline uses the symbols published by Nasdaq as of November 2, 2026,
with CIKs and company names matched through the SEC ticker directory.
[Nasdaq constituent snapshot][ndx-constituents] · [SEC tickers][sec-tickers]

Schedule `./bin/chop constituents sync` externally for S&P 500 updates.
The command fetches one snapshot and reports additions, removals and
ticker renames. An explicit `--index sp500` selects the same workflow.
Import later Nasdaq-100 snapshots as reviewed JSON in the same format.

S&P 500 sync checks each Wikipedia ticker and CIK against the SEC directory.
If both are absent, sync can reuse the company name from the latest Register
S&P 500 snapshot dated today or earlier when the pair matches exactly.
It logs a warning with the ticker, CIK and snapshot date. A conflicting SEC
listing or an unverified pair blocks publication. Sync reports all such
discrepancies together and leaves the published set unchanged.

Keep `data/cache/constituents/` when recreating `register.db`. Full
`./bin/chop register reprocess` restores the index history and each latest
set file. Run `./bin/chop constituents reprocess` to replay only constituents.
Add `--index sp500` or `--index nasdaq100` for one index. If no archive exists
yet, seed it with the import commands above.

[ndx-constituents]: https://www.nasdaq.com/docs/global-indexes/NDX
[sec-tickers]: https://www.sec.gov/files/company_tickers.json


## Comparing snapshots

Each reviewed S&P 500 or Nasdaq-100 set has one snapshot per observation
date and one member per normalized ticker. The archive uses
`data/cache/constituents/<index>/<date>.json`. Snapshots must
include a date, source URL, and 500–550 members for `sp500` or 100–110
for `nasdaq100`. Identical snapshots can be replayed. Conflicting
snapshots for the same date are rejected.

During development, correct the dated JSON file in the archive, recreate
`register.db`, then run `./bin/chop register reprocess`. Get the maintainer's
approval before changing an existing ticker's CIK in the archive.

During S&P 500 sync, a member missing both MIC and ISIN can inherit them
from a single confirmed listing matching its CIK and normalized ticker
on the snapshot date. Replay uses the identifiers in the archived file.

The first snapshot is the baseline. Compare consecutive snapshots by ISIN
when unique on both sides. A shared unique ISIN with a new ticker is a
rename. Match the rest by CIK and ticker unless both known ISINs differ.
This prevents an added identifier from appearing as a membership change
and lets a single share class enter or leave independently. Dates mark the
first observed change. Official effective dates require separate evidence.

See the [Register import measurements][register-import-notes] for a
dated example of snapshot size and the trade-offs of filtering filers.

## Russell holdings

Use the iShares IWB and SMMD equity holdings as proxies for the Russell
1000 and Russell 2500. These funds cannot establish official membership
or effective dates. For SMMD, sync reads the expanded holdings to include
the securities underlying its IWM position without counting them twice.

Run `make gateway-start` to apply the
[iShares gateway rule](outbound-gateway.md#policy). Select either fund or
request both with a single SEC directory fetch.

```sh
./bin/chop constituents sync --index russell1000
./bin/chop constituents sync --index russell2500
./bin/chop constituents sync --index russell1000 --index russell2500
```

Each fund reports `written`, `unchanged` or `failed`. A failed SEC lookup
stops both downloads. A failed fund leaves its own history intact and the
command exits with an error after processing the other fund.

The CLI keeps all equities. A reported zero becomes `"weight_pct": "0"`.
When iShares supplies `-`, the snapshot omits `weight_pct`. Unlisted
positions with distinct names can share a ticker, including a security
and its contingent value right. The CLI assigns a CIK only when the
normalized ticker matches one issuer. Unmatched and ambiguous tickers
count separately.

IWB can list two positions under the same ticker and exchange, as it did
for SYY on 2026-12-17. Sync retains both when the names differ, exactly one
has a reported weight and neither has an ISIN or CUSIP. Register compares
these positions by name as well as ticker and CIK. Price selection uses
the weighted name once per ticker and CIK. The market values stay separate.

Snapshots live under `CHOP_DATA_DIR`, which defaults to `data/`.

```text
raw/constituents/<index>/<as-of>_<fetched-utc>_<sha256>.json
```

Sync verifies the latest file and skips a write when the enriched holdings
have the same SHA-256, even on a new date. The summary shows the observed
date and retained path. Changes to weights, market values or CIKs can
create a new version without a membership change. Same-day corrections
keep earlier files. Older source dates are rejected.

Russell sync writes only raw JSON. It leaves the Register database, archive
and published sets untouched.
[Price commands](market-inspection.md#russell-holdings) read the latest
verified snapshot for each requested fund directly.

[register-import-notes]: ../engineering/audits/register-import-notes.md
