# Database conventions

## Keys

Use `id` for a generic row identifier. Keep the domain name for an identifier
already used by an upstream source or import workflow, such as a filing
`accession` (`accession_number` in polling), an issuer `cik`, an SIC `code`, or
a Register `batch_id`.

Use a composite key when the columns together identify the row. Examples
include a market observation `(provider, symbol, observation_date)`, a forex
observation `(currency, denomination, observation_date)`, a filer snapshot
`(cik, observed_on)`, and an analysis dividend event `(cik, id)`.

Use `<entity>_id` for a reference to a generic `id`, and qualify it where the
role matters, as in `underlying_security_id`, `issuer_party_id`, or
`owner_party_id`. References to natural keys use the natural key's name or a
role-qualified name such as `source_accession`. Composite references retain
the identifying columns, as in market's `(provider, symbol)`.

## Missing values

Use `NULL` for optional operational timestamps and absent or cleared errors.
Required timestamps stay `NOT NULL`, with `CURRENT_TIMESTAMP` when insertion
itself records the event. Zero defaults on counters and flags describe an
initial state. Polling work-failure records require a diagnostic and record
resolution separately in `resolved_at`. Register listing and association
`valid_to` values use `''` for open-ended calendar date ranges.

## Numeric precision and units

- Market OHLC and adjusted close, cash dividends, and split ratios use
  approximate SQLite `REAL`. Prices are in the row's currency per share.
  Dividend amounts are USD per share in the current Yahoo ingest. Volume is
  a whole count when supplied. Splits store a numerator and denominator.
- Forex `rate` is an approximate `REAL` ratio from the ECB series for the
  stored currency and denomination. Ingest preserves the source quote
  direction and applies no scaling or inversion.
- Analysis stores dividend `amount_per_share` as decimal `TEXT` alongside
  `currency`. XBRL dividend observations carry decimal text and the filing's
  unit reference. The fact can describe a per-share or aggregate amount.
- Ownership preserves SEC-reported values, quantities, percentages, and
  summary counts as `TEXT`. Interpret value units from the filing and
  quantity units from the reported type where supplied. Computed coverage
  counts are `INTEGER` counts of filings.

If a market-to-analysis dividend comparison needs decimal equality, use a
shared decimal representation and compare amounts in the same currency per
share. An exact comparison would need the provider's original decimal amount.

## Queries and repositories

Use `Get`, `List`, and `Count` for reads, and `Create`, `Update`, `Delete`, or
`Upsert` for mutations. Keep domain verbs such as `ClaimWork` and
`MarkOutboxPublished` when they describe a state transition. Use `:execrows`
when the caller needs an affected-row count. Finishing a specific market
repair or marking an outbox message published requires the target row.
Bulk repair completion and failure resolution can succeed with zero matches.

Prepare query sets on reusable store handles and for Register imports.
Bind those queries to transactions with `WithTx`. Use `dbgen.New` for
short-lived Register reads, binding it to the transaction for snapshot reads.

Keep generated rows inside the repository. A missing entity lookup returns
an error matching `os.ErrNotExist`. Lists, existence checks, and optional
state reads preserve their empty-result behavior.

Ownership batches 13F positions in bounded inserts inside the filing
transaction to reduce statement executions. Its import deduplication uses
SQL on the reserved connection that owns the temporary table and ignores
conflicts on `accession`.

## Provisioning and transaction boundaries

Keep persistent DDL in each store's current schema. Setup enables and
verifies WAL and stamps new databases with `PRAGMA user_version = 1`.
Apply schema changes by recreating the affected database and replaying
retained inputs. Normal opens require an existing, nonempty database.
A store operation can reveal a wrong file.

[SQLite handles](../internal/platform/sqlite/existing.go) use a busy
timeout and default to one connection. Writers enable foreign keys.
Ownership allows two connections during its import session. Store UTC
instants as sortable text with optional fractional seconds, for example
`2026-01-01 12:00:01.1`. Civil dates use `YYYY-MM-DD`.

- Register commits each SEC snapshot with its success marker. Failure
  rolls back the data and records the error separately. The prior success
  and row count remain available.
- Financial processing writes compatibility JSON before committing the
  filing and dividend views together. Failed writes can be retried before
  the SQLite projection becomes reusable.
- Polling commits discoveries and outbox messages together. Publication
  and failure updates only affect pending messages. Acknowledged rows
  retain their publication metadata. Manual retry resets the attempt count
  before publishing so an immediate worker sees a fresh budget. The last
  error remains available if publication fails.
- Register search and ownership company reports use read transactions.
  Separate market chart queries can see different commits during sync.
  The calendar inventory can miss concurrent catalog inserts until the
  next scan. See [deferred read consistency](../TODO.md#database-and-market).
