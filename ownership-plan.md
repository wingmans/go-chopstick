# Ownership reporting plan

## Recommendation

Keep Atom running for near-real-time news. Use the SEC daily index to
complete each filing day's event catalog across all forms. Acquire
supported ownership filings market-wide and filter at report time. Keep
each filing once, including unchanged positions in successive quarters.
Use the latest two quarters for institutional comparisons.

Use EDGAR for disclosures and OpenFIGI for security identification. Keep
daily prices outside this workflow. Defer N-PORT, commercial feeds, long
historical charts and position-level storage optimizations.

This is a proposal. The [current ownership scope](docs/ownership-scope.md)
describes the existing parsers, import paths and automatic selection rules.

## First milestone — a two-quarter investor report

1. **Validate the existing pipeline.** Start with Pershing Square Inc.
   (CIK `0002026053`). Run the four filings below as offline fixtures
   through the existing ownership importer in a temporary database.
   Reconcile each holdings filing to its summary, check the effective
   quarters and the notice, then replay the inputs to check for duplicates.
2. **Produce the investor table.** Use reported names, CUSIPs and security
   classes. Sort by reported value and show prior and current shares,
   share change, reported USD value, portfolio weight and source filings.
   Calculate weights from the full quarter's reported value. List positions
   no longer reported separately. Check the movement counts below before
   considering an optional allocation chart.
3. **Validate additional investors.** Check the same table against
   Duquesne Family Office and Berkshire Hathaway. Reprocess existing
   notices and verify that ambiguous links remain unresolved.
4. **Reconcile discovery.** Keep Atom running, catch up from daily indexes
   and compare the catalog with refreshed quarterly indexes each week.
5. **Acquire ownership market-wide.** Start with filings since the earlier
   of the last two completed quarter ends. Measure coverage and validate
   reports before explicitly importing older history.

Next, verify the first live acquisition against the investor acceptance
cases and measure OpenFIGI coverage before publishing company reports.

### Acceptance case — Pershing Square, Q2 to Q3 2026

- Apply the [June amendment][ps-add] to the [June holdings][ps-june].
  The corrected total is $25,521,452,281. The amendment adds a position
  in Pershing Square Inc. that would otherwise appear new in September.
- Reconcile all 17 [September rows][ps-sept] to 16 positions worth
  $30,796,550,126. Combine both Howard Hughes rows into 27,852,064
  shares worth $2,050,468,952. Preserve both source rows.
- Count two new positions, one increase, eight reductions and five
  unchanged positions. Show Hertz separately as no longer reported.
  Amazon and Uber are small reductions. Compare exact share quantities
  before rounding and keep unchanged shares distinct from unchanged value.
- Follow the [manager notice][ps-notice] to the reporting entity without
  duplicating holdings. Replaying the inputs must give identical results.

### Step 1 results — 2026-12-19

The current importer processed all four cached submissions in an isolated
database. The three holdings filings matched their summary pages. All 33
rows in `effective_institutional_positions` matched the source XML for
issuer, class, CUSIP, value, shares and other managers.

| Period | Source rows | Distinct positions | Reported USD |
|---|---:|---:|---:|
| June original | 15 | 14 | 19,465,692,772 |
| June after NEW HOLDINGS | 16 | 15 | 25,521,452,281 |
| September | 17 | 16 | 30,796,550,126 |

The June amendment added one row worth $6,055,759,509. Both Howard
Hughes rows survived in each quarter. Grouping by manager, CUSIP, class,
amount type and option type within each quarter reproduced the movement
counts above. The manager lists on individual rows changed formatting
between quarters. Keep those lists for provenance and compare positions
after grouping.

Replay reused all four accessions. Forced reprocessing yielded identical
effective rows, summaries and notices. The ownership package tests passed.

### Step 2 results — investor table

Search by manager name or CIK on `/ownership`. Investor pages use local
filings independently of the company set. With the four submissions above,
`/ownership/investors/0002026053` shows Pershing Square Inc. Opening
`/ownership/investors/0001336528` follows the September notice from
Pershing Square Capital Management, L.P. to the same portfolio.

The parser now stores the reporting manager as a related filing party.
Only a single verified CIK with a holdings baseline in the notice quarter
can resolve a notice. Reprocess older notices to populate this relationship.
The [offline acceptance test](internal/web/site/investor_test.go) uses
abridged SEC submissions with the original holdings and summary totals.
It checks both routes to the portfolio and the comparison counts above.

