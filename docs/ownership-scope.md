# Ownership pipeline scope

## Choosing a command

| Task | Command | Input |
|---|---|---|
| Check running queues | `chop status` | Running ingest worker |
| Check [filing coverage](#check-coverage) | `chop ownership status --verbose` | Local indexes, cache and outcomes |
| [Download queued history](#resume-queued-history) | `chop ownership resume` | Existing queue and gateway |
| [Reprocess cached inputs](#replay-cached-filings) | `chop ownership replay` | All dates in the local cache |
| [Select older filings](#load-older-history-explicitly) | `chop ownership backfill` | Master index and explicit filters if supplied |
| [Rank managers](#institutional-holders) | `chop ownership holders --cik …` | Issuer CIK |
| [Investigate disclosures](#disclosure-quality) | `chop ownership quality` | Local 13F records |

Use the [cheat sheet](cheat-sheet.md#daily-sec-workers) for terminal
setup. Open [investor reports](#investor-reports) in the web viewer.

## Reading disclosures

Report holdings as disclosed, with their event or report date and filing
date. A missing filing or earlier position leaves uncertainty. An opening
balance cannot be inferred from a transaction delta alone.

- Forms 3, 4 and 5 describe insider holdings and transactions. A reported
  post-transaction balance can establish a new baseline. The latest view
  keeps derivative and non-derivative positions, direct and indirect
  ownership, and distinct ownership descriptions separate.
- Structured Schedule 13D/G reports record beneficial ownership. The latest
  view ranks each issuer, owner and security by event date, filing date,
  then accession. Adding successive disclosures would double count.
- 13F-HR describes a manager's quarterly positions. Changes between reports
  do not identify trade dates. A 13F-NT notice indicates reporting elsewhere
  and cannot establish a zero position. For each manager and period, the
  effective view takes the latest non-additive position report and includes
  subsequent NEW HOLDINGS amendments. A restatement replaces the baseline.

These families can overlap. Keep their totals separate. A manager's CIK
does not identify every issuer held, and a holding in an ETF does not
describe that ETF's constituent portfolio.

## Investor reports

Search for a 13F manager by name or CIK under Ownership. The directory
shows up to 25 matches from local filings across all company sets.
Open `/ownership/investors/{cik}` for the latest reported quarter.
The table compares quantities with the immediately preceding quarter and
links to the local filing viewer. It keeps option types, principal amounts
and share classes separate. Weights use all disclosed rows for the quarter.
The [SEC's Form 13F instructions][units] changed the reporting unit from
thousands to dollars for filings made on or after January 3, 2023.

Processing checks each filing's row sum against its summary in the
original units. Even a one-unit discrepancy can accompany a much
larger scale error. A mismatch in any selected filing hides USD values
and weights for that quarter. Affected lists use issuer order, including
positions no longer reported when the previous quarter is affected.
The company page and terminal report also withhold that manager's USD
values for the affected quarter.

A restatement replaces earlier filings for the quarter. Values return
when the effective baseline and all subsequent additions reconcile
individually. An addition cannot cancel an earlier discrepancy.
If a complete disclosure has only small differences (at most half the
number of rows per filing), the report notes possible rounding unless
the peer comparison indicates a unit error. Values stay withheld.

Share changes require complete quantities in both quarters. The investor
page [adjusts for supported splits](ownership-corporate-actions.md) and
flags uncertain comparisons for review.
Missing baselines, row count mismatches, combination reports,
confidential omissions and placeholder rows in zero-entry filings
prevent comparisons. A changed class description is shown alongside the
prior label when the CUSIP, amount type and option type identify exactly
one position in each quarter.

A notice can point to a reporting manager's entire portfolio. Only one
identified manager with holdings for that same quarter can resolve it.
When same-day filing order differs from SEC acceptance order, review
both filings. The selected baseline still follows filing date and accession.

### Estimated 13F values

Even a filing that balances can use the wrong units. Processing compares
each manager's implied prices with those in other local disclosures for
the same quarter.

1. For each CUSIP, sum share values and quantities before dividing.
   Exclude options, principal amounts and placeholder CUSIPs. Apply the
   unit convention for each filing date.
2. Look at up to 16 managers in CIK order per CUSIP. Exclude the subject
   manager. Use only complete, reconciled standalone baselines or
   restatements. A later notice or additive amendment excludes that
   manager as a reference. Each manager contributes one price.
3. Require at least three peers and at least two thirds of the reference
   group within 10% of the median. Flag a portfolio when either price
   is 900 to 1,100 times the other for at least five CUSIPs and at least
   80% of all comparable CUSIPs in the same direction.
4. Show an **estimate** only when every comparison indicates a low value
   and a single complete shares-only filing under the dollar convention
   balances exactly. Options and principal prevent estimation. Multiply
   its filed values by 1,000 for display. Weights use the same multiplier
   in numerator and denominator. Other flagged portfolios show a warning
   with USD and weights withheld.

These thresholds are Chopstick's judgement. Sparse data can leave a unit
error undetected. Unflagged values follow the filing convention. Processing
refreshes affected decisions when peers or amendments arrive. Estimates
never enter the source data or peer comparisons. Shares, changes and
% Out are independent of the estimate.
See the [Duquesne review][valuation].

[units]: https://www.sec.gov/rules-regulations/staff-guidance/frequently-asked-questions-about-form-13f
[valuation]: ownership-plan.md#step-14a--duquesne-and-13f-values-2026-12-26

## Disclosure quality

Run `chop ownership quality` offline to review local 13F records. The
summary counts current manager portfolios by quarter. A manager may
appear in several categories. Local failures count filings separately.
Use `ownership status --verbose` to check index and acquisition coverage.

```sh
./bin/chop ownership quality
./bin/chop ownership quality --issue scale
./bin/chop ownership quality --cik 1536411 --quarter 2026-09-30
./bin/chop ownership quality --cik 1536411 --verbose --csv > duquesne.csv
```

- `--issue` accepts `all`, `gap`, `disclosure`, `count`, `value`, `scale`,
  `order` and `placeholder`. Check missing inputs and unresolved notices
  locally. Confidential omissions and combination reports can limit
  coverage without indicating a filing error.
- `--cik` takes a manager CIK. Review filing dates, acceptance times,
  accession links, summary counts, sums and any resolving restatement.
  The difference is the row sum minus the filed total in original units.
- `--verbose` lists issues. With a manager CIK it expands the current
  portfolio's share comparisons, including the peer prices and sources.
  `--csv` writes a row per filing or, for expanded evidence, per security
  and peer. Repeated filing totals in those rows must only be counted once.
  A scale warning is a screening result. Review the linked documents
  before deciding whether to contact the SEC. Nothing is sent.

## Institutional holders

In **Ownership**, select a company ticker to see its 13F holders. Use
Previous and Next to change the quarter. Each manager name opens the
latest portfolio report. The dates under Filed open the source filings
for the displayed position. The issuer evidence link opens the Schedule
13D/G filing that supports the CUSIP match. The quarter selection leaves
the separate beneficial ownership and insider sections unchanged.

Use an issuer CIK and a calendar quarter end. Without `--quarter`, the
command selects the last completed quarter in UTC. The report works
offline. The ownership database supplies positions and dated Schedule
classes. Register checks splits. Percentages also require parsed financial
data. Opening the original Schedule still requires the raw file.

```sh
./bin/chop ownership holders --cik 1018724 --quarter 2026-09-30
./bin/chop ownership holders --cik 1652044 --quarter 2026-06-30 --verbose
```

Each CUSIP has its own ranking, manager count and reported share sum.
Schedule 13D/G evidence must link that CUSIP to a single issuer by the
position date. A later 13F disclosure can still report that position.
Conflicting issuer links are withheld. The report does not backdate
today's ticker or combine share classes.

When several tickers share a CIK, the company page shows the issuer
name alone. An exact ticker search in Filings keeps the selected ticker.

- The table ranks each manager's latest reported shares across the two
  quarters. A stale row comes from the preceding quarter when a complete
  newer portfolio is unavailable. A complete portfolio omitting the
  security removes it from the table. Counts and sums include only
  positive share positions in the selected quarter.
- Only share rows without puts or calls contribute. The report uses the
  same restatements, additions and summary checks as investor reports.
  Notices add no holdings. The filing date column shows the last filing
  contributing to the position. Use `--verbose` for class descriptions
  and paths to the local investor and filing pages.
- Partial portfolios contribute disclosed shares. Shared discretion,
  other managers and possible duplicate additions can inflate sums.
  Matching quantities and values across amendments trigger a warning.
  Both source rows remain visible in the underlying filings.
- Change is the difference in shares between two comparable positions.
  A dash means unavailable. Changes are withheld for partial portfolios,
  possible repeated additions, conflicting explicit class labels, a
  local split in the interval or missing calendar data. If the calendar
  cannot be read, both reports retain shares and exact percentages, warn
  and withhold changes and estimates of shares outstanding. A value
  mismatch hides reported USD while preserving valid share quantities.
- The partial coverage warning uses the latest saved 13F backfill
  interval. Clearing it requires a [verified index window][window]
  from the position date through the end of the following quarter
  and successful processing of every listed 13F. Later amendments
  can still change the results.

[window]: #verifying-the-13f-index-window

The CLI and web read the same [validated portfolios](ownership-portfolios.md).
Processing commits each filing and the affected portfolios together.
The next report sees the correction without a web restart. Databases
created before this schema change need recreation and a replay of the
ownership inputs. Keep the original filing cache intact.

### Percentage of shares outstanding

**% Out** divides a manager's disclosed shares by shares outstanding for
that class at the position's period end. Stale rows use their own quarter.
The figure describes the reported position. Shared reporting and partial
coverage make summing these percentages unreliable.

Both reports show the share count and observation date for each period.
Click the date on the company page to inspect the financial filing. The
terminal prints its accession. An **est.** label marks the closest earlier
count within 90 days. Estimates require local split history and no active
split between the observation and period end. A later filing may report an
earlier observation. A later observation never fills a gap.

The report uses the analysis index and parsed 10-K and 10-Q filings,
including amendments. Processing saves the Schedule 13D/G class with its
accession after checking the issuer, security and CUSIP. It strips
recognized dollar par-value wording. Each quarter uses the latest Schedule
filed by quarter end. If that filing names multiple CUSIPs or leaves the
class ambiguous, the report withholds the percentage.
An unclassified common share count requires a single dated CUSIP and no
competing class evidence. For a named class, the XBRL member must match.
Repeated facts count once. Compatible rounded values yield to the most
precise count.

Class warnings apply to each quarter separately. When the Schedule names
a class, a manager reporting another class for that CUSIP loses its
percentage and share change. For a verified single-class count with a
generic Schedule, competing 13F letters disqualify rows claiming either
letter. Other managers can still show percentages. A generic Schedule
for multiple classes leaves all percentages unavailable. A majority
of managers cannot establish a class.

Flagged positions retain their filed CUSIP, shares and source links.
The reported totals still include those current positions. Review the
flags before interpreting a total as shares of one class.

The GAAP common-stock equity component can support a generic share count.
Subsidiary counts are excluded. A separate class breakdown within that
component blocks a generic match. If the filing reports positive treasury
shares, the component must agree with same-date issued shares less
treasury shares at the reported precision. This check never supplies a
missing count. Without treasury evidence, a component series that conflicts
with a direct count cannot fill dates lacking a direct observation in
that filing. Conflicting counts on the same date remain subject to review.

A dash means the percentage is unavailable. Look above the table for
missing data, ambiguous classes, conflicting counts or split warnings.
Individual rows also omit percentages for possible repeated amendments,
class conflicts or positions exceeding the outstanding count. A dollar
value mismatch alone leaves the percentage available.

## Acquisition and parser support

Ownership acquisition covers Forms 3, 4 and 5, structured Schedules 13D/G,
13F-HR holdings, 13F-NT notices and their amendments across all issuers.
The [form registry](../internal/edgar/ownership/forms.go) defines parser
support. Financial filings retain their own company set and start year.

Normal ingest downloads Atom discoveries, scheduled daily and weekly
index discoveries, and on-demand requests. Scheduled catch-up stays live
even when an index publishes a filing late. The polling store deduplicates
accessions before publishing. Amendments have separate accessions.

By default, startup queues no new ownership history. To select history
from the local master index, give ingest an inclusive SEC filing date.

```sh
./bin/chop ingest run --from-date 2026-06-30
```

Use `CHOP_OWNERSHIP_FROM_DATE` to share the start date across invocations.
The flag takes precedence over the process environment and then `.env`.
Leave the setting unset for daily ingest only. The financial start year
has no effect on ownership selection. Dates from the saved monitoring
start onward remain with scheduled discovery.

The date stays fixed across quarter boundaries. It selects filings by
publication date. Reports use the period in each submission. A late
amendment may need an older baseline. Changing the date leaves already
queued downloads and stored filings intact.

### Resume queued history

Start the [daily workers](cheat-sheet.md#daily-sec-workers). If the
history consumer is missing after an upgrade, run `./bin/chop doctor repair`
with NATS running. Ingest also transfers older automatic selections from
Downloads to Ownership history. Use `./bin/chop status` and let Selection
and the initial transfer finish before interpreting an empty queue.

When ready, run this in another terminal.

```sh
./bin/chop ownership resume
```

The command drains the history queue and exits. Press `Ctrl+C` to pause
history alone. Run the same command to continue. Existing raw files and
current parser outcomes are reused. The process worker can finish parsing
after the download command exits. Check coverage separately.

If a retry publishes the filing but cannot clear the previous download
failure, the command reports the error and requests redelivery. Once
the polling database is writable again, run the same command. It can
reuse the cached filing and clear the failure. Moving work into the
history queue alone leaves the failure open.

Full `chop backfill` and `chop rebuild edgar` use the same ownership date
setting for discovery and drain both download queues. The separate
`chop ownership backfill` imports from an index directly. Use
`ownership resume` for the paused queue. It takes no date filter.

### Replay cached filings

If your ownership database predates the `schedule_class` column on
`beneficial_reports`, recreate it and replay the cache before switching
workers and readers. Replay alone cannot update the schema.

For a missing database, first run `./bin/chop setup --ownership`.
Then run `./bin/chop ownership replay`. Replay reuses completed filings,
retries failures and can replace outdated outcomes. It never deletes
or recreates the database.

Replay scans accession-named `.txt` files in `cache/filings` under
`CHOP_DATA_DIR`. It reads SEC headers to identify ownership forms across
all dates, including filings absent from the local indexes. It ignores
`CHOP_OWNERSHIP_FROM_DATE`. No gateway, NATS, workers or downloads are
needed. Use `--cache-dir` and `--database` to override the local paths.

Each filing commits independently. Press Ctrl+C to interrupt and rerun
the command to resume. Replay checks the accession in the filename
before opening the submission. It assumes retained files are immutable
and skips completed outcomes for the current parser version without
verifying file contents.
Check stderr for unreadable headers and failed filings.

At the default log level, replay reports progress on stderr about every
10 seconds between files. The final summary goes to stdout. Progress
counts all cache directory entries scanned, including unrelated files.
The percentage, elapsed time and throughput restart at zero on each run.
Throughput counts newly processed filings per second since this run
began. Reused filings count toward progress but do not increase throughput.

Replay cannot establish whether the cache contains every filing in a
period. It leaves index coverage unchanged. Use
`./bin/chop ownership status --verbose` to compare with local indexes.
After a database recreation, the saved intervals are empty. A company
page can therefore show partial coverage even when every locally indexed
filing has processed. See [how to verify the index window][window].

### Check coverage

`chop ownership status` reads stored outcomes. Without a start date it
covers the whole local database. With `--from-date` or the environment
setting it starts on that filing date. Through shows the latest stored
filing date. The command runs independently of the workers.

```sh
./bin/chop ownership status
./bin/chop ownership status --from-date 2026-06-30 --verbose
```

Verbose mode compares the local master and daily indexes with cached
files and current parser outcomes. Its date range runs from the requested
start (or first indexed match) through the latest indexed match. Each
family shows the latest indexed filing date, expected unique accessions,
cached files and bytes, missing files, processed, failed, unsupported
and pending counts. The report reads local data without downloading.
The all-sources table includes stored filings discovered by Atom before
the indexes arrive. Counts can change during a scan when workers run.

A missing or empty file, failed parse or absent current outcome makes the
family partial. Pending includes filings whose download has yet to finish.
Use `chop failures list` to inspect download and processing errors.
Completion describes the available index rows. It cannot establish that
all publications are present or that every holding was disclosed.

### First acquisition checks

Use these read-only checks after acquisition. June 30 is the start of
the Q2 and Q3 2026 sample. Substitute the filing date used for your run.
Keep ingest running for the failure lists. Increase the limit if a list
reaches 100 rows.

```sh
./bin/chop ownership status --from-date 2026-06-30 --verbose
./bin/chop failures list --stage download --limit 100
./bin/chop failures list --stage ownership --limit 100
```

1. Record the window, latest indexed dates and coverage by family.
   Compare the dates with the daily publications and check for failures
   beyond the latest index. An empty outbox alone cannot prove coverage.
   Separate absent raw files from cached filings awaiting processing.
2. Confirm all eight [acceptance filings][fixtures] have a
   cached submission and a processed outcome. Check the filing links in
   the investor reports. For Q2 and Q3 2026, verify the following under
   `/ownership/investors/{cik}`.
   - Pershing (`2026053`) has 16 September positions. Check the June
     amendment and confirm the notice (`1336528`) leads to the same
     positions. Hertz appears separately as no longer reported.
   - Berkshire (`1067983`) has 30 September positions. Apple appears once
     with 227,917,808 shares and unchanged quantity.
   - Duquesne (`1536411`) has 65 September positions. Both quarters warn
     about value discrepancies. Share changes remain visible, with USD
     values and weights withheld.
3. Check the report periods and any newer amendments before comparing
   results. The pages show the latest quarter. For the fixed reference
   periods, run the offline tests below. Record raw bytes and SQLite size
   after processing settles. Check that another pass over unchanged
   inputs leaves accession counts and reports stable.

```sh
go test -mod=readonly -count=1 ./internal/web/site \
  -run '^Test(Pershing|Berkshire|Duquesne)InvestorReport$'
```

[fixtures]: ownership-plan.md#step-13a--investor-reports-2026-12-27

### Load older history explicitly

Use either `--from-year` or `--from-date` for a direct ownership backfill.
Both override the environment date. Without either flag or a configured
date, the direct import retains its 2022 default. Preview the requested
range and forms with `--noop` before downloading. The preview reads only
the master index. It requires no gateway or database. The summary on
stdout counts selected index rows and planned unique accessions, even
with `--log error`. Cached accessions still count toward the plan.
Actual imports use the gateway and write their summary to stdout too.

To include amendments, select those forms as well. Legacy `SC 13D/G`
entries are recognized by the manual importer and recorded as unsupported.

```sh
./bin/chop ownership status --verbose
./bin/chop ownership backfill --from-year 2025 --to-year 2025 --noop
```

Use `--cik` to select rows for one CIK in the master index. For 13F,
use the reporting manager's CIK. Both padded and unpadded values work.
The filter combines with filing years and form types. See the
[Duquesne preview][duquesne-preview].

[duquesne-preview]: ../engineering/audits/ownership/duquesne-13f/README.md#reproduce-the-duquesne-selection

### Verifying the 13F index window

A direct backfill without CIK or form filters records coverage for
unique accessions. Once the listed 13Fs are cached and processed, it
checks the master against the retained quarterly SEC ZIPs in
`cache/index-zips`. For a custom master path the ZIP directory is
`../index-zips` relative to the directory containing the master.

The check compares filing dates, forms and paths in source order across
all forms. Each intervening archive must cover its quarter end. The SEC
header's last data date sets the final cutoff. Missing archives, unreadable
dates or different rows leave the 13F warning in place. No extra downloads
are made to verify the index.

Filtered imports, previews, replay and status checks leave saved intervals
unchanged. An interval saved before this check was introduced retains its
old bounds until a new unfiltered direct backfill records coverage.
Use [verbose status](#check-coverage) to inspect local inputs separately.

For the former constituent filter, see the [historical baseline][former].

[former]: ownership-plan.md#previous-issuer-selection-policy
