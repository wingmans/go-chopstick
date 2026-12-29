# Validated 13F portfolios

**Step 15 · 2026-12-27**

Processing owns one portfolio per reporting manager and quarter end.
The CLI and web read the same committed positions, dollar treatment,
warnings and filing links. Comparing 13F portfolios requires no raw
13F submissions, amendment selection or new peer checks. The company
report uses stored Schedule 13D/G classes and parsed financial filings
for [percentages][percentage-of-shares-outstanding].

See [report usage][ownership-scope], the [cost measurements][cost]
and the [full replay baseline](ownership-plan.md#full-replay-baseline).
The ownership store remains on v1. Recreate an older ownership database
and replay the cached inputs before switching workers and readers to
this schema. The filing cache is independent of the database.

## Processing responsibilities

The worker processes retained files through `ProcessRetained`. Direct
backfill uses `ProcessOne`. [Offline replay][replay] scans the local
cache. All three reach `parseAndSave` in [the importer][importer].
The ownership parser reads XML and [the store][store] owns transactions.

Keep every cached submission byte-for-byte as received. Processing and
replay must leave its hash unchanged. Retain the filed summary and row
values in SQLite, including their original units. Keep amendments under
their own accessions. Source rows retain their accession and row number,
discretion, voting information and other managers.

## What processing writes

The only new table is `portfolios`, keyed by `manager_party_id` and
`report_period`. Processing maintains the baseline or notice accession,
quantity completeness, valuation decision, totals, warnings and peer
counts. Only managers with a CIK contribute to cross-filing comparisons
or company counts.

Reuse the [existing tables and indexes][schema].

- `filings` retains filing metadata, status and diagnostics. Keep manager
  links and notices even when a submission has no position rows.
- `institutional_summaries` holds the manager's filed summary per
  accession. Separate fields record effective selection, actual row
  count, sum in filed units, mismatches and the filing's USD multiplier.
  For a holdings filing without a summary, record the absence explicitly
  on the reconciliation row. Leave the filed figures unknown, retain
  selection and mark the portfolio incomplete with USD withheld.
- `institutional_positions` remains the only copy of the parsed lines.
  Keep the original quantities and values. Record any line-level
  exclusion or overlap identified during processing alongside the row.

The first contributing share row per CUSIP carries the combined implied
price and comparison result for that manager and period. The original
amounts stay on their own lines. All report decisions survive a restart.

## What reports read

The instrument key is CUSIP, reported class, amount type and put/call.
Reuse `InvestorSecurity`. Sum all matching lines within an accession,
including separate discretion lines. Preserve the first issuer label in
source order. Record shared discretion and possible repeated additions
before grouping loses the evidence. Keep both sides of an overlap.

The regular SQLite view `effective_institutional_positions` joins
selected rows to their stored decisions. It applies each accession's
unit multiplier and exposes conventional and display USD separately.
It retains the source accessions. A portfolio can exist without rows.

Use the existing indexes by manager and period, and by CUSIP and period.
Filter before grouping. A company query should read only matching
instruments and the corresponding portfolio headers, including current
headers for managers found only in the preceding quarter.

### Check against the local sample

A read-only grouping of processed filings reproduced the [14a.1 audit]
counts. The figures include placeholders and exclude the two failed
Handelsbanken submissions.

| Measure | June 2026 | September 2026 |
|---|---:|---:|
| Effective holdings portfolios | 8,972 | 8,916 |
| Selected filings | 9,033 | 8,938 |
| Selected source rows | 3,468,536 | 3,566,861 |
| Instruments grouped within each filing | 2,567,048 | 2,582,561 |
| Instruments grouped across each portfolio | 2,557,771 | 2,577,643 |

Persisting grouped contributions would add 5,149,609 rows. Start with
indexed reads and measure both report paths before considering a second
copy. Pershing reconciled to 15 June positions from 16 rows in two
filings and 16 September positions from 17 rows in one.

## 15b — Select and reconcile filings

1. Start with processed manager filings, including filings without rows.
   Use [quarterFilings][selection]. Order by filing date and accession,
   independent of arrival order. Keep the latest baseline or restatement
   and subsequent NEW HOLDINGS additions. A restatement replaces prior
   contributions. A notice stops selection. An addition without a
   baseline cannot establish a portfolio.
2. Distinguish holdings, notice and missing baseline. Keep the notice
   accession and a unique reporting manager link when available. The
   investor report may follow it for the same quarter. Never copy that
   manager's holdings. Unresolved notices and missing baselines supply
   no positions or evidence of an exit.
3. Reconcile each selected filing separately in filed units. Preserve
   the summary and actual counts and sums. A count mismatch, confidential
   omission, combination report or discarded placeholder makes quantities
   incomplete. Keep disclosed quantities. A genuine zero-entry report
   with no placeholder or other warning can establish an empty book.
4. Use checked integer arithmetic. Under the
   [SEC reporting convention][sec], multiply filed thousands by 1,000
   for filings dated before 2023-01-03. Use a factor of one thereafter.
   Apply each accession's own filing date, including amendments. This
   expresses nominal USD without adjusting for inflation or later prices.
   Keep suspected filing mistakes separate from this unit conversion.
   Never substitute zero for an invalid number or a withheld value.

**Zero-entry summaries.** Across both quarters, 25 processed rows had a
nonzero CUSIP despite zero entries, total value, quantity and row value.
Some name Microsoft or Alphabet. Preserve the filed rows. Exclude these
placeholders from positions and mark the disclosure incomplete. Test
this separately from an explicit zero in a populated filing.

**Same-day filings.** Preserve the submission acceptance time alongside
the filing date for review. Keep the existing selection order for parity.
For September, Winslow's restatement ending `000006` reconciles, but
its original ending `000005` was accepted later. StoryOne also has two
different totals under the same filing date. Flag these conflicts for
review. Neither ingestion order nor a balanced total resolves precedence.

## 15c — Decide USD treatment and refresh affected portfolios

Keep quantity completeness independent of valuation. Persist the
conventional total, USD treatment, nullable display total, mismatch and
rounding flags, scale direction, match count and comparison count.
Use one decision for the portfolio and its positions.

| Treatment | Display rule |
|---|---|
| Filed | Use conventional USD when checks allow it. |
| Estimated | Apply the approved multiplier once and label the estimate. |
| Withheld | Return null for USD and weights. Retain valid quantities. |

Missing baselines and notices have no valuation. A mismatch in any
selected filing withholds USD, even if differences cancel. Keep the
possible-rounding explanation. Preserve [the existing thresholds][units]
and the [peer selection order][peers], including the 16-candidate limit
before excluding the subject and checking reconciliation. Only filed
share evidence can influence another portfolio. No market feed is needed.

**Safeguards.** PeakShares illustrates a price ratio in the opposite
direction. Withhold suspected overstatements without dividing by 1,000.
Estimation requires a shares-only portfolio. This excludes 31 estimates
from the earlier audit that included options or principal. A full replay
is needed to measure the net difference across both quarters.

### Changes and replay

- In the same transaction as `Save`, capture the old portfolio's manager,
  period and share CUSIPs before replacing rows. Rebuild both old and new
  manager-period keys if the identity changes. Apply the same rule when
  `RecordOutcome` makes a previously processed filing ineligible. Remove
  the portfolio when no eligible source remains. Clear selection flags
  on superseded filings while retaining their reconciliation evidence.
- Recompute the manager's own result. For added, removed or changed
  peer evidence, recheck managers holding those CUSIPs in that quarter.
  Include changes to eligibility and candidate ordering even when
  quantities stay equal. When a manager sorts beyond the first 16
  candidates, its prices cannot change the reference for other holders.
  Recount comparisons for each changed portfolio once. Estimates never
  feed back into peer inputs, so the refresh stops after that pass.
- Commit sources and derived results together before acknowledgement.
  Roll back on a processing or storage error. A known disclosure defect
  is a committed warning. Replaying identical inputs must reproduce the
  same results, including when the last peer arrives after the subject.
- Measure a large manager amendment and a full offline replay. Record
  managers rechecked, transaction time and database growth. If broad
  overlap causes excessive work, compare old and new candidate sets
  before rechecking holders. Keep validation out of report requests.

## 15d — Switch readers and remove the cache

Keep the current report types. Investors read two portfolio headers and
their positions. Companies select ordinary shares for the requested
CUSIPs, retain class warnings and count each manager once per CUSIP.
Only positive current shares contribute to totals. A missing or partial
quarter can retain a prior holding as stale. Suppress changes unless both
quantities are comparable. Keep issuer mapping, dated denominators,
corporate actions and presentation in their existing report paths.

The investor and company paths no longer scan portfolios for validation
or maintain a cache. An explicit evidence request can expand peer prices
without changing the stored result.

## 15e — Disclosure quality and investigation evidence

Report issues by manager, quarter and category in the terminal and CSV.
Distinguish acquisition gaps, permitted disclosure limits, arithmetic
discrepancies and suspected unit errors. Show which issues a later
amendment resolved. Route missing inputs to local follow-up.

Generate a manager's evidence on demand from the existing records.
Include CIK, dates, accessions, EDGAR links, filed and calculated figures,
differences, peer comparisons, relevant instructions and limitations.
Identify the comparison filings used and the date of the review.
Use [ownership quality](../../../docs/ownership-scope.md#disclosure-quality) for
terminal and CSV output. SEC submission remains a manual decision.

## Acceptance checks

- Verify unchanged cached hashes and filed values after replay. Test a
  pre-2023 baseline with a later dollar-denominated addition. A suspected
  scale error must leave both the source and its unit convention intact.

- Pershing retains both Howard Hughes lines and its June addition.
  A resolved notice adds no duplicate holdings. Test an orphan addition,
  a superseding restatement and an empty table with and without a warning.
- Duquesne retains shares and withholds USD. Test a qualifying estimate,
  a mixed portfolio, PeakShares and a correction restoring filed USD.
- Replay in reverse order, replace an accession, remove an eligible peer
  and retry after rollback. Compare positions, sources, totals, decisions
  and warnings. An unrelated quarter must be unchanged.
- Compare cold CLI, first web request, repeat request and restart against
  the same committed snapshot. Verify identical company values and flags,
  including stale positions, conflicting classes and withheld changes.
  Check query plans and timings against the [existing baseline][cost].
- Reproduce the Duquesne evidence from local filings. Keep inferred
  scale errors separate from exact arithmetic differences and legitimate
  confidential omissions.

[cost]: ownership-plan.md#follow-up-c--portfolio-validation-during-processing
[replay]: ../../../docs/ownership-scope.md#replay-cached-filings
[importer]: ../../../internal/edgar/ownership/importer/workflow.go
[store]: ../../../internal/edgar/ownership/store/store.go
[schema]: ../../../internal/edgar/ownership/store/sql/schema.sql
[sec]: https://www.sec.gov/rules-regulations/staff-guidance/frequently-asked-questions-about-form-13f
[selection]: ../../../internal/edgar/ownership/store/portfolio.go
[units]: ../../../docs/ownership-scope.md#estimated-13f-values
[peers]: ../../../internal/edgar/ownership/store/sql/queries/portfolios.sql
[14a.1 audit]: ownership-plan.md#step-14a1--post-acquisition-valuation-audit-2026-12-27

[percentage-of-shares-outstanding]: ../../../docs/ownership-scope.md#percentage-of-shares-outstanding
[ownership-scope]: ../../../docs/ownership-scope.md
