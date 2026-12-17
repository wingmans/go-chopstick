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
| Security | Internal ID and unique ISIN identify an instrument. CUSIP, FIGI and share class describe it. |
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
import. The `constituents import` command below loads index membership.

## Browse stock indexes

Open **Register → Indexes** to browse dated S&P 500 and Nasdaq-100
constituents. Each company row shows its member tickers and links to its
company profile and local filings. The changes panel compares the selected
snapshot with the previous retained observation.

With a current Register database, seed the S&P 500 from an existing set file
and import the dated Nasdaq-100 baseline:

```sh
./bin/constituents import data/sets/sp500.json
./bin/constituents import golden/nasdaq100-2026-11-02.json
```

The baseline uses the symbols published by Nasdaq as of November 2, 2026,
with CIKs and company names matched through the SEC ticker directory.
[Nasdaq constituent snapshot][ndx-constituents] · [SEC tickers][sec-tickers]

Schedule `./bin/constituents sync` externally for S&P 500 updates. The command
fetches one snapshot and reports additions, removals, and ticker renames.
Import later Nasdaq-100 snapshots as reviewed JSON in the same format.

Keep `data/cache/constituents/` when recreating `register.db`. Full
`./bin/chop register reprocess` restores the index history and each latest
set file. Run `./bin/constituents reprocess` to replay only constituents, or
add `--index sp500` or `--index nasdaq100` for one index. If no archive exists
yet, seed it with the import commands above.

[ndx-constituents]: https://www.nasdaq.com/docs/global-indexes/NDX
[sec-tickers]: https://www.sec.gov/files/company_tickers.json


## Comparing snapshots

Each index has one snapshot per observation date and one member per
normalized ticker in the snapshot. The archive uses
`data/cache/constituents/<index>/<date>.json`. Snapshots must
include a date, source URL, and 500–550 members for `sp500` or 100–110
for `nasdaq100`. Identical snapshots can be replayed. Conflicting
snapshots for the same date are rejected.

During S&P 500 sync, a member missing both MIC and ISIN can inherit them
from a single confirmed listing matching its CIK and normalized ticker
on the snapshot date. Replay uses the identifiers in the archived file.

The first snapshot is the baseline. Compare consecutive snapshots by ISIN
when unique on both sides. A shared unique ISIN with a new ticker is a
rename. Match the rest by CIK and ticker unless both known ISINs differ.
This prevents an added identifier from appearing as a membership change
and lets a single share class enter or leave independently. Dates mark the
first observed change. Official effective dates require separate evidence.

See the [Register import measurements](register-import-notes.md) for a
dated example of snapshot size and the trade-offs of filtering filers.
