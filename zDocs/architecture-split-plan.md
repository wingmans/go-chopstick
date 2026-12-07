# Chopstick service split

Organize the source tree around ingest, processing, and web, then run each
as an independent service. Retained SEC submissions are the data handoff.
JetStream delivers durable work notices, and SQLite serves the web read
layer. Preserve filing eligibility, operator workflows, and web behavior.

See the [target architecture](architecture-diagram-to-be-v4.svg) and the
[current architecture](architecture-diagram-as-is.svg).

## Target source tree

```text
cmd/
  chop/                Operator CLI entry point
  chop-ingest/         Ingest service entry point
  chop-process/        Processing service entry point
  chop-web/            HTTP service entry point
  ingest/constituents/ Standalone constituent job entry point
internal/
  ingest/              Ingest service and job API
    internal/edgar/    Discovery, selection, acquisition, polling store
    prices/            Yahoo sync and market.db
    forex/             ECB sync and forex.db
    constituents/      Constituent snapshot job
  process/
    internal/edgar/    Financial, ownership, and news workers
  web/
    internal/site/     HTTP handlers, templates, and SQLite readers
  operator/
    cli/               Flags, help, and dispatch
    internal/maintenance/  Setup, repair, and offline workflows
  edgar/
    events/            Shared JetStream subjects, event types, and bindings
    sec/               Shared SEC client and filing identifiers
  platform/            Filesystem, SQLite, transport, and outbound support
```

Keep each app's implementation in a nested `internal` package where Go
should restrict imports. Yahoo, ECB, and Wikipedia adapters are private to
their ingest jobs. The SEC client, filing parsers, and read-model types live
under `internal/edgar` because several apps use them. The constituent model
lives under `internal/constituents`. Web uses shared read models, the retained
files, and the local command client.

## Service boundaries

- **`chop-ingest`** owns SEC index preparation, Atom polling, discovery
  deduplication, filing selection, and submission downloads. It uses
  `polling.db` for discovery state and the outbox. It retains raw submissions
  before publishing successful acquisition outcomes. Selection decisions
  and acquisition outcomes cross the service boundary through independently
  run JetStream. Yahoo, ECB, and constituent jobs retain their existing
  one-shot commands and scheduling.
- **`chop-process`** polls JetStream and reads the retained submissions.
  It writes parsed artifacts, `analysis.db`, and `ownership.db`. It projects
  selected and skipped filing decisions into `feed.db`. Acknowledge
  processing deliveries after committing their outputs and make redelivery
  safe.
- **`chop-web`** serves the existing pages and artifact viewer using local
  files and read-only SQLite connections. The on-demand download action
  sends the accession to ingest over the existing local TCP transport.
  Ingest looks up the filing and publishes the existing on-demand event.

## Implementation

1. Move packages under their owning areas in behavior-preserving steps.
   Start by moving HTTP presentation to `internal/web`, then group the
   one-shot ingest jobs. Move operator workflows and split the current
   EDGAR pipeline package by responsibility. Update imports, Templ and
   sqlc paths, and tests with each move. Keep the current runtime composition
   working until the extracted services are ready.
2. Extract the web service and move news projection into processing. Verify
   that page reads work with ingest, processing, and NATS stopped. Keep the
   existing response when a download request cannot be queued.
3. Split ownership acquisition from processing. Reuse the existing
   ownership discovery durable and its cursor for acquisition. Add a
   durable outcome consumer for processing. Preserve the completed-filing
   check through a read-only ingest lookup in `ownership.db`. Preserve
   current live and index eligibility rules and recorded download failures.
   Keep the existing `ownership` retry command working across both phases
   through the shared pipeline failure ledger in `polling.db`.
4. Build and document separate foreground commands for `chop-ingest`,
   `chop-process`, and `chop-web`. Retire the `chopd` executable and its
   single-command startup. Keep `chop` as the operator CLI, with ingest
   hosting its live control endpoint. Use per-service locks and shared
   maintenance coordination so setup, backfill, and rebuild can still
   obtain exclusive access.

## Verification and cutover

- Compare the current and split runtimes on the same fixtures. Verify Atom
  and index deduplication, filing selection, raw paths, financial and
  ownership views, and news.
- Exercise restarts around file writes and JetStream acknowledgements.
  Verify ownership retry behavior and the web download action with ingest
  both available and unavailable.
- Stop processing, ingest filings, and then stop ingest and the outbound
  gateway. Start processing with JetStream running and verify it drains
  the backlog from the retained files into SQLite.
- Run the Go suite and smoke-test independent startup and shutdown. Stop
  the old daemon before cutover. Provision the new ownership consumer
  additively while retaining the databases, stream, and consumer cursors.
