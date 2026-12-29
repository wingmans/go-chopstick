# Validated 13F portfolios

Processing owns one portfolio per reporting manager and quarter end.
The CLI and web read the same committed positions, dollar treatment,
warnings and filing links. Comparing 13F portfolios requires no raw
13F submissions, amendment selection or new peer checks. The company
report uses stored Schedule 13D/G classes and parsed financial filings
for [percentages](ownership-scope.md#percentage-of-shares-outstanding).

## Filing selection

Each manager and quarter has a separate report. Filing date and accession
determine order. A restatement replaces prior contributions. Later NEW
HOLDINGS amendments add positions. An addition alone cannot establish
a portfolio. A notice can link to a reporting manager for the same
quarter. A missing baseline or unresolved notice cannot establish an exit.

Rows with the same CUSIP, class, amount type and put/call indicator
are grouped within a filing. A manager can report several lines for
different types of discretion. Source accessions remain visible. Review
overlaps and same-day conflicts before interpreting changes.

Count mismatches, confidential omissions, combination reports and
zero-entry placeholders limit quantity comparisons. Disclosed quantities
remain visible. A clean zero-entry report can establish an empty book.

## Values and warnings

Each filing, including an amendment, uses its own filing date. Filed
thousands before January 3, 2023 are converted to nominal USD. Later
filings use dollars. The report checks each filing against its summary
before combining positions. Differences that cancel across filings still
count as discrepancies.

| Treatment | Display rule |
|---|---|
| Filed | Use conventional USD when checks allow it. |
| Estimated | Apply the approved multiplier once and label the estimate. |
| Withheld | Return null for USD and weights. Retain valid quantities. |

Notices and missing baselines have no valuation. Estimates require a
shares-only portfolio. Suspected overstatements stay withheld. See
[estimation rules](ownership-scope.md#estimated-13f-values) and
[disclosure quality](ownership-scope.md#disclosure-quality) for the
warnings, evidence and CSV reports. Reports use committed data and can
be viewed without the original submissions.

The [processing review][review] records selection examples, replay
measurements and the checks used to verify the reports.

[review]: ../engineering/audits/ownership/portfolio-processing.md