The report reads all rows for the selected filings. This preserves distinct
lines even when they share the identifiers used by the existing effective
view. Missing baselines, partial disclosures and row count mismatches
suppress movement labels. Comparisons use reported quantities without
adjustment for splits or identifier changes.

### Step 3 results — additional investors, Q2 to Q3 2026

All 338 information table rows matched the original XML. The two new
offline acceptance cases cover both manager consolidation and options.

| Manager | June | September | New | Increased | Reduced | Unchanged | Gone¹ |
|---|---:|---:|---:|---:|---:|---:|---:|
| Berkshire | 29 | 30 | 1 | 4 | 6 | 19 | 0 |
| Duquesne | 95 | 65 | 18 | 16 | 17 | 14 | 48 |

¹ Gone means no longer reported. Counts include separate option positions.

**Berkshire Hathaway.** The [June][brk-june] and [September][brk-sept]
reports each include 14 other managers and 89 rows. The totals reconcile
to $299,253,556,246 and $304,196,581,325. Apple's 12 rows in each quarter
sum to 227,917,808 shares. Its reported value changed with no share change.

**Duquesne Family Office.** Amazon common stock increased by 231,000
shares while its calls stayed at 459,300 underlying shares. DBV and YPF
changed class descriptions. Match changed labels only for a unique CUSIP,
amount type and option type in both periods. Display the prior label.

Both Duquesne entry counts reconcile. The [June][duq-june] values sum
to 5,210,856 against 5,210,860 on the summary. The [September][duq-sept]
values sum to 4,470,867 against 4,470,866. For Alphabet, D.R. Horton and
Delta in June, Berkshire's implied values per share are about 1,000 times
Duquesne's. Preserve the source numbers without guessing a multiplier.
Show share changes and a warning. Withhold USD values and weights for
each affected quarter.

**Notice replay.** Five cached 13F-NT filings supplied 21 manager
references, 13 with CIKs. All five name multiple managers and remain
unresolved. The ownership database retained 4,887 filings.

### Step 4 results — daily and weekly reconciliation

Ingest checks for work at startup and at 06:00 New York time. The first
pass covers seven calendar days ending the day before the latest scheduled
run. Subsequent passes resume from saved progress. A failed pass retries
within an hour. The SEC directory determines which days have indexes.
Ingest rechecks the active quarter and the prior quarter during rollover
for late publications.

Under `cache/indexes/daily/`, each raw `master.YYYYMMDD.idx` has a
`YYYY-MM-DD.json` report named for its publication date. Within each
report, look up the filing date and divide `atom` by `indexed` for the
Atom match rate. Each unique accession in that publication counts once.
The `all` and `ownership` groups also show `known_batch` and `new`.
The index filing date replaces the Atom update date in News. The catalog
keeps the first source and queues each accession once.

Each Saturday or on catch-up, ingest refreshes the relevant quarters
through Friday. It compares the monitored dates in those quarters,
starting no earlier than the initial window. It queues missing discoveries
and lists differences in `weekly-YYYY-MM-DD.json` using Friday's date.
Review form and date changes and possible removals by accession. The
weekly check leaves existing records in place.

Offline fixtures cover missing publications, retries, duplicate CIK paths,
late entries, quarter rollover and outbox deduplication. Live coverage
measurement starts when ingest runs with these changes.

### Step 5 results — market-wide ownership acquisition

Automatic master discovery covers all issuers for supported ownership
forms, including notices and amendments. The financial start year and
constituent set still apply to financial filings. Older ownership history
requires an explicit `chop ownership backfill`. Moving the start date does
not remove stored history. The index supplies filing dates. The report
period comes from the submission, so a late amendment can still require
an older baseline.

On December 20, 2026, the automatic window starts June 30. The local
master runs through December 14. A read-only check with
`chop ownership status --verbose` found the following unique accessions.

| Family | Indexed | Cached | Missing raw | Processed |
|---|---:|---:|---:|---:|
| 13F | 23,630 | 41 | 23,589 | 3 |
| 13D/G | 14,793 | 284 | 14,509 | 155 |
| Forms 3/4/5 | 69,026 | 2,970 | 66,056 | 814 |
| **Total** | **107,449** | **3,295** | **104,154** | **972** |

