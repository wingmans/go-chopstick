# Russell integration review

The implementation notes below record the original selection design.
For current conflict handling see [market data][market-inspection].

## User story

As a Chopstick operator, I want to fetch both Russell equity universes from
the existing constituents CLI, match each holding to an SEC issuer when
possible, and retain a dated JSON history. I need to see unresolved matches
and distinguish an unchanged run from a new version.

As a price operator, I want to select either Russell universe or both in
one run, fetch each stock once and compare performance with the matching
ETF. I want to reuse saved holdings without preparing a manifest by hand.

## Source capabilities

The list uses the [Register index definitions][indexes] and the
[iShares fund definitions][ishares] used by acquisition. These static
Go slices keep capabilities visible without a plugin registry, dynamic
loading or a dependency injection framework. Extend the relevant slice
when adding a source and test its supported operations.

## Acquisition and storage

1. Sync defaults to `sp500`. Run it separately from Russell sync. Repeat
   `--index` for both Russell funds. Reject unknown or repeated indexes
   and incompatible Wikipedia or output overrides before requests.
   Import and replay apply only to Register indexes.

2. [Russell acquisition][russell] lives beside [FetchSP500][membership].
   The [iShares adapter][ishares] handles the provider's CSV format.
   Requests use the gateway client with a 30-second timeout. Both funds
   share the [gateway policy's][rules] one-request-per-second limit for
   `www.ishares.com`. See the [gateway guide][gateway] for setup.

3. Fetch the SEC directory once per invocation with the existing contact
   user agent, ticker URL and [sec.FetchCompaniesByCIK][sec]. Build a
   reverse lookup from normalized ticker to distinct ten-digit CIKs.
   Process funds serially. A directory failure stops the run before any
   writes. A fund failure leaves its history intact. Report each outcome
   and exit nonzero if any requested fund failed.

4. Print one summary per fund with index, fund, as-of date, equity count,
   resolved and unresolved counts, digest prefix, path and outcome
   (`written`, `unchanged` or `failed`). On a skip, report the retained
   path and the newly observed date separately.

## Parsing and identity

- Adapt the holding fields, enrichment order and result summary from
  [the original chat][note]. It references undefined download, CSV,
  snapshot, hashing and write helpers. Use the project packages above
  instead of copying its standalone program or placeholder credentials.
- Bound downloads, check HTTP status and reject HTML or incomplete inputs.
  Use Go's `encoding/csv` with variable record widths. Handle a UTF-8 BOM,
  quoted commas, metadata, repeated headers and trailing disclosures.
  Read the fund identity and as-of date from the source preamble.
- Recognize each table by its headers. In the inspected [IWB file][iwb-csv],
  use `Market Weight` for the percentage. In [SMMD][smmd-csv], use
  `Weight (%)` and identify the expanded section by `Shares` in place of
  `Quantity`, matching fund and date, and absence of the IWM fund position.
  Reject missing or ambiguous sections. Never concatenate tables.
- Keep equities with zero or undisclosed weights. A reported zero becomes
  `"weight_pct": "0"`. A dash in the weight column leaves the field
  absent. Exclude cash, collateral and derivatives. Validate columns,
  row widths, date, identity and duplicate securities. Accept 900–1,150
  IWB equities and 2,250–2,750 expanded SMMD equities as a check against
  incomplete downloads.
- Distinct unlisted positions can share a ticker. For example, SMMD
  reports ADRO for both a position and its contingent value right.
  Preserve both names. Reject repeated nonempty ISINs or CUSIPs.
  Reject duplicate listed tickers except for
  [paired IWB positions][holdings-guide].
- Reuse [`constituents.NormalizeTicker` and `NormalizeCIK`][sets]. Handle
  provider-specific share-class spellings in the adapter. Preserve the
  original ticker and keep separate classes even when they share a CIK.
  Assign a CIK only for a unique match. Keep ambiguous and unmatched rows
  without a CIK and count them separately. The chat's first-candidate
  fallback depends on map iteration order and can assign the wrong issuer.

## Raw JSON and versioning

Resolve paths through `appdata.Dir.Path` so `CHOP_DATA_DIR` works. With
the default data root, use the following layout.

```text
data/raw/constituents/russell1000/<as-of>_<fetched-utc>_<sha256>.json
data/raw/constituents/russell2500/<as-of>_<fetched-utc>_<sha256>.json
```

The retained JSON is the enriched intermediate snapshot requested in the
story. Include a format version, index, fund, source URL, ISO as-of date,
UTC fetch time, row and resolution counts, full digest and holdings.
Keep ticker, source ticker, name, sector, asset class, exchange, market
value, weight percentage and optional CIK, CUSIP and ISIN. Preserve decimal
precision. The inspected files omit CUSIP and ISIN. Keep the date and
fund once per snapshot. Leave the chat's cross-fund flags out of each
file. Computing overlap requires two snapshots with matching dates.

1. After enrichment, sort deterministically by normalized ticker and
   security identifiers, using the remaining fields to break ties.
   Compute SHA-256 once over a canonical JSON encoding of format version,
   index, fund and sorted holdings, including resolved CIKs. Exclude
   timestamps, as-of date, source URL, counts, formatting and the digest
   itself. Normalize numeric formatting before hashing.
2. Read the most recent version for this index by as-of date and then
   fixed-width UTC fetch time. Verify its digest. A missing history starts
   a baseline. Fail visibly on unreadable or corrupt history or a source
   date older than the latest retained observation.
3. Equal digest means no write, even after a date change or row reorder.
   The retained date remains the first observation of that version.
   This history records changes and cannot prove a check ran every day.
4. A changed holding, weight, market value or CIK creates a version,
   including a correction on the same date. A return from A to B to A
   records all three observations. Market values can change daily, so a
   new raw file alone does not imply a membership change.
5. Follow [Register's atomic file publication pattern][replay]. Write a
   temporary file in the destination directory, check write and close
   errors, publish without replacing an existing version and clean up
   on failure. Leave earlier files untouched.

Keep these files separate from [Register's dated archive][register].
Register imports reviewed S&P 500 and Nasdaq-100 sets, requires company CIKs
and accepts one snapshot per index per date. Raw holdings may have missing
CIKs or multiple revisions. The [snapshot writer][history] stops at raw
JSON. The Register index browser and `chop constituents list` share the
[four-index catalog][indexes]. The browser reads the latest revision per
date directly from raw holdings and displays unresolved rows without links.
The [operator guide][holdings-guide] describes the current commands.
The [Russell backlog](../../TODO.md#russell-constituents) tracks membership
verification, better identity matching, comparisons, publication of
reviewed sets and Register replay.

## Acceptance checks

- Check that `chop constituents list` shows all four sources without a
  database or network connection. Test import and offline replay using
  the Nasdaq-100 baseline and a temporary Register database.
- Use synthetic CSV and SEC fixtures and the existing CLI gateway test
  pattern. Verify both funds in one run make one SEC request. Test an
  individual selection, failure of one fund and the unchanged S&P default.
- Cover the IWB weight columns, both SMMD sections, repeated equities,
  missing sections, quoted values, a truncated file and an HTML response.
- Verify ten-digit CIKs, ambiguous tickers, separate share classes,
  omitted identifiers and counts. A newly resolved CIK changes the hash.
- Under a temporary data root, verify a repeat leaves file count, bytes
  and modification time unchanged. Test reordered rows, a new date alone,
  changed weights, same-date corrections, reversions and failed writes.
  Check that no raw file appears in Register's cache or current sets.
- Update [the operator guide][register] with CLI examples, output paths
  and coverage limits. Run the focused tests without live imports.

```sh
go test ./cmd/chop \
  ./internal/ingest/membership/... ./internal/ingest/prices/... \
  ./internal/constituents ./internal/register
```

## Price integration

### 1. Read Russell holdings in Go

Expose a small reader in the membership package. Reuse the existing
history reader to select the newest retained version by as-of date,
then UTC fetch time. Verify the format, index, fund, counts, filename
and digest. Resolve each fund independently and report its retained
date. An unchanged fund can legitimately have an older retained date.

Convert eligible holdings to the existing constituent member type. Keep
listed securities with valid tickers, names and unique SEC matches.
Select paired IWB positions once using the name with a reported weight.
Preserve separate share classes. Count and report excluded rows once
per fund, including missing or ambiguous CIKs, invalid ticker spellings
and unlisted positions. Keep the raw files intact.

Fail before downloads if a requested snapshot is missing, corrupt or
has no eligible members. Identify the failed set and the relevant
`chop constituents sync` command. Keep holdings refresh explicit. Price
commands must never initiate iShares or SEC downloads to resolve a set.

### 2. Centralize security selection

Resolve named sets in the prices package. Identify Russell sources from
the static iShares fund definitions. For all other named sets, load
the validated manifest under `sets/`. Keep custom manifests and the
default selection on their existing path.

### 3. Extend the existing price commands

Make `--set` repeatable across all five commands. Use a shared selection
path for named sets, including repair and offline replay. Resolve
`russell1000` and `russell2500` through the membership reader. Continue
using the existing manifest reader for other names and custom files.
Preserve default selection when no source is given. Keep `--manifest`
mutually exclusive with `--set`.

### 4. Deduplicate before scheduling

Resolve and validate every requested set before registering securities
or scheduling work. Merge by normalized ticker in a deterministic order.
The original design rejected writes for conflicting CIKs. Since
M04, sync warns and skips those symbols. See [market data][market-guide].
Read-only status warns and checks coverage once per Yahoo symbol.
Apply `--ticker` after combining stocks and benchmarks. Existing date,
batch, timeout, retry and recovery behavior continues to apply.

### 5. Include the matching ETF benchmark

Extend price-only benchmark selection to include one ETF per Russell
set. Keep the ETFs out of company membership and EDGAR processing.
Preserve their real ticker, ETF name, volume, adjusted closes and
dividends. Never assign a synthetic company CIK.

| Set | Benchmark | Instrument |
| --- | --- | --- |
| `sp500` | `^GSPC` | Index |
| `nasdaq100` | `^NDX` | Index |
| `russell1000` | `IWB` | ETF |
| `russell2500` | `SMMD` | ETF |

Use the two ETFs for consistent historical comparisons. In the December
2026 Yahoo check, `^RUI` had history but `^R25I` returned only one close.
Both ETFs had daily history. ETF returns can differ from index returns.

### 6. Reuse the existing price pipeline

Russell supplies the stock selection. Yahoo remains the price provider.
Storage operations already take a provider identifier, while the runner
constructs the Yahoo client directly and assumes Yahoo in reporting and
batch replay. Keep the existing packages and explicit, static wiring.

When a second price provider is selected, use its actual requirements
to define a small Go fetch interface. At that point, isolate provider
selection, response conversion, reporting and batch replay by provider.
Defer a provider flag until then.

Use native Go for acquisition, parsing and selection. No shell execution,
`jq`, subprocesses, intermediate manifests, DI frameworks or dynamic
loading. Route all iShares, SEC and Yahoo traffic through the configured
gateway with no direct fallback. Keep the current database schema.

### 7. Verify and document the integration

Report eligible and excluded rows per fund, overlap, unique stock count,
benchmarks and final selection before acquisition. The December 16, 2026
snapshots give the following acceptance example. Future counts will vary.

| Selection | Count |
| --- | ---: |
| IWB eligible stocks | 1,030 |
| SMMD eligible stocks | 2,484 |
| Excluded rows across both funds | 22 |
| Shared stock tickers | 519 |
| Unique stocks | 2,995 |
| ETF benchmarks | 2 |
| Total selected before ticker filters | 2,997 |

- Test each Russell set alone, both together and combinations with
  existing sets. Verify ticker filtering, benchmark deduplication,
  distinct share classes and conflicting identities.
- Use temporary data roots and fixtures for missing or corrupt history,
  same-day revisions, different retained dates and ineligible rows.
  Verify that selection failures cause no price downloads or writes.
- Exercise all five commands. Verify incremental reuse of existing price
  history, ETF corporate actions, offline status and replay, and gateway
  routing through a local mock. Preserve default and custom manifests.
- Keep CLI help and the [market guide][market-guide] in sync. Reviewed
  Russell set publication and Register replay remain
  [open](../../TODO.md#russell-constituents).

[note]: ../../zz-Russel.md
[russell]: ../../internal/ingest/membership/russell.go
[history]: ../../internal/ingest/membership/russell_history.go
[ishares]: ../../internal/ingest/membership/internal/ishares/holdings.go
[holdings-guide]: ../../docs/register.md#russell-holdings
[market-guide]: ../../docs/market-inspection.md
[indexes]: ../../internal/register/indexes.go
[membership]: ../../internal/ingest/membership/snapshot.go
[sec]: ../../internal/edgar/sec/companies.go
[sets]: ../../internal/constituents/set.go
[rules]: ../../infra/outbound.rules
[gateway]: ../../docs/outbound-gateway.md
[register]: ../../docs/register.md#comparing-snapshots
[replay]: ../../internal/register/index_replay.go
[iwb-csv]: https://www.ishares.com/us/products/239707/ishares-russell-1000-etf/latest-holdings.csv
[smmd-csv]: https://www.ishares.com/us/products/288024/ishares-russell-2500-etf/latest-holdings.csv

[market-inspection]: ../../docs/market-inspection.md
