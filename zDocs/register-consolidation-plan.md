# Securities register design

## Entity, security, and listing

`register.db` distinguishes entities, securities, and listings, and records
dated issuer and depositary relationships. Alphabet's `GOOGL` and `GOOG` are
separate share classes with separate ISINs and listings, tied to the same
entity. The curated pilot supports retained imports and as-of lookup.

The design adds a searchable entity directory, starting with SEC filers. Today,
CIK lookup reaches the filer through a security association. The directory
gives each filer an identity that can be found by CIK or name before any
security is known. Stable internal IDs also let the register represent entities
with identifiers from other jurisdictions.

Use the normalized CIK to connect an EDGAR filer to a curated entity when
there is one confirmed match. Keep curated entity IDs and dated links. A
conflicting CIK association stays unresolved for review. The same filer and
its linked securities should be found in either import order.

### Proposed entity fields

These are logical record groups. The existing security, listing, and dated
association fields continue to describe instruments and their relationships.

| Record | Fields | Meaning |
| --- | --- | --- |
| Entity | `entity_id`, `display_name`, `entity_type` | Stable internal ID, preferred display name, and optional sourced type such as company, fund, or individual. |
| Entity identifier | `entity_id`, `scheme`, `value` | Searchable CIK, LEI, or a local registry identifier. Keep identifiers as text. Normalize SEC CIKs to ten digits, including leading zeros. |
| Entity name | `entity_id`, `name`, `name_kind` | Searchable current, former, or observed name. Record effective dates when the source provides them. |
| Entity address | `entity_id`, `address_kind`, `address_lines`, `city`, `region`, `postal_code`, `country` | Separate business and mailing addresses. Each observation is a complete address as supplied by its source. |
| Entity contact | `entity_id`, `contact_kind`, `value` | Optional business phone, company website, investor relations website, or published corporate contact email. |
| Entity classification | `entity_id`, `scheme`, `scheme_version`, `code`, `source_label`, `activity_role` | Sourced industry classification. Keep the code as text, the scheme version when known, and the primary or secondary role when the source distinguishes it. |
| Industry code reference | `scheme`, `scheme_version`, `code`, `label`, `parent_code` | Shared code dimension for search, display, and rollups within a scheme. The parent code is optional. |

Each observation carries a source reference and observation date. The reference
identifies a retained snapshot, filing accession, or official company page.
Record effective dates when supplied and preserve earlier observations when a
value changes. A blank field in a later snapshot leaves the previous sourced
value visible with its date. Business and mailing addresses stay distinct, and
email comes from an official page that publishes it as a company or IR contact.

### Industry classification

SIC is used outside EDGAR. The SEC publishes its own four-digit SIC list, and
the UK has a separate five-digit SIC classification. The United Nations
publishes ISIC as an international reference. Store the scheme and version
alongside the code so national schemes can coexist.
[SEC SIC code list][sic-list] · [UK SIC][uk-sic] · [UN ISIC][un-isic]

Use `sec-sic` for the SEC scheme. The SEC code list supplies the reference
titles. Each filer's `sic` and `sicDescription` in `submissions.zip` supply the
code and source label. Keep the dated reference snapshot as provenance. Use
filing headers to fill gaps or record historical observations. Leave the
industry blank when the sources provide no classification.
[SEC Submissions API][submissions] · [EDGAR header fields][edgar-header-fields]

Alphabet's 2025 10-K gives CIK `0001652044`, a Mountain View business address,
and SIC `7370`. Both Alphabet share classes use the same entity classification.
[Alphabet filing header][alphabet-10k]

### Industry crosswalks

The code reference works like a warehouse dimension. The natural key is
`(scheme, scheme_version, code)`. The dated entity classification records
which code a source gives the entity. A separate crosswalk can link one code
to one or more codes in another scheme or version. Keep the published mapping
source and whether the target is equivalent, broader, narrower, or overlaps.

| Jurisdiction | Registration identifier | Industry classification |
| --- | --- | --- |
| United States, EDGAR | CIK identifies an SEC filer. | [SEC SIC][sic-list] |
| Brazil | [CNPJ][cnpj] identifies a business registration, including establishments. | [CNAE][cnae] classifies economic activity. Keep principal and secondary activities where supplied. |
| Netherlands | The [KVK number][kvk-number] identifies a Business Register entry. | [SBI][kvk-sbi] classifies activities. Statistics Netherlands publishes the code list and version crosswalks. [CBS][cbs-sbi] |

