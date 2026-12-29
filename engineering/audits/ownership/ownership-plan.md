# Ownership reporting plan

## Recommendation

Keep Atom running for near-real-time news. Use the SEC daily index to
complete each filing day's event catalog across all forms. Acquire
supported ownership filings market-wide and filter at report time. Keep
each filing once, including unchanged positions in successive quarters.
Use the latest two quarters for institutional comparisons.

**Decision.** [Portfolio validation belongs in processing][validation].
The CLI and web reports must read the same cleaned, validated holdings
from the ownership store. Preserve cached filings byte-for-byte and
retain reported amounts in their original units. Convert historical
units only in derived results.

[validation]: #follow-up-c--portfolio-validation-during-processing

Use EDGAR for disclosures and OpenFIGI for security identification. Keep
daily prices outside this workflow. Defer N-PORT, commercial feeds, long
historical charts and position-level storage optimizations.

This plan records design decisions, dated experiments and acceptance
results. Use the [ownership guide](../../../docs/ownership-scope.md) for current
commands and reporting rules. The [architecture review](ownership-review.md)
tracks open engineering work.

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
5. **Acquire ownership market-wide.** For this sample use
   `--from-date 2026-06-30`. Measure coverage and validate reports before
   explicitly importing older history.
6. **Validate reporting and pilot security matching.** Replay the cached
   filings and investor fixtures offline, then measure OpenFIGI coverage
   on the original 13F sample. Repeat the investor checks on the first
   live acquisition before publishing company reports.
7. **Acquire the two-quarter sample.** Verify the investor reports on live
   filings and measure coverage. Step 7a separates daily ingest from
   [manual history downloads][resume-queued-history].
8. **Identify securities.** Replay cached OpenFIGI and SEC data offline
   (8a) and save corroborated mappings in Register (8b). Incremental
   lookups (8c) remain deferred.
9. **Company institutional holders.** Offline validation (9a), the
   terminal report (9b) and the company page (9c) are complete.
10. **Ownership percentages.** The shares outstanding audit (10a),
    terminal percentages (10b) and company page (10c) are complete.
11. **Financial filing coverage.** The offline audit (11a), local quarterly
    processing (11b), gap review (11c) and share-count recognition
    (11c.1) are complete. The targeted batch and validation (11d.1
    through 11d.4) are complete.
12. **Finish the two-quarter acquisition.** The manual run and retry
    checks are complete. See 14c for the two Handelsbanken exceptions.
13. **Evaluate market-wide reports.** The investor checks (13a) and
    company coverage comparison (13b) are complete. See the December 27
    results below.
