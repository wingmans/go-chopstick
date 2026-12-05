# Securities register plan

## First release

Build a local securities register with the full reference model. Start with a
curated JSON batch backed by reviewed filings and exchange documents.

### Identifier hierarchy and attributes

```mermaid
flowchart LR
    Entity[Legal entity] -->|Issues| Security[Security]
    Security -->|Trades through| Listing[Exchange listing]
    Receipt[Depositary share] -->|Represents underlying shares| Security
```

| Record | Identifiers |
| --- | --- |
| Legal entity | Stable internal entity ID, optional CIK and LEI |
| Security | Stable internal security ID, ISIN and optional CUSIP |
| Listing | Ticker plus MIC |

Store optional FIGI on the security or listing identified by the source.
Record the legal entity name, security type and share class, and listing venue.
Link depositary shares to their underlying security with a sourced conversion
ratio and label depositary and operating-issuer SEC associations by role.
The first release accepts supplied LEIs and FIGIs in curated batches and shows
them in lookup results. The initial lookup keys are ISIN and CIK.

Track the effective date range, source reference, verification status, and last
verified date of a mapping. Use inclusive start and exclusive end dates. Keep
candidates visible and require evidence tying the security to the registrant
for confirmation.
Allow a later import to close an association with evidence. Reject conflicts
between overlapping confirmed associations for the same role.

### ISIN–CIK reference table

