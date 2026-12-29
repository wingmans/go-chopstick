# Taxonomy validation evidence

These historical reviews describe their original runs. For current
commands see [validation](../../docs/edgar/validation.md). The former
struct-literal advice below is historical. The project disables that
rule in its [lint configuration](../../.golangci.yml).

The manually cross-checked company values are kept in
[`golden/manual-checks.json`](../../golden/manual-checks.json). This is the
approved baseline for the five-company, two-year spot check. Its source
labels, fiscal periods, signs, and values were checked by a human and are
enforced by `scripts/manual-checks.sh`.

## Current Golden-19 Acceptance Boundary

Run `20260919T092015Z` is the current accepted 19-company baseline:

- 205/205 expected 10-K filings parsed;
- zero processing or compact-lint failures;
- zero unexplained hard core gaps;
- 18 filings still report a missing core metric, all with reviewed evidence or
  an accepted source limitation.

The remaining gaps are accepted for the current top-level aggregate goal:

- diluted EPS may be absent when the filing exposes only dimensional/basic EPS
  evidence; the dimensional facts remain preserved in `filing.json`;
- Caterpillar may report a broader consolidated cash concept instead of the
  narrow cash concept;
- the identified Linde filing has no consolidated revenue or investing
  cash-flow fact available for the selected period.

This acceptance does not mean the taxonomy is complete. It means these cases
do not block the current product goal of reliable consolidated company-level
metrics. New parser or taxonomy changes must continue to pass the manual
baseline and must not increase unexplained hard core gaps.

## Code Review Discipline

Go code and tests should satisfy `exhaustruct_v5`. Struct literals should list
every field, including intentional zero values. This makes new fields visible
at compile and lint time so callers choose whether the value should be
populated, empty, or nil.

## Linter review

### Current hard-gap notes

Run `data/validation/runs/20260917T181634Z` reduced unexplained core gaps to
the small set below. These are intentionally left as hard gaps rather than
taxonomy aliases until fresh evidence justifies a safer rule:

- Caterpillar 2015-2018 is missing compact `cash`. Source facts include
  restricted-cash and cash-flow concepts, but no obvious consolidated
  `cash` equivalent that should be mapped to the dashboard metric.
- Linde 2018 is missing compact `revenue` and `investing_cash_flow`. The filing
  is sparse, with only 133 source facts, and appears to be a special
  pre-combination or transitional filing rather than a normal operating-year
  taxonomy miss.

Future validation runs should treat this list as review context, not as a
permanent suppression list. If later filings or manual source review show a
clear consolidated concept, add the alias with a focused before/after run.

## Taxonomy Tuning Scope And Fast Loop

The immediate product goal is reliable consolidated, company-level aggregates:
revenue, profit, assets, liabilities, equity, cash, cash flow, per-share
values, and the inputs needed by the current ratios. Taxonomy work should be
prioritized by whether an unmapped concept can change one of those outputs.

The 132,484 source-level findings in the 2026-09-18 validation run are not
132,484 defects. They are finding groups across 685,898 source facts, including
476,419 dimensional facts. Many describe segments, geographies, products,
share classes, debt terms, fair-value tables, or other disclosure detail. They
matter for future analysis, but mapping them into the current compact company
view would risk treating a slice or disclosure component as a consolidated
total.

For the current phase:

1. Prioritize unmapped concepts that repeatedly block a core compact metric or
   cause an accounting identity or ratio failure.
2. Review high-frequency concepts only after checking their contexts, units,
   periods, and statement role. Frequency alone is not evidence that a mapping
   is correct.
3. Keep dimensional facts in the source report, but exclude them from the
   consolidated mapping queue unless a future dimension-aware feature explicitly
   requests them.
4. Keep industry-sensitive metrics in a separate review lane. Do not add
   company profiles merely to make the headline counts look cleaner.
5. Stop mapping when the candidate no longer changes a top-level output or
   removes a real quality failure. The goal is useful coverage, not an empty
   unmapped-concept list.