The December 11 submissions metadata gives **5.99 GB** for 103,146 of the
missing files. Sizes for 1,008 others were unavailable. Allow roughly
**12 hours** for the initial downloads at the observed mean times by
family. The local logs contained 2,747 insider, 145 beneficial and 32
institutional downloads. Larger filings, concurrent work and retries can
change that estimate. The figures exclude later daily publications.

An isolated replay of 3,601 cached submissions from June 30 through
December 18 included recent Atom discoveries beyond the master. All parsed
in 4.86 seconds with local reads and storage. The uncompressed inputs took
76.67 MB and SQLite grew 17.31 MB. In 21 local reads per report, median
latency was 3.58 ms for Cresset's 1,891 positions and 1.01 ms for Walmart's
company report. Only 32 submissions were institutional. Measure SQLite
again after the first full window before extrapolating.

The live download has not been run. Before loading older years, check
coverage by family, review failures, and repeat the Pershing, Duquesne
and Berkshire comparisons. See the [operator notes](docs/ownership-scope.md).

## Daily acquisition and retention

1. Each morning, cache the [SEC daily indexes][indexes] published since
   the last successful pass. Retry missing publication days. Read every
   row, including late entries for earlier dates. Normalize compact SEC
   dates and group analysis by the index filing date.
2. Send discoveries through the existing polling store. It deduplicates
   Atom and index rows by accession before enqueueing outbox events.
   Use the normal discovery path for catch-up. Once a week, compare the
   refreshed quarterly index with the catalog to identify later corrections
   and removals.
3. Apply document selection after discovery. For ownership, include
   13F-HR, 13F-NT, structured Schedules 13D/G, Forms 3/4/5 and amendments.
   Reuse the raw cache and parser-version checks. Retry failures and keep
   amendments as separate filings.
4. Record expected unique accessions from the index alongside processed,
   failed and unsupported counts by family. Show partial coverage when
   files are missing. A completed import can still contain confidential
   omissions or unresolved securities.
5. Resolve newly encountered identifiers in batches. Keep the original
   responses for offline replay. Mapping failures must leave the filing
   available for manager reports and later resolution.

Keep older raw filings, dated security evidence and the history needed to
resolve amendments, insider balances and the latest 13D/G disclosures.
The two-quarter reporting window does not trigger deletion.

### Measuring Atom coverage

Before daily catch-up, compare unique indexed accessions with those first
recorded by Atom, matching across dates. Report matches, previously known
batch entries and new discoveries separately for all forms and ownership.
Count late entries against their filing day. Keep discovery coverage
separate from download and processing success.

For December 15–18, 2026, the daily indexes listed 11,813 filings after
deduplicating accessions within each filing day. The local Atom catalog
matched 8,892 (75.3%). Of 3,814 supported ownership filings, 2,916 matched
(76.5%). This sample excludes backdated rows and includes any local polling
interruptions. The catalog retains only the first discovery source.

An unchanged quantity confirms a position on a new date. Its reported
value, voting authority or investment discretion can change. In a small
local sample of 1,080 comparisons across five managers, 238 had unchanged
shares and only six also had unchanged reported value. Deduplicate the
filing intake and compute position changes when reading the reports.

## Security identification

Reuse Register's securities, listings and dated CIK associations. Use
issuer CIK and CUSIP pairs from structured 13D/G reports as evidence.
For wider coverage, map distinct 13F CUSIPs and SEC-listed tickers through
the [OpenFIGI mapping API][mapping]. Compare share-class FIGIs and check
the issuer, instrument type and listing before confirming a match.

- Keep internal security IDs. OpenFIGI accepts CUSIPs but does not return
  issuer CIKs or proprietary identifiers such as ISIN. Allow missing ISINs
  in Register while preserving uniqueness for known values.
- Keep share classes separate. Reject placeholder identifiers and flag
  conflicts, ticker reuse and ambiguous historical matches for review.
- Use the existing HTTP client and outbound gateway with a dedicated
  OpenFIGI rule. Cache results locally and refresh unresolved or changed
  identities. Page requests should work offline.
- Measure coverage against the 2,252 distinct 13F CUSIPs in the planning
  sample. Report unique matches, conflicts and misses separately. Check
  the [OpenFIGI reuse terms][figi] before distributing identifier data.

## Reports

**Investors.** Compare two consecutive reporting quarters by manager and
security. Show shares, reported USD value, weight in the reported 13F
portfolio and changes in shares. Highlight new, increased, reduced and
no-longer-reported positions. Link to filings and show publication dates.
Quarterly changes cannot establish trade dates. Flag unresolved splits
or changes of security identity before classifying a change.

