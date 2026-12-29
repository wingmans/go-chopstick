# Prepare Chopstick for another financial feed

**Deferred.** Follow the [other exchanges](other-exchanges.md) decision
to establish reliable routine EDGAR operation before expanding coverage.

## Start with the replay contract

Keep the rule Chopstick already follows. Once a source file is on disk, we can
rebuild its database output without contacting the provider. Prepare that
contract using retained EDGAR submissions, ECB XML, and a small test ZIP
containing multiple filings. This phase prepares the existing system for Brazil
and leaves live Brazil ingestion for a subsequent task.
[Chopstick architecture][architecture] · [ECB replay][ecb-replay]

Treat **source** and **market** as separate concepts. CVM publishes Brazil’s
annual DFP and quarterly ITR filings. B3 publishes exchange quotes through a
separate feed. Share the rules for retaining files, identifying records, and
preserving currency. Keep the filing and quote models separate.
[CVM annual filings][cvm-dfp] · [CVM quarterly filings][cvm-itr] ·
[B3 historical quotes][b3-quotes]

## Ingestion and parsing

Keep discovery, URL construction, pagination, archive formats, and parsing with
each provider. Use the existing outbound HTTP client and gateway for request
budgets and bounded `429` retries. Keep the SEC request gate specific to SEC.
Keep EDGAR’s JetStream subjects and workers for EDGAR. A periodic ZIP feed can
run as a batch using the same file-first contract.
[Outbound client][outbound] · [EDGAR extraction worker][extraction]

Use small Go signatures at the handoff. `RawInput` is the shared value to
introduce now. The fetch and parser signatures show how a later archive adapter
fits.

```go
type RawInput struct {
    Source, Dataset, ObjectKey string
    Path, SHA256, URL          string
    FetchedAt                 *time.Time
}

// A provider's fetch entry point returns a finalized local file.
func Fetch(ctx context.Context, client *http.Client, key string) (RawInput, error)

// A filing parser can emit one submission or many filings from a ZIP.
type ParseFilings func(
    ctx context.Context,
    input RawInput,
    emit func(FilingRecord) error,
) error
```

- **Fetch and refresh.** Write to a temporary file, validate and checksum it,
  then publish it into the existing cache. Store the source URL, object key,
  digest, and fetch time in a sidecar so a database reset preserves lineage.
  Keep changed snapshots under distinct paths. A legacy file’s fetch time is
  unknown when the cache cannot establish it.
- **Replay and backfill.** Replay enumerates retained files and verifies their
  digests. Backfill fetches missing files and uses the same local processing
  path. Commit one filing at a time and report processed, reused, and failed
  counts. A crash after file finalization or an interrupted database write
  leaves a file that can be replayed.
- **Failures.** Retry transient acquisition failures within a bounded budget.
  Report a corrupt file, unknown format, or invalid record against its source
  key and locator. An identical input with the same parser and normalization
  versions is reusable. A version change triggers reprocessing. Distinct
  upstream filing revisions remain separately addressable.

## SQL lineage and exact values

Keep SQLite schemas at v1. Test recreation and replay from retained files
in a disposable data root using the existing setup commands.

| Storage | Proposed shape |
|---|---|
| `analysis.db` filing views | Key by `(source, dataset, source_issuer_id, source_document_id, source_revision)`. Map EDGAR’s CIK and accession into that key. Add `jurisdiction`, `form_type`, `filed_on`, nullable `accepted_at`, `report_end_on`, and the lineage fields below. Keep the typed normalized payload and the existing EDGAR read APIs. |
| Filing lineage | Store `raw_object_key`, `raw_path`, `raw_sha256`, and a `source_locator` that identifies the submission or the archive member and record. Store nullable `fetched_at`, `parser_version`, normalization/schema version, and `normalized_at`. Use `YYYY-MM-DD` for civil dates and UTC for known timestamps. |
| `forex.db` daily observations | Key by `(provider, series_key, effective_on)`. Store `base_currency`, `quote_currency`, `rate_text`, nullable `published_at` and `fetched_at`, and the raw path, digest, and parser version. The row represents the selected observation for that date. Retained source snapshots preserve revisions. |

