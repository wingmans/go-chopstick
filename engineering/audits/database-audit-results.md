# SQLite and sqlc audit

| Category | Rating | High | Medium | Low | Takeaway |
|---|---|---:|---:|---:|---|
| Naming & DDL Consistency | Minor Issues | 0 | 0 | 5 | SQL names are consistently lowercase snake_case. Keys, indexes, and constraints use several naming conventions. |
| Data Model & Constraints | Needs Work | 0 | 6 | 2 | SQLite accepts invalid keys and rates, and timestamp ordering can misclassify market leases and ownership coverage. |
| `sqlc` & Repository Uniformity | Minor Issues | 0 | 1 | 7 | All six configurations compile. Retry accounting, query organization, and repository contracts need alignment. |
| SQLite Connection/Tx Safety | Needs Work | 1 | 4 | 1 | A failed Register refresh can leave partially replaced data visible. WAL and snapshot guarantees vary by entry point. |

This is the original audit against revision `2a968eb`, before the first
schema iteration. Names and source line numbers refer to that revision.
See the [original audit prompt](database-audit.md) and the
[database follow-up note](database-follow-ups.md) for current work.

The review assumed a single writer and a single reader. It covered schema
SQL, hand-written queries, `sqlc.yaml`, and hand-written Go database code.
Generated files and unrelated application code were outside the scope.

The repository uses `database/sql` with the `sqlite3` driver from
`github.com/mattn/go-sqlite3` v1.14.52. The review covered six databases, 40
persistent tables, one temporary table, four views, 25 explicit indexes, and
107 named queries. Domain keys include provider and symbol in market data,
currency pair and observation date in forex, accession in polling and
ownership, and CIK plus accession in filing analysis. Register listings and
associations use half-open calendar-date intervals. Polling deduplicates
accessions and outbox event IDs. [Driver dependency][driver] ·
[SQLite opener][sqlite-open] · [Register interval queries][register-queries]

`sqlc` v1.31.1 compiled all six configurations, and the targeted Go tests
passed. In-memory SQLite probes reproduced the timestamp ordering, nullable
primary key, forex rate, CIK lookup, and Register replay findings.

## Naming & DDL Consistency

- **Low · Table names and namespaces.** `polling_outbox`, `market_sync_state`,
  `ownership_coverage`, and `ownership_run_seen` depart from the plural-noun
  convention. Market consistently prefixes tables with `market_` inside
  `market.db`. Ownership and polling also use feature prefixes. Register
  names its security–entity relationship `associations`. Document the domain
  names and prefix exceptions, or use short names such as `prices`,
  `sync_states`, and `outbox_messages` in a versioned rename.
  [Market DDL][market-schema] · [Polling DDL][polling-outbox] ·
  [Ownership coverage][ownership-coverage] · [Session DDL][session-ddl] ·
  [Register associations][register-associations]

- **Low · Key names.** Register's core tables and polling's integer row keys
  use `id`. Other single-column keys use `batch_id`, `code`,
  `accession_number`, `cik`, `observation_id`, `accession`, `party_id`, or
  `security_id`. Composite keys are established for observations, dated
  relationships, and filing children. Ownership filing foreign keys use
  `accession` or `source_accession`. Register's self-reference uses
  `underlying_id`, and market foreign keys reuse natural-key columns.
  Document the natural-key exceptions and use `id` for generic single-column
  keys. For role-qualified references, use names such as
  `underlying_security_id`. [Register keys][register-schema] ·
  [Polling keys][polling-schema] · [Analysis keys][analysis-dividend] ·
  [Ownership keys][ownership-parties] · [Market keys][market-schema] ·
  [Forex key][forex-schema]

- **Low · Index and constraint names.** All 25 explicit indexes omit
  `idx_`. Register uses `*_by_*`. The other stores use shortened table or
  column names, such as `market_actions_date` and `ownership_filings_status`.
  Both non-primary-key unique declarations (`securities.isin` and
  `polling_outbox.event_id`) and all four `CHECK` declarations are unnamed.
  Use `idx_<table>_<columns>`, `uq_<table>_<columns>`, and
  `chk_<table>_<rule>`. Update Register's two `INDEXED BY` references in the
  same change. [Register DDL][register-schema] ·
  [Register index hints][register-index-hints] ·
  [Polling unique key][polling-outbox] · [Market indexes][market-schema] ·
  [Ownership checks][ownership-schema] · [Forex check][forex-schema]