An earlier 19-company review covered 222 annual filings from 2015 onward.
Coverage depends on retained quarters and the date range. Compare like
periods when assessing changes. The set spans multiple industries but
cannot establish compatibility with every issuer.

The rapid taxonomy iteration loop should be:

1. Select one canonical metric or one small related cluster, such as
   liabilities and equity.
2. Query the detailed JSON report for the highest-frequency candidate concepts
   affecting that metric.
3. Inspect a few source facts from different companies and years, including
   context, dimensions, unit, period, and sign.
4. Make one small, human-approved taxonomy change.
5. Run source coverage against existing parsed data. Linting saved
   compact JSON alone cannot project new rows. Use a targeted local
   `parse --reprocess` when you need refreshed statements and ratios.
6. Compare metric presence, quality issues, identity checks, and
   candidate counts before and after.

The validation script defines three outcomes in its summary. See
[validation][validation] for current setup and refresh options.

- `RED` indicates a processing, coverage, taxonomy or quality failure.
- `REVIEW` means checks passed but unexplained hard core gaps remain.
- `GREEN` means checks passed and no unexplained hard core gaps remain.

Related-evidence gaps and dimensional-EPS gaps remain visible in the coverage
reports, but do not block `GREEN` because they are explicitly explained and do
not represent a safe consolidated mapping failure.

### Human-reviewed hard-gap baseline

The validation gate keeps hard core gaps visible while allowing a human to
approve narrow, filing-specific exceptions. The canonical baseline is
`golden/taxonomy-validation-exceptions.json`. It currently contains six
entries: four Caterpillar `cash` near-matches and two Linde 2018 unavailable
metrics (`revenue` and `investing_cash_flow`).

An exception matches only the exact `cik`, `accession`, and `metric`. It records
the reason and source evidence, but never creates a value or changes a filing
view. Accepted exceptions are reported separately from unexplained gaps. A run
is `GREEN` only when operational checks pass and the number of unexplained hard
gaps is zero.

The human review process is deliberate:

1. Run validation and inspect each hard gap in the raw filing and parsed view.
2. Add only confirmed, filing-specific exceptions to the JSON baseline.
3. Commit the baseline with the code change and review rationale.
4. Re-run validation and confirm that accepted exceptions remain visible and
   no new unexplained gaps are hidden.

Do not add broad issuer, metric, year, or industry wildcards. Do not use the
baseline to turn a broader concept into a narrower metric. For example,
Caterpillar's `CashCashEquivalentsAndShortTermInvestments` is accepted as a
reviewed near-match, not silently mapped to pure cash. Future work may add a
separate cash-and-short-term-investments metric.

For a smaller review use the five-company `golden` set and a single
10-K filing year, then compare against the full `us-gaap` set.

Berkshire's diluted-EPS gap is currently a valid `REVIEW` result: the 2024
filing has basic EPS facts scoped to share-class dimensions and no consolidated
diluted-EPS fact. It should not be resolved by selecting one class or mapping
basic EPS to diluted EPS.

### Derived liabilities decision

Some filings report a consolidated liabilities-and-equity total and an equity
total without a standalone liabilities fact. The compact view may derive
liabilities as `liabilities_and_equity - equity` only when the selected facts
share the same period, instant context, and normalized unit. Plain equity is
preferred; NCI-inclusive equity is used only when plain equity is absent. The
derived row is marked with a `derived` namespace and does not alter the raw
filing or source taxonomy report.

This does not make `LiabilitiesAndStockholdersEquity` a taxonomy alias for
`liabilities`, and it does not promote dimensional EPS to diluted EPS. When
plain equity is absent, the compact view now exposes the NCI-inclusive value as
an explicitly derived fallback for the main equity row while retaining the
original supplemental row. Ratios using the main equity row therefore use the
reported total available for that filing; readers that require attributable-to-
parent equity must use the supplemental/source evidence.

[validation]: ../../docs/edgar/validation.md
