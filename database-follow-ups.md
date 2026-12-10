# Database follow-ups after iteration one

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
