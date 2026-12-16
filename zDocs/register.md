# Register discussion

## Unilever and Magnum

> Or unilever spinning of magnum ice company

Exactly. Unilever's separation of The Magnum Ice Cream Company (TMICC) is
another excellent case for your registry, particularly because it introduces
cross-border corporate actions.

Unlike GE, this involves a foreign issuer, multiple stock exchanges and
different regulatory disclosure systems. It is a useful test of whether your
registry can operate beyond US domestic companies.

### Unilever–Magnum timeline

| Date | Corporate event |
| --- | --- |
| March 19, 2024 | Initial separation announcement |
| February 13, 2025 | Magnum identity and demerger strategy announced |
| July 1, 2025 | Internal legal separation substantially completed |
| October 2025 | Shareholder circular published |
| December 6, 2025 | Demerger completed |
| December 8, 2025 | Magnum starts public trading |
| December 9, 2025 | Unilever share consolidation |

[Unilever demerger information][unilever-demerger]

### How your registry should interpret this

**Before separation**

- Unilever PLC (CIK `0000217410`)
- Ice Cream Business, a controlled business division

**At completion of demerger**

Ownership at separation, not necessarily current ownership.

Unilever retained a 19.85% minority interest at completion. This means the
original parent-subsidiary relationship evolved into a minority shareholding
relationship rather than disappearing entirely.

[Unilever interim report filed with the SEC][unilever-retained-stake]

### Important EDGAR difference

Because Unilever and Magnum are foreign private issuers, monitoring domestic US
filings alone would be insufficient.

| US domestic issuer | Foreign private issuer |
| --- | --- |
| 8-K | 6-K |
| 10-K | 20-F |
| 10-Q | Interim disclosures via 6-K |
| Form 10 registration | Form 20-F registration, where applicable |

For spin-off discovery, your business logic should also recognize terminology
such as demerger, in specie dividend, carve-out and separation.

**Actual documents to study**

- Unilever (CIK `0000217410`)
  - [SEC submissions JSON][unilever-submissions]
  - [6-K containing demerger terms][unilever-terms]
- Magnum (CIK `0002071668`)
  - [SEC submissions JSON][magnum-submissions]
  - [2025 Form 20-F][magnum-annual], its first annual report following
    separation