- **Low · Column names do not always expose the value's role.** Market's
  `bootstrap_complete` and `reconciliation_required` and ownership's
  `confidential_omitted` omit the boolean prefix. Market's `lease_until`
  is an instant. Register's `first_seen` participates in calendar-date
  comparisons. Count columns such as `facts` and `attempts` depart from the
  singular-name rule. Use names such as `is_bootstrap_complete`,
  `is_reconciliation_required`, `has_confidential_omissions`,
  `lease_expires_at`, `first_seen_on`, and `fact_count`. Keep `_date` and
  `_on` for calendar dates. [Market columns][market-state] ·
  [Ownership summary][ownership-summary] ·
  [Register date comparison][register-queries] ·
  [Analysis fact count][analysis-schema]

- **Low · Go initialism configuration varies by package.** Hand-written
  types and helpers follow Go casing, including `CIK`, `IRWebsite`,
  `EventID`, and `SourceSHA256`. Go callers still use spellings such as
  `Cik`, `CiksJson`, `SourceUrl`, `IrWebsite`, and `SicCode` at the query
  boundary because the `sqlc.yaml` rename maps differ. Standardize the
  mappings and update the callers together. [Configuration][sqlc-config] ·
  [Market caller][market-register] · [Analysis caller][analysis-list] ·
  [Register caller][register-filer]

## Data Model & Constraints

- **Medium · `STRICT` and key nullability vary.** Only Register's ten
  tables are `STRICT`. Other DDL allows `NULL` in eight single-column text
  primary keys, including `processed_accessions.accession_number`,
  `dividend_views.cik`, `dividend_observations.observation_id`, and the
  ownership filing, party, security, summary, and session keys. SQLite also
  accepts nonnumeric text in `forex_rates.rate` despite `CHECK (rate > 0)`.
  Add explicit `NOT NULL` to text keys and adopt `STRICT` through
  versioned changes after validating existing rows and converting
  `DATETIME` declarations. Preserve the supported legacy forex DDL
  separately because its opener compares against the current schema text.
  [Polling DDL][polling-schema] · [Analysis DDL][analysis-dividend] ·
  [Ownership DDL][ownership-schema] · [Session DDL][session-ddl] ·
  [Legacy forex opener][forex-legacy] · [SQLite key semantics][sqlite-pk]

- **Medium · Timestamp encodings can reverse time order.** Polling uses
  `DATETIME` with `CURRENT_TIMESTAMP`. Analysis binds Go `time.Time` to
  `DATETIME`. Register writes second-precision RFC3339 `TEXT`, and market
  and ownership write variable-width RFC3339Nano `TEXT`. In that format,
  `00:00:01.1Z` sorts before `00:00:01Z`. The actual `ClaimWork` statement
  rejected an expired lease in that case, and `LatestCoverage` ranked the
  earlier completion first. Standardize instants on fixed-width UTC text
  or integer epoch units. Convert existing values before changing
  comparisons and keep calendar dates as `YYYY-MM-DD`.
  [Polling timestamps][polling-schema] · [Analysis write][analysis-save] ·
  [Register formatter][register-timestamp] ·
  [Market formatter][market-timestamp] · [Lease comparison][market-claim] ·
  [Coverage ranking][ownership-latest-coverage]

- **Medium · Polling CIK spellings can defeat exact filters.**
  `SaveDiscoveries` stores the incoming CIK verbatim, and `ListFilings`
  uses equality. A row stored with `1` disappears when the filter is
  `0000000001`. Register and analysis already pad numeric CIKs. Normalize
  known CIKs on polling writes and filters, backfill existing rows, and
  define storage for unknown CIKs. [Polling write][polling-discoveries] ·
  [Polling filter][polling-list] ·
  [Register normalization][register-normalize] ·
  [Analysis normalization][analysis-normalize]