For comparison across markets, use published concordances at an explicit
reporting level and version. IBGE publishes CNAE 2.0 to ISIC Rev. 4
correspondences. The Dutch SBI 2025 is based on NACE Rev. 2.1. These schemes
can have different levels of detail. Preserve each original code and keep
derived reporting categories separate. For a one-to-many mapping, leave the
result ambiguous unless a common parent category or an explicit allocation
rule is available. [IBGE correspondence][cnae-isic] · [CBS][cbs-sbi] ·
[UN classifications][un-concordances]

## Where the data comes from

### First release

| Source name | Input | Register use | Eventual check cadence |
| --- | --- | --- | --- |
| `submissions` | [`submissions.zip`][submissions-file] | Filer CIKs, names, business and mailing addresses, published phone and website fields, and SEC SIC. | Daily if warranted after measuring the archive import. |
| `sic-codes` | [SEC SIC code list][sic-list] | Versioned code-to-title reference for `sec-sic`. | On a published change or a deliberate refresh. |

The SEC republishes the Submissions archive nightly. Initial runs report source
bytes, parse time, input rows, and distinct identities where applicable.
Read the filer profiles from the ZIP and leave filing history in the retained
source. Measure download size, import time, and disk growth before scheduling.
[EDGAR data sources][edgar] · [Submissions archive][submissions]

### Later SEC sources

| Source name | Input | Register use | Eventual check cadence |
| --- | --- | --- | --- |
| `cik` | [`cik-lookup-data.txt`][cik-file] | Filers and observed names, including funds, individuals, and historical filers. | Weekly |
| `company-tickers` | [`company_tickers_exchange.json`][company-tickers] | Candidate CIK, ticker, and venue associations. Keep the original venue label when its MIC is unknown. | Daily |
| `fund-tickers` | [`company_tickers_mf.json`][fund-tickers] | Fund CIK, series, class, and ticker observations. Preserve separate series and classes. | Daily |
| `13f-list` | [Official 13F securities list][13f] | Dated reportable securities with CUSIPs and class descriptions. Keep unresolved matches as evidence. | Quarterly |

The CIK list is historically cumulative. Keep its names as observations unless
another source establishes effective dates or identifies the current name.
Treat a ticker snapshot's date as the date of observation. If a previously seen
ticker disappears, retain the earlier observation and investigate. Close a
listing only when evidence establishes what changed and when.

### Reuse existing Chopstick data

| Source | How the register uses it | Refresh target |
| --- | --- | --- |
| EDGAR filing catalog and cached submissions | Read discoveries already in `polling.db`. Use the cached raw filing for issuer, class, or listing evidence. | Daily after index publication, with intraday discovery from the existing Atom poller. |
| `ownership.db` | Use existing 13F positions for reported CUSIPs and class descriptions, and structured 13D/G for subject-issuer evidence. Keep the reporting manager separate from the issuer of a holding. | As ownership imports complete. |
| [N-PORT datasets][nport] | Add fund holdings and reported identifiers when needed for security discovery. | Later, by quarterly data release. |
| Index constituent snapshots | Use the existing constituent-set workflow to measure register coverage. Report ETF holdings under the fund and snapshot date when using them as a proxy. | Check daily where the source supports it. |

SEC registrants, listed securities, and reportable securities are three
overlapping populations. S&P 500, MSCI World, and MSCI ACWI can each be used to
report coverage over the same register. A filer may have several share classes,
as Alphabet does. Keep its CIK, each security's ISIN, and each listing's ticker
and venue at their respective levels. [Chopstick architecture][architecture] ·
[EDGAR data sources][edgar]

Use Circle to review IPO discovery. Use the
[Unilever–Magnum spin-off][magnum-case] to review separation and listing dates
as distinct events. Filing activity can also supply evidence of each filer's
roles, such as issuer or investment manager.

## Retained source files

Follow the forex and prices pattern. `sync` imports any unapplied retained SEC
files, then fetches today's file through the outbound gateway if it is missing.
Keep one file per source per UTC date. Parse the retained ZIP or HTML directly
and commit its records and import status to SQLite. `reprocess` reads the same
files offline.
[Forex ingest][forex] · [Market data workflow][prices] ·
[Outbound gateway][gateway]