- [Unilever's dedicated demerger information page][unilever-demerger]

### Two linked corporate actions

This transaction is especially interesting for your institutional ownership
analytics because it involves both:

- A spin-off distribution: one Magnum share for every five eligible Unilever
  shares or ADSs.
- A subsequent Unilever share consolidation: eight new shares for every nine
  existing shares.

[Unilever transaction terms][unilever-demerger]

**Illustrative institutional holdings**

| Stage | Unilever shares | Magnum shares |
| --- | ---: | ---: |
| Original position | 900,000 | — |
| After Magnum distribution | 900,000 | 180,000 |
| After Unilever share consolidation | 800,000 | 180,000 |

Illustrative calculation assuming no intervening trades, full entitlement and
rounding down fractional shares.

Without corporate action awareness, your ownership analysis could incorrectly
identify two investment signals:

| Observation | Incorrect interpretation |
| --- | --- |
| Unilever position decreased by 11.11% | Institutional selling |
| New Magnum position appeared | Institutional buying |

Neither necessarily represents an investment decision.

### Multiple listings

Magnum also introduces another important business rule: one security can trade
on multiple exchanges.

Its shares were admitted to trading on Euronext Amsterdam, the London Stock
Exchange and the New York Stock Exchange.

[Magnum listing announcement filed with the SEC][magnum-listing]

Your registry needs to distinguish the company, its issued securities and their
individual listings. Otherwise, you risk counting the same economic ownership
more than once.

### Why this matters for your registry scope

Neither Unilever nor Magnum is an S&P 500 constituent. A discovery process
restricted to S&P 500 companies would miss this event.

I would therefore distinguish these tracking universes:

| Universe | Purpose |
| --- | --- |
| S&P 500 | Core index research |
| EDGAR-listed issuers | Broader company discovery |
| Spin-off candidates | Forward-looking corporate events |
| Recent spin-offs | Post-separation ownership research |
| Former constituents | Historical continuity |
| Related companies | Parents, subsidiaries and successors |

The Magnum case is a particularly good business-logic test because it combines
foreign issuer disclosures, corporate lineage, retained ownership, multiple
listings, share distribution and share consolidation.

It demonstrates why corporate events should support multiple related actions
with independent effective dates, rather than being treated as a single change
to a company profile.

## Global coverage

> I like to track eg msci world. 2500 shares.
> Are these in edgar?

A substantial proportion of MSCI World companies are in EDGAR, but not all of
them. If you expand your registry from the S&P 500 to global equities, EDGAR can
no longer be your sole company data source.

One distinction: MSCI World covers large- and mid-cap companies across 23
developed markets, typically around 1,300–1,500 constituents. MSCI ACWI, which
also includes emerging markets, is closer to the 2,500-company universe you
describe.

### Which international companies are in EDGAR?

| Company category | EDGAR coverage |
| --- | --- |
| US-listed domestic companies | Extensive |
| Foreign companies listed on NYSE or Nasdaq | Generally extensive |
| Foreign companies with registered ADR programs | Varies by registration status |
| Foreign companies trading only on domestic exchanges | Generally limited or absent |
| Foreign companies held by US institutional investors | May appear in ownership filings without their own reporting obligations |

There is an important distinction between a company appearing in an EDGAR filing
and a company being an SEC reporting issuer.

As of November 30, 2026, MSCI reports:

| Index | Constituents | Markets |
| --- | ---: | --- |
| MSCI World | 1,249 | Developed markets |
| MSCI ACWI | 2,413 | Developed and emerging markets |

### Examples of international EDGAR coverage

| Company | Country | EDGAR reporting |
| --- | --- | --- |
| Apple | US | 10-K, 10-Q, 8-K |
| ASML | Netherlands | 20-F, 6-K |
| Toyota | Japan | 20-F, 6-K |
| SAP | Germany | 20-F, 6-K |
| Unilever | UK | 20-F, 6-K |
| Novo Nordisk | Denmark | 20-F, 6-K |
| TSMC | Taiwan | 20-F, 6-K |
| Petrobras | Brazil | 20-F, 6-K |
| Nestlé | Switzerland | Limited |
| LVMH | France | Limited |
| Tencent | China | Limited |

For the last three, you would primarily rely on other disclosure sources.

### Where to get the global constituent register

A practical starting point is downloading the holdings of physically replicating
index ETFs.

| Universe | Holdings source |
| --- | --- |
| S&P 500 | SPY |
| MSCI World | URTH / IWDA |
| MSCI ACWI | ACWI / SSAC |
| MSCI Emerging Markets | EEM |
| FTSE All-World | VWCE |

[iShares MSCI ACWI ETF holdings][acwi-holdings]

ETF providers frequently offer downloadable holdings containing company names,
tickers, exchanges, countries, sectors and security identifiers.

These are useful discovery sources, although ETF holdings are not guaranteed to
exactly reproduce index constituents.

### Global identity resolution

For a global registry, CIK becomes an optional identifier rather than a
requirement.

| Identifier | Purpose |
| --- | --- |
| CIK | SEC registrant |
| LEI | Global legal entity |
| ISIN | International security |
| CUSIP | Primarily North American security |
| SEDOL | Security identification |
| FIGI | Financial instrument identification |
| MIC | Exchange identification |

Two particularly interesting free resources:

- GLEIF API — legal entity names, addresses, registration details and certain
  parent relationships.
- OpenFIGI API — security identifier resolution.

GLEIF is especially relevant to your company registry because it provides
international legal entity reference data independently of EDGAR.

### International equivalents of EDGAR

| Market | Disclosure source |
| --- | --- |
| United States | EDGAR |
| Japan | EDINET |
| Canada | SEDAR+ |
| South Korea | OpenDART |
| Brazil | CVM Open Data |
| United Kingdom | FCA National Storage Mechanism |
| Hong Kong | HKEXnews |
| Taiwan | MOPS |
| Australia | ASX announcements |
| European Union | National disclosure repositories |

Japan, South Korea and Brazil are particularly interesting for programmatic data
acquisition.

### Global registry business logic

Each company should have a disclosure profile describing what information you
can realistically obtain.

| Coverage attribute | Possible values |
| --- | --- |
| SEC reporting | Full / limited / none |
| Local regulatory reporting | Available / unavailable |
| Institutional ownership | Full / partial / unknown |
| Corporate action monitoring | Active / limited |
| Company profile | Complete / partial |
| IR contacts | Verified / unverified |

### Your existing ownership tracking can go global

There is another EDGAR source that becomes particularly valuable here: Form
N-PORT.

Unlike 13F, which is restricted to designated reportable securities, N-PORT
filings from applicable US registered funds can disclose international portfolio
holdings.

| Source | Ownership coverage |
| --- | --- |
| 13F | Designated reportable securities |
| 13D/G | Significant beneficial ownership of covered securities |
| N-PORT | Registered fund portfolios, including foreign securities |
| ETF holdings | Individual fund portfolio disclosures |
| Local regulators | Country-specific ownership disclosures |

[SEC Form N-PORT datasets][sec-nport]

This means you can potentially track US fund ownership of companies that do not
themselves report to the SEC.

However, that is not equivalent to comprehensive global institutional ownership
coverage.

### How I would proceed

I would bootstrap the entire MSCI ACWI universe first, then measure actual data
coverage:

1. Discover the approximately 2,400 constituent securities.
2. Resolve their ISINs and issuing companies.
3. Match against the SEC ticker and CIK register.
4. Resolve remaining companies through GLEIF and other sources.
5. Match against your existing 13F ownership data.
6. Extend ownership coverage through N-PORT.
7. Identify companies requiring local regulatory sources.

I have not performed the actual constituent-to-EDGAR matching, so I would not
estimate a precise coverage percentage yet.

Build a global registry with EDGAR as your first data provider, rather than
building an EDGAR registry that you later try to make global.

## The ISIN–CIK cross-reference

> Should we create a table with isin cik data? So we have a reference

Yes. An ISIN–CIK cross-reference register would be one of the most valuable
components of your project, especially as you expand from the S&P 500 to MSCI
ACWI.

However, I would not treat it as a simple one-to-one mapping. ISIN identifies a
security, while CIK identifies an SEC registrant.

### Identifier hierarchy and reference data

Conceptually, your cross-reference could contain:

| Company | ISIN | CUSIP | CIK | Ticker |
| --- | --- | --- | --- | --- |
| Apple | US0378331005 | 037833100 | 0000320193 | AAPL |
| Microsoft | US5949181045 | 594918104 | 0000789019 | MSFT |
| Alphabet A | US02079K3059 | 02079K305 | 0001652044 | GOOGL |
| Alphabet C | US02079K1079 | 02079K107 | 0001652044 | GOOG |
| Nestlé | CH0038863350 | — | Unresolved | NESN |
| LVMH | FR0000121014 | — | Unresolved | MC |

An unresolved CIK does not necessarily mean the company has no CIK. It means you
have not established the relevant association.

I would also include these reference attributes:

| Attribute | Purpose |
| --- | --- |
| LEI | International legal entity identification |
| FIGI | Additional instrument identification |
| MIC | Exchange identification |
| Security type | Common stock, ADR, preferred, etc. |
| Share class | Distinguish issued securities |
| Valid from / to | Historical identifier mapping |
| Source | Evidence for the association |
| Verification status | Confirmed or candidate |
| Last verified | Data freshness |

### Where to obtain the mappings

There is no comprehensive free SEC master file containing all ISIN-to-CIK
mappings. You can, however, construct one from several complementary sources.

| Source | Identifiers available |
| --- | --- |
| SEC ticker mapping | CIK, ticker, exchange |
| SEC 13F securities list | CUSIP, issuer name, class |
| Schedule 13D/G | Subject CIK, CUSIP |
| N-PORT | ISIN, CUSIP, LEI and other identifiers, where reported |
| ETF holdings | ISIN, ticker, company name |
| GLEIF | LEI, legal entity information |
| GLEIF–ANNA mapping | ISIN, LEI |
| OpenFIGI | Security identifier cross-references |

The GLEIF–ANNA ISIN-to-LEI mapping is particularly interesting for your
international expansion.

[GLEIF ISIN-to-LEI relationship files][gleif-isin-lei]

### You already have part of the mapping

Since you're processing institutional ownership, you likely already possess
thousands of CUSIPs.

For US securities, the ISIN incorporates the nine-character CUSIP.

You can derive candidate US ISINs from verified US CUSIPs by calculating the
ISIN check digit.

Do not blindly apply this conversion to every CUSIP in a 13F filing. Foreign
securities, ADRs and other instruments require appropriate identifier
resolution.

### Build the mapping progressively

1. **Import global securities.** Obtain ISINs from MSCI ACWI ETF holdings.
2. **Match EDGAR registrants.** Use ticker, exchange, issuer name and share
   class.
3. **Resolve existing ownership data.** Connect your known CUSIPs to securities.
4. **Verify through filings.** Use 13D/G and N-PORT to establish stronger
   identifier associations.
5. **Resolve international entities.** Use ISIN-to-LEI mappings and local
   disclosure sources.
6. **Continuously reconcile.** Detect new securities, identifier changes and
   corporate actions.

### Be careful with ADRs

This is particularly important for MSCI World and MSCI ACWI.

For example, TSMC has:

| Attribute | Ordinary share | ADR |
| --- | --- | --- |
| Company | TSMC | TSMC |
| ISIN | TW0002330008 | US8740391003 |
| Ticker | 2330 | TSM |
| Exchange | Taiwan | NYSE |
| Economic exposure | 1 ordinary share | 5 ordinary shares |

These are different securities representing exposure to the same company.

Your registry should understand the underlying security relationship and the
conversion ratio. Otherwise, aggregating institutional ownership across ordinary
shares and ADRs could produce incorrect results.

Also distinguish the underlying company's CIK from any CIK associated with the
depositary or ADR registration.

### Maintain identifier history

Mergers, spin-offs and reorganizations can introduce new ISINs, CUSIPs and CIKs.

Your reference register must answer both:

- Which company is associated with this ISIN today?
- Which company was associated with this security on a historical reporting
  date?

That second question is critical for processing historical institutional
ownership.

### Temporal design note

Design Register tables so a past state can be reconstructed later. Use
date-only validity ranges for listings and identifier associations. Keep
the start inclusive and the end exclusive, following `valid_from` and
`valid_to`. Store when a fact was observed or imported separately from
when it took effect. Use UTC for stored processing timestamps, and preserve
the original precision and time zone of any reported event time.

Keep dated versions and their source evidence so a later correction can
be traced to the earlier record. Defer new reconstruction commands and
historical views to a future feature.

### The complete reference model

| Identifier | Identifies |
| --- | --- |
| Internal entity ID | Your permanent entity identity |
| CIK | SEC registrant |
| LEI | Legal entity |
| Internal security ID | Your permanent security identity |
| ISIN | Security |
| CUSIP | Security |
| FIGI | Financial instrument |
| Ticker + MIC | Trading listing |

I would make this identifier cross-reference register your first priority,
before expanding company profiles, IR contacts or corporate event tracking.

Once it is established, every new EDGAR filing, institutional holding, index
constituent and corporate action can be resolved against the same reference
system.

The main limitation is that no single source provides complete global mappings.
Your register will become progressively more complete as you ingest and
reconcile additional evidence.

If you want, I can:

- Create ISIN–CIK reference table
- Design identifier hierarchy diagram
- Outline attributes for reference data

[acwi-holdings]: https://www.ishares.com/us/products/239600/ishares-msci-acwi-etf
[gleif-isin-lei]: https://www.gleif.org/en/lei-data/lei-mapping/download-isin-to-lei-relationship-files
[magnum-annual]: https://www.sec.gov/Archives/edgar/data/2071668/000110465926029805/micc-20251231x20f.htm
[magnum-listing]: https://www.sec.gov/Archives/edgar/data/2071668/000117184325007787/f6k_120825.htm
[magnum-submissions]: https://data.sec.gov/submissions/CIK0002071668.json
[sec-nport]: https://www.sec.gov/data-research/sec-markets-data/form-n-port-data-sets
[unilever-demerger]: https://www.unilever.com/investors/the-magnum-ice-cream-company-demerger/
[unilever-retained-stake]: https://www.sec.gov/Archives/edgar/data/217410/000021741026000057/ul-20260630.htm
[unilever-submissions]: https://data.sec.gov/submissions/CIK0000217410.json
[unilever-terms]: https://www.sec.gov/Archives/edgar/data/217410/000021741025000064/demergerupdate.htm

## EDGAR corporate calendar

Open **Calendar** from the Register page at `/register/calendar`. The latest
milestone dates appear first. Filter by the displayed company’s name prefix
or exact CIK, event type, and the first event-local date to include.
The report includes earnings releases and calls, shareholder meetings, cash
dividends, IPOs, spin-offs, stock splits, and mergers. Open an event for the
quoted filing evidence and earlier disclosures. The optional `as_of` URL
parameter filters by SEC disclosure date. The `known_at` URL parameter uses
when this Register database committed each extraction.

| Table | Contents |
| --- | --- |
| `event_sources` | SEC accession, source URL, retained submission path and hash, and filing and disclosure dates. |
| `event_extractions` | Parser version, processing time, outcome, and any diagnostic for a source. |
| `events` | Stable identity for a corporate event and its reconciliation key. |
| `event_observations` | Dated milestones, status, local time and exchange, terms, related events, and document-level evidence. |
| `event_participants` | Reported companies and roles with optional links to Register entities, securities, and listings. |

The calendar shares `register.db`. Register's normal setup creates its
tables. For a schema change, use the repository's Register recreation
procedure with retained inputs. Restore the Register SEC sources before
replaying the calendar. Local processing history starts with the recreated
database.

```sh
./bin/chop setup --register
./bin/chop register reprocess
```

Full Register reprocess extracts calendar events from retained raw
submissions across issuers. Use `register calendar reprocess --from DATE`
with `--set` or repeatable `--cik` for a targeted offline replay.
`setup-dev.sh` runs a targeted replay after its EDGAR backfill.
Use `register calendar status` with the same scope to see missing
submissions and extraction diagnostics. Use
`register calendar sync` to fetch missing raw filings explicitly. Moving
`--from` earlier extends the scope. Both import commands skip completed
accessions before opening a raw file or making an SEC request.