- **Medium · Dividend projection keys do not enforce issuer ownership.**
  `SaveDividendView` replaces events and observations by CIK. Neither child
  table references `dividend_views(cik)`, and the globally unique
  observation hash excludes CIK. Identical observation inputs for two
  issuer views collide. Add CIK foreign keys with `ON DELETE CASCADE` and
  scope uniqueness to `(cik, observation_id)`. Ownership filing children,
  Register former names, and market bar details already cascade from
  their owning rows. Shared references generally use default `NO ACTION`,
  as do declared foreign keys on updates. Preserve those lifecycle
  choices and Register's deferred underlying-security foreign key.
  [Dividend DDL][analysis-dividend] · [Observation ID][analysis-obs-id] ·
  [Ownership FKs][ownership-schema] · [Register FKs][register-schema] ·
  [Market detail FK][market-bars]

- **Medium · DDL leaves several durable value rules to Go.** Market's
  `validateBatch` checks prices and mutually exclusive dividend/split
  fields. Its DDL accepts invalid action types, inconsistent action
  fields, negative counters, and integers other than 0 or 1 in flags.
  Ownership's integer flags also lack 0/1 checks. Ownership constrains
  filing and coverage statuses. Analysis filing status and Register
  association status are unconstrained. Add named checks for stable
  enums, binary flags, nonnegative counts and volume, and ordered repair
  dates. Keep source fields such as `equity_swap_involved` as text until
  missing and raw values have a defined normalization.
  [Market DDL][market-schema] · [Go validation][market-validate] ·
  [Ownership flags][ownership-schema] ·
  [Ownership status check][ownership-coverage] ·
  [Analysis status][analysis-schema] ·
  [Register status][register-associations]

- **Medium · The market bar table and invalidation trigger can drift.**
  `Initialize` applies `bar_details.sql` to existing v1 files outside the
  schema-version transaction. `hasBarDetails` checks only the table. A
  file missing the trigger can pass writable open and retain stale high,
  low, or volume after an open or close correction. Apply the table,
  trigger, and version change in one migration transaction. Explicitly
  recognize old v1 files on the compatibility read path.
  [Market initialization][market-init] ·
  [Presence check][market-bar-check] · [Invalidation trigger][market-bars]

- **Low · Defaults and missing values have multiple meanings.**
  `polling_dead_letters.received_at` defaults to the current time and
  permits explicit `NULL`. Register's `attempts.finished_at` and
  ownership's optional coverage times use `''`. Polling publication
  time and Register import time use `NULL`. Retry errors also mix `''`
  and `NULL`. Make receipt time mandatory, use `NULL` for events that
  have yet to occur and for cleared errors, and migrate the predicates.
  Document defaults that describe an initial state, such as zero attempts
  or a false flag. [Polling defaults][polling-schema] ·
  [Register defaults][register-schema] ·
  [Ownership optional times][ownership-time]

- **Low · Numeric precision and units are implicit.** Market dividend
  amounts and forex rates use `REAL`. Analysis dividend amounts and
  ownership filing values use `TEXT`. Ownership stores source summary
  counts as text and derived coverage counts as integers. Document which
  values preserve reported decimal text, which are approximate, and
  which counts are parsed integers. Where market and analysis dividend
  amounts need exact comparison, use a shared decimal representation
  with an explicit per-share unit and currency.
  [Market amounts][market-schema] ·
  [Forex rate][forex-schema] · [Analysis dividends][analysis-dividend] ·
  [Ownership summary counts][ownership-summary] ·
  [Coverage counts][ownership-coverage]

## sqlc & Repository Uniformity