```text
data/register/raw/
  <sequence>-<sha256>.json
  sec/
    submissions/<date>.zip
    sic-codes/<date>.html
```

Curated JSON files retain their batch IDs and database receipts. Setup moves
files from the legacy accepted and pending directories into the flat archive.
The SEC table adds reference titles when available. Filer observations retain
their own SIC codes and labels.
[Register operator guide][register-guide]

## CLI

Use the existing `chop register` group under Market data. Put the routine
commands in the same order as `chop forex`. `--source` selects an enabled
source for `status` and `sync`, or a retained source for `reprocess`.

| Command | Help text |
| --- | --- |
| `chop register status [--source <name>]` | Show stored SEC sources, import progress, and errors. |
| `chop register sync [--source <name>]` | Synchronize enabled SEC sources or a selected source. |
| `chop register reprocess [--source <name>]` | Import retained register files offline. |
| `chop register export [query] [--sic <code-or-title>] [--as-of <date>] [--output <format>]` | Export register results as text, JSON, or CSV. |

- `status` reads local state. Show each source's last sync, import date,
  record count, and error, plus overall filer and security coverage.
- `sync` defaults to `submissions` and `sic-codes`. Use `--source` to select
  one source.
- `reprocess` reads local SEC data and applies unapplied curated JSON. With
  `--source`, it reads only that SEC source. It keeps the original dates.
- `export` reads the local register and writes to stdout. Use `--output text`,
  `--output json`, or `--output csv`, with text as the default. An unfiltered
  export lists entities. A SIC filter can be used on its own.

### Existing commands

| Command | Role |
| --- | --- |
| `chop register lookup --cik <cik>` or `lookup --isin <isin>` | Exact lookup with `--as-of`. Include matching filers even when they have no linked security. |
| `chop register report` | Report distinct-security coverage for the requested `--as-of` date. |
| `chop register import <file>` | Retain and apply a curated JSON batch. |

Use the same matching rules in `export` and the viewer. Match current and
historical names case-insensitively and recognize CIK, LEI, ISIN, CUSIP, FIGI,
and ticker. Keep a leading-zero CIK and its unpadded form equivalent.
Normalize SEC SIC to four digits for exact matching. For example, the SEC
reference table's `100` and the EDGAR filing's `0100` refer to the same code.
A text SIC filter matches industry titles. Combine a query and a SIC filter
when both are present. As-of results use the effective date when known and the
observation date otherwise. Reprocessing keeps the original observation date.
Show both dates when they differ. Future classification filters identify their
scheme explicitly.
[SEC SIC code list][sic-list] · [EDGAR SIC example][dole-10k]

`chop register export --sic 7370` lists entities in that SEC SIC category.
To open those results in Excel, write them to a CSV file.

```sh
chop register export --sic 7370 --output csv > sic-7370.csv
```

In Excel's CSV import, set CIK and SIC columns to Text to keep leading zeros.

## Register viewer

Use the existing read-only `/register` page and its server-rendered search form.
Add **SEC SIC** beside the existing text search and as-of date, with a hint
that it accepts a code or industry title. Keep filters in the URL and preserve
them on pagination. **Clear** returns to the initial search view.

- Name, CIK, and SIC searches show one row per matched entity. Show its name,
  CIK and LEI where available, SIC code and title, location, and linked
  securities. A filer with no linked security still has a result.
- Security or ticker searches show the matching security and its listings with
  a link to the entity profile. Distinguish share classes and trading venues.
- The entity profile shows known names, identifiers, industry classification,
  addresses, and published contacts. Link each section to the source and date.
  Show securities and listing history below the profile.

### Future company logos

Attach an optional company logo to the entity so its share classes and
listings can reuse it. Prefer an image published on the issuer's official
site or in its media kit. Keep the source, observation date, and a reference
to the local image in the register. Show the logo beside the company name
in profiles, calendars, and reports. Use the name alone when no logo is
available.

## Delistings

Record a confirmed delisting through the existing curated `closures` entry.
Set its exclusive `to` date to the effective delisting date and cite the
exchange notice or filing that establishes it. The closure applies to that
listing's venue. Keep the security and its historical listings available for
as-of lookup.
[Register operator guide][register-guide]

## Corporate actions and price data

`register.db` owns changes to dated entities, securities, and listings. The
current scope covers confirmed delistings through listing closures. If broader
tracking becomes useful, record reviewed events such as mergers and spin-offs
against the affected register IDs and retain their source evidence.

