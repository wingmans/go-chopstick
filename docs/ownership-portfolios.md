# Validated 13F portfolios

**Step 15a · design decision · 2026-12-27**

Processing owns one portfolio per reporting manager and quarter end.
The CLI and web read the same committed positions, dollar treatment,
warnings and filing links. A report can compare two quarters without
opening submissions, selecting amendments or checking peer prices.

This is the target for 15b–15d. The [current reports](ownership-scope.md)
still validate portfolios on demand. See the [cost measurements][cost].

## Processing responsibilities

Keep both existing paths. The worker processes retained files through
`ProcessRetained`. Direct backfill uses `ProcessOne`. Both reach
`parseAndSave` in [the importer][importer]. Keep XML parsing in
`ownership` and the transactional work in [the ownership store][store].
Ingest continues to acquire files. No new worker or service is needed.

Keep the cached submission, hash, filing metadata, manager links,
notices, summaries and original position rows. Never overwrite a filed
amount with an estimate. Source rows retain their accession and row
number, discretion, voting information and other managers.

## What processing writes

Use three derived tables in `ownership.db`. Identify a portfolio by
`manager_party_id` and `report_period`. Only a manager with a CIK can
contribute to cross-filing comparisons or company counts.

| Table | One row per | Contents |
|---|---|---|
| `portfolios` | Manager and quarter | Baseline state, quantity completeness, valuation decision, totals, warnings and peer counts |
| `portfolio_filings` | Selected accession in a portfolio | Sequence, role, actual row count, filed-unit sum, count and value mismatches |
| `positions` | Selected accession and instrument | Manager, period, instrument, issuer label, quantity, conventional USD, source row count and overlap flags |

Link each selected accession to its portfolio and to `filings`. Use
the accession and instrument key to identify a position contribution.
The instrument key is CUSIP, reported class, amount type and put/call.
Reuse `InvestorSecurity`. Sum all matching lines within an accession,
including separate discretion lines. Preserve the first issuer label in
source order. Record shared discretion and possible repeated additions
before grouping loses the evidence. Keep both sides of an overlap.

Use the existing `effective_institutional_positions` name for the shared
read view over the processed data. Replace its ranking logic. Today it
can discard distinct rows, mix amount types and accept orphan additions.
The view sums contributions by portfolio and instrument and exposes the
stored USD decision. Link each contribution to its filing directly and
back to the original lines by accession and instrument key. A portfolio
can exist without any positions.

Index the two read paths by manager and period, and by CUSIP and period.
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

Keeping accession-level contributions costs 14,195 additional groups
across both quarters. This preserves the source links without a separate
position-to-filing table. Pershing reconciled to 15 June positions from
16 rows in two filings and 16 September positions from 17 rows in one.

## 15b — Select and reconcile filings

1. Start with processed manager filings, including filings without rows.
   Reuse [quarterFilings][investor]. Order by filing date and accession,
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
4. Reuse `positionAmounts` and checked integer arithmetic. Convert values
   from thousands for each filing dated before 2023-01-03.
   Store conventional USD separately from the amount readers may show.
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

**Proposed safeguards for 15c.** Use PeakShares to test the reciprocal
price ratio under the same agreement thresholds. Withhold a flagged
reverse error without dividing by 1,000. Review the 31 existing estimates
that include options or principal. Withhold USD if the share evidence
cannot justify a multiplier for all instruments. Record differences
from the audit separately.

### Changes and replay

- In the same transaction as `Save`, capture the old portfolio's manager,
  period and share CUSIPs before replacing rows. Rebuild both old and new
  manager-period keys if the identity changes. Apply the same rule when
  `RecordOutcome` makes a previously processed filing ineligible. Remove
  derived rows when no eligible source remains.
- Recompute the manager's own result. For added, removed or changed
  peer evidence, recheck managers holding those CUSIPs in that quarter.
  Include changes to eligibility and candidate ordering even when
  quantities stay equal. Check each affected manager once against its
  full set of comparable instruments. Estimates never feed back into
  peer inputs, so the refresh stops after that pass.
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

Replace report-time `scanQuarter`, peer lookups and `holderChecks` once
both readers pass the same fixtures. Keep the v1 schema in the ownership
store and regenerate sqlc. Recreate the disposable database and replay
cached inputs only on an explicitly requested run.

### Acceptance checks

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

[cost]: ../ownership-plan.md#follow-up-c--portfolio-validation-during-processing
[importer]: ../internal/edgar/ownership/importer/workflow.go
[store]: ../internal/edgar/ownership/store/store.go
[investor]: ../internal/edgar/ownership/store/investor.go
[units]: ownership-scope.md#estimated-13f-values
[peers]: ../internal/edgar/ownership/store/sql/queries/institutional.sql
[14a.1 audit]: ../ownership-plan.md#step-14a1--post-acquisition-valuation-audit-2026-12-27
