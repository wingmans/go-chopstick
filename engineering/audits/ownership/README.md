# Ownership audit evidence

These snapshots document the December 2026 [ownership review][plan].
They reflect the data available on each review date. See the
[ownership specification][spec] for current reporting behavior.

| Step | Evidence | Purpose |
| --- | --- | --- |
| 11a | [Filing inventory](ownership-11a.csv) | Identify financial filings available for share counts. |
| 11c | [Percentage gaps](ownership-11c.csv) | Explain why specific securities lack a displayed percentage. |
| 11d | [Accession list](ownership-11d.txt) and [batch results](ownership-11d4.csv) | Match 59 candidate filings to 68 checks. |
| 13b | [Before](ownership-13b.csv) and [after acquisition](ownership-13b-post.csv) | Compare coverage by quarter, issuer CIK and CUSIP. |
| 14a.1 | [Valuation audit](ownership-14a1.csv) | Trace value checks and suspected unit discrepancies. |

The [Duquesne review](duquesne-13f/README.md) keeps the SEC inquiry,
PDF, source filings inventory and supporting comparisons together.
The [cheat sheet][preview] shows how to preview the 11d accession list.

Treat CIKs, CUSIPs and accession numbers as text when opening the CSVs.

See the [seven findings](ownership-review.md), [processing checks][checks]
and [first acquisition sample](acquisition.md). Later coverage verification
remains [separate](../../../TODO.md#register-and-ownership).

[checks]: portfolio-processing.md
[plan]: ownership-plan.md
[spec]: ../../../docs/ownership-scope.md
[preview]: ../../../docs/cheat-sheet.md#targeted-quarterly-filings