`market.db` stores Yahoo's dividend and split observations by provider and
symbol alongside price bars. A change to those observations can trigger a
refresh of adjusted price history. If an ownership workflow later needs a
split as a confirmed event, link its evidence to the affected security using
the listing and date. The provider observation still supports price replay.
[Market data workflow][prices]

### Future company calendar

Show announced dates on the entity or security profile using the register's
stable IDs. Keep the source, announcement date, and scheduled date. Preserve
rescheduling and cancellations so the upcoming view reflects the latest notice.

- Dividends can have separate ex-dividend, record, and payable dates. Show
  announced amounts when available. Reuse filing-derived dates and amounts
  from `analysis.db`. `market.db` supplies the dividend observations reported
  by the price provider. [Dividend dates][dividend-dates]
- Shareholder meetings can have their own voting record date. Use the meeting
  notice or proxy statement for the announced dates. [Proxy example][proxy]
- Keep fiscal year and quarter ends with the issuer's reporting calendar.
  Show announced earnings releases separately. Some issuers use a 52- or
  53-week fiscal year with a varying end date. [Fiscal year example][fiscal]

## Design checks

- Searching by a former name or padded CIK can find a filer with no security.
- Searching SEC SIC `7370` can show Alphabet once, with `GOOG` and `GOOGL`
  linked to the same entity. An ISIN lookup still resolves the specific class.
- Upgrading a populated version 1 database preserves the curated records and
  batch receipts. Reprocessing the retained files returns the same results.
- A delisted security remains queryable. Its closed listing appears before
  the effective date, and other active listings remain queryable afterward.
- A company with a business address and a different mailing address keeps both.
  An as-of lookup shows earlier evidence with its own date.
- Importing identical data twice adds no duplicate observations. A failed
  import leaves previous results searchable. Reprocess works offline.
- `status`, `sync`, and `reprocess` cover both SEC sources by default and
  honor `--source`.
- `export` and the viewer return the same matches for the same query, SIC, and
  date. Text, JSON, and CSV exports read the same stored results.

## Long-term global coverage

Use the same entity, security, and listing model across markets. A CIK
identifies an SEC filer and is optional in the global register. The curated
import already allows an empty CIK. Stable internal IDs let Chopstick link
records even when different sources supply different identifiers.

| Identifier | What it identifies |
| --- | --- |
| CIK | An SEC filer. |
| LEI | A legal entity that has an LEI, across jurisdictions. |
| ISIN | A financial instrument, such as one share class. |
| CUSIP | A security, primarily in the United States and Canada. |
| SEDOL | A security in a market, using the LSEG identifier. |
| FIGI | A financial instrument at the venue, market, or share-class level, depending on the FIGI type. |
| MIC | A trading venue or market segment. Use it with the ticker and effective dates to identify a listing. |

Keep each identifier's scheme and source. A foreign issuer can have a local
filer ID and a CIK. Its local shares and a depositary receipt can have distinct
ISINs. A match on issuer name or ticker alone is a lead for review.

**GLEIF** is a source for legal entity names, addresses, and registration
details, with direct and ultimate accounting parent relationships where
reported. [GLEIF API][gleif-api] · [GLEIF data dictionary][gleif-dictionary]

### OpenFIGI enrichment

Use OpenFIGI after a security or listing is known. Start with the curated
register where an ISIN or CUSIP is available and the FIGI is missing. A ticker
with its MIC can help narrow a listing match. For example, look up the existing
`GOOG` Class C security by its ISIN `US02079K1079`, then check any venue-level
result against the `GOOG` listing on `XNAS`.
[OpenFIGI mapping API][openfigi-api]

- For equities, a confirmed share-class FIGI fits `register_securities.figi`.
  A venue-level FIGI fits `register_listings.figi`. Keep composite FIGIs in the
  source evidence. Multiple plausible matches or a conflict with a stored FIGI
  go to review. [FIGI allocation rules][figi-standard]
- The mapping response returns FIGIs and descriptive metadata. A CUSIP from a
  13F holding can supply a mapping lead. Creating a security in the current
  register still requires a sourced ISIN. [OpenFIGI mapping API][openfigi-api]