Resolve restatements before applying subsequent NEW HOLDINGS amendments.
Preserve distinct legitimate rows. Follow 13F-NT notices to the reporting
manager where verified. Missing baselines, notices and incomplete reports
cannot establish exits. Avoid counting the same portfolio twice.

**Companies.** Rank managers by their latest reported shares through the
selected quarter. Flag older positions. Use only the selected quarter for
totals and distinct manager counts across all eligible rows. Exclude
options and principal amounts. Flag possible shared-reporting overlap.
Keep beneficial ownership, insider holdings and transactions separate.

Use same-class XBRL shares outstanding for each position's reporting date.
Allow an earlier observation up to 90 days old, label the estimate and
show the denominator date. Withhold percentages when evidence is missing,
ambiguous or affected by an unresolved split. Defer aggregate insider and
free-float percentages.

## Sizing and verification

The local SEC master index and cached submissions metadata matched all
281,964 unique accessions filed from 2025-12-01 through 2026-11-30.
Figures include amendments. Sizes are decimal, uncompressed submission
bytes, excluding indexes, SQLite, filesystem overhead and OpenFIGI.

| Filing family | Filings | Raw GB/year | MB/calendar day |
|---|---:|---:|---:|
| 13F holdings and notices | 46,806 | 8.12 | 22.3 |
| Schedules 13D/G | 34,492 | 1.48 | 4.0 |
| Forms 3/4/5 | 200,666 | 3.84 | 10.5 |
| **Total** | **281,964** | **13.44** | **36.8** |

Across 248 active days, median volume was 34.7 MB and the 95th percentile
was 188.6 MB. Peak volume was 447.3 MB on 2026-08-14. The busiest day by
count had 5,309 filings. Use 6,000 filings and 500 MB as a daily planning
target. Allow extra capacity for missed days and backfills.

Budget **23–34 GB for the first year** including an estimated 6–15 GB for
ownership SQLite, up to 250 MB for initial mapping responses and 3–5 GB
of headroom. Validate these estimates after a representative import.

Gzip tests on 4,887 cached filings suggest roughly 3.15 GB/year for
compressed source data. The institutional sample had only 32 filings.
Defer compression until larger measurements justify adapting byte-offset
reads, replay and the filing viewer.

Verify with offline fixtures that a repeated run adds no duplicates, a
missed day can be recovered, unchanged positions remain distinguishable
from missing reports, and amendments and notices yield correct totals.
Measure database growth and company and manager query times before adding
indexes or precomputed summaries. Keep all stores on v1 and reuse the
existing Go, SQLite, sqlc and templ stack.

## Before completing the ownership feature

- [ ] Reassess the share-only rule for value mismatches after market-wide
  ingestion. Measure how often totals differ, distinguish minor rounding
  from potential unit errors and check later amendments. Use Duquesne as
  the regression case. Decide what evidence would justify showing USD
  values or weights again. Keep raw filings unchanged.
- [ ] Review split and security identity changes before treating movements
  as comparable across corporate actions.

[indexes]: https://www.sec.gov/search-filings/edgar-search-assistance/accessing-edgar-data
[mapping]: https://www.openfigi.com/api/documentation
[figi]: https://www.openfigi.com/about/faq
[ps-june]: https://www.sec.gov/Archives/edgar/data/2026053/000117266126003790/0001172661-26-003790-index.htm
[ps-add]: https://www.sec.gov/Archives/edgar/data/2026053/000117266126005426/0001172661-26-005426-index.htm
[ps-sept]: https://www.sec.gov/Archives/edgar/data/2026053/000117266126005427/0001172661-26-005427-index.htm
[ps-notice]: https://www.sec.gov/Archives/edgar/data/1336528/000117266126005462/0001172661-26-005462-index.htm
[brk-june]: https://www.sec.gov/Archives/edgar/data/1067983/000119312526352200/xslForm13F_X02/primary_doc.xml
[brk-sept]: https://www.sec.gov/Archives/edgar/data/1067983/000119312526463399/xslForm13F_X02/primary_doc.xml
[duq-june]: https://www.sec.gov/Archives/edgar/data/1536411/000153641126000006/xslForm13F_X02/primary_doc.xml
[duq-sept]: https://www.sec.gov/Archives/edgar/data/1536411/000153641126000011/xslForm13F_X02/primary_doc.xml