14. **Review remaining quality issues.** The Duquesne review (14a) and
    post-acquisition unit checks (14a.1) are complete. The investor page
    [checks corporate actions][ownership-corporate-actions] (14b).
    The parser recognises [empty placeholders](#handelsbanken-parsing-errors)
    in zero-entry filings (14c).
15. **Validate portfolios during processing.** The [store][portfolios]
    reconciles selected filings, refreshes affected peers and commits
    the results with each filing. Company and investor reports use the
    same decisions. Review issues with `chop ownership quality`.

[portfolios]: ../../../docs/ownership-portfolios.md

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
The [offline acceptance test](../../../internal/web/site/investor_test.go) uses
abridged SEC submissions with the original holdings and summary totals.
It checks both routes to the portfolio and the comparison counts above.

The report reads all rows for the selected filings. This preserves distinct
lines even when they share the identifiers used by the existing effective
view. Missing baselines, partial disclosures and row count mismatches
suppress movement labels. This first version used raw quantities.
Step 14b added [corporate action checks][ownership-corporate-actions].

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
late entries, quarter rollover and outbox deduplication. See the
[measured Atom coverage](#measuring-atom-coverage).

### Step 5 results — market-wide ownership acquisition

Master discovery covers all issuers for supported ownership forms,
including notices and amendments. Use `--from-date` or set
`CHOP_OWNERSHIP_FROM_DATE` to queue ownership history. Without a date,
daily ingest continues and status shows all local dates. Changing the
start date preserves queued work and stored history. The financial start
year and constituent set still apply to financial filings. The report
period comes from the submission, so a late amendment can still require
an older baseline.

The December 20, 2026 sample started June 30. The local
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

### Step 6 results — offline validation, 2026-12-20

The local master and polling catalog cover different filings. The master
ends December 14. The catalog includes later discoveries through December
18. Of 3,984 supported catalog accessions in the window, 3,601 had a
processed outcome and 320 had cached submissions without an outcome.
The remaining 63 had unresolved download errors on December 15–18
(60 HTTP 504 and three HTTP 502). These included 62 Forms 4 and one
Schedule 13D/A, all outside the local master.

Replaying the union of cached inputs in an isolated database processed
6,148 unique filings. The 3,295 master and 3,921 catalog inputs overlap
by 1,068 accessions. All 320 pending catalog submissions parsed. A
second pass reused every filing. The 65 holdings reports reconciled to
their summaries after excluding eight all-zero placeholder rows in
confidential reports declaring zero entries. Five notices remained
separate. The live ownership database was unchanged.

All eight acceptance filings were indexed but absent from the local raw
cache. Adding the checked-in fixtures to the isolated replay reproduced
the Pershing, Berkshire and Duquesne results above, including the notice
and Duquesne warnings. Replaying them left the reports unchanged.

### Steps 7 and 7a — partial acquisition and manual resume

On December 21 the live reports matched the acceptance cases. At the
pause, 15,380 of 111,263 indexed ownership filings were processed. Normal
ingest now handles Atom and scheduled catch-up while historical ownership
downloads wait in a separate durable queue. Run `chop ownership resume`
in a separate terminal when ready. See the
[terminal commands](../../../docs/ownership-scope.md#resume-queued-history).
After the download completes, follow the
[first acquisition checks][first-acquisition-checks]
before loading older years.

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
- If the keyless pilot demonstrates useful coverage, register for an
  OpenFIGI API key before scaling up. Keep the key outside the repository.

### Step 6 mapping pilot — 2026-12-20

**Proceed with the free source.** The keyless experiment produced 1,464
security candidates across 1,457 issuer CIKs. They matched 480 of the 503
symbols (95.4%) in the December 18 S&P 500 set by both ticker and CIK.
Another 984 candidates fell outside that set. This measures the overlap
with a small portfolio sample. A missing constituent may simply have no
position in the sample. No Register records were written.

The original 4,728 position rows yielded 2,252 distinct identifiers.
The expanded replay above includes other filings. The following counts
are mutually exclusive.

| Outcome | Identifiers |
|---|---:|
| Unique candidate, including 1,219 common stocks and 41 ETPs | 1,464 |
| No exact SEC listing, including 727 ETPs | 728 |
| Class spelling requires review | 3 |
| Conflicting or ambiguous share classes or issuer CIKs | 0 |
| Warrants without a share-class FIGI | 2 |
| No US equity result | 54 |
| Excluded placeholder `000000000` | 1 |

Of 2,251 identifiers submitted, 2,095 yielded a single share class via
`ID_CUSIP`. Retrying the 104 letter-prefixed misses as `ID_CINS` recovered
100 more, bringing share-class coverage to 2,195 (97.5%). Use `ID_CINS`
first for those identifiers in future runs. In 56 cases multiple symbols
referred to one share class.

The pilot compared US equity results with tickers, exchanges and CIKs
in the December 11 SEC submissions ZIP. It checked 1,470 ticker queries,
including spelling variants. Candidates required a single SEC listing
and agreement between identifier and ticker lookups on share class,
US composite, ticker, instrument type and name. Local 13D/G disclosures
corroborated 100 candidate CIKs. Review names and dated issuer evidence
before confirming links. A present-day ticker cannot establish which
issuer used it on a reporting date.

For example, OpenFIGI returned distinct classes for `BRK/A` and `BRK/B`.
The SEC spellings `BRK-A`, `BRK-B` and `BF-B` returned no match. Keep
these three cases for review. Preserve historical 13D/G evidence for
older identifiers even when a current lookup fails.

The [mapping API][mapping] ran through the gateway in batches of up to
ten. The 384 completed request and response pairs occupy 1.32 MB under
`cache/openfigi/2026-12-20/` in the data directory. For offline replay,
pair files by base name and rows by array position. Retry incomplete
batches separately. All retries completed.

Keep exchange-traded products (ETPs), such as funds and notes, in manager
portfolios. A fund position contributes no direct shares to the ownership
totals of companies in its portfolio. Keep fund and note matches separate
from common stock even when the SEC supplies an issuer CIK.

### Steps 8a and 8b — offline matching and Register, 2026-12-21

The [offline command][map-ownership-securities-offline]
replayed the December 20 OpenFIGI cache and December 11 SEC directory.
The partial ownership database contained 11,432 distinct 13F identifiers.

| Decision | Identifiers |
|---|---:|
| Confirmed with Schedule 13D/G evidence | 326 |
| Candidate without Schedule corroboration | 1,109 |
| Candidate requiring name review | 16 |
| Unresolved exchange | 13 |
| Other unresolved, including one placeholder | 788 |
| No cached identifier lookup | 9,180 |

The 326 confirmed securities covered 325 issuer CIKs. The temporary
Register retained both Alphabet classes and a second run added no rows.
The mappings first appear on December 20. No live Register import ran.

Of the 480 symbols with matching ticker and CIK in the December 18 S&P
500 set, 118 passed confirmation, 361 remained candidates and one lacked
a recognized exchange. Review additional issuer evidence and the dates
needed for historical company reports before claiming broad coverage.
Keep the original plan to obtain a free API key before scaling lookups.

### Step 9a — company ownership validation, 2026-12-26

**The sample supports a holder table with partial coverage.** Only 937
of 23,668 indexed 13F filings in the acquisition window were processed.
The index runs through December 18. Filing dates determine acquisition,
while reporting periods determine the quarters below. A lower September
count gives no evidence of selling.

The offline audit re-parsed 863 processed Q2 and Q3 filings, including
notices. Accession, form, filing date, period and source hash matched.
All 347,456 rows matched the investor query on issuer, class, CUSIP,
amount, amount type, option type and value. An independent pass applied
the filings in chronological order and reproduced the selected accessions
and all five sets of manager quantities and raw values.

#### Dated issuer evidence

All five CUSIPs have a single issuer CIK in the Schedule 13D/G evidence
available by each quarter end. The most recent supporting 13Gs below
report March 31 events. Symbols are current labels for these checks.

| Symbol | CUSIP | Issuer CIK | Schedule 13G | Filed |
|---|---|---|---|---|
| AAPL | 037833100 | 0000320193 | 0002100119-26-000139 | 2026-04-29 |
| MSFT | 594918104 | 0000789019 | 0002100119-26-000820 | 2026-04-30 |
| AMZN | 023135106 | 0001018724 | 0002100119-26-000133 | 2026-04-29 |
| GOOGL | 02079K305 | 0001652044 | 0002100119-26-000161 | 2026-04-29 |
| GOOG | 02079K107 | 0001652044 | 0002100119-26-000137 | 2026-04-29 |

Use the dated CUSIP and issuer pair for historical attribution. Require
evidence filed by the position date and withhold ambiguous matches.
Keep the Register listings effective December 20. Earlier issuer evidence
does not establish a historical ticker or exchange. For 9b, look up each
13F CUSIP directly in dated Schedule evidence. The current mapping query
also requires a 13F mentioning that identifier filed by the cutoff, which
can miss a first holding disclosed after quarter end.

Alphabet's 13Gs say “Common Stock” for both classes. Two 13Fs filed
June 30 explicitly identify Class A (`0001845843-26-000001`) and Class C
(`0001793399-26-000002`). Keep the CUSIPs separate. Flag inconsistent
class descriptions, such as Class A against the Class C identifier in
`0001042063-26-000009`. Never move shares based on free text alone.

#### Reconciled sample

Each count represents distinct reporting managers with positive shares.
Sums include disclosed rows from partial portfolios and potential shared
positions. These are checks on the local filings, not estimates of total
institutional ownership. The stale column counts June holders with no
effective September portfolio in the sample. They contribute nothing to
September counts or sums.

| Symbol | June managers | June shares | September managers | September shares | Stale June holders |
|---|---:|---:|---:|---:|---:|
| AAPL | 445 | 1,209,529,498 | 5 | 229,969,171 | 443 |
| MSFT | 461 | 578,260,811 | 5 | 4,773,156 | 459 |
| AMZN | 442 | 837,535,071 | 6 | 10,092,607 | 439 |
| GOOGL | 438 | 593,268,489 | 4 | 80,002,614 | 435 |
| GOOG | 401 | 407,368,850 | 3 | 27,969,982 | 400 |

The investor selection rules retained 658 filings for 647 June portfolios
and 11 filings for 11 September portfolios. Excluding options and principal
removed 1,464 June rows and seven September rows across these securities.
Restatements displaced another 23 June share rows. Group the remaining
3,189 June and 37 September rows by manager, period and CUSIP, retaining
their accessions. The existing `effective_institutional_positions` view
loses some distinct lines. For Apple in June it returns 1,175,456,494
shares, 34,073,004 fewer than the investor calculation.

#### Cases for 9b

- **Restatements.** CalSTRS corrected reversed shares and value fields
  across all five securities. For Apple, `0001081019-26-000020` replaces
  6,446,426,607 with 22,278,223 shares. Both filings have an August 24
  filing date. The cached acceptance timestamps confirm their order.
- **Possible overlap.** Eight June manager and security pairs repeat
  identical shares and value across accessions marked NEW HOLDINGS and
  their baselines. Check Capital's Amazon row of 206,057 shares appears
  in `0001032814-26-000005`, `-000006` and `-000007`. The investor rules
  sum them to 618,171. Flag these cases for review and retain the source
  rows. Matching numbers alone cannot prove duplication. Flag shared
  discretion and other managers separately.
- **Stale and missing.** Duquesne reported 336,300 Class A shares in
  June and omitted that position from its complete September share
  table. Do not carry it forward. Pzena's September additive amendment
  lacks a baseline. Its June positions remain stale with changes unknown.
  A notice adds no shares to its reporting manager's portfolio.
- **Comparisons.** Berkshire's Apple position stays at 227,917,808.
  Pershing's Microsoft position falls from 6,206,730 to 4,064,779.
  Duquesne's Amazon shares rise from 541,600 to 772,600. Exclude its
  calls on 459,300 shares each quarter and keep its USD values hidden.
  The local calendar has no dated split for the four issuers between
  quarter ends. Recheck corporate actions as coverage grows.

To repeat the manager and issuer checks from the repository root, point
the test at the directory with `ownership.db` and `cache/filings/`.
It opens the database read-only, re-parses selected submissions and logs
the new counts. The test skips by default. It needs the sample filings.

```sh
CHOP_OWNERSHIP_SAMPLE="$PWD/data" go test -mod=readonly -count=1 -v \
  ./internal/edgar/ownership/store -run '^TestCompanyOwnershipSample$'
```

### Step 9b — institutional holder report, 2026-12-26

The [terminal report](../../../docs/ownership-scope.md#institutional-holders)
uses the investor filing selection and summary checks. It reads dated
issuer evidence directly from Schedule 13D/G disclosures. The first
13F mentioning an identifier can arrive after the reporting date.
The command checks the Register calendar before displaying changes.

The Step 9a sample test now compares the report with the investor
calculation and cached submissions. All ten manager counts and share
sums matched the table above. Amazon's September report showed six
managers with 10,092,607 shares and excluded 439 stale rows from totals.
Pershing reported 58,078 fewer shares. Duquesne reported 231,000 more
and its dollar value remained hidden. The Check Capital row retained
the reported sum with a possible amendment overlap warning.

### Step 9c — company ownership page, 2026-12-26

The company page shares the terminal report's quarter selection, holder
ranking, warnings and split check. Each CUSIP has its own table. Manager
names open portfolio reports. Filing dates open the contributing filings.
Changing the quarter leaves the latest beneficial and insider reports
in place.

Browser checks against the local sample reproduced Amazon's June and
September totals and both Alphabet share classes for September. The
Amazon links opened Pershing's portfolio and the underlying 13F filing.

### Step 10a — shares outstanding audit, 2026-12-26

**Use the existing parsed XBRL for the first percentages.** The local
sample supports testing the calculation. Broad coverage will require
more quarterly financial filings as well as more 13Fs. The two-quarter
ownership download alone cannot fill the financial data gap.

#### Local S&P 500 coverage

The December 18 set contains 503 symbols for 500 distinct issuer CIKs.
Of those issuers, 101 had completed periodic filings dated April 1 or
later in the 2026 sample. The audit read 86 annual reports, 52 quarterly
reports and one quarterly amendment. Only 19 issuers had a 10-Q.

| Quarter end | Same date | Earlier only | Either | Current 13F | Both |
|---|---:|---:|---:|---:|---:|
| 2026-06-30 | 24 | 27 | 51 | 69 | 21 |
| 2026-09-30 | 25 | 41 | 66 | 114 | 28 |

Each number counts issuers once. Earlier means up to 90 calendar days
before quarter end, inclusive. Current 13F requires at least one manager
in the selected quarter after the Step 9 report applies its filing and
issuer rules. Both means a count candidate and a current holder at the
same issuer. **This is an upper bound.** They may cover different classes
and still need identity, precision and split checks. A stale row uses its
own reporting quarter, even when displayed beside newer holdings.

The audit uses the instant in the fact's context. It includes later
filings reporting an eligible historical instant. A backtest would also
need a publication cutoff. Adding cover-page facts to the balance sheet
search raised candidate coverage from 36 to 51 issuers in June and from
38 to 66 in September.

#### Five acceptance securities

The ten observations below match the original cached XBRL and the
parsed facts. The dates are the shares outstanding dates in 2026.

| Security | June date | Shares | September date | Shares |
|---|---|---:|---|---:|
| AAPL | Jun 27 | 14,608,963,000 | Sep 26 | 14,532,259,000 |
| MSFT | Jun 30 | 7,427,000,000 | Sep 30 | 7,427,000,000 |
| AMZN | Jun 30 | 10,783,000,000 | Sep 30 | 10,811,000,000 |
| Alphabet A | Jun 30 | 5,868,000,000 | Sep 30 | 5,888,000,000 |
| Alphabet C | Jun 30 | 5,527,000,000 | Sep 30 | 5,578,000,000 |

- **Apple** needs an estimate label for both periods. The fiscal dates
  precede the 13F dates by three and four days. The later July and
  October cover-page counts are ineligible for June and September.
- **Microsoft** repeats the June count twice in the 10-K and again in
  the following 10-Q. Count it once. Both quarters round to millions.
- **Amazon** distinguishes shares issued from shares outstanding. The
  June filing reports 11,298,000,000 issued and 10,783,000,000 outstanding.
- **Alphabet** supplies separate A, B and C facts and a combined count.
  Never use the combined 12,230,000,000 or 12,294,000,000 for either
  listed class. The balance sheet uses `CommonClassCMember` while the
  cover uses `CapitalClassCMember`. The Step 9a issuer links and 13F
  labels leave conflicting class evidence. Withhold the affected
  percentages until a dated CUSIP-to-class match is established.

#### Guidance for 10b

1. Use `ListFilingSummaries` on the local analysis store to find periodic
   filings and `parser.LoadParsedFiling` to read their `filing.json`.
   The current financial summaries omit class dimensions. None of the
   1,333 local periodic filing payloads in `analysis.db` contained either
   outstanding-share concept. No new parser or feed is needed.
2. Match `us-gaap:CommonStockSharesOutstanding` and
   `dei:EntityCommonStockSharesOutstanding` by namespace and local name.
   Resolve context and unit in the same instance. Require the issuer,
   a positive whole number in shares, and a compatible class. The audit
   counts undimensioned facts and facts with a single explicit
   `StatementClassOfStockAxis` as candidates. Exclude unrelated dimensions,
   equivalent shares, issued shares and weighted averages from percentages.
3. Prefer the same date, then the closest earlier eligible observation.
   Check splits between the count date and the position date. Keep the
   accession, instant, class and reported precision. Negative XBRL
   decimals indicate rounding. The values are already in shares.
   Caterpillar's June count of 459,674,889 agrees with 459,700,000 at
   the latter's reported precision. Prefer the more precise compatible
   value and withhold unresolved conflicts.
4. Show the manager's reported shares divided by same-class outstanding
   shares as a percentage. Label estimates and show the count date. Keep
   the coverage warning and avoid claiming market-wide institutional
   ownership from incomplete, potentially overlapping manager reports.

Run the read-only audit against the retained sample. It requires the
S&P 500 set, `analysis.db`, `parsed/` and `ownership.db`. It checks the ten
facts by accession, issuer, class, instant and value. The coverage counts
are logged so they can change with local data.

```sh
CHOP_OWNERSHIP_SAMPLE="$PWD/data" go test -mod=readonly -count=1 -v \
  ./internal/edgar/ownership/store -run '^TestSharesOutstandingSample$'
```

### Steps 10b and 10c — percentage reports, 2026-12-26

The [two reports][percentage-of-shares-outstanding]
use the same calculation. Both show a count and source for each displayed
period or explain why the percentage is unavailable. They read the original
Schedule for the dated class title because later 13F labels may change the
shared security record.

For September, Pershing's 8,505,779 Amazon shares represented 0.0787% of
10,811,000,000 outstanding. Duquesne showed 0.0071% with USD withheld.
June rows in that report used 10,783,000,000. Microsoft used a same-date
count. Berkshire's Apple position showed 1.5684% estimated from September
26. Both Alphabet classes retained their holdings with percentages withheld
for conflicting class evidence.

### Step 11a — financial filing coverage, 2026-12-26

**Start with the 439 cached 10-Qs.** Both financial commands ran with
`--noop`. A separate offline pass parsed and normalized all 439 in memory
successfully. No filings were downloaded or imported. The ownership
backlog remains paused.

#### Why quarterly coverage is thin

The local financial ingest selects the 19-CIK `us-gaap` set. It already
accepts 10-Q and 10-Q/A. Only 18 CIKs match the December 18 S&P 500 set.
All 55 quarterly filings for those 18 were processed. Oracle adds one
outside that intersection. Discovery covers many more companies than
financial processing. No indexed quarterly filing below had an unresolved
work failure.

The [filing inventory][ownership-11a] covers the 500 issuer CIKs
in that S&P set and the local master index through December 18. Filter by
symbol or index CIK to see each accession. Dates and byte sizes come from
local submissions and the December 9 and 11 SEC metadata snapshots. Five
uncached December filings lack report dates and sizes.

| 2026 filing year | 10-Q | 10-Q/A | Total |
|---|---:|---:|---:|
| Reuse | 55 | 1 | 56 |
| Reuse under earlier CIK | 1 | 0 | 1 |
| Cached, awaiting processing | 439 | 0 | 439 |
| Missing locally | 995 | 1 | 996 |
| Indexed | 1,490 | 2 | 1,492 |

Exxon's June accession `0000034088-26-000093` is indexed under
`0002115436`. The parser reuses the submission under `0000034088`.
Keep those identities separate when checking percentage coverage.

#### Quarter coverage

Group by known report end within 90 days through quarter end, inclusive.
Include annual reports for fiscal year ends. All 66 annual filings in
these windows were already processed. Each cell counts filings.

| Report end in 2026 | Reuse | Parse locally | Missing | Missing raw GB |
|---|---:|---:|---:|---:|
| April 1 – June 30 | 53 | 0 | 448 | 6.75 |
| July 2 – September 30 | 48 | 406 | 43 | 0.45 |

Only RKT and SN lack a download among known September 30 reports.
These windows help size acquisition. The calculation uses the fact date.
Comparative values and cover pages can help even when a filing's report
end falls outside the window.

#### Projected effect on the holder reports

The offline comparison supplied the extra share facts in memory to the
existing holder calculation, keeping 13Fs, class evidence and splits
fixed. Run from the repository root so relative Schedule paths resolve.
Count each issuer once if at least one current manager row shows
`% Out`. Exclude stale rows from this comparison.

| Quarter | With holders | Showing % now | Projected | Exact | Estimated |
|---|---:|---:|---:|---:|---:|
| June | 69 | 19 | 20 | 13 | 7 |
| September | 114 | 24 | 70 | 57 | 13 |

OXY is the only June addition. September gains 46 issuers, including
MCD, NFLX and OXY. No issuer loses coverage in the simulation. Exact
and estimated counts refer to the projected results.

For comparison with Step 10a, dated candidates rise from 51 to 59 in
June and 66 to 344 in September across the full set. Of those, 22 and
85 respectively also have current holders. In September, 15 of the 85
still lack a percentage for every class. Step 11c separates the reasons
by security. More 13Fs could change both the sample and results.

#### What a download would cost

The inventory flags 53 missing reports for 50 issuers with a current
holder and no dated count candidate after local processing. Filter
`check_period` for June (47) or September (6). For 23 other September
gaps, a prior report filed during the window might supply a cover-page
count. Filter `check_cover` for these. Ten overlap the June list, giving
66 distinct filings to investigate. These are leads, not confirmed counts.

Each download option below is an alternative **after** the local pass.
Disk includes new raw data, parsed and normalized JSON and the filing
view payload. Sizes use decimal GB.

| Scope | Filings | Download GB | Extra disk GB | Minutes |
|---|---:|---:|---:|---:|
| Process local cache | 439 | 0 | 5.90 | 5–10 |
| Missing reports for current holders | 53 | 0.70 | 1.32 | 3–13 |
| Include prior cover checks | 66 | 0.84 | 1.59 | 4–15 |
| Full filing year for the 50 issuers | 104 | 1.30 | 2.46 | 6–24 |
| Both report windows across the set | 491 | 7.20 | 13.60 | 31–127 |
| Full filing year across the set | 996 | 13.71 | 25.89 | 59–242 |

The 439 submissions already occupy 6.64 GB. Their measured serialized
output was 89% of raw size. Apply that ratio to downloads and substitute
the median 10-Q size for the five unknowns. Allow extra space for SQLite
indexes, WAL, dividends and Register. The full year including local
processing would add about 32 GB of financial data, separate from 13Fs.

Budget 0.8 seconds per filing from 55 logged processing times. Download
times assume effective throughput of 1–5 MB/s plus processing. Add about
43 seconds for each master index scan. Retries and throttling can extend
these estimates.

#### Commands used for the audit

Use the existing finite financial workflow from the repository root.
These read-only previews reproduced the inventory.

```sh
./bin/chop parse --set sp500 --year 2026 \
  --form-type 10-Q --form-type 10-Q/A --noop
./bin/chop filings --set sp500 --year 2026 \
  --form-type 10-Q --form-type 10-Q/A --noop
```

Step 11b uses **only the first command** without `--noop`. It skips
missing raw files, reuses completed work and writes parsed filings and
analysis views. Register excludes 10-Qs from company profile updates.

The second command without `--noop` would also fetch all 996 missing
submissions. The selector uses filing year and issuer, so the 53, 66
and 491 filing scenarios are sizing estimates. The current command
cannot select those precise accessions. Keep the global financial set
unchanged with its 2022 start year. Leave ownership backfill separate.

### Step 11b — process cached quarterly filings, 2026-12-26

The preview matched every accession in the 11a inventory. Keep that CSV
as the pre-run snapshot. The local command finished in **5 minutes 19
seconds**. It processed 439 quarterly filings for 438 issuers, reused 57
filings and recorded zero failures. All 439 new analysis views were
complete and their issuer, form, filing date and report end matched
the inventory. All 996 missing submissions stayed outside the run.

The repeat preview reused all 496 submissions and planned zero work.
Allocated disk space grew by **5.92 GB** across parsed files, cache
fingerprints and analysis including SQLite sidecars. The new filing
JSON, normalized views and analysis payloads totaled 5.90 GB. Analysis
gained 439 filing views. The 4,098 Register profiles and 23,997 ownership
filings were unchanged. No downloads or ownership backfill ran.

The persisted reports matched the 11a projections. Each issuer needs
at least one current manager row showing a percentage to qualify. The
partial 13F sample limits coverage to 69 and 114 issuers respectively.

| Quarter | With holders | Before | After | Exact date | Estimated |
|---|---:|---:|---:|---:|---:|
| June | 69 | 19 | 20 | 13 | 7 |
| September | 114 | 24 | 70 | 57 | 13 |

Across the 500 issuers, the sample test found 59 June and 344 September
count candidates, including 22 and 85 issuers with current holders.
For a CLI spot check, Pershing's 15,412,744 Netflix shares now show
0.3753% of 4,106,325,903 shares on September 30. The source is
`0001065280-26-000291`.

### Step 11c — remaining percentage gaps, 2026-12-26

The [gap inventory][ownership-11c] lists each current CUSIP
with no displayed percentage, using the same dated Schedule, financial
filings and split checks as the reports. Symbols label issuers. Use the
CUSIP to identify the security. The table counts **securities**.

| Evidence gap | June | September |
|---|---:|---:|
| No eligible dated fact, missing report in window | 47 | 6 |
| No eligible dated fact, check earlier cover page | 0 | 23 |
| Dated fact, no matching class | 0 | 6 |
| Ambiguous class | 2 | 8 |
| Conflicting class descriptions | 2 | 2 |
| Conflicting share counts | 0 | 1 |
| **Withheld** | **51** | **46** |

That leaves **49 June and 44 September issuers** without any percentage.
Alphabet accounts for two withheld CUSIPs per quarter. Berkshire's
Class A is covered while Class B is withheld. Counting the eight
September ambiguities as eight entirely uncovered issuers would miss
that distinction.

#### Where more filings could help

The CSV links the 47 June and six September gaps to missing period
reports (`period`). September's six are ADI, GD, LOW, RKT, SNA and WDAY.
The other 23 have local reports with cover dates from October 15 through
November 2, too late for September. Their preceding reports (`cover`)
might provide an earlier observation. Ten overlap June's list. All
66 distinct missing accessions reconcile to the 11a inventory.

Some of these gaps also require better class evidence. Eight of the 47
June titles and seven of the 29 September titles fall outside the
current matching rules. A download alone cannot resolve those cases.

#### Evidence already on disk

- **Excluded XBRL contexts.** The CSV lists financial accessions with
  in-window share facts before class and dimension checks. Among gaps
  without an eligible dated fact, 13 in June and seven in September
  have `CommonStockMember` on `StatementEquityComponentsAxis`. The
  reader accepts only undimensioned counts or the stock class axis.
  Review these separately. ETR's subsidiary counts cannot stand in for
  the parent. WDAY's generic count cannot establish Class A shares.
- **Schedule titles.** Of six September class mismatches, AZO, ETN and
  VTR have par-value text and an unclassified count. EL names Class A
  with par-value text and has an August 12 Class A count. REGN has a
  generic title against a Class A count. GRMN says “Registered Shares”.
  Review title matching before treating any of these as equivalent.
- **Ambiguities.** In both quarters STZ has competing classes and
  Berkshire's second CUSIP has a generic Schedule title. September
  adds HON and CPAY with multiple identifiers, plus CMCSA, LEN, SPG
  and WTW with class members that a generic title cannot identify.
  Retain the separate Alphabet class conflicts from Step 9a.
- **Conflicting values.** MTD's `0001037646-26-000074` reports
  21,683,802 in the GAAP fact and 19,890,405 on the cover page for
  September 30. Both specify whole shares. Keep the percentage blank.

### Step 11c.1 — share-count recognition, 2026-12-26

Compared the original and revised holder reports for the same 187
security-quarter pairs. The [11c inventory][ownership-11c]
remains the baseline. The counts below include each issuer once when
at least one current manager has a supported percentage.

| Quarter | With holders | Before | After | Exact date | Estimated |
|---|---:|---:|---:|---:|---:|
| June | 69 | 20 | 23 | 13 | 10 |
| September | 114 | 70 | 76 | 61 | 15 |

- June adds DPZ, FSLR, HSIC and ROST. HON is now withheld.
- September adds AMP, AZO, CSGP, DGX, EL, ETN, PODD and VTR. CSX and
  SO are now withheld. All three newly withheld cases have conflicting
  counts for the same date beyond the reported rounding precision.
- EL uses 247,291,223 Class A shares on August 12 as an estimate.
  The September Class B count cannot replace it. REGN remains ambiguous
  and MTD still has conflicting counts.

The [selection rules][percentage-of-shares-outstanding]
now handle dollar par values and common-stock equity components.
Testing exposed equity tables that report issued shares under the
outstanding-share tag. ZBH's September component matches the 319.6
million shares issued despite 129.5 million treasury shares. Reject it.
AMP's 86,983,652 outstanding shares reconcile to 338,609,083 issued
less 251,625,431 in treasury. Use the reported count.

**For 11d**, 59 distinct download candidates remain for 56 issuers
(775 MB raw). In the baseline inventory, exclude the June checks for
DPZ, FSLR, HSIC and ROST and the September cover checks for AMP, CSGP,
DGX and PODD. AMP's filing still serves June. That leaves 43 June
reports, six September reports and 19 earlier cover checks with nine
overlaps. Keep the historical acquisition paused. No new filing,
reprocessing or database change was needed for these results.

### Steps 11d.1 and 11d.2 — targeted filing preview, 2026-12-26

The [accession list][ownership-11d] contains the 59 distinct
10-Qs above. The [preview command][targeted-quarterly-filings]
uses the existing financial filing workflow. It resolves the complete
list against the local master before starting a download.

The master contains 74 rows for these 59 accessions. Without the set
filter, five joint filings selected a co-filer's archive path. With
`--set sp500`, all 59 planned paths matched the accession and issuer
CIK in the 11a inventory. No raw submission was present. The preview
selected and planned 59, reused zero, processed zero and failed zero.
SEC metadata puts raw downloads at 775,301,347 bytes. Budget roughly
1.46 GB including parsed output, plus database overhead.

### Steps 11d.3 and 11d.4 — batch results, 2026-12-26

**The batch added coverage for 30 issuers in June and 20 in September.**
Three gained coverage in both quarters. The audit compared the same 187
security-quarter pairs with the 59 filings excluded and included. Each
issuer counts once per quarter if at least one current manager row shows
`% Out`. No existing percentage or selected count changed.

| Quarter | With holders | Before | After | Exact date | Estimated |
|---|---:|---:|---:|---:|---:|
| June | 69 | 23 | 53 | 37 | 16 |
| September | 114 | 76 | 96 | 62 | 34 |

September gained 20 issuers, but only RKT had a new September 30
denominator. The 19 new estimates use counts 36 to 87 days old. Fifteen
were over 60 days old. Retain the estimate labels and observation dates.
These results describe the partial local 13F sample.

#### Filing and percentage checks

The [batch results][ownership-11d4] trace 68 checks to 59
accessions. Nine filings were candidates for both quarters. The CSV
records the issuer, CUSIP, Schedule, XBRL count and date or the reason
for withholding. Exact means same date. Reported values can be rounded.

| Check | Exact date | Estimated | Withheld |
|---|---:|---:|---:|
| June reports | 24 | 6 | 13 |
| September reports | 1 | 4 | 1 |
| Earlier covers for September | 0 | 15 | 4 |

All 59 raw hashes matched the parsed and normalized files. Filing
identities, dates and report ends matched the inventory. All analysis
views were complete and matched the normalized files. The repeat preview
reused all 59 and planned zero work.

Checked each new denominator against its issuer's XBRL facts, Schedule
class, 90-day window and split history. Recalculating current manager
percentages reproduced all 10,307 displayed values, including the 4,092
new ones. June still excludes 26 manager rows with possible amendment
overlap despite an available count.

#### Remaining gaps

Across all current securities, 18 June and 20 September percentages
remain withheld. Berkshire has a covered Class A and an uncovered
Class B. Alphabet has two withheld securities. The uncovered issuer
totals are therefore 16 and 18.

| Reason by security | June | September |
|---|---:|---:|
| No same-class count within 90 days | 10 | 6 |
| Ambiguous share class | 3 | 9 |
| Conflicting class descriptions | 2 | 2 |
| Conflicting share counts | 3 | 3 |

- BMY's July 22 cover count supports a September estimate only. The
  June 30 covers for BDX and ETR are 92 days before September 30.
- WDAY's August 25 Class A count qualifies. AON lacks a Class A count.
  NXPI and SNA lack a supported class match.
- CSX and SO report conflicting June values. FIS reports an equity
  component equal to issued shares despite treasury shares. Keep the
  existing safeguards.

#### Storage and next decision

The raw files total 775,301,347 bytes. Parsed JSON adds 684,629,160
bytes, normalized views 3,884,049 and fingerprints 3,455. The 59 SQLite
payloads add 2,292,545 bytes. Together these total **1.466 GB** of
content, excluding database and filesystem overhead. The allocated
files outside SQLite occupy 1.464 GB. The analysis database and its
sidecars used the same allocated space as after 11b.

Proceed to the manual two-quarter 13F run when ready. Reassess financial
gaps against the larger holder population before another 10-Q batch.

### Step 12a — acquisition size and readiness, 2026-12-26

The local master and daily indexes cover **111,263 unique ownership
accessions** filed from June 30 through December 18, 2026. All were
present in the polling catalog. Of 17,639 cached submissions, 15,380
had current processed outcomes. No parse failures or unsupported forms
were recorded in this window.

| Family | Missing raw | Cached to parse | Pending total | Extra raw GB |
|---|---:|---:|---:|---:|
| 13F | 22,692 | 39 | 22,731 | 4.05 |
| Schedules 13D/G | 12,847 | 123 | 12,970 | 0.59 |
| Forms 3/4/5 | 58,085 | 2,097 | 60,182 | 1.00 |
| **Total** | **93,624** | **2,259** | **95,883** | **5.64** |

**Storage.** The December 9 and 11 SEC submissions snapshots supplied
sizes for 91,655 missing files (5.591 GB). For the other 1,969, use the
mean missing file size for each exact form, separating amendments and
notices. The existing 564 MB of raw filings is already on disk.

Allow roughly **3.6 GB more for ownership SQLite including indexes**.
Of 246 MB in use, institutional tables and their estimated share of
security identifiers account for 152 MB against 188 MB of processed
13F inputs. Scaling by remaining 13F bytes gives about 3.3 GB. Scaling
the remaining tables by pending non-13F filing count adds about 0.3 GB.
The identifier estimate uses row counts. Large managers and differences
in disclosures can change both ratios. Measure again after the run.

Reserve **12–15 GB free** for this remaining window, including room for
JetStream, SQLite write-ahead logs and filesystem overhead. The volume
had 430 GiB free. These estimates exclude other feeds and future filings.

**Queue readiness.** The gateway was healthy. NATS and the ingest and
process workers were stopped. The persisted history consumer exists,
but live pending and unacknowledged counts still need checking. The
polling outbox had no unpublished messages and no dead letters.

Of the pending accessions, 95,820 came from batch discovery and 63 from
Atom. All 63 Atom cases and five batch cases had unresolved download
failures (65 HTTP 504 and three HTTP 502). These 68 are already included
in missing raw files, comprising 66 insider filings and two 13D/G filings.
Check them separately even if history drains successfully.

### Step 12b — acquisition order, 2026-12-26

**Recommendation.** Use the existing manual resume for an overnight run.
For a short session focused on investor reports, a bounded 13F import
can deliver the first useful results sooner. Defer queue changes.

| Scope | Downloads | Extra raw GB | Active hours | With stalls |
|---|---:|---:|---:|---:|
| 13F including notices and amendments | 22,692 | 4.05 | 1.9 | 2.8 h |
| 13F plus 13D/G | 35,539 | 4.64 | 2.9 | 4.2 h |
| All ownership families | 93,624 | 5.64 | 6.7 | 9.6 h |

These are download scenarios. The December 20–21 step 7 ingest log
recorded 11,483 ready submissions in about 67 minutes. Excluding one
20.6-minute gap during request failures, mean intervals between ready
events were 0.307 seconds for 13F, 0.274 for 13D/G and 0.233 for insiders,
grouped by the arriving form. The slower column applies the same share
of downtime to each scenario. Allow additional time for queue transfer,
new daily work, parsing and retries. Direct imports parse serially.

**Full resume.** One durable consumer handles all historical forms.
`ownership resume` has no family filter. It can be paused and restarted.
Stopping after two hours gives no assurance of a complete 13F quarter.

**Priority option.** The existing `ownership backfill` accepts a separate
`--master` and repeated `--form-type` flags. An offline `--noop` check
using a temporary index of pending accessions confirmed 22,731 unique
13F candidates and 35,701 with 13D/G. Both include cached work. No
submissions were acquired. The temporary index was discarded.

If choosing this route, regenerate a separate index from the polling
catalog for the exact filing dates above, matching the local indexes
and excluding current outcomes. Include 13F-HR, 13F-NT and both
amendments. Add Schedules 13D/G and amendments for beneficial ownership
and issuer identification. Keep those disclosures separate from 13F
totals. Forms 3/4/5 can wait for insider reporting.

Preview the restricted file with `--noop` and explicit 2026 year bounds
and form filters. Year bounds on the normal master would also select
filings before June 30.
Keep the normal master intact and history paused during a direct import.
The import leaves queued messages in place. A later resume can reuse
current outcomes. Prioritizing changes time to the first report and
adds preparation work. Completing all families still costs the full
download volume.

### Steps 12c and 12d — download and processing, 2026-12-27

See [manual downloads](../../../docs/ownership-scope.md#resume-queued-history)
and [acquisition checks][first-acquisition-checks].

All 44 download retries succeeded. The June 30 to December 23 filing
window includes 2,041 accessions after the December 18 baseline. The
last local daily index is December 23. The weekly check through December
25 lists no additions, corrections or removals.

| Family | Indexed and cached | Processed | Failed | Raw bytes |
|---|---:|---:|---:|---:|
| 13F | 23,702 | 23,700 | 2 | 4,242,911,681 |
| Schedules 13D/G | 15,123 | 15,123 | 0 | 716,687,953 |
| Forms 3/4/5 | 74,479 | 74,479 | 0 | 1,306,280,125 |
| Total | 113,304 | 113,302 | 2 | 6,265,879,759 |

The whole ownership database occupied 3,795,947,520 bytes plus a
172,562,112-byte WAL at inspection. It held 8,053,310 13F position rows.
The raw byte count above covers only the indexed window.

#### Handelsbanken parsing errors

**Step 14c — verified offline, 2026-12-27.** Both Svenska Handelsbanken
AB (publ) 13F-HR submissions report zero entries and zero value. Each
has a single row with a blank issuer, zero shares and zero value.

| Report date | Filed | Accession | Row CUSIP |
|---|---|---|---|
| 2026-06-30 | 2026-08-04 | 0001643792-26-000009 | M46528101 |
| 2026-09-30 | 2026-10-19 | 0001643792-26-000012 | 000000000 |

Both cached submissions processed successfully in a temporary database.
The parser drops the placeholder before creating securities or positions
and records a diagnostic. The filed summary remains unchanged. Both
reports treat the quarter as incomplete. An earlier holding can appear
as stale but contributes nothing to current totals. The original audit
counts below predate this fix.

### Step 13a — investor reports, 2026-12-27

All three fixture tests passed. Across the seven holdings submissions,
all 371 XML rows matched the stored issuer, class, CUSIP, quantity,
quantity type, option side and value. The eighth filing is the Pershing
notice. All eight filing links opened. The three investor pages and the
notice page were identical on a second read.

| Manager | June | September | New | Increased | Reduced | Unchanged | No longer reported |
|---|---:|---:|---:|---:|---:|---:|---:|
| Pershing Square | 15 | 16 | 2 | 1 | 8 | 5 | 1 |
| Berkshire Hathaway | 29 | 30 | 1 | 4 | 6 | 19 | 0 |
| Duquesne Family Office | 95 | 65 | 18 | 16 | 17 | 14 | 48 |

- Pershing's June amendment brings the total to $25,521,452,281.
  September totals $30,796,550,126. Both Howard Hughes rows combine to
  27,852,064 shares. The notice resolves to the same positions. Hertz
  appears separately as no longer reported.
- Berkshire totals $299,253,556,246 and $304,196,581,325. Apple appears
  once with 227,917,808 shares in both periods.
- Duquesne still fails both summary checks. The suspected 1,000× unit
  discrepancy appears in 86 of 86 comparable securities in June and
  60 of 60 in September. The page withholds values and weights. Amazon
  shares rose by 231,000 while calls stayed at 459,300 underlying shares.

### Step 13b — offline company coverage, 2026-12-26

**Dated issuer links are the largest gap.** Of the 500 issuer CIKs in
the December 18 S&P 500 snapshot, only 69 had a usable Schedule 13D/G
link by June 30 and 127 by September 30. The 326 Register listings start
December 20. Keep their dates intact. This audit used the existing cache
through December 18 with acquisition paused and 13a deferred.

| Issuers out of 500 | June 30 | September 30 |
|---|---:|---:|
| No unique dated issuer link | 431 | 373 |
| Linked, no current or stale holder | 0 | 9 |
| Linked, stale holders only | 0 | 4 |
| Current holders, all percentages withheld | 16 | 18 |
| Current % Out using an earlier count only | 16 | 34 |
| Current % Out using a quarter-end count | 37 | 62 |

Each issuer appears once per column. Require at least one displayed
manager percentage for any class to count an issuer as covered. Prefer
the exact-date category if both apply. That gives **53 of 500 (10.6%)**
in June and **96 of 500 (19.2%)** in September. Only 49 qualified in
both quarters. A quarter-end count can still be rounded.

The [security audit][ownership-13b] lists all 203 linked
security-quarter pairs, including 16 without current holders. The
symbols label the issuer in the December set. Use the CUSIP to identify
the security. For example, Berkshire qualifies via Class A even though
the index symbol is BRK-B and Class B percentages remain withheld.

#### How much evidence supports the reports?

| Local sample | June | September |
|---|---:|---:|
| Effective 13F manager portfolios across all issuers | 647 | 11 |
| S&P 500 issuers with current holders | 69 | 114 |
| S&P 500 securities with current holders | 71 | 116 |
| Current manager and security pairs | 13,479 | 200 |
| Current pairs showing % Out | 10,141 | 166 |
| Stale pairs excluded from current counts | 32 | 13,444 |

September has just one current manager for 60 of its 114 issuers.
DOC, DPZ, FIS and SBAC have only stale rows. Apple has five current
managers beside 443 stale ones. These differences reflect incomplete
filing coverage and cannot establish buying or selling.

Of the 38 security-quarter pairs with all current percentages withheld,
16 lacked a matching count within 90 days, 12 had ambiguous classes,
six had conflicting counts and four had conflicting class descriptions.
Possible amendment overlap suppressed another 26 June manager percentages
on securities with a usable count. Of 34 September estimates, 17 use
counts older than 60 days. Keep the estimate label and observation date.

#### Beyond the index

Count distinct nine-character alphanumeric identifiers on effective
positive share positions, excluding options, principal and the all-zero
placeholder. Require a single issuer CIK supported by the position date.
Later 13F filings may report those holdings. Later Schedules cannot
establish an earlier link.

| All local 13F identifiers | June | September |
|---|---:|---:|
| Eligible identifiers | 11,050 | 2,058 |
| Unique link by quarter end | 211 | 353 |
| First evidence after quarter end | 1,091 | 8 |
| No local Schedule evidence | 9,748 | 1,697 |

No held identifier had competing dated CIKs. Outside the December set,
140 issuers in June and 217 in September had linked current holders.
Only one had a displayed percentage, Exxon Mobil under its earlier CIK
`0000034088` in June. Keep it separate from `0002115436` in the set.
The other 139 June and all 237 September securities outside the set
lacked local outstanding-share facts.

#### Verification and follow-up

An independent SQL selection of baselines, restatements and additions
matched manager counts and share totals for every held identifier.
Recomputed current percentages matched the holder logic using the
Register split calendar and parsed financial filings. All 68 checks
from [11d.4][ownership-11d4] agreed. Direct company reports
also matched for Apple, Berkshire, Alphabet, Exxon Mobil and FIS.

The paused window starts June 30. All 19 indexed Schedules filed that
day are already processed. More 13Fs can add June managers, but the
queue cannot supply earlier issuer evidence. For July through September,
6,083 of 7,844 indexed Schedules remain unprocessed. Schedules filed
after September cannot establish links for either quarter.

### Step 13b — after acquisition, 2026-12-27

**September rose from 96 to 181 issuers with a current % Out. June
fell from 53 to 51.** The same 500 issuer CIKs, quarter ends and
90-day limit apply. Only 47 issuers qualify in both quarters. The
[updated audit][ownership-13b-post] covers 332 linked
security-quarter pairs. Compare it with the
[paused sample][ownership-13b] by quarter, CIK and CUSIP.

| Issuers out of 500 | June 30 | September 30 |
|---|---:|---:|
| No unique dated issuer link | 431 | 246 |
| Linked, no current holders | 0 | 0 |
| Current holders, all percentages withheld | 18 | 73 |
| Current % Out using an earlier count only | 16 | 58 |
| Current % Out using a quarter-end count | 35 | 123 |
| **At least one current % Out** | **51 (10.2%)** | **181 (36.2%)** |

The last row sums the two rows above it. Each issuer with a dated link
now has current holders in at least one class. Two September identifiers
have no holders, but CPAY and News Corp each have another linked CUSIP.

| Local sample | June | September |
|---|---:|---:|
| Effective 13F manager portfolios across all issuers | 8,972 | 8,916 |
| S&P 500 issuers with current holders | 69 | 254 |
| S&P 500 securities with current holders | 71 | 259 |
| Current manager and security pairs | 153,767 | 377,459 |
| Current pairs showing % Out | 109,316 | 269,525 |
| Stale pairs excluded from current counts | 31 | 3,348 |
| Percentages withheld for possible amendment overlap¹ | 197 | 462 |

¹ Counts only rows with an otherwise usable denominator. Apple has
6,194 current September managers and 110 stale ones, up from five
current and down from 443 stale. The 6,189 displayed current percentages
use the September 26 estimate. The five remaining rows have possible
amendment overlap. Company reports still show partial coverage. There
is no completed coverage interval recorded in the ownership database.

#### What changed

- **Links.** All 7,844 July to September Schedules are processed.
  September gained 127 linked issuers, 77 with a usable percentage.
  June gained none. The download starts on June 30 and all 19 Schedules
  from that day were already processed.
- **Holders.** Of the 13 September issuers previously missing current
  holders, 12 now show a percentage. SBAC still lacks a matching count.
- **Denominators.** No previously displayed count changed value, date or
  financial source where both runs displayed a percentage. NXPI gained
  a July 24 estimate because the latest eligible Schedule says
  `Common Stock`. ECHO and RKT lost class-specific evidence when newer
  Schedules used generic titles. WDAY's newer `Class A Stock` title
  fails the current class matcher. Of the
  [68 earlier checks][ownership-11d4], only NXPI, RKT and WDAY
  changed their denominator outcome.
- **Class conflicts.** AMZN and Berkshire Class A lost percentages in
  both quarters. For Amazon (`023135106`), one 13F row says Class A and
  one says Class C each quarter. For Berkshire (`084670108`), a single
  Class B label in each quarter conflicts with the Class A rows. See
  `0001486946-26-000004` and `0001486946-26-000008`. The current rule
  withholds percentages for the whole security. Keep these examples
  for review before changing the rule.

September gained 90 issuers and lost five, a net gain of 85.
June lost two. Among the 98 security-quarter pairs with current holders
and no displayed percentage, 54 have no matching count within 90 days,
20 have ambiguous classes, ten have conflicting class descriptions,
eight have conflicting counts and six lack outstanding-share facts.
Of 58 September estimates, 22 use counts older than 60 days.

#### Beyond the index and verification

| All local 13F identifiers | June | September |
|---|---:|---:|
| Eligible identifiers | 23,394 | 20,287 |
| Unique link by quarter end | 217 | 3,717 |
| Competing issuer CIKs by quarter end | 0 | 12 |
| First evidence after quarter end | 4,420 | 1,040 |
| No local Schedule evidence | 18,757 | 15,518 |

Outside the December set, 146 issuers in June and 3,139 in September
had linked current holders. Only one per quarter had a percentage.
June uses Exxon Mobil's earlier CIK `0000034088`. September uses
Bio-Techne `0000842023` with an August 17 count. Of 3,458 September
securities outside the set, 3,447 lacked outstanding-share facts.

The offline audit grouped filings once per manager and used the holder
report's amendment, stale-position, class and share-count rules. An
independent SQL selection agreed on manager counts and share totals for
all 3,934 uniquely linked, held security-quarter pairs. Recalculation
confirmed the displayed current percentages, including small positions
and estimates. The local quarterly and daily indexes matched all 113,304
ownership accessions and form types in the filing window.

Direct company reports matched for Apple, Berkshire, Alphabet, FIS and
both Exxon Mobil CIKs across the two periods. The reports with holdings
took 11 to 36 seconds each in this local run. Apple's September report
took the longest. These timings include the outstanding-share lookup.

**Next coverage check.** The local April 1 to June 29 indexes list
1,525 uncached Schedule 13D/G accessions against 419 of the 431 missing
June CIKs. Extending to January 1 gives 2,776 candidates across 426 CIKs.
Start with April if pursuing June coverage. Keep all index CIKs for each
accession until selection, then download each submission once. The index
can also name the reporting investor. Confirm the issuer and security in
the filing before accepting a link. These are candidates only. No older
history was downloaded.

#### Holder report follow-up, 2026-12-27

The [post-acquisition CSV][ownership-13b-post] records the
original audit. The [revised class checks][holder-classes] restored
percentages for these current manager positions.

[holder-classes]: ../../../docs/ownership-scope.md#percentage-of-shares-outstanding

| Security | June | September |
|---|---:|---:|
| Amazon | 6,198 of 6,208 | 6,212 of 6,220 |
| Berkshire Class A | 1,428 of 1,433 | 1,401 of 1,406 |

The September Berkshire Class A CUSIP also includes 144,772 shares
labelled `CL B NEW` in `0001504492-26-000006`. Keep that row visible
and flagged. Do not interpret the reported share sum as verified Class A
ownership. Berkshire B and both Alphabet classes still lack an
unambiguous denominator. GoDaddy lacks a matching count within 90 days.

Compared 31,066 September report rows for Apple, Amazon, Berkshire,
Alphabet and GoDaddy. Holdings, values, source filings and stale status
matched the earlier reports. Four additional share changes were withheld
for class conflicts. June and September manager counts matched the CSV.

In a local run including split and share-count lookups, September Apple
took 24.3 seconds before the change, 14.0 seconds on the first request
afterwards and 0.6 seconds on repeat. The other four companies took
0.3 to 1.6 seconds each in the same process. First requests and separate
CLI runs still pay for the portfolio and peer checks.

#### Follow-up C — portfolio validation during processing

**Before step 15.** Both entry points used the same holder report code.
The web server kept the ownership store open, so a second company could
reuse checks for managers it shared with the first. Each invocation of
`chop ownership holders` opened a fresh store and repeated that work,
even for the same company.

**Memory check, 2026-12-27.** With all 17,888 effective June and September
manager portfolios checked, clearing the cache reduced the live Go heap
from 53.8 to 2.7 MiB after garbage collection. Peer quotes accounted for
45 MiB of the 51 MiB retained. Cloning the maps temporarily added 7.5 MiB.
The cache retains one reporting window and has no fixed byte limit.
These measurements exclude SQLite and temporary report allocations.

**Implemented.** Processing produces one consistent portfolio per
manager and quarter. Investor and company reports read those results
without scanning portfolios or validating peer prices on demand.

- [x] 15a — Define the [portfolio model and processing rules][portfolios].
      Check grouping and source attribution against both local quarters.
- [x] 15a.1 — Reuse filed summaries, position rows and the existing view.
      Persist validation decisions with one new manager-quarter table.
- [x] 15b — Resolve amendments, reconcile each filing in its original
      units and store selection and unit conversion decisions.
- [x] 15c — Persist valuation decisions and revalidate affected managers
      after late filings and corrections. Verify replay order independence.
- [x] 15d — Switch both readers, remove the report-time validation cache
      and compare cold CLI and web results before and after a correction.
- [x] 15e — Report disclosure quality and generate per-manager evidence
      for manual review and possible SEC submission.

**Verification, 2026-12-27.** A temporary database with 23 cached
submissions reproduced Pershing's 16 September positions and
$30,796,550,126 total. The sample flagged both Duquesne quarters as low
and PeakShares June as high. Duquesne's sums differed by −4 and +1 in
filed units. Winslow and StoryOne showed same-day ordering conflicts.
Cached hashes matched after processing. Replacing Geode's 8,379-row
filing took 0.36 seconds in this small sample.

A separate synthetic restatement of those 8,379 rows introduced a
one-dollar discrepancy. Saving it took 0.36 seconds, added 3.41 MiB
to SQLite and refreshed eight valuation decisions. Duquesne's September
comparisons fell from 22 to four when Geode became ineligible. June
stayed at 59. The September arithmetic mismatch still withheld USD.

A separate fixture compared a fresh CLI with first and repeat web
requests. Both showed 1,234 shares and a value mismatch. After replacing
the accession, both showed 2,222 shares and cleared the mismatch. A new
web server returned the same result. One stale manager stayed excluded.

**Replay benchmark, 2026-12-28.** A fresh save skips replacement cleanup.
The primary key on `security_identifiers` now starts with the source
accession. SQLite uses it for replacement cleanup. The 13F parser tracks
seen CUSIPs per filing and keeps the first label and all position rows.
Resuming replay skips completed accessions before reading their headers.

Two fresh databases used the same 5,022 cached files, sampled across
the sorted filenames with selected 13F examples added. Both processed
4,826 filings, including 929 institutional filings and 374,839 position
rows. All 16 tables matched row for row apart from update timestamps.

| Local replay | Before | After |
|---|---:|---:|
| Fresh database, one run each | 89.94 s | 55.80 s |
| Completed database, median of three runs | 0.219 s | 0.069 s |

For a separate replacement check, deleting one accession's 90 identifiers
from 248,102 rows took 12.17 ms before and 0.15 ms after the key change.
These are median statement times over 11 warm runs with each transaction
rolled back. The query plan changed from a table scan to an index search.

The original build ran first. Filesystem caching and the mix of filings
can affect the numbers. These timings exclude setup and downloads.

**Replay step 5a — 13F peer validation, 2026-12-28.** The current
replay checks a security again as managers file for the same quarter.
An offline experiment kept filing reconciliation, amendment selection
and share price calculation in each save. After loading the sample, it
looked up peers once per quarter and CUSIP, compared each eligible
position and decided each holdings portfolio once. It reused the same
16-candidate limit, eligibility rules, median and valuation logic.

| Work on the same 5,022 files | Per filing | One final pass |
|---|---:|---:|
| Replay including validation | 52.84 s | 37.29 s |
| Time spent on peer checks and valuations | 18.95 s | 4.68 s |
| Peer lookups | 240,911 | 29,208 |
| Position comparisons attempted | 1,469,331 | 240,465 |
| Portfolio valuation decisions | 6,186 | 771 |

The timed runs used fresh temporary databases, one at a time, with the
prototype first. Its 32.61 s load plus 4.68 s validation reduced elapsed
time by 29% on this sample. Even without peer checks, successive blocks
of 1,000 files took between 4.34 and 10.07 s. File counts alone make a
poor estimate of the work remaining.

All 702,272 rows across 16 tables matched apart from update timestamps.
Of the 771 holdings portfolios, both runs used filed values for 735,
estimated seven and withheld 29. Notices and missing baselines stayed
separate. Foreign key checks passed.

**Restart risk.** Forcing a rollback just before the final commit left
all 4,826 processed filings in place with no completed peer checks.
After reopening, replay reused every filing. Explicitly rerunning the
final pass reproduced all 16 tables. A reader could see incomplete
valuations in the meantime. A restart that only checks for new filings
would skip the outstanding validation entirely.

#### Replay step 5b — bounded batch design

Proposed for offline replay only. The current command still commits
each filing independently.
Keep live processing and direct backfill on their existing paths. A
reader must see either the previous committed portfolios or the complete
new batch, including all changes to other managers' valuations.

1. In `importer.Replay`, retain filename order and the existing
   `NeedsImport` check. Parse outside the write transaction. Start the
   benchmark with at most 32 parsed filings or 10,000 institutional
   positions per batch. Flush before exceeding either limit and at the
   end of the scan. Save an oversized filing alone. These are trial
   limits, with no new settings.
2. Reuse the store's `Save` logic inside one SQLite transaction. Keep
   reconciliation, amendment selection and share prices per filing.
   Defer only the peer checks. Collect the old and new manager-quarter
   keys and the union of their previous and current quarter-CUSIP pairs.
   Include removals and eligibility changes even if shares stay equal.
3. Use the final rows in the transaction to look up peers once per pair.
   Keep the existing 16-candidate rule. If every changed manager sorts
   beyond a full candidate list, check only those changed holders.
   Otherwise recheck all holders of that pair. Decide each rebuilt
   holdings portfolio and each portfolio with changed comparisons once,
   including portfolios that lost their last comparison. Commit together.
4. On a parse failure or unsupported form, flush earlier filings first.
   Use the existing `RecordOutcome` path so a replaced filing can lose
   eligibility immediately. Keep unreadable header diagnostics and
   continue scanning as today.

Count processed filings only after commit. Hold 100% until the last
batch commits. Cancellation or a storage error discards pending work
and rolls back the open transaction. Rerunning skips committed successes
and unsupported forms, retries failures and replays unfinished work.
No checkpoint table or separate final pass is needed.

**Before adoption.** Compare against per-filing replay on the 5a sample
and a set of large managers with overlapping holdings. Measure elapsed
time, peak memory and longest transaction. Check all 16 tables excluding
update timestamps. Test a restatement across a batch boundary, removal
of a peer, cancellation before commit and restart. Verify a second
connection sees consistent results throughout. The 29% saving above
applies only to the single final pass experiment.

#### Replay step 5c — progress

Removed the remaining-time estimate from progress and the final
summary. Keep the [scan percentage, filing counts,
throughput and elapsed time][replay-cached-filings].

#### Full replay baseline

On December 28 the operator ran `./bin/chop ownership replay` with
per-filing commits. The run scanned **129,931 entries** and processed
**121,931 filings** at **67.4 filings/s**, with zero reused and zero
failed. The remaining 8,000 entries were outside the processed count.
The summary does not identify them individually.

| Elapsed | User CPU | System CPU | CPU utilisation |
|---:|---:|---:|---:|
| 30:08.09 | 941.09 s | 779.43 s | 95% |

Use this run for the next full comparison. The 5a sample has fewer
peers. Its speedup cannot be extrapolated to the full cache. Check
database size, report timings and [disclosure quality][quality] separately.
A successful replay alone cannot establish index coverage.

[quality]: ../../../docs/ownership-scope.md#disclosure-quality

#### Post-replay validation

On December 28, 2026 the operator repeated the full replay after adding
dated Schedule classes. The rebuilt database contains 121,931 processed
filings and no failed outcomes. The operator reported zero reused. All
eight acceptance filings and both Handelsbanken submissions processed.

| Run | Entries | Filings/s | Replay elapsed | Shell elapsed | User CPU | System CPU |
|---|---:|---:|---:|---:|---:|---:|
| Baseline | 129,931 | 67.4 | 30:08 | 30:08.09 | 941.09 s | 779.43 s |
| Dated classes | 129,931 | 66.2 | 30:41 | 46:05.98 | 939.83 s | 751.48 s |

Replay elapsed increased by 33 seconds (1.8%). The second shell timing
includes another 15:24.98 beyond the replay clock. The logs do not
explain the difference. Keep both measurements for future comparisons.

The cache contains the 121,931 ownership submissions, 4,880 submissions
for other forms and 3,120 fingerprint files. Checking the headers
accounted for all 8,000 entries outside the processed count. SQLite
occupied 4,096,880,640 bytes (3.82 GiB) with 8,053,310 institutional
position rows and 23,195 manager-quarter records, including notices
and missing baselines.

**Coverage.** The [verbose status check][replay-status] used June 30 as
the first filing date. The last indexed ownership filing was December 23.

| Family | All processed | Indexed in window | Cached in window | Processed in window |
|---|---:|---:|---:|---:|
| 13F | 23,712 | 23,702 | 23,702 | 23,702 |
| Schedule 13D/G | 15,635 | 15,123 | 15,123 | 15,123 |
| Forms 3/4/5 | 82,584 | 74,479 | 74,479 | 74,479 |
| Total | 121,931 | 113,304 | 113,304 | 113,304 |

Missing, failed, pending and unsupported counts were zero in every family.
The remaining 8,627 stored filings predate the window. A read-only check
matched 573,082 master rows across all forms to the retained Q2, Q3 and Q4
archives. The last archive header established a December 26 cutoff.

The rebuilt database has zero coverage records. [Replay][replay-input]
scans files and cannot attest to omissions from an index. Only a
[direct backfill][replay-index] without CIK, form or row limits records
the checked interval. Status and previews leave it unchanged.

The [holder report][replay-holders] needs a recorded, complete 13F interval
from the selected quarter end through the next quarter end. The archives
span June 30 through September 30, but the June report has no saved
interval. September also needs December 31. Both warnings remain valid.
After the December 31 cutoff is available, refresh the indexes and check
the window from June 30 again. A direct backfill can then record coverage
for both quarters and acquire any missing filings. No replay is needed.

**Reports.** All 34,996 rows matched between the CLI and the web company
pages before and after F2, O4 and O5. The check compared manager, CIK,
shares, percentage, change, USD, period, latest filing date, flags and
totals after normalizing display formatting. Percentages include eligible
stale rows. Manager and share totals exclude them.

| Issuer and CUSIP | Quarter | Managers | Stale | Percentages shown | Rows with class conflict |
|---|---|---:|---:|---:|---:|
| Amazon 023135106 | June | 6,208 | 1 | 6,199 | 2 |
| Amazon 023135106 | September | 6,220 | 116 | 6,328 | 2 |
| Alphabet 02079K107 | June | 5,304 | 0 | 0 | 0 |
| Alphabet 02079K305 | June | 5,856 | 1 | 0 | 0 |
| Alphabet 02079K107 | September | 5,265 | 97 | 0 | 4 |
| Alphabet 02079K305 | September | 5,827 | 101 | 0 | 4 |

Amazon used exact quarter-end counts of 10,783,000,000 and 10,811,000,000
shares. Alphabet lacked unambiguous class evidence for a denominator in
both quarters. Its issuer heading lost the arbitrary GOOGL prefix. This
was the only change across the four company and three investor pages.

Timings below are individual observations in seconds after the fixes.
CLI runs used fresh processes. Web checks rendered local HTTP requests
in process, including server startup on first open and reopen. They did
not flush the OS cache. Repeat and reopened pages were byte-identical.

| Company | Quarter | CLI | Web first | Web repeat | Web reopened |
|---|---|---:|---:|---:|---:|
| Amazon | June | 3.35 | 1.958 | 0.299 | 0.297 |
| Amazon | September | 2.10 | 1.439 | 0.373 | 0.364 |
| Alphabet | June | 1.44 | 0.779 | 0.439 | 0.446 |
| Alphabet | September | 1.49 | 0.916 | 0.579 | 0.585 |

The [quality report][quality] counted 8,973 June and 8,917 September
holdings portfolios. Processing estimated USD for 156 and 144 and
withheld it for 369 and 319 respectively. These are disclosure checks.
Local failures were zero. September totals were $30,796,550,126 for
Pershing and $304,196,581,325 for Berkshire. Duquesne retained both
value mismatch warnings and no USD estimates.

[replay-status]: ../../../docs/ownership-scope.md#check-coverage
[replay-input]: ../../../internal/edgar/ownership/importer/replay.go#L25
[replay-index]: ../../../internal/edgar/ownership/importer/workflow.go#L136
[replay-holders]: ../../../internal/edgar/ownership/store/holders.go#L100

### Step 14a — Duquesne and 13F values, 2026-12-26

**Decision.** Keep the share-only policy for unreconciled quarters.
Never correct a filing by guessing a multiplier. The [SEC instructions
for Form 13F][units] specify dollar rounding starting January 3, 2023.
Reconcile each accession in its filed units before applying the unit
convention for its filing date. This includes amendments filed after
the change for a period before it.

| Duquesne | Rows | Row sum | Summary | Difference |
|---|---:|---:|---:|---:|
| [June][duq-june] | 95 | 5,210,856 | 5,210,860 | −4 |
| [September][duq-sept] | 65 | 4,470,867 | 4,470,866 | +1 |

Both counts match. No later 13F amendment for this manager appeared in
the local indexes through December 18. The September Amazon share row
reports 192,493 for 772,600 shares, or about 0.24915 per share. The
median for four other managers was about 249.15. Amazon was the only
September comparison with at least three peers. In June, all 86
comparable share positions showed a roughly 1,000-fold gap.

**Local audit.** The stored summaries matched the cached XML for all
747 holdings filings, including 50 amendments. The quantities, values
and normalized CUSIPs matched for all 354,207 rows. The audit excluded
notices. In 36 filings the row sum differed from the summary. Six of
those also had count discrepancies.
Of the 36, 24 had a gap no larger than half the row count, consistent
with rounding in isolation. Eight of those 24 also showed a possible
scale error in the peer comparison below. A small tolerance would
silently accept suspect values.

**Independent check.** For June and September 2026, group positive
share positions by accession and CUSIP, excluding options, principal
and the placeholder CUSIP. Divide summed value by summed shares. Use
the same quarter and CUSIP from at least three other managers whose
original filings reconcile on count and value. Divide the peer median
by the subject's value per share. For the sample screen, require five
comparable CUSIPs and flag a median ratio between 900 and 1,100.

Of 585 filings with matching counts and totals and enough comparisons,
**45 also showed a possible 1,000-fold scale error**. For example,
`0001050743-26-000010` reconciles at 8,698,596 across 1,390 rows.
All 672 comparable CUSIPs fell in that range. The sample is heavily
weighted toward June. Treat these results as review candidates. They
do not establish a correction or a market-wide error rate.

**Reporting.** Preserve raw inputs. Keep quantities, eligible changes
and ownership percentages independent of valuation. Hide USD, weights
and value ranking for a mismatched quarter. List those positions by
issuer. A reconciled restatement can restore values only if subsequent
additions also reconcile. Check each quarter independently. For matching
totals, disclose the assumption that the filer used the required units.
Step 14a.1 extends the original offline comparison to the reports.

### Step 14a.1 — historical unit checks and estimates

The proxy review covered 17 Duquesne filings from September 2022 through
September 2026. The December 2022 report filed in February 2023 used
dollars. The next 15 summaries suggest a return to thousands. Four of
those filings balance exactly. This pattern warrants review. It does
not establish an official correction.

The [fixtures](../../../internal/web/site/testdata/duquesne) now include four
earlier submissions. They preserve the original holdings and summaries.

| Period | Rows | Filed summary | Row sum minus summary |
|---|---:|---:|---:|
| September 2022 | 65 | 1,763,330 | −1 |
| December 2022 | 58 | 2,020,266,796 | 0 |
| March 2023 | 48 | 2,307,782 | −2 |
| March 2024 | 73 | 4,387,664 | 0 |

The March 2024 test uses three synthetic managers with five comparable
securities. With that evidence the report labels USD 4,387,664,000 as
an estimate. Without peers it shows the filed 4,387,664. The raw amount
survives replay. See the
[estimate rules](../../../docs/ownership-scope.md#estimated-13f-values).

**Local results before 12c.** The read-only company sample checks
effective manager portfolios. Step 14a counted individual filings.

| Period | Suspected scale errors | Of which estimated | Possible rounding |
|---|---:|---:|---:|
| June 2026 | 53 | 30 | 10 |
| September 2026 | 0 | 0 | 1 |

Duquesne's June comparison flagged all 86 comparable securities.
September lacked enough comparisons. Both summaries still disagree with
their rows, so both quarters withhold USD and weights. The sample
reconciled quantities for Amazon, Apple, Microsoft and both Alphabet
classes. Repeat after 12d with the larger peer population.

```sh
CHOP_OWNERSHIP_SAMPLE="$PWD/data" go test -count=1 -v \
  ./internal/edgar/ownership/store -run '^TestCompanyOwnershipSample$'
```

### Step 14a.1 — post-acquisition valuation audit, 2026-12-27

**Keep the existing thresholds.** The two quarters produced 587 suspected
scale errors across 327 managers. Of those managers, 260 were flagged
in both quarters. A check using all eligible peers reproduced every
flag and estimate decision. This tests sensitivity to peer selection.
It cannot establish the true dollar amounts or a false-positive rate.

| Effective manager portfolios | June | September | Total |
|---|---:|---:|---:|
| Portfolios | 8,972 | 8,916 | 17,888 |
| Suspected 1,000× understatement | 314 | 273 | 587 |
| Of those, shown as estimates | 173 | 158 | 331 |
| Of those, USD withheld | 141 | 115 | 256 |
| Value mismatch in a selected filing | 248 | 220 | 468 |
| Both value mismatch and scale flag | 38 | 30 | 68 |
| Possible rounding | 106 | 87 | 193 |
| Row count mismatch | 148 | 142 | 290 |
| USD withheld for any reason | 351 | 305 | 656 |
| USD shown as filed | 8,448 | 8,453 | 16,901 |

The 656 withheld portfolios comprise 256 flagged for scale and 400
with only a valuation mismatch. Count discrepancies affect quantity
comparisons separately. Even a one-unit summary difference coincided
with a scale flag in ten portfolios. Duquesne still differs by −4 in
June and +1 in September. All 86 and 60 comparable CUSIPs respectively
support the scale warning. Neither quarter qualifies for an estimate.

#### Scope and checks

The local sample includes filings through December 23. An independent
read of all 18,274 processed 13F-HR and 13F-HR/A submissions confirmed
the cached file hashes and XML summaries. All 7,392,830 rows matched
the database on CUSIP, amount, amount type, put/call and filed value.
The two [Handelsbanken failures](#handelsbanken-parsing-errors) remain
outside these figures. Notices supply no positions.

The effective selection retained 7,035,397 rows from 17,971 accessions.
The company sample also checked Apple, Amazon, Microsoft and both
Alphabet CUSIPs against the cached submissions and holder reports.

For the wider check, use all reconciled, complete standalone baselines
or restatements for the same quarter. Exclude the subject manager.
Use one implied price per manager and CUSIP, with positive share
quantities and no options. Apply the existing median agreement and
portfolio thresholds. The comparison counts changed for 75 flagged
portfolios. In 1,175 portfolios even the wider check found fewer than
five comparable CUSIPs. An unflagged result offers little assurance
in these cases.

#### Amendment review

Evaluate each step against the same final peer population to isolate
the effect of the filing. This does not reconstruct what was known
on each filing date.

- Of 283 restatements, 38 cleared a value mismatch. Of these, 37
  restored filed USD and one qualified for an estimate. Two
  restatements introduced a mismatch. Of 90 NEW HOLDINGS amendments,
  three introduced a mismatch and none cleared one.
- AR Asset Management's June restatement changed the Apple value
  from 73,345 to 73,344,658 for the same 253,472 shares. See
  `0001080166-26-000003` and `0001080166-26-000020`. The original
  summary balanced. The restatement removed the scale flag.
- CalSTRS restated June again on November 13. The Apple check now
  expects 22,338,787 shares from `0001081019-26-000022`, superseding
  the August restatement's 22,278,223.
- Two September filing sequences have same-day accession order that
  differs from acceptance order. Review Winslow (`0001286534`) and
  StoryOne (`0002079652`) before moving selection into processing.
  Winslow's restatement reconciles while its later accepted original
  does not. Retain both timestamps and the amendment evidence.

#### Cases to carry into processing

- **Reverse direction.** PeakShares' June filing `0001398344-26-013991`
  balanced at 134,381,603,000. Its implied prices were about 1,000
  times *higher* than peers in 122 of 122 comparisons. All 133 September
  comparisons were near parity. The current screen displays June as
  filed. Add a reverse-direction review case before considering any
  correction.
- **Mixed values.** Banque Cantonale Vaudoise's June filing
  `0001793755-26-000006` balanced. Of 816 comparisons, 604 supported
  the multiplier and 195 were near parity. A portfolio median alone
  would suggest multiplying even those 195. Keep the agreement rule.
- **Instruments outside the screen.** Of 331 estimates, 31 include
  options or principal amounts. For Alken Asset Management, the share
  comparisons supported the multiplier in both quarters, but all 55
  comparable principal positions were near parity on value per unit.
  Scaling both principal and value can leave that ratio unchanged.
  Review the scope of estimates before applying a share-based inference
  to other instruments.
- **Insufficient evidence.** In 15 portfolios all available comparisons
  supported the multiplier but only one to four were available. Another
  25 had five or more matches below the 80% agreement threshold in the
  wider check. Neither group qualifies for a displayed estimate.

#### Reading the [audit CSV][ownership-14a1]

The CSV contains 1,920 review rows, including all 373 amendments. It
keeps filing sequences, scale flags, count and value mismatches, the
additional review cases above and selected controls. It omits routine
single filings. Filter `is_current=yes` for the 1,537 current review rows.
The table above uses the entire population.

- Group by quarter and manager CIK. Read CIKs as text. Stage follows
  filing date then accession. The accepted timestamp comes from the
  submission header. Selected accessions are space separated.
- Difference means the row sum less the filed summary, in filed units.
  Each accession must reconcile separately. USD treatment describes
  the report at that stage. Only flagged rows have sample counts.
- The `all_` columns use the wider peer group. Ratios divide the peer
  median by the subject price. Near parity means within 10% of one.
  Reverse matches use the reciprocal of the 900 to 1,100 range.
- The `extra_` counts are diagnostic only. For current estimates with
  options or principal, group by CUSIP, amount type and put/call.
  Compare like instruments using the wider peer rules. Other means
  outside both ranges. Unverified means no reliable comparison.

### Duquesne evidence review — 2026-12-26

The [evidence and draft letter][duquesne-review] cover
the 12 quarters ending December 2023 through September 2026. The
ownership importer used a temporary master restricted to CIK 1536411,
filing years 2024–2026 and the 13F holdings, notice and amendment forms.
The preview selected 12 submissions. The live run processed ten through
the proxy and reused two. It left the market-wide history queue paused.

All 819 stored rows matched the original submissions. The evidence
compares three named managers using a fixed sample for review. Their
36 comparison filings were read separately through the proxy and were
not added to the ownership database. The SEC inquiry has been sent.

## Reports

Use the [investor guide](../../../docs/ownership-scope.md#investor-reports)
and [company guide](../../../docs/ownership-scope.md#institutional-holders)
for current rules. Aggregate insider and free-float percentages remain
deferred.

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

### Previous issuer selection policy

The following measurements describe the former constituent filter.
They provide a baseline for comparing the change in acquisition volume.

#### Validation snapshot

A partial `ownership.db` was compared with the 2022 through 2026
master index before the clean rebuild. Parsed issuer relationships were the
oracle, and candidate selection used only master-index rows.

| Set | Family | Issuer filings | Selected | Missed | Recall |
|---|---|---:|---:|---:|---:|
| `us-gaap` | Form 4 | 249 | 249 | 0 | 100% |
| `sp500` | Form 4 | 5,145 | 5,145 | 0 | 100% |
| `sp500` | Schedule 13D | 4 | 4 | 0 | 100% |

The partial database contained no parsed Schedule 13G issuer relationships and
no Schedule 13D issuer relationships for `us-gaap`. Those cells could not be
validated.

Candidate precision in the parsed sample was 92.2% for `us-gaap` Form 4 and
98.7% for `sp500` Form 4. Lower precision creates extra downloads but does not
lose issuer data.

#### Previous candidate counts

The retained master index used for this assessment yielded these unique
accession counts under the former index policy.

| Set | Form 4/4A | Schedule 13D | Schedule 13G | Total |
|---|---:|---:|---:|---:|
| `us-gaap` | 8,402 | 86 | 523 | 9,011 |
| `sp500` | 165,744 | 460 | 9,492 | 175,696 |

These are safe candidate counts. Parsing determines the actual issuer and can
identify false positives.

## Before completing the ownership feature

- [x] Add optional `--cik` to `chop ownership backfill`. Preview and
  import share the same index filter. Targeted runs leave market-wide
  coverage unchanged. Both `1536411` and `0001536411` selected the same
  12 filings in the [Duquesne preview][duquesne-review].
- [x] Repeat the [14a.1 valuation audit][audit14] for both quarters.
  Review flags, amendments and possible false positives before changing
  thresholds or extending estimates to other cases.
- [x] Review split and security identity changes in investor comparisons.
  Show the prior quantity alongside its split-adjusted equivalent and
  withhold changes for unresolved events and identifier changes.

[audit14]: #step-14a1--post-acquisition-valuation-audit-2026-12-27
[indexes]: https://www.sec.gov/search-filings/edgar-search-assistance/accessing-edgar-data
[units]: https://www.sec.gov/rules-regulations/staff-guidance/frequently-asked-questions-about-form-13f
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

[ownership-11a]: ownership-11a.csv
[ownership-11c]: ownership-11c.csv
[ownership-11d]: ownership-11d.txt
[ownership-11d4]: ownership-11d4.csv
[ownership-13b]: ownership-13b.csv
[ownership-13b-post]: ownership-13b-post.csv
[ownership-14a1]: ownership-14a1.csv
[duquesne-review]: duquesne-13f/README.md

[resume-queued-history]: ../../../docs/ownership-scope.md#resume-queued-history
[ownership-corporate-actions]: ../../../docs/ownership-corporate-actions.md
[first-acquisition-checks]: ../../../docs/ownership-scope.md#first-acquisition-checks
[map-ownership-securities-offline]: ../../../docs/register.md#map-ownership-securities-offline
[percentage-of-shares-outstanding]: ../../../docs/ownership-scope.md#percentage-of-shares-outstanding
[targeted-quarterly-filings]: ../../../docs/cheat-sheet.md#targeted-quarterly-filings
[replay-cached-filings]: ../../../docs/ownership-scope.md#replay-cached-filings
