# Database follow-ups after iteration one

The [original audit](zzz-audit-results.md) records the findings before the
schema changes.
This note tracks the work still open after the first iteration and standalone
setup changes.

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

- All six databases use `user_version = 1`. Schema changes use fresh
  databases and replay. Ownership's import session creates a temporary
  table on its reserved connection.
- Market stores the complete daily observation in `prices`. Later replay
  rows replace earlier observations for the same provider, symbol, and date.
- Setup verifies that SQLite enabled WAL. Keep this check in setup, where
  journal mode is set. Writable connections enable foreign keys, and all
  connections use a busy timeout.
- SQLite opens check the schema version. Feature queries surface wrong-file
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
- All `sqlc` queries with parameters use named arguments. Standardize query
  verbs where the existing names obscure intent.
- Market lease claims and polling discovery and outbox inserts use
  `:execrows` for affected-row counts. Decide how repair completion and
  outbox publication should handle a missing target.
- Review ownership's raw batch insert and pinned-session SQL. Preserve the
  existing transaction and connection boundaries. Keep a documented
  exception where generated queries would add avoidable import cost.
- Apply a consistent prepared-query policy across Register and long-lived
  stores.
- Align entity lookup errors and use repository-owned result types. Polling
  now owns its filing type. Register's source status still exposes a
  generated type.
- Documented natural and composite keys, role-qualified references, missing
  values, and numeric precision and units in the
  [database conventions](docs/database-conventions.md).

## Repeat the audit after cleanup

Run the [original audit prompt](zzz-sql-audit.md) against the updated
repository. Compare each [original finding](zzz-audit-results.md) with the
current code and mark it fixed, open, superseded, or consciously rejected.
Record the reason for each conscious rejection and capture new findings
separately.