All six configurations use SQLite, `database/sql`, prepared-query
generation, and empty-slice generation. There are no type overrides. At the
hand-written SQL boundary, nullable strings use `sql.NullString`. Nullable
market prices and volume use `sql.NullFloat64` and `sql.NullInt64`. Market
converts those wrappers to pointers at the domain boundary. The inventory
was 19 `:one`, 28 `:many`, 57 `:exec`, and 3 `:execresult`. The `:one`
reads use keys, one-row aggregates or `EXISTS`, or an explicit `LIMIT 1`.
[Configuration][sqlc-config] ·
[Nullable analysis parameters][analysis-event] ·
[Market conversions][market-history]

- **Medium · Recording a polling failure and returning its attempt count
  are separate operations.** `Store.RecordWorkFailure` commits the upsert
  and then reads `WorkFailureAttempts`. A second operation can change the
  count between statements, and a failed read leaves the increment
  committed even though the caller received an error. The consumer uses
  that count to decide when to terminate delivery. Return `attempts`
  directly from the upsert with `RETURNING attempts` and a `:one`
  annotation. [Repository method][polling-record-failure] ·
  [Polling SQL][polling-failure-sql] · [Retry decision][retry-decision]

- **Low · Layout is grouped by database.** Each configuration points at
  a single `queries.sql`. Polling mixes catalog, outbox, and failures.
  Ownership mixes filings, institutional positions, and ownership
  reports. Split the multi-aggregate query files along those boundaries
  and configure `sqlc` to read the query directories. Forex's single
  aggregate fits its current file. [Query paths][sqlc-config] ·
  [Polling queries][polling-queries] · [Ownership queries][ownership-queries]

- **Low · Query names are PascalCase and use several verb conventions.**
  The files mix noun-led names (`ImportsBySource`, `FilingState`,
  `PendingOutboxCount`, `LatestObservation`), generic `Save` and `Insert`,
  and operation names such as `ClaimWork`. Prefer `ListImportsBySource`,
  `GetFilingStateByAccession`, `CountPendingOutboxMessages`, and
  `GetLatestObservation`. Retain `Upsert` and business verbs where they
  communicate conflict or state-transition behavior.
  [Register names][register-import-query] ·
  [Ownership names][ownership-queries] · [Polling names][polling-outbox-sql] ·
  [Forex names][forex-queries] · [Market claim][market-claim]

- **Low · Complex statements still bind by position.** `UpsertFiler`,
  `SaveFiling`, `SaveInsiderTransaction`, `UpsertFilingView`, and
  `InsertDiscoveredAccession` contain long runs of `?`. Forex's date-window
  queries mix `?` and `sqlc.arg` in one statement. Use named arguments
  throughout multi-field mutations and filters, and `sqlc.narg` for
  intentionally nullable inputs. [Register upsert][register-filer-upsert] ·
  [Ownership writes][ownership-save] ·
  [Insider insert][ownership-insider] · [Analysis upsert][analysis-queries] ·
  [Polling insert][polling-queries] · [Forex filters][forex-queries]

- **Low · Row-sensitive mutations use broader or weaker annotations than
  their callers need.** `ClaimWork`, `InsertDiscoveredAccession`, and
  `SaveOutboxMessage` use `:execresult` solely for `RowsAffected`. Use
  `:execrows` for all three. `CompleteRepair` and `MarkOutboxPublished`
  return success for zero matches. Define whether a missing target is an
  error for each, and use `:execrows` where existence is required. Keep
  `:exec` for intentionally idempotent operations such as
  `ResolveWorkFailure`. [Market claim][market-claim] ·
  [Market repair caller][market-repair-caller] ·
  [Polling row-count callers][polling-discoveries] ·
  [Polling publish and resolve SQL][polling-outbox-sql]

- **Low · Ownership has two domain SQL paths outside `sqlc`.**
  `saveInstitutionalPositions` builds positional batch inserts on the
  transaction. `ImportSession.MarkSeen` executes a raw insert on a pinned
  connection. Both bind values. Use a named, prepared `sqlc` insert on the
  existing transaction for positions if measured import performance permits
  it. For session deduplication, use a query set bound to the reserved
  connection or document the connection-local exception and use
  `ON CONFLICT(accession) DO NOTHING` to target duplicates explicitly.
  [Position batch][ownership-positions] ·
  [Session operations][ownership-session]

