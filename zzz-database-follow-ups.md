# Database follow-ups after iteration one

The [original audit](audit.md) records the findings before the schema changes.
This note tracks the work still open after the first iteration and standalone
setup changes.

The first iteration standardized SQL naming and Go initialisms, applied
`STRICT` and non-null text keys, normalized polling CIKs, and scoped dividend
child keys to the issuer. It chose fresh development databases at
`user_version = 1` and retired the unversioned forex opener.

## Register snapshot imports

The audit's high-severity finding remains open. The SIC refresh clears and
inserts rows in separate commits. A failed submissions replay can also leave
changed rows visible under the previous completion marker. Commit a snapshot's
data and success marker together. Roll back the data on failure and record the
attempt separately. Verify that readers see the last complete snapshot during
a refresh and after an interrupted replay.

## Timestamp encoding

The first iteration uses `TEXT` for timestamps previously declared as
`DATETIME` so the columns can be used in SQLite `STRICT` tables. Each store
continues writing the same timestamp format.

- Polling uses SQLite `CURRENT_TIMESTAMP` with a space separator and whole UTC
  seconds, such as `2026-01-01 12:00:01`.
- Filing analysis writes UTC text with a space separator, optional fractional
  seconds, and a numeric offset, preserving its previous driver format.
- Register writes whole-second RFC3339 UTC text.
- Market and ownership write RFC3339Nano UTC text. Go strips trailing
  fractional zeros and omits the fraction at whole seconds.

Variable-width RFC3339Nano does not sort chronologically as text at the
whole-second boundary. For example, `12:00:01.1Z` sorts before `12:00:01Z`
because `.` sorts before `Z`. Market's `ClaimWork` can therefore reject an
expired lease, and ownership's `LatestCoverage` can choose an earlier
completion. Mixed separators and offsets also make text comparisons across
these formats unreliable.

Choose a single encoding for UTC instants, such as fixed-width UTC text with
nine fractional digits or integer epoch units. Change writers, readers, SQL
defaults, and comparisons together. Test whole-second boundaries and convert
existing rows or regenerate them from retained inputs. Keep calendar dates as
`YYYY-MM-DD` and define a consistent representation for missing timestamps.

## Durable value constraints

Add named SQLite checks for rules that apply to stored data regardless of
the writer.

- Market binary sync flags, nonnegative failure counts and volume, ordered
  repair dates, and price and corporate-action value rules already enforced
  in the Go store.
- Ownership binary flags. Review the allowed and missing values of SEC source
  fields such as `equity_swap_involved` before constraining them.
- Register listing and association intervals, and the allowed association
  statuses. Confirm the allowed analysis filing statuses before adding a
  corresponding check.

Keep Go validation for errors that need to identify the source record. Test
each SQL check with valid, invalid, and nullable values as applicable.

## Read-only web access during input jobs

Once the required schemas are initialized, `chop-web` should be able to start
and serve committed data while an input job is running. It opens the SQLite
databases read-only. The shared `chopd.lock` currently ties web availability to
the full duration of an exclusive EDGAR backfill or rebuild, including the
phase that only imports data into the provisioned databases.

Review the lock scope around routine ingestion and the replacement of
databases or parsed artifacts. Coordinate readers during replacement so web
opens the current database files afterward. Verify that web can start and
serve existing data during the subsequent import.

## Schema lifecycle and connection checks

- Identify the database feature on open. All six databases use
  `user_version = 1`, so version alone cannot distinguish them. A feature
  marker or required-object check should also cover the Register inspection
  path and the market compatibility reader.
- Provision the market bar table and invalidation trigger together. Verify
  both before accepting writable storage so a revised price cannot retain
  stale bar details after a partial setup.
- Scan the result of enabling WAL and verify journal mode on normal open.
  Keep the per-connection foreign-key setting and busy timeout.
- Set an explicit pool limit for ordinary polling and Register handles.
  Account for the second connection reserved by ownership's import session.

## Read and write boundaries

- Give compound results a coherent read snapshot where the caller relies on
  one. Review ownership company reports, forex coverage, market sync state,
  and Register search. Register's securities load already uses one read
  transaction.
- Decide whether one filing's analysis and dividend projections must publish
  together. If so, commit them in one SQLite transaction and make
  compatibility-file writes independently retryable.
- Return the committed polling retry count from the failure upsert. Use
  `RETURNING attempt_count` so the consumer receives the count from its own
  mutation.

## SQL and repository conventions

- Group `sqlc` queries by aggregate in multi-aggregate stores. Standardize
  query verbs and use named parameters for complex statements.
- Use `:execrows` when callers only need affected-row counts. Decide how
  repair completion and outbox publication should handle a missing target.
- Review ownership's raw batch insert and pinned-session SQL. Preserve the
  existing transaction and connection boundaries. Keep a documented
  exception where generated queries would add avoidable import cost.
- Apply a consistent prepared-query policy across Register and long-lived
  stores. Keep an explicit compatibility path where an older market schema
  requires a limited query set.
- Align entity lookup errors and use repository-owned result types. Polling
  now owns its filing type. Register's source status still exposes a
  generated type.
- Document the natural and composite key exceptions, remaining missing-value
  conventions, and numeric precision and units. Decide where missing values
  should use `NULL` and where SEC source text needs to be preserved.

## Repeat the audit after cleanup

Run the [original audit prompt](sql-audit.md) against the updated repository.
Compare every finding in [audit.md](audit.md) with the current code and mark
it fixed, open, superseded, or consciously rejected. Record the reason for
each conscious rejection and capture any new findings separately.
