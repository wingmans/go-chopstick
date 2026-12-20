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
3. **Expand coverage.** Validate the same table against Duquesne Family
   Office and Berkshire Hathaway. Then verify daily index reconciliation,
   measure OpenFIGI mapping coverage and expand acquisition market-wide
   before publishing company reports. The first two steps require no
   price feed, security mapping service or market-wide backfill.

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

**Open issue for step 2.** The notice contributed zero holdings. Its XML
identifies Pershing Square Inc. by CIK `0002026053` and file `028-25746`.
The September holdings report confirms the reverse relationship with
Pershing Square Capital Management, L.P. (CIK `0001336528`). This check was
manual. The parser retains the other manager's name and file number but
drops its CIK. Preserve that CIK and match it to a holdings report for the
same quarter before automatically following a notice. Leave an unverified
link unresolved.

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

[indexes]: https://www.sec.gov/search-filings/edgar-search-assistance/accessing-edgar-data
[mapping]: https://www.openfigi.com/api/documentation
[figi]: https://www.openfigi.com/about/faq
[ps-june]: https://www.sec.gov/Archives/edgar/data/2026053/000117266126003790/0001172661-26-003790-index.htm
[ps-add]: https://www.sec.gov/Archives/edgar/data/2026053/000117266126005426/0001172661-26-005426-index.htm
[ps-sept]: https://www.sec.gov/Archives/edgar/data/2026053/000117266126005427/0001172661-26-005427-index.htm
[ps-notice]: https://www.sec.gov/Archives/edgar/data/1336528/000117266126005462/0001172661-26-005462-index.htm