Use the dated register associations to produce a shared reference table for
the CLI and viewer lookup results. Show entity, security and share class,
ISIN, CUSIP, CIK and registrant role, ticker and MIC, mapping status, and
source. Keep rows with an unresolved CIK visible. List multiple exchange
listings under their security so they count once in coverage totals. See the
[example rows](scripts/register.md#identifier-hierarchy-and-reference-data).

## Setup, commands, and replay

- Provision `register.db` and `register/raw/` under `CHOPSTICK_DATA_DIR` in
  `chop setup`. Provide `chop setup --register` for standalone setup.
- `chop register import <file>` retains the exact JSON bytes with a sequence
  number and SHA-256, then applies the batch. `chop register refresh` processes
  unapplied files in order. `chop register replay` rebuilds the projection from
  accepted files in a single transaction.
- Use one archive writer lock. Validate an imported batch within the database
  transaction and move the file to the accepted archive before committing the
  projection and its receipt. Refresh applies accepted files with a missing
  receipt before handling newer files. Keep rejected files and diagnostics.
  An interrupted import retries the whole batch. Identical reimports preserve
  existing data and later corrections.
- Show live phase and row counts. Persist batch attempts, counts, and the last
  error for `chop register status` and the web viewer.
- `chop register lookup --isin <ISIN>` and `lookup --cik <CIK>` show applicable
  records and evidence. `chop register report` counts distinct securities by
  mapping status. Both accept `--as-of YYYY-MM-DD` and default to today's UTC
  date.

## Viewer and acceptance checks

Add a read-only **Register** sidebar entry and `/register` page in `chop-web`.
Show coverage, recent batch outcomes, and an as-of-date lookup by ISIN or CIK.
Reuse the CLI queries. Show a useful empty state and setup guidance if needed.

- Cover Alphabet's separate share classes, TSMC ordinary shares and ADSs,
  Magnum's multiple listings, and an unresolved CIK for Nestlé in the pilot.
  Test two different securities sharing the same ticker on different venues.
- Verify that supplied LEIs and FIGIs survive import and replay, and that
  records with missing optional identifiers remain searchable by ISIN or CIK.
- Test repeat setup and import, an as-of-date correction, rejected batch
  rollback, and interruption before and after archive acceptance. Verify
  that replay reproduces the projection and rolls back on failure. Exercise
  the sidebar, route, and read-only lookup. Run `make test` for the patch.

## Expanding coverage

Add automated LEI and FIGI enrichment when a source requires it. Integrate
the register with existing filing, ownership, constituent, and corporate
action workflows as those consumers adopt it.

Start with `sp500` as a bounded coverage check, with `us-gaap` as a regression
fixture. The selected set supplies candidate tickers, CIKs, and issuer names
and defines the denominator for the gap report. In the follow-up collector,
accept `--set sp500` and retain its dated snapshot with the output evidence.
Identify missing or unresolved mappings by listing and share class. Resolve
security identifiers and listings from dated sources before confirming
mappings. Keep all imported evidence in the shared register. Broader filing
discovery, exchange sources, and fund snapshots can add securities outside
the selected set and close gaps inside it.

Run two complementary imports after the S&P 500 baseline.

1. Import a complete, dated iShares MSCI ACWI holdings snapshot or equivalent.
   Keep the original snapshot and account for every source row. Report imported
   holdings coverage separately from the percentage with verified CIK links.
   Use the fund and date as the universe label. [iShares holdings][acwi]
2. Discover securities from EDGAR by form type independently of index
   membership. Start with saved submissions and a bounded quarterly index
   backfill. SEC indexes supply the form, filer CIK, filing date, and raw
   document path. Chopstick's financial processing currently filters by its
   configured set and downloads `S-1` and `S-1/A` on demand. Give register
   discovery its own form selection and reuse the saved submissions.
   [SEC index documentation][edgar-index] · [Chopstick operator guide][chop]

For the filing import, use the following evidence in order of availability.

| Filing | Evidence for the register |
| --- | --- |
| `10-K`, `10-Q`, `20-F`, `40-F` | Cover-page registrant, security classes, ticker, and exchange when reported. |
| `S-1`, `F-1`, and amendments | Issuer and offering terms, including any proposed listing. A proposed listing stays pending. |
| `8-A12B`, `424B4` | Exchange registration, listing approval where stated, and final offering terms. Record the actual trading start when a source establishes it. |
| Schedule `13D`/`13G` | Subject issuer and reported CUSIP. Use the subject issuer role regardless of who filed. |
| `N-PORT` | Reported security identifiers, including ISIN or CUSIP where present. The fund's filer CIK represents the fund. |

[SEC XBRL cover-page guide][xbrl] · [Form 8-A][8a] ·
[Schedule 13G example][13g] · [Form N-PORT][nport]

Start extraction with tagged cover-page fields joined by their share-class
context. Preserve each filing accession, document, source locator, and
observation date. Emit evidence as a retained batch before applying it. Keep
observations with missing security identifiers as candidates for resolution.
Confirm an ISIN association when evidence ties it to the same issuer and
class. A filing date alone leaves the listing start date unknown.

Use [Circle's initial S-1][circle-s1], [final prospectus][circle-424b4], and
[first annual 10-K as a public company][circle-10k] to test that discovery can
start ahead of index membership and that successive filings add evidence to
one security. For markets with limited EDGAR coverage, add official exchange
security directories and listing notices when integrating the market. Keep
market-specific source formats and symbol conventions in their importers.

## Corporate events and listing history

After the pilot, support reviewed events in retained batches before building
filing extraction. Give each event stable references to the affected entities,
securities, and listings. Record the source, announcement date, status, and
effective date of each action. Apply changes to the register when the evidence
establishes their effect. Keep the earlier records queryable as of their dates.

| Event | What to record |
| --- | --- |
| Merger or acquisition | Acquirer, target, legal survivor, and which securities continue, convert, or are canceled. Record cash or share consideration when known. |
| Spin-off or demerger | Parent, new issuer and securities, any retained stake, and the distribution ratio. Date the distribution, listing, and any parent share consolidation separately. |
| Distress or closure | Record bankruptcy, reorganization, liquidation, legal dissolution, and cancellation of shares as distinct milestones when documented. |
| Listing or reporting change | Record the venue, last trading date and delisting date when known, any OTC or foreign listing, and changes in SEC reporting status. |
| Rename, ticker change, or reuse | End-date the old name or listing. Preserve the stable identity when the source establishes continuity. Resolve a reused ticker by venue and date. |

Use Form 8-K to discover US events, including signing, closing, bankruptcy,
and listing changes. Use Form 6-K and local filings for foreign issuers. Use
Form 25 for US exchange delisting and Form 15 for the registration or reporting
change it describes. Use exchange notices for trading dates and reliable legal
or regulatory records for dissolution or share cancellation. A missing price
or removal from an index leaves the lifecycle status unresolved.
[Form 8-K][8k] · [Form 6-K][6k] · [Form 25][25] · [Form 15][15]

Use Unilever–Magnum to test a spin-off with a retained stake, multiple listing
venues, a share distribution, and a separate parent consolidation. Add cases
for a completed and a withdrawn merger, delisting with continued trading on
another venue, and eventual share cancellation. Confirm that historical
holdings and price lookups can resolve the old security, including after
ticker reuse. Apply confirmed events to price scheduling and ownership
analysis after the event history and replay are verified.
[Magnum annual report][magnum] · [Unilever retained stake][unilever]

[6k]: https://www.sec.gov/about/forms/form6-k.pdf
[8a]: https://www.sec.gov/files/form8a.pdf
[8k]: https://www.sec.gov/about/forms/form8-k.pdf
[13g]: https://www.sec.gov/Archives/edgar/data/1652044/000210011926000137/xslSCHEDULE_13G_X02/primary_doc.xml
[15]: https://www.sec.gov/about/forms/form15.pdf
[25]: https://www.sec.gov/about/forms/form25.pdf
[acwi]: https://www.ishares.com/us/products/239600/ishares-msci-acwi-etf
[chop]: docs/index.md
[circle-s1]: https://www.sec.gov/Archives/edgar/data/1876042/000119312525070481/0001193125-25-070481-index.htm
[circle-424b4]: https://www.sec.gov/Archives/edgar/data/1876042/000119312525135795/d737521d424b4.htm
[circle-10k]: https://www.sec.gov/Archives/edgar/data/1876042/000187604226000062/crcl-20251231.htm
[edgar-index]: https://www.sec.gov/search-filings/edgar-search-assistance/accessing-edgar-data
[magnum]: https://www.sec.gov/Archives/edgar/data/2071668/000110465926029805/micc-20251231x20f.htm
[nport]: https://www.sec.gov/files/formn-port.pdf#page=13
[unilever]: https://www.sec.gov/Archives/edgar/data/217410/000165495426001155/a6773s.htm
[xbrl]: https://www.sec.gov/files/edgar/filer-information/specifications/xbrl-guide-2026-11-20.pdf