- **Low · Prepared-query usage varies by open path.** Register prepares
  during setup and imports and uses `dbgen.New` for reads, including
  its correctly transaction-bound `LoadSecurities`. Market deliberately
  uses `New` for pre-bar databases because the full query set includes the
  missing table. Document that exception and choose a consistent policy
  for short-lived Register handles and long-lived stores.
  [Register setup][register-setup] · [Register snapshot][register-load] ·
  [Market compatibility open][market-read]

- **Low · Missing-row and error contracts vary at exported boundaries.**
  Polling `GetFiling` exposes `sql.ErrNoRows` and a generated type through
  its `Filing` alias. Analysis loaders translate misses to `os.ErrNotExist`.
  Ownership `Status` wraps the SQL error, and Register `SourceStatus`
  exports `[]dbgen.Import`. Define repository-owned types and a consistent
  missing-record contract for entity lookups. Preserve explicit empty
  results for existence and optional-state operations. Wrap operational
  errors with the operation and key. [Polling API][polling-filing] ·
  [Analysis lookup][analysis-load] · [Ownership status][ownership-status] ·
  [Register API][register-source-status]

## SQLite Connection/Tx Safety

Writable handles enable foreign keys per connection and use immediate
transactions. Both modes set a 5,000 ms busy timeout, and reader handles
use `mode=ro`. Hand-written transaction paths propagate the caller context,
defer rollback, and bind queries to the transaction. Ownership's
two-connection limit accommodates its pinned temporary-table session.
The caller uses an uncanceled cleanup context. The review found no unclosed
hand-written row iterator or transaction on the paths reviewed.
[Shared opener][sqlite-options] · [Busy timeout][sqlite-open] ·
[Ownership pool][ownership-pool] · [Session cleanup][ownership-cleanup]

- **High · Register refreshes expose partial state and can leave it behind
  after failure.** `storeSIC` commits `ClearCodes` and each insert
  separately. Readers can see an empty or partial dictionary, and a
  failure can leave it that way. Submissions reprocessing also commits
  row by row. On a failed replay of a previously imported date,
  `RecordImport` preserves the old `imported_at`, which still qualifies
  the changed rows for reads. The checked-in SQL reproduced that
  visibility. Put each snapshot's changes and success marker in one
  transaction. Roll back on failure, then record the failed attempt
  separately and preserve the last complete snapshot.
  [Import orchestration][register-import] · [SIC replacement][register-sic] ·
  [Submission writes][register-submissions] ·
  [Import marker][register-import-query] ·
  [Read visibility predicate][register-visibility]

- **Medium · WAL is requested during setup and unverified on normal open.**
  `initializeSchema` discards the result of `PRAGMA journal_mode=WAL`.
  SQLite can return the previous mode when conversion is unavailable.
  `OpenExisting` only verifies schema version, and legacy forex files
  can bypass WAL setup through `openLegacy`. Scan and require the
  returned mode during setup, verify journal mode on open, and give
  supported legacy files an explicit setup path to establish WAL.
  [Shared initialization][sqlite-wal] ·
  [Existing-file open][sqlite-existing] ·
  [Legacy forex setup][forex-setup] · [SQLite WAL activation][sqlite-wal-doc]

- **Medium · Compound reads can combine different commits.**
  `LoadCompanyOwnership`, forex `ReadCoverage`, market `ReadSyncState`,
  and Register `Search` assemble logical results from independent
  statements or handles. A single writer can commit between reads. Use
  one SQL statement or a short transaction on a read-only handle when a
  result needs a coherent snapshot. Register's `LoadSecurities`
  demonstrates the transaction pattern.
  [Ownership aggregate][ownership-company] ·
  [Forex coverage][forex-coverage] ·
  [Market sync state][market-read-state] ·
  [Register search][register-search] ·
  [Register snapshot][register-load]