- Run enrichment through the outbound gateway after adding `api.openfigi.com`
  to its policy. Keep the request and response JSON under
  `register/raw/openfigi/` for replay. A prepared batch should explicitly attach
  the identifier to an existing record and preserve its source. The current
  importer inserts new security and listing records, so this update needs a
  defined batch operation. The API is public and free, with rate limits.
  [Outbound gateway][gateway] · [OpenFIGI API limits][openfigi-api]

### Disclosure sources by market

| Market | Disclosure source |
| --- | --- |
| United States | [SEC EDGAR][edgar] |
| Japan | [EDINET][edinet], with a registered API key for automated access. |
| Canada | [SEDAR+][sedar] |
| South Korea | [OpenDART][opendart], with an API for filings and corporate codes. |
| Brazil | [CVM Open Data][cvm], with downloadable public-company datasets. |
| United Kingdom | [FCA National Storage Mechanism][fca-nsm] |
| Hong Kong | [HKEXnews][hkexnews] |
| Taiwan | [Market Observation Post System (MOPS)][mops] |
| Australia | [ASX market announcements][asx-announcements] |
| European Union | [National officially appointed disclosure repositories][eu-disclosures] |

Japan, South Korea, and Brazil are candidates for the first non-US source
evaluation. Start with one market and apply the same retention and replay
workflow. A useful first check is finding a local issuer without a CIK and
resolving its securities and listings using evidence from that market.

## Legend

| Term | Meaning |
| --- | --- |
| SEC | U.S. Securities and Exchange Commission. [SEC][edgar-glossary] |
| EDGAR | Electronic Data Gathering, Analysis, and Retrieval. The SEC's electronic filing system. [SEC][edgar-glossary] |
| CIK | Central Index Key. The SEC's identifier for a filer. Chopstick stores it as ten digits, including leading zeros. [SEC][submissions] |
| LEI | Legal Entity Identifier. A 20-character identifier for a legal entity. [GLEIF][lei-standard] |
| ISIN | International Securities Identification Number. A 12-character identifier for a financial instrument. [ANNA][isin-standard] |
| CUSIP | A nine-character security identifier widely used in the United States and Canada. The name comes from the Committee on Uniform Securities Identification Procedures. [CUSIP Global Services][cusip-standard] |
| SEDOL | Stock Exchange Daily Official List. A seven-character security identifier maintained by LSEG. [LSEG][sedol-standard] |
| FIGI | Financial Instrument Global Identifier. A 12-character identifier that can identify an instrument at the trading-venue level. [OpenFIGI][figi-standard] |
| MIC | Market Identifier Code. A four-character code for a trading venue, such as `XNAS` for Nasdaq. [ISO 10383][mic-standard] |
| SIC | Standard Industrial Classification. EDGAR uses the SEC's four-digit list. Other jurisdictions can use their own SIC scheme. [SEC][sic-list] · [UK SIC][uk-sic] |
| Ticker | The trading symbol for a listing. The register records it with the venue and effective dates. |
| ETF | Exchange-traded fund. A fund whose shares trade on an exchange. |
| Form 13F | Quarterly report of designated securities holdings by institutional investment managers subject to SEC reporting. [SEC][form-13f] |
| Schedule 13D/G | Beneficial ownership disclosures generally triggered by ownership of more than 5% of a covered equity class. [SEC][schedule-13dg] |
| Form N-PORT | Portfolio holdings report for covered registered funds. [SEC][nport] |

