# Ownership pipeline scope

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

If position values disagree with a filing's summary, the report warns
and hides USD values and weights for that quarter. Share changes remain
available when both quarters have complete quantities. Missing baselines,
row count mismatches, combination reports and confidential omissions
prevent comparisons. A changed class description is shown alongside the
prior label when the CUSIP, amount type and option type identify exactly
one position in each quarter.

A notice can point to a reporting manager's entire portfolio. Only one
identified manager with holdings for that same quarter can resolve it.
For notices parsed before the reporting CIK was retained, use
`ownership backfill --reprocess` with a master index restricted to the
affected notices. No database schema change is needed.

[units]: https://www.sec.gov/rules-regulations/staff-guidance/frequently-asked-questions-about-form-13f

## Acquisition and parser support

The [structured parsers](../internal/edgar/ownership/forms.go) support
these families and amendments. Legacy `SC 13D/G` entries are recognized
and recorded as unsupported. Live selection accepts recognized ownership
forms before applying the financial filters. Explicit historical imports
use the local master index and default to 2022 onward. Preview a selection
before downloading missing filings.

```sh
./bin/chop ownership backfill --form-type 13F-HR --from-year 2025 --noop
./bin/chop ownership status
```

Daily and weekly [index reconciliation](news.md#discovery-and-download)
uses the live selection rules for new discoveries across all issuers.
The [historical master-index scope](../internal/ingest/edgar/ownership_scope.go)
is narrower. A matching constituent CIK selects Form 4 or structured
Schedule 13D/G, including amendments. Forms 3, 5 and 13F are outside this
historical selection.

## Why the Master Index Can Select Issuers

The SEC master index commonly contains one ownership accession under both the
reporting owner and the issuer. Discovery deduplicates by accession, so the
filing is selected when any row for that accession has a CIK in the configured
set.

This can select a filing in which a set member is the reporting owner of an
outside issuer. That is a harmless extra download. Missing an issuer filing is
the important failure mode.

## Validation Snapshot

The existing partial `ownership.db` was compared with the 2022 through 2026
master index before the clean rebuild. Parsed issuer relationships were the
oracle, and candidate selection used only master-index rows.

| Set | Family | Issuer filings | Selected | Missed | Recall |
|---|---|---:|---:|---:|---:|
| `us-gaap` | Form 4 | 249 | 249 | 0 | 100% |
| `sp500` | Form 4 | 5,145 | 5,145 | 0 | 100% |
| `sp500` | Schedule 13D | 4 | 4 | 0 | 100% |

The partial database contained no parsed Schedule 13G issuer relationships and
no Schedule 13D issuer relationships for `us-gaap`. Those cells could not be
validated. These cells still need an issuer-level recall check.

Candidate precision in the parsed sample was 92.2% for `us-gaap` Form 4 and
98.7% for `sp500` Form 4. Lower precision creates extra downloads but does not
lose issuer data.

## Clean-Rebuild Candidate Counts

The retained master index used for this assessment yielded these unique
accession counts under the automatic index policy:

| Set | Form 4/4A | Schedule 13D | Schedule 13G | Total |
|---|---:|---:|---:|---:|
| `us-gaap` | 8,402 | 86 | 523 | 9,011 |
| `sp500` | 165,744 | 460 | 9,492 | 175,696 |

These are safe candidate counts. Parsing determines the actual issuer and can
identify false positives.

See [remaining ownership work](../TODO.md#register-and-ownership).
