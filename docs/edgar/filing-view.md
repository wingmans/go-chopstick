# `filing-view.json`

The dashboard reads compact views from `analysis.db`. The workflow also
writes a JSON copy for inspection and taxonomy lint alongside the
source-level parser output.

```text
data/parsed/{10-digit-cik}/{accession}/
  filing.json
  filing-view.json
```

`filing.json` remains the source-level parser result. `filing-view.json` can
be rebuilt at any time and must never be treated as a replacement for the raw
SEC submission or the verbose parsed result.

## Top-Level Fields

| Field | Purpose |
| --- | --- |
| `schema_version` | Version of the compact view format. |
| `parser_version` | Parser version that produced the view. |
| `taxonomy_version` | Taxonomy registry version used for the projection. |
| `source_path` | Local source reference retained for lineage. |
| `source_sha256` | Checksum of the original submission. |
| `metadata` | Filing identity, dates, CIK, form, and company. |
| `documents` | Lightweight inventory of filing documents. |
| `summary` | Selected financial facts grouped by period type. |
| `statements` | Compact income, balance-sheet, and cash-flow sections. |
| `ratios` | Derived ratios with their formulas and source periods. |
| `quality` | Data-quality findings produced during compact-view build. |
| `counts` | Document, instance, fact, context, and projection-exclusion counts. |
| `diagnostics` | Parser diagnostics retained for the UI and debugging. |

## Summary

`summary` currently contains groups such as:

```json
{
  "title": "Fiscal year",
  "periods": ["FY2026", "FY2025", "FY2024"],
  "rows": [
    {
      "label": "Revenue",
      "concept": "RevenueFromContractWithCustomerExcludingAssessedTax",
      "unit": "USD",
      "values": {
        "FY2026": {
          "value": "331839000000",
          "nil": false,
          "unit_ref": "U_USD"
        }
      }
    }
  ]
}
```

Values remain strings. This avoids floating-point loss and preserves the
source value exactly. The concept and normalized unit remain attached for
comparison, while each value retains the source unit reference so later
taxonomy work can be audited back to the original XBRL fact.

## Target Shape

The view now contains explicit sections for:

- income statement;
- balance sheet;
- cash flow;
- key ratios derived from those statements.

Each statement contains the same period groups used by the summary, such as
`Fiscal year`, `Quarterly`, `Year to date`, and `Instant`. Each row retains its
source concept and normalized unit. Each value also retains its context
reference, source unit reference, and decimals so displayed values can be
traced back to the verbose parsed filing.

Dimensional facts are excluded from summary and statement projection. They
remain available in `filing.json`, and the compact view records their count in
`counts.dimensional_facts_excluded`.

Ratios require two exact numeric values for the same period with matching
resolved units. Both contexts must identify the same entity using the same
identifier and scheme. If either is missing, the ratio is omitted. Context
IDs may differ. Examples include gross margin, operating margin, net margin,
current ratio and liabilities to equity.

Chopstick derives missing liabilities only when the balance sheet total
and equity share a resolved unit and an instant context in the same XBRL
instance. Context IDs can repeat in separate documents. The filing detail
keeps the reported values and diagnostics visible.

`quality.identity_checks` records accounting identity checks evaluated during
the compact-view build. These findings currently focus on balance-sheet
identities, using normalized units and rounding tolerances from source
decimals. They are warnings only and do not change reported values.

## Company history

Annual figures link to the filing that supplied them. A comparative figure
comes from a later reporting year. When a newer value lacks the required
evidence, history shows a warning with its accession and retains the last
supported value. A partial filing can still supply an independently
supported fact.

Revenue growth compares consecutive fiscal years in the same unit. It
shows the change as a percentage of the prior year's revenue, rounded to
two decimal places. One 10-K can supply both figures. Growth is absent
when either figure is missing or disputed, or the prior value is zero.

The page lists original 10-Ks found in the local catalog without a local
view. When any are missing, the page marks the risk disclosure comparison
as pending. Both original texts are required, even when a later filing
supplies both revenue figures. The warning clears when all listed originals
have local views. The page does not verify or compare the text.

The catalog lists up to 100 matches and does not establish the fiscal
period of a missing filing.

## Taxonomy and validation

The [embedded taxonomy](taxonomy.md) maps aliases to stable product keys.
For example, `Revenues`, `SalesRevenueNet`, and
`RevenueFromContractWithCustomerExcludingAssessedTax` can describe revenue.
Keep the original concept and namespace available to audit that choice.

The [coverage fixture][fixture] tests metric presence, dimensional
evidence, and reviewed hard gaps. See [validation](validation.md).

[fixture]: ../../internal/edgar/filing/report/testdata/golden-expected-coverage.json
