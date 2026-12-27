# Duquesne Family Office LLC — Form 13F unit review

**Review date** 26 December 2026 · **CIK** 0001536411

The evidence suggests that values in multiple submissions may be stated
in thousands of dollars. This is an inference from filings. Only the
filer or the SEC can clarify the reporting treatment. No correction,
finding of wrongdoing or official determination is asserted.

## Review materials

- [Email draft](letter.md) for the SEC's Division of Investment Management.
  Replace the signature and attach [the two-page review](evidence.pdf).
  No inquiry has been sent.
- [Quarterly results](quarters.csv) for all 12 filings. The difference
  column subtracts the summary value from the sum of the filed rows.
- [Filing sources](filings.csv) for all 48 submissions. Each row includes
  the SEC accession, filing index, XML table link and SHA-256 hash of
  the complete submission. Use quarter end and filer to join the files.
- [Security comparisons](comparisons.csv) with unscaled values, quantities
  and implied prices. Import CIK and CUSIP as text to keep leading zeros.
  Empty peer fields indicate unavailable observations.

The [SEC contacts page][contact] lists IMOCC@sec.gov for interpretive
questions. The [Form 13F update][update] also gives that address. Use
the [official TCR channel][tcr] for a formal tip about a possible
violation. The draft is an informal request for guidance. Check the
[latest filings][history] for amendments before sending.

## Results

The 12 filings contain 819 information table rows. All entry counts
match. Four row sums agree exactly with the summary and eight differ by
one to four filed units. A small difference can be consistent with
rounding. It cannot by itself explain a factor of 1,000.

Of 776 eligible security-quarter observations, 545 had two or more
reference managers. In 494 of those, at least two managers reported
implied per-share values between 900 and 1,100 times Duquesne's.
This includes 175 observations with all three managers in that range.

| Reference manager | Overlaps | Within 900–1,100 times |
|---|---:|---:|
| Geode Capital Management, LLC | 704 | 697 |
| Renaissance Technologies LLC | 477 | 397 |
| Bridgewater Associates, LP | 303 | 303 |

For December 2023 and March 2024, all 80 Renaissance overlaps were
close to parity. The other two managers showed the larger scale
difference. Across the 12 quarters seven Geode comparisons were outside
the range. All exceptions and unmatched securities remain in the CSV.

## Method and limitations

1. Select the 12 quarterly reports filed in 2024–2026. The first period
   ends December 31, 2023 and the last ends September 30, 2026. Check
   Form 13F notices and amendments in SEC submission histories. Only
   original holdings reports appeared for these periods.
2. Check the counts and sum every filed value before filtering rows.
   Match the 819 stored Duquesne rows and submission hashes to the raw
   cache. The 36 peer reports reconciled on counts and sums.
3. Within each manager, date and nine-character CUSIP, aggregate rows
   with positive SH quantities and no put/call indicator. Exclude the
   all-zero CUSIP and nonpositive aggregate values. Divide aggregate
   value by aggregate shares. Compare the same CUSIP on the same date.
4. Divide each peer's implied per-share value by Duquesne's. Count the
   inclusive range 900–1,100 using unrounded figures. CSV prices use nine
   decimal places and ratios use five. The denominator of 545 counts
   security-quarter observations, including repeated securities across
   quarters. It excludes 231 observations with fewer than two peers.

This review uses three fixed managers to make the comparisons traceable.
The range is a screening choice. The comparison uses only managers'
filings. The managers may share data sources and can make errors in
prices, quantities or identifiers. No adjusted valuations appear here. The
[application's estimate rules][estimates] separately require agreement
from at least three peers, plus other safeguards.

## Reproduce the Duquesne selection

`chop filings --cik` accepts financial forms. Ownership backfill accepts
a master path and year and form filters. The following preview uses a
temporary index restricted to Duquesne. The December 26 preview selected
12 unique accessions. The subsequent import reused two and processed
ten through the proxy. The comparison managers were reviewed separately.

```sh
index=$(mktemp)
awk -F '|' '$1 == 1536411 && $3 ~ /^13F-(HR|NT)(\/A)?$/' \
  data/cache/indexes/master.tsv > "$index"
./bin/chop ownership backfill --master "$index" --noop \
  --from-year 2024 --to-year 2026 \
  -f 13F-HR -f 13F-HR/A -f 13F-NT -f 13F-NT/A
rm -f "$index"
```

The year bounds select filing dates. Check later years separately for
new amendments to these same reporting periods.

The [form instructions][form] and [FAQs 36 and 62][faq] describe the
reporting convention. FAQs 58a and 58b discuss correcting an error.
Recheck any later restatement before reusing this evidence.

[contact]: https://www.sec.gov/about/divisions-offices/division-investment-management/division-investment-management-contacts
[update]: https://www.sec.gov/files/divisions/investment/imannouncements/im-info-2013-08.pdf
[tcr]: https://www.sec.gov/submit-tip-or-complaint/report-possible-securities-law-violations
[history]: https://www.sec.gov/edgar/browse/?CIK=1536411
[form]: https://www.sec.gov/files/form13f.pdf
[faq]: https://www.sec.gov/rules-regulations/staff-guidance/frequently-asked-questions-about-form-13f
[estimates]: ../ownership-scope.md#estimated-13f-values
