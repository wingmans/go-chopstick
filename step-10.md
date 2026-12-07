# Step 10: EDGAR service boundaries

Deferred after review. The patch was reverted. This note records the proposal
for a future discussion.

## Current behavior

- Processing records and resolves work failures in `polling.db` through
  `ingest.OpenFailureStore`. Processing needs the file at startup and can use
  it while ingest is stopped.
- Ingest reads `ownership.db` to skip acquiring filings that processing has
  already handled. Processing also checks whether an ownership filing needs
  importing when it receives an acquisition outcome.
- The News handler reads the filing from `feed.db` and sends its accession over
  local TCP. Ingest opens `feed.db` again to recover the filing metadata before
  publishing the on-demand selection event.

## Reverted proposal

- Move the failure ledger to a shared `failures.db`. Both daemons would open
  it directly through a dedicated sqlc store. The patch added a database flag,
  startup checks, setup and rebuild handling, and a copy of legacy failure
  records during `chop setup`. Processing would no longer need `polling.db`.
- Let ingest acquire or reuse the raw ownership filing and publish its outcome
  through the existing JetStream handoff. Processing would own the decision to
  import or skip it. If a previously processed filing's raw copy were missing,
  ingest could fetch it again before processing recognized the duplicate.
- Send the filing reference from web to ingest with the News download request.
  Ingest would validate the reference and publish the selection event. This
  would remove the second `feed.db` lookup and change the local command payload.

## Questions for review

- Is starting processing without the polling file a requirement? The existing
  service-split test already verifies that processing drains retained work with
  ingest stopped. A separate ledger would still have two writers and would add
  a file, schema, configuration, and recovery path.
- Is the ownership read worth keeping to avoid refetching filings whose raw
  files are missing? The answer can be decided independently of the ledger.
- Is removing one News lookup worth changing the command contract between web
  and ingest? This can also be decided independently of the ledger.

The acceptance test is `TestServicesDrainRetainedFilingsAfterIngestStops`
in `internal/operator/internal/maintenance/service_split_test.go`.
