# IPO and spin-off candidates in News

Use the News topic filter to find public SEC filings worth reviewing. The
filter identifies filing candidates. A registration statement can cover a
different transaction, and the filing date alone does not establish a
listing or distribution date.

## What to watch

| News topic | EDGAR forms | What to look for |
| --- | --- | --- |
| IPO candidates | `S-1`, `S-1/A`, `F-1`, `F-1/A` | An initial U.S. offering and its amendments, including offerings by foreign private issuers. |
| Spin-off candidates | `10-12B`, `10-12B/A` | A registration under Section 12(b) that describes a parent distributing shares of a subsidiary. |

[S-1][s1] and [F-1][f1] are Securities Act registration forms. They can
also cover transactions such as resales. [Form 10][form10] registers
securities under Section 12(b) or 12(g) of the Exchange Act. The spin-off
filter starts with the Section 12(b) EDGAR submission types in the table.

## How to review a lead

1. Open the SEC filing or use **Download** and **View** in News. Use the
   issuer's CIK to follow amendments while a ticker is still proposed.
2. For an IPO, read the prospectus cover for the offering type, proposed
   exchange and ticker, and any stated price range. Those details may
   change between amendments. Track public filings as they become available.
3. For a spin-off, look for the information statement, often Exhibit 99.1.
   Check the parent and subsidiary, distribution ratio, record date, and
   distribution date. Read carve-out financials alongside any pro forma
   adjustments. [Example Form 10-12B/A][spin-example]

The SEC describes different effectiveness clocks for Form 10. Section
12(b) generally uses 30 days after the SEC receives exchange certification.
Section 12(g) generally uses 60 days after filing. Effectiveness and the
first day of trading are separate milestones. [SEC reporting manual][manual]

## Rollout

1. Seed the last 90 calendar days of candidate metadata during ingest
   startup reconciliation. Use the retained local master index and include
   issuers outside the configured financial set. Coverage depends on the
   latest filing date in the local indexes.
2. Continue collecting new public filings through Atom. The catalog uses
   the accession as its key, so an amendment appears as a separate filing.
3. Filter News by topic, then narrow by company, CIK, form, or date. Fetch
   raw submissions through the existing on-demand download and cache flow.

Follow-up work can look for earlier parent `8-K` announcements, link a
`424B4` pricing prospectus to an IPO already under review, and confirm deals
from the filing text. [Example IPO prospectus][ipo-example]

[s1]: https://www.sec.gov/about/forms/forms-1.pdf
[f1]: https://www.sec.gov/about/forms/formf-1.pdf
[form10]: https://www.sec.gov/submit-filings/forms-index/aboutformsform10pdf
[manual]: https://www.sec.gov/about/divisions-offices/division-corporation-finance/financial-reporting-manual/frm-topic-1
[spin-example]: https://www.sec.gov/Archives/edgar/data/2132873/000119312526381915/d127770d1012ba.htm
[ipo-example]: https://www.sec.gov/Archives/edgar/data/2058707/000119312526334997/d40469d424b4.htm