- **Medium · Analysis commits the dividend and filing projections
  separately.** `saveViews` persists the dividend contribution first.
  A later filing build, compatibility-file write, or filing-store error
  leaves the dividend changes committed. If one filing's projections
  should publish together, build both before writing. Add a repository
  operation that commits the SQLite changes together and make
  compatibility-file writes independently retryable.
  [Workflow boundary][analysis-workflow] · [Filing write][analysis-save] ·
  [Dividend write][analysis-save-dividend]

- **Medium · Schema version alone can accept the wrong database.**
  Register, market, and forex all use `user_version = 1`. Register
  `InspectSchema` stops after the shared open. Market's legacy read path
  can return a handle when `market_bar_details` is missing without
  checking the base market tables. A different v1 database can pass
  preflight and fail on use. Verify a feature-specific `application_id`
  or required base objects, including on legacy paths.
  [Version check][sqlite-version] · [Register inspection][register-inspect] ·
  [Market fallback][market-read] · [Forex version][forex-version]

- **Low · Polling and Register leave pool size implicit.** Filing
  analysis, market, and forex cap each handle at one connection.
  Polling and Register retain the default unlimited open-connection
  count. Polling serializes only discovery batches with its mutex.
  For the stated workload, apply a one-connection default per ordinary
  reader or writer handle and keep ownership's two-connection import
  exception. Retain the busy timeout. Document that per-handle pool
  limits do not serialize separate processes.
  [Polling prepare][polling-prepare] · [Polling mutex][polling-mutex] ·
  [Register writer open][register-writer] · [Analysis pool][analysis-pool] ·
  [Forex pool][forex-pool]

## Missing context and assumptions

- Runtime PRAGMAs, stored values, and legacy-file prevalence in deployed
  databases were outside the review. Findings use checked-in code, test
  databases, and in-memory fixtures.
- Natural and composite keys were treated as intentional where repository
  lookups and upserts depend on them. Naming exceptions are identified for
  explicit documentation.
- Required precision when comparing provider and SEC amounts, and whether
  filing and dividend projections must publish together, are domain
  decisions that affect the schema or transaction boundary.