[edgar]: https://www.sec.gov/search-filings/edgar-search-assistance/accessing-edgar-data
[cik-file]: https://www.sec.gov/Archives/edgar/cik-lookup-data.txt
[company-tickers]: https://www.sec.gov/files/company_tickers_exchange.json
[fund-tickers]: https://www.sec.gov/files/company_tickers_mf.json
[submissions]: https://www.sec.gov/search-filings/edgar-application-programming-interfaces
[submissions-file]: https://www.sec.gov/Archives/edgar/daily-index/bulkdata/submissions.zip
[alphabet-10k]: https://www.sec.gov/Archives/edgar/data/1652044/000165204426000018/0001652044-26-000018-index-headers.html
[edgar-header-fields]: https://www.sec.gov/edgar/searchedgar/edgarzones.htm
[sic-list]: https://www.sec.gov/search-filings/standard-industrial-classification-sic-code-list
[dole-10k]: https://www.sec.gov/Archives/edgar/data/1857475/0001857475-26-000028-index.html
[uk-sic]: https://www.ons.gov.uk/methodology/classificationsandstandards/ukstandardindustrialclassificationofeconomicactivities
[un-isic]: https://unstats.un.org/unsd/econstats/classifications/isic
[un-concordances]: https://unstats.un.org/unsd/classifications/econ
[cnae]: https://www.ibge.gov.br/estatisticas/todos-os-produtos-estatisticas/9078-classificacao-nacional-de-atividades-economicas.html
[cnae-isic]: https://ftp.ibge.gov.br/Informacoes_Gerais_e_Referencia/Classificacoes/CNAE/cnae2_0_2edicao/cnae2_0_2edicao_20150609.pdf#page=408
[cnpj]: https://www.gov.br/pt-br/servicos/inscrever-ou-atualizar-cadastro-nacional-de-pessoas-juridicas
[kvk-number]: https://www.kvk.nl/en/about-the-business-register/kvk-number-all-you-need-to-know/
[kvk-sbi]: https://www.kvk.nl/en/about-the-business-register/overview-standard-business-categories-sbi-codes/
[cbs-sbi]: https://www.cbs.nl/en-gb/our-services/methods/classifications/activiteiten/standard-industrial-classifications
[13f]: https://www.sec.gov/rules-regulations/staff-guidance/official-list-section-13f-securities
[nport]: https://www.sec.gov/data-research/sec-markets-data/form-n-port-data-sets
[architecture]: ../docs/architecture.md#edgar-handoff
[forex]: ../docs/ecb-ingest.md#synchronization-and-freshness
[prices]: ../docs/market-inspection.md
[dividend-dates]: https://www.investor.gov/introduction-investing/investing-basics/glossary/ex-dividend-dates-when-are-you-entitled-stock-and
[proxy]: https://www.sec.gov/Archives/edgar/data/1799788/000149315226048537/formdef14a.htm
[fiscal]: https://www.sec.gov/Archives/edgar/data/939767/000093976726000116/exel-20261002.htm
[gateway]: ../docs/outbound-gateway.md
[register-guide]: ../docs/index.md#securities-register
[magnum-case]: register.md#unilever-and-magnum
[edgar-glossary]: https://www.sec.gov/submit-filings/filer-support-resources/edgar-glossary
[lei-standard]: https://www.gleif.org/en/organizational-identity/lei-vlei/the-legal-entity-identifier-lei
[isin-standard]: https://anna-web.org/identifiers/
[cusip-standard]: https://www.cusip.com/
[figi-standard]: https://www.openfigi.com/about/allocation-rules
[mic-standard]: https://www.iso20022.org/market-identifier-codes
[form-13f]: https://www.sec.gov/rules-regulations/staff-guidance/frequently-asked-questions-about-form-13f
[schedule-13dg]: https://www.sec.gov/resources-small-businesses/going-public/officers-directors-10-shareholders
[sedol-standard]: https://www.lseg.com/content/dam/lseg/en_us/documents/sedol/sedol-masterfile-faqs-170321.pdf#page=2
[gleif-api]: https://www.gleif.org/en/lei-data/gleif-api
[gleif-dictionary]: https://www.gleif.org/id/newsroom/blog/transforming-data-into-opportunities-metric-of-the-month-average-total-data-quality-score/2025-01-29_gleif-data-dictionary_v1.1_final.pdf#page=69
[openfigi-api]: https://www.openfigi.com/api/documentation
[edinet]: https://disclosure2dl.edinet-fsa.go.jp/guide/static/disclosure/WZEK0090_001.html
[sedar]: https://systems.securities-administrators.ca/onlinehelp/general-help/getting-started/general-public-access/
[opendart]: https://opendart.fss.or.kr/guide/main.do?apiGrpCd=DE001
[cvm]: https://dados.cvm.gov.br/dataset/?groups=companhias
[fca-nsm]: https://www.fca.org.uk/markets/primary-markets/regulatory-disclosures/national-storage-mechanism
[hkexnews]: https://www.hkexnews.hk/
[mops]: https://mops.twse.com.tw/
[asx-announcements]: https://www.asx.com.au/markets/trade-our-cash-market/announcements
[eu-disclosures]: https://www.esma.europa.eu/publications-and-data/interactive-single-rulebook/transparency-directive/article-21-access

![Current six-table entity diagram](register-data-model.png)