Put the raw reference directly on the normalized record. Several filings from
one ZIP will repeat its path and digest. That is a reasonable trade-off for a
simple lookup and one fewer table. Keep the existing filing payload for
statements. Add a fact table when there is a concrete cross-filing SQL query to
support. [Current filing schema][filing-schema]

- **Reported amounts.** Preserve the source currency and unit at the value
  level, together with the exact decimal and source scale or precision. Store
  decimals as SQLite `TEXT` or JSON strings and use `math/big.Rat` for
  arithmetic. A CVM value reported in thousands needs a scale multiplier.
  EDGAR’s XBRL `decimals` describes precision. Keep missing values separate
  from zero.
- **Reporting currency.** Select the target currency explicitly at read time.
  Keep the reported amount intact. A conversion returns the actual rate date
  and its source. An account-level translation policy can come later, when a
  report needs to distinguish period-end rates from period averages.
- **FX direction and dates.** Define a rate as quote currency per one base
  unit. ECB’s BRL series is BRL per EUR. A BRL-to-USD cross uses BRL/EUR and
  USD/EUR observations from the **same effective date**. Start with exact-date
  lookup and return an unavailable result when either leg is missing. Preserve
  a publication timestamp only when the source supplies one. Read the exact
  rate from retained XML, since the current SQLite `REAL` values have already
  passed through floating point. Convert to `float64` at the chart boundary.
  [ECB BRL series][ecb-brl] · [Current FX schema][fx-schema]

## Implementation sequence and acceptance

1. **Prove the disk handoff.** Add the source reference and sidecar at the
   existing EDGAR and ECB archive boundaries. Test interrupted writes, checksum
   mismatch, changed snapshots, and legacy files with missing timestamps.
2. **Make filing identity source-aware.** Update the analysis schema and upsert
   path. Keep EDGAR search and detail behavior, and run the existing golden
   filing tests. Use a test ZIP to prove that one file can yield several
   filings, that two sources can use the same native ID, and that revisions and
   replay behave correctly.
3. **Make FX exact.** Rebuild `forex.db` from retained XML. Test exact decimals
   beyond floating-point precision, rate direction, same-date crosses, and
   missing dates. Confirm that the existing charts still read the rebuilt
   database.
4. **Run the rebuild twice with network access disabled.** The runs should
   produce the same keys, amounts, and source references, apart from processing
   timestamps. Replaying into a populated database should produce no duplicate
   rows.

When B3 quote ingestion is scheduled, address two concrete constraints at the
price boundary. The Yahoo batch writer currently supplies `USD`, and the price
table requires an adjusted close. A B3 adapter needs to preserve the source
currency and quote unit, identify the listing through the register, and allow
an unavailable adjusted close. That work belongs with the quote feed.
[Yahoo batch writer][yahoo-batch] · [Price schema][price-schema] ·
[B3 quote specification][b3-quotes]

[architecture]: ../engineering/architecture.md
[ecb-replay]: ../docs/ecb-ingest.md
[cvm-dfp]: https://dados.cvm.gov.br/dataset/cia_aberta-doc-dfp
[cvm-itr]: https://dados.cvm.gov.br/dataset/cia_aberta-doc-itr
[b3-quotes]: https://www.b3.com.br/en_us/market-data-and-indices/data-services/market-data/historical-data/equities/historical-quote-data/
[outbound]: ../internal/platform/outbound/client.go
[extraction]: ../internal/process/internal/edgar/extraction.go
[filing-schema]: ../internal/edgar/filing/store/sql/schema.sql
[ecb-brl]: https://data.ecb.europa.eu/data/datasets/EXR/EXR.D.BRL.EUR.SP00.A
[fx-schema]: ../internal/ingest/forex/internal/store/sql/schema.sql
[yahoo-batch]: ../internal/ingest/prices/batch.go
[price-schema]: ../internal/ingest/prices/internal/store/sql/schema.sql
