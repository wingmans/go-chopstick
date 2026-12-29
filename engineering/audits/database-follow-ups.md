# Database follow-ups after iteration one

## December 29 store review

Working tree on `7ac9ae6`, including pending decisions. See the
[run record](repository-audit-results.md#verification-on-december-29)
for scope, exclusions and test limits.

[Procedure](database-audit.md) · [Conventions](../database-conventions.md)
· [Prior IDs][dec-prior]
· [Agent queue](repository-audit-results.md#agent-handoff)

Read all six entries in [sqlc.yaml](../../sqlc.yaml) and executed each
current schema independently in memory with SQLite 3.55.0. The application
uses [mattn/go-sqlite3](../../internal/platform/sqlite/existing.go#L16).
The Python probes test SQL semantics only. No application database was
used for them. Table counts exclude SQLite internals and the temporary
ownership table. At intake, the schemas and generated bindings matched
the [previous store inventory][dec-stores]. Later changes to the analysis
store are recorded [below](#other-stores-and-prior-decisions).

[dec-prior]: repository-audit-results.md#original-27-by-position-in-the-previous-list
[dec-stores]: repository-audit-results.md#store-inventory-and-follow-ups

| Category | Rating | High | Medium | Low | Evidence |
| --- | --- | --- | --- | --- | --- |
| Naming and DDL | Pass | 0 | 0 | 0 | DB-N1–N5 retained. All 49 persistent tables are strict. Generic, natural and composite identifiers follow the current guide. |
| Data model and constraints | Pass | 0 | 0 | 0 | DB-M1–M5 and M7–M8 retained, M6 superseded. Four ownership views. Empty schema foreign key checks had no violations. |
| sqlc and repositories | Needs work | 1 | 0 | 0 | DB-Q1–Q5 and Q7–Q8 retained, Q6 accepted. M05 below applies the new issuer policy to the existing upsert. |
| Connections and transactions | Pass for current requirements | 0 | 0 | 0 | DB-T1, T3–T4 and T6 retained. T2 and T5 accepted. D1 and D2 remain deferred. |

### Issuer identity

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| M05 / P2 | High | Resolved | [Issuer decision](repository-audit-results.md#issuer-approval-decision) · [internal/ingest/prices/run.go:122](../../internal/ingest/prices/run.go#L122) → [internal/ingest/prices/internal/store/store.go:163](../../internal/ingest/prices/internal/store/store.go#L163) → [internal/ingest/prices/internal/store/sql/queries/prices.sql:15](../../internal/ingest/prices/internal/store/sql/queries/prices.sql#L15) | Registration overwrites CIK and name before fetch, repair or replay. Existing bars stay attached to the symbol. Both orders reproduced in memory. | Guard the stored mapping in the existing registration transaction. Preserve unchanged identities and exclude the conflicted symbol from subsequent work. Report it to the caller. No automatic issuer transition. | Extend [internal/ingest/prices/internal/store/store_test.go:12](../../internal/ingest/prices/internal/store/store_test.go#L12) with both orders, failed fetch, replay and repair. Preserve name, CIK, bars, actions and sync state. Keep approved succession distinct from an unapproved write. |

**M05 · 2026-12-29.** TestPriceCommandsPreserveStoredIssuerAcrossRuns
reproduced an issuer overwrite on failed fetch in either order. After guarding
the upsert, fetch, replay and repair reject the conflict. Sync skips it and
recovers unaffected prices. Prices, actions and state stayed intact. Price
package tests passed using temporary stores and local HTTP fixtures. The
transition test starts from a separately approved mapping. No live issuer
change or SYY decision.

Using the
[market schema](../../internal/ingest/prices/internal/store/sql/schema.sql#L1),
bind the named operands of `RegisterSecurity` twice to provider `yahoo`,
symbol `SYY`, distinct names and the two CIKs. With `0000096021` first,
the stored value became `0002134688`. Reversing the order left
`0000096021`. Neither direction has approval.
[R1](../../TODO.md#register-and-ownership)
requires separate dated evidence. The SQL result says nothing about the
real issuer succession.

A separate test used [a temporary market store][market-fixture].
Register SYY as “first”, save a November 20 close of 11, then register
the other CIK as “second” an hour later. In both orders registration
returned nil. Joining prices to securities on provider and symbol
reported the same close of 11 under the second issuer. Preserve the
[existing transition test][market-change] for an explicitly approved
case. Its current inputs do not distinguish approval.

[market-fixture]: ../../internal/ingest/prices/internal/store/store_test.go#L217
[market-change]: ../../internal/ingest/prices/internal/store/store_test.go#L12

### Other stores and prior decisions

**I3 · 2026-12-29.** The [v1 analysis schema][review-schema] now stores
review identity and dismissal beside each filing. The [upsert][upsert]
preserves dismissal only for matching evidence. A short-lived writer
performs a conditional update on explicit POST. The site keeps its
long-lived handles read-only. See [chunk 06][review-checks] for the
replay and stale-form checks. The counts below include EDGAR-06 and I3.

[review-schema]: ../../internal/edgar/filing/store/sql/schema.sql#L10
[upsert]: ../../internal/edgar/filing/store/sql/queries/filings.sql#L31
[review-checks]: repository-audit-results.md#chunk-06-verification--2026-12-29

| Store | Tables / queries | Recheck |
| --- | --- | --- |
| Analysis | 4 / 14 | [Combined commit](../../internal/edgar/filing/store/store.go#L418) and rollback tests. Exact CIK lookup explains EDGAR-06. Resolve the caller's filing identity without relaxing unrelated lookups. |
| Ownership | 16 / 59 | [Import session](../../internal/edgar/ownership/store/session.go#L15) owns the temporary table. Accession deduplication and the separate report read transaction remain. |
| Polling | 4 / 21 | [Discovery](../../internal/ingest/edgar/polling/store/discoveries.go#L42) and outbox share a transaction. [Retry mutation](../../internal/ingest/edgar/polling/store/sql/queries/failures.sql#L20) returns the updated count. Resolution affects pending work only. |
| Forex | 1 / 4 | [Pair and date](../../internal/ingest/forex/internal/store/sql/schema.sql#L1) and finite quote constraints retained. |
| Market | 5 / 19 | [Security and bar keys](../../internal/ingest/prices/internal/store/sql/schema.sql#L10) explain why M05 can reattribute old observations. |
| Register | 19 / 43 | [Snapshot commit](../../internal/register/sic.go#L289) and [calendar reconciliation](../../internal/register/calendar_write.go#L151) retained. Same-day conflicts remain rejected. |

The project [pin](../../scripts/install-tools.sh#L7) is sqlc v1.31.1.
Both `.tools/bin/sqlc compile` and `.tools/bin/sqlc diff` passed across
158 named queries. The system version v1.32.0 produces unrelated drift,
including argument order. Use the project binary. No generation needed.

The [December 11 findings](#new-findings) and
[calendar follow-up](#corporate-calendar-follow-up)
remain reconciled. [D1](../../TODO.md#d1-review-chart-consistency-postponed)
and [D2](../../TODO.md#d2-review-catalog-consistency-postponed) remain
acceptable until a report requires one snapshot across separate reads.
Keep v1, current transactions, setup-only WAL checks and existing pools.
No new database ID, migration, lock or version check proposed.

The [original audit](database-audit-results.md) records the findings before the
schema changes.
This note tracks the cleanup and its follow-up audit.

The first iteration standardized SQL naming and Go initialisms, applied
`STRICT` and non-null text keys, normalized polling CIKs, and scoped dividend
child keys to the issuer. It chose fresh development databases at
`user_version = 1` and retired the unversioned forex opener.

## Register snapshot imports

Fixed. Register commits each SIC or submissions snapshot with its success
marker in one transaction. On failure it rolls back the data and records the
attempt separately, preserving the previous completion marker and row count.
Regression tests cover a failed submissions replay and a rejected SIC
completion marker. Both leave the previously committed data visible.

## Timestamp encoding

New database writes use UTC text such as `2026-01-01 12:00:01.1`, with up to
nine fractional digits. Polling's `CURRENT_TIMESTAMP` already uses the same
format at whole-second precision. With no suffix, the whole-second value
sorts before any fractional time in the same second. Calendar dates remain
`YYYY-MM-DD`.

Market lease claims and ownership coverage ranking normalize older RFC3339
values when comparing them. Their Go readers accept both formats.

Fixed. Ownership coverage and Register attempts use `NULL` for missing
timestamps. Register attempts and the polling outbox use `NULL` for absent or
cleared errors. Recreate `ownership.db`, `register.db`, and `polling.db` and
replay their inputs to apply the changed schemas at `user_version = 1`.

## Durable value constraints

Add named SQLite checks for rules that apply to stored data regardless of
the writer.

- Market now checks binary sync flags, nonnegative failure counts and
  volume, ordered repair dates, valid prices, and dividend and split fields.
  Apply the new schema by recreating `market.db` and replaying its inputs.
- Ownership now checks the eight normalized boolean fields. It preserves
  SEC source text such as `equity_swap_involved`. Apply the new schema by
  recreating `ownership.db` and replaying its inputs.
- Register now checks listing and association date ranges and accepts
  `confirmed` and `candidate` as association statuses. Apply the new schema
  by recreating `register.db` and replaying its inputs.
- Analysis now accepts the four parser statuses `complete`, `no_xbrl`,
  `unsupported`, and `partial` for filing views. Apply the new schema by
  recreating `analysis.db` and replaying its inputs.

Keep Go validation for errors that need to identify the source record. Test
each SQL check with valid, invalid, and nullable values as applicable.

## Read-only web access during input jobs

The shared maintenance lock was removed. `chop-web` opens SQLite read-only
and can serve committed data during backfill. For a destructive EDGAR
rebuild, stop web during file replacement and restart it at the
`starting backfill` log line so it opens the new `analysis.db`.

## Schema lifecycle and connection checks

- Setup stamps new databases with `user_version = 1`. Apply schema changes
  by recreating the database and replaying inputs. Keep v1 until the user
  explicitly directs a version change. Ownership's import session creates
  a temporary table on its reserved connection.
- Market stores the complete daily observation in `prices`. Later replay
  rows replace earlier observations for the same provider, symbol, and date.
- Setup verifies that SQLite enabled WAL. Keep this check in setup, where
  journal mode is set. Writable connections enable foreign keys, and all
  connections use a busy timeout.
- SQLite opens detect empty databases. Feature queries surface wrong-file
  errors. Services use the stores they open at startup, and web opens Market,
  Forex, and Register when a request needs them.
- SQLite handles default to one connection. Ownership reserves two for its
  import session.

## Read and write boundaries

- Ownership company reports and Register search use a read transaction.
  Direct Register profiles include listing history in that same read. Forex
  coverage and market sync state each use one SQL statement.
- Filing analysis and its dividend update publish in one SQLite transaction.
  The workflow writes the compatibility JSON before it commits the database
  views, so it can retry a failed write without publishing partial SQLite data.
- Fixed polling retry accounting. The failure upsert uses
  `RETURNING attempt_count` so the consumer receives the count from its own
  mutation.

## SQL and repository conventions

- Polling groups its queries into catalog, outbox, and failures. Ownership
  groups its queries into filings, institutional, beneficial, and insider.
  Market groups its queries into prices, actions, and sync. Analysis groups
  its queries into filings and dividends. Register groups its queries into
  securities, filers, and sources.
- All `sqlc` queries with parameters use named arguments. Query names use
  standard read and mutation verbs and retain explicit state transitions.
- Market lease claims and polling discovery and outbox inserts use
  `:execrows` for affected-row counts. Single-repair completion and outbox
  publication also use `:execrows` and report missing targets.
- Ownership keeps bounded position batches and its connection-local
  deduplication SQL. The latter targets conflicts on `accession`.
- Reusable handles and Register imports prepare queries. Short-lived
  Register reads use `dbgen.New`, bound to the transaction for snapshots.
- Entity lookup errors match `os.ErrNotExist`. Polling's filing record and
  Register's import status use repository-owned types.
- Documented natural and composite keys, role-qualified references, missing
  values, and numeric precision and units in the
  [database conventions](../database-conventions.md).

## Repeat audit on 2026-12-11

Reviewed `41abce9` against the [original prompt](database-audit.md). Of the 27
original findings, 23 are fixed, one is superseded, and three are closed by
explicit design choices. The findings below record subsequent decisions.

### Original findings

Naming and DDL (five fixed)

- Fixed · Table names and database namespaces.
- Fixed · Generic, natural, composite, and role-qualified key names.
- Fixed · Index, unique constraint, and check constraint names.
- Fixed · Boolean, timestamp, calendar-date, and count column names.
- Fixed · Go initialisms across all six SQL configurations.

Data model (seven fixed, one superseded)

- Fixed · Strict typing and key nullability, including the import temp table.
- Fixed · Sortable UTC timestamps and the lease and coverage comparisons.
- Fixed · Polling CIK normalization on catalog writes and filters.
- Fixed · Issuer-scoped dividend child keys and cascade deletes.
- Fixed · The named checks for the original market, ownership, Register,
  and analysis cases.
- Superseded · Market bar table and trigger drift. Bar fields live in
  `prices`, so there is no separate DDL or compatibility path to maintain.
- Fixed · Mandatory receipt time and `NULL` for optional operational times
  and cleared optional errors.
- Fixed · Documented numeric precision and units. Exact cross-source dividend
  equality remains conditional on a feature requiring it.

SQL and repositories (seven fixed, one design choice)

- Fixed · The failure upsert returns its own attempt count.
- Fixed · Query file layout by aggregate.
- Fixed · Query naming and explicit verbs for state transitions.
- Fixed · Named parameters in hand-written `sqlc` queries.
- Fixed · Affected-row contracts for the original five mutations.
- Design choice · Keep bounded 13F inserts and pinned temp-table SQL. The
  former avoids one statement per position. The latter targets duplicate
  accessions and runs on the connection that owns the table.
- Fixed · Documented prepared-query policy for reusable stores and imports.
- Fixed · Repository-owned types and consistent lookup miss handling.

Connection and transaction safety (four fixed, two design choices)

- Fixed · Register commits each SEC snapshot and its success marker together.
- Design choice · Setup verifies WAL, where it changes journal mode. Normal
  opens rely on provisioned files, and the legacy forex opener is gone.
- Fixed · The four original compound reads use one snapshot each.
- Fixed · Analysis commits filing and dividend SQLite projections together.
- Design choice · Keep `user_version = 1` and use real store operations to
  surface a wrong file. Skip a feature identity or inspection preflight.
- Fixed · Explicit pool limits, including the ownership import exception.

The ingest and process role locks remain. Web has no role lock or shared
maintenance lock and uses read-only SQLite handles.

### New findings

- **Fixed · Manual EDGAR retry ordering (Medium).** `RetryWorkFailures` now
  resets the attempt count before publishing and preserves the last error.
  A worker that runs immediately gets a fresh retry budget, and a failed
  publish leaves the item eligible for another manual retry.
  [Retry workflow](../../internal/ingest/edgar/polling/failures.go)
- **Fixed · Outbox updates can overwrite a published row (Low).** Both
  publication updates now apply to pending rows only. An acknowledged row
  keeps its publication time, attempt count, and cleared error. A missing
  row returns `os.ErrNotExist`.
  [Outbox SQL][outbox]
- **Deferred · Market chart reads can mix commits (Low).** A sync can commit
  corrected prices and new actions between chart queries. The possible
  mismatch affects one chart response during a concurrent sync. Keep the
  existing reads given the low risk and revisit if it becomes visible.
  [Chart load](../../internal/web/handlers/charts/series.go)
- **Fixed · Forex allows positive infinity (Low).** `rates.rate` now uses
  the same finite positive check as market prices.
  [Forex DDL](../../internal/ingest/forex/internal/store/sql/schema.sql)
- **Fixed · Negative operational counts outside Market (Low).** Named
  checks enforce nonnegative polling attempt counts, Register import and
  attempt counts, and ownership coverage counts. SEC-reported quantities
  remain source text.
  [Polling DDL](../../internal/ingest/edgar/polling/store/sql/schema.sql) ·
  [Register DDL](../../internal/register/sql/schema.sql) ·
  [Ownership DDL](../../internal/edgar/ownership/store/sql/schema.sql)

Recreate `forex.db`, `polling.db`, `register.db`, and `ownership.db` and
replay their inputs to apply these checks at `user_version = 1`.

`sqlc compile` and the full Go test suite passed. SQLite probes verified 39
strict persistent tables, one strict temporary table, and the data checks
above. Temporary Go probes reproduced both polling orderings and verified
WAL, the five-second busy timeout, writer foreign keys, and the default
one-connection pool. No live databases were audited or modified.

## Corporate calendar follow-up

- Resolve events by reconciliation key first. Use date matching for
  revisions and send revisions without a single match to review.
- Refresh filing metadata during retries of incomplete accessions so
  historical reports use the corrected disclosure date.
- Calendar terms use JSON objects. Calendar SQL follows the named
  constraint, typed JSON, and prepared query conventions. Recreate and
  replay `register.db` at v1 to apply the DDL.
- Polling catalog pagination can pick up concurrent inserts on the next
  run. A snapshot across pages is deferred.

[outbox]: ../../internal/ingest/edgar/polling/store/sql/queries/outbox.sql
