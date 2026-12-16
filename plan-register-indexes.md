# Browse stock indexes from Register

## Summary

Add an **Indexes** link on `/register` that opens `/register/indexes`. Start
with **S&P 500** and **Nasdaq-100**. Each index opens an alphabetical company
list with all its member tickers on one row and links to the company and its
local filings.

Keep dated constituent snapshots in `register.db`. Compare each snapshot
with the previous one to see which securities came in or went out.
An external scheduler calls the CLI periodically. Each scheduled refresh
runs once and exits.

## Database and membership history

| Table | What it records |
| --- | --- |
| `indexes` | Stable ID (`sp500` or `nasdaq100`), display name, and provider |
| `index_snapshots` | Index ID, observation date, and source URL, with one snapshot per index and date |
| `index_members` | Snapshot ID, normalized ticker, CIK, source name, optional exchange MIC and ISIN, with one row per ticker in a snapshot |

Use `STRICT` tables and named constraints in the existing Register schema.
Write each validated snapshot and its members in one transaction through
`sqlc`. A CIK can appear on several member rows and can be stored before its
company profile is available in Register.

Add optional `mic` and `isin` fields to the retained JSON member format and
store them on the member row. MIC identifies the listing venue and ISIN
identifies the security. Use values from reviewed source evidence or a
confirmed Register mapping for that listing on the snapshot date. Omit
unknown values in the input and store them as `NULL` in SQLite. Replay uses
the values retained in each snapshot.

Match members by ISIN when it identifies a single row in both snapshots.
For the remaining rows, match by `(CIK, ticker)` unless both rows have
different known ISINs. This treats a ticker rename with a shared ISIN as a
symbol change and a newly supplied ISIN on an unchanged row as enrichment.
The first snapshot establishes the baseline. A later snapshot can add or
remove a share class while the company stays in the index. Change dates
describe when we first observed the difference. Keep the full snapshots
and derive the changes from them.

## Commands and browser

- `./bin/constituents sync` fetches S&P 500 through the existing source
  workflow, retains the dated JSON, updates SQLite and the current set file,
  and prints additions, removals, and confirmed ticker renames. Keep the
  existing bare command as shorthand.
- `./bin/constituents import <file>` applies a reviewed snapshot in the
  existing set JSON format. Use it to seed the current local S&P 500
  snapshot and to load dated Nasdaq-100 constituent files. Prepare one real
  Nasdaq-100 baseline from a published list, using its stated date and SEC
  CIKs. Periodic Nasdaq-100 updates use the same command when a new reviewed
  snapshot is available.
  [Nasdaq’s published constituent list][nasdaq-constituents]
- `./bin/constituents reprocess` reads
  `data/cache/constituents/<index>/<date>.json` offline, updates Register,
  and restores the latest `data/sets/<index>.json`. Support `--index` for
  a targeted replay. Full `chop register reprocess` calls the same replay
  logic. Identical inputs are safe to rerun. Reject conflicting same-date
  files and incomplete or invalid snapshots before they can change membership.
- `/register/indexes/<index>` shows the latest snapshot by default, with a
  selector for retained dates, a name or ticker filter, and an **Added /
  Removed** section for the selected snapshot. Link **Company** to
  `/register?cik=…` and **Filings** to `/filings?cik=…`. Alphabet shows
  `GOOG` and `GOOGL` together. Berkshire shows `BRK-B`, the member ticker
  in the source.

## Effective date

Add the **official effective date** later when a source supplies it. Keep it
distinct from when we observed the change.

## Review and rollout

1. Review schema and CLI first. Verify a baseline, an addition, a removal,
   a share-class-only change, a ticker rename with a shared ISIN, and a
   reused ticker with a different ISIN. Check that a newly supplied MIC or
   ISIN on an unchanged row produces no membership change. Verify a rejected
   snapshot, an identical rerun, and an offline rebuild that restores both
   indexes and their current set files.
2. Review the browser with both indexes. Check Alphabet’s grouped row,
   Berkshire’s single member ticker, historical snapshot selection, and
   both CIK links.
3. Use the current v1 schema. Recreate `register.db` with
   `chop setup --register` and replay retained inputs when ready to roll out.
   Point the external schedule at `./bin/constituents sync` for S&P 500.

[nasdaq-constituents]: https://www.nasdaq.com/docs/global-indexes/NDX