[analysis-dividend]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/edgar/filing/store/sql/schema.sql#L22
[analysis-event]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/edgar/filing/store/sql/queries.sql#L58
[analysis-list]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/edgar/filing/store/filings.go#L38
[analysis-load]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/edgar/filing/store/store.go#L304
[analysis-normalize]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/edgar/filing/store/store.go#L284
[analysis-obs-id]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/edgar/filing/store/store.go#L265
[analysis-pool]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/edgar/filing/store/store.go#L69
[analysis-queries]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/edgar/filing/store/sql/queries.sql#L1
[analysis-save]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/edgar/filing/store/store.go#L87
[analysis-save-dividend]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/edgar/filing/store/store.go#L163
[analysis-schema]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/edgar/filing/store/sql/schema.sql#L1
[analysis-workflow]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/edgar/filing/workflow/persistence.go#L32
[driver]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/go.mod#L9
[forex-coverage]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/ingest/forex/internal/store/store.go#L147
[forex-legacy]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/ingest/forex/internal/store/store.go#L64
[forex-pool]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/ingest/forex/internal/store/store.go#L94
[forex-queries]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/ingest/forex/internal/store/sql/queries.sql#L1
[forex-schema]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/ingest/forex/internal/store/sql/schema.sql#L1
[forex-setup]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/ingest/forex/internal/store/store.go#L20
[forex-version]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/ingest/forex/internal/store/schema.go#L5
[market-bar-check]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/ingest/prices/internal/store/store.go#L160
[market-bars]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/ingest/prices/internal/store/sql/bar_details.sql#L1
[market-claim]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/ingest/prices/internal/store/sql/queries.sql#L56
[market-history]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/ingest/prices/internal/store/history.go#L85
[market-init]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/ingest/prices/internal/store/store.go#L98
[market-read]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/ingest/prices/internal/store/store.go#L137
[market-read-state]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/ingest/prices/internal/store/store.go#L535
[market-register]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/ingest/prices/internal/store/store.go#L209
[market-repair-caller]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/ingest/prices/internal/store/store.go#L302
[market-schema]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/ingest/prices/internal/store/sql/schema.sql#L1
[market-state]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/ingest/prices/internal/store/sql/schema.sql#L47
[market-timestamp]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/ingest/prices/internal/store/store.go#L724
[market-validate]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/ingest/prices/internal/store/store.go#L587
[ownership-cleanup]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/edgar/ownership/importer/workflow.go#L124
[ownership-company]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/edgar/ownership/store/company.go#L67
[ownership-coverage]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/edgar/ownership/store/sql/schema.sql#L277
[ownership-insider]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/edgar/ownership/store/sql/queries.sql#L127
[ownership-latest-coverage]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/edgar/ownership/store/sql/queries.sql#L204
[ownership-parties]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/edgar/ownership/store/sql/schema.sql#L28
[ownership-pool]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/edgar/ownership/store/store.go#L114
[ownership-positions]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/edgar/ownership/store/store.go#L522
[ownership-queries]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/edgar/ownership/store/sql/queries.sql#L1
[ownership-save]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/edgar/ownership/store/sql/queries.sql#L66
[ownership-schema]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/edgar/ownership/store/sql/schema.sql#L1
[ownership-session]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/edgar/ownership/store/session.go#L15
[ownership-status]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/edgar/ownership/store/store.go#L171
[ownership-summary]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/edgar/ownership/store/sql/schema.sql#L133
[ownership-time]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/edgar/ownership/store/store.go#L835
[polling-discoveries]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/ingest/edgar/polling/store/discoveries.go#L57
[polling-failure-sql]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/ingest/edgar/polling/store/sql/queries.sql#L85
[polling-filing]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/ingest/edgar/polling/store/store.go#L71
[polling-list]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/ingest/edgar/polling/store/sql/queries.sql#L33
[polling-mutex]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/ingest/edgar/polling/store/discoveries.go#L42
[polling-outbox]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/ingest/edgar/polling/store/sql/schema.sql#L26
[polling-outbox-sql]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/ingest/edgar/polling/store/sql/queries.sql#L73
[polling-prepare]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/ingest/edgar/polling/store/store.go#L132
[polling-queries]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/ingest/edgar/polling/store/sql/queries.sql#L1
[polling-record-failure]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/ingest/edgar/polling/store/failures.go#L21
[polling-schema]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/ingest/edgar/polling/store/sql/schema.sql#L1
[register-associations]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/register/sql/schema.sql#L38
[register-filer]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/register/load.go#L97
[register-filer-upsert]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/register/sql/queries.sql#L40
[register-import]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/register/sic.go#L235
[register-import-query]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/register/sql/queries.sql#L25
[register-index-hints]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/register/sql/queries.sql#L92
[register-inspect]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/register/register.go#L39
[register-load]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/register/load.go#L235
[register-normalize]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/register/model.go#L134
[register-queries]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/register/sql/queries.sql#L1
[register-schema]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/register/sql/schema.sql#L1
[register-search]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/register/search.go#L130
[register-setup]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/register/register.go#L23
[register-sic]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/register/sic.go#L280
[register-source-status]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/register/sic.go#L39
[register-submissions]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/register/submissions.go#L122
[register-timestamp]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/register/register.go#L49
[register-visibility]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/register/sql/queries.sql#L85
[register-writer]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/register/sic.go#L79
[retry-decision]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/edgar/events/consumer.go#L126
[session-ddl]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/edgar/ownership/store/sql/session.sql#L1
[sqlc-config]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/sqlc.yaml#L3
[sqlite-existing]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/platform/sqlite/existing.go#L45
[sqlite-open]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/platform/sqlite/existing.go#L111
[sqlite-options]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/platform/sqlite/existing.go#L33
[sqlite-pk]: https://www.sqlite.org/lang_createtable.html#the_primary_key
[sqlite-version]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/platform/sqlite/existing.go#L129
[sqlite-wal]: https://github.com/wingmans/go-chopstick/blob/2a968ebafab6ba4131220306d80ba970b5c9c48a/internal/platform/sqlite/existing.go#L155
[sqlite-wal-doc]: https://sqlite.org/wal.html#activating_and_configuring_wal_mode
