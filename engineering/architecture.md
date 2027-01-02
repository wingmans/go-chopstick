# Chopstick Architecture

Chopstick runs EDGAR acquisition, processing, and HTTP presentation as
independent foreground services. Raw filings are the data handoff. JetStream
delivers selected filings and acquisition outcomes, and SQLite
stores the views served by web.

## Source tree

The executables share one Go module. Nested `internal` directories let Go
enforce each app's private implementation boundary.

- `cmd/chop` parses arguments, resolves settings, handles signals, configures
  logging, dispatches commands and translates errors into exit codes.
- `chop ingest run` calls [ingest.Run](../internal/ingest/run.go).
  Ingest owns the gateway check and the local command server.
  `internal/ingest/edgar` owns Atom, quarterly-index import, reconciliation,
  selection, submission acquisition, and the polling store. Setup and
  processing access the polling database through ingest's API.
  `internal/ingest/membership` acquires index membership snapshots, using the
  shared set model in `internal/constituents`.
- `internal/ingest/admin` defines the commands and JSON payloads used by
  `chop`, `chop-web`, and `chop ingest run`. `internal/platform/transport`
  handles the TCP exchange.
- `chop process run` calls [process.Run](../internal/process/run.go) for
  financial extraction and ownership processing. The workers are private to
  processing. The operator runs backfill through the ingest and process APIs.
  Financial extraction and operator filing commands share the submission
  workflow in `internal/edgar/filing/workflow`.
- `cmd/chop-web` calls [viewer.Serve](../cmd/internal/viewer/viewer.go)
  to open the site and configure the HTTP server. `internal/web` runs it.
  The site owns the routes and read-only stores. The caller closes the
  site after the server stops.
- `internal/operator/maintenance` provisions stores, checks dependencies
  and coordinates EDGAR backfill and rebuild.
- Under the [CLI rules](cli-rules.md), commands can print
  one-line confirmations. `internal/operator` formats tables and multi-line
  reports. For example, `chop failures retry` prints the number requeued,
  and `chop status` passes its output stream to `operator.Status`.
- `internal/ingest/forex` selects pairs, resolves date windows, and runs sync
  and reprocess, reporting each completed pair to the CLI.
- `internal/edgar/events` owns the shared JetStream contract and bindings.
  The rest of `internal/edgar` contains the shared SEC client, parsers,
  models, and stores. `internal/platform` contains infrastructure support.

The web directories are siblings under `internal/web`.

```text
internal/web/
    webserver.go   HTTP lifecycle and startup checks
    site/          Router, read-only stores, shared assets
    handlers/      HTTP handlers grouped by feature
    templates/     Shared shell, feature pages, and partials
    components/    Chart and artifact viewers with their own assets
    response/      HTML, JSON, and HTMX response helpers
```

The filing inspector and `chop artifacts serve` both open bundles through the
artifact viewer component. The dashboard reads filing summaries from SQLite,
and company history reads the issuer's annual filing payloads. The Charts page
loads the chart's own stylesheet and script. HTMX swaps the plot panel within
that page.

## EDGAR handoff

Atom and index discoveries populate the filing catalog in `polling.db`.
`polling/store` writes each new accession and its outbox message in one
transaction. `polling` normalizes discoveries, publishes pending messages,
and queues retries. The store marks outbox rows published after JetStream
acknowledges them.

One ingest worker pulls from the News and automatic download queues.
After each submission it takes the oldest available News request before
resuming automatic work. Both inputs share one downloader, request gate,
failure ledger and acknowledgement path. A request waiting for retry
becomes eligible again when its delay expires.

A separate durable consumer holds historical ownership selections until
`chop ownership resume` drains it. Both workflows save raw submissions to
`cache/filings/<accession>.txt` and record download failures in
`polling.db`. Automatic ownership requests
check the existing import outcome before downloading. Ingest finalizes the raw
file before publishing the financial or ownership completion event.
Processing reads local submissions, writes the corresponding views, and
commits output before returning success. The shared consumer clears any
prior failure for the stage and accession before acknowledging success.
If clearing fails, it requests redelivery. Transferring work to the
history queue preserves the failure until the download succeeds.

All continuous SEC readers share the ingest process's request gate. The
outbound gateway enforces the aggregate upstream request budget. Acquisition
workers use the SEC retry delay for throttled requests. The JetStream consumer
applies the delay when scheduling redelivery. Processing can drain queued work
from retained files while ingest and the gateway are stopped.

## Storage and web

Database provisioning is an explicit operator action. Run `chop setup` to
provision the SQLite schemas and JetStream resources. The `--market`,
`--forex`, and `--register` targets provision their local files independently.
If a required database is missing or uninitialized, the service exits before
starting its workers or listener and prints the database path and the setup
command. Run that command, then restart the service. Services open existing
databases only. Ingest and processing each acquire their own lock, open
their stores and check the required JetStream consumers. Each service
releases its resources on startup failure or after its workers stop.

- `chop ingest run` requires polling and ownership.
- `chop process run` requires polling, analysis, and ownership.
- `chop-web` requires polling, analysis, and ownership at startup. It opens
  market, forex, and Register on demand.

News reads the polling catalog directly. The [Register](../docs/register.md)
stores SEC profiles, securities, dated index membership, and calendar
observations. Its calendar extraction runs through the CLI.
`chop constituents` coordinates index acquisition, import and replay.

The ingest and process services each hold a lock for their own role.
`chop-web` can read committed data while backfill writes to the databases.

Keep schema definitions and static queries together in each store's `sql/`
directory. The root `sqlc.yaml` generates the corresponding `dbgen/` code.
Setup applies the baseline schema in a transaction. A normal database open
selects the access mode and binds queries. Ownership creates its temporary
deduplication table on the connection reserved for each bulk import.

From a clean checkout, verify that the generated SQL is current.

```sh
make generate
test -z "$(git status --porcelain -- ':(glob)internal/**/dbgen/*.go')"
```

The site keeps its database connections read-only. An explicit filing
[dismissal](../docs/edgar/index.md#filing-review-and-recovery) opens a
short-lived writer on the configured analysis database. The update
requires a matching CIK, accession and current review key.
Its filings, ownership, news, and status pages use the existing routes.
News lists filings from polling and offers to view a cached submission or
request a download. The viewer reads local files and generates disposable
bundles. The News download action forwards the accession over local TCP to
ingest, which queues the request for the shared downloader.

SEC submissions and index ZIPs are retained. Atom XML is transient. Yahoo
retains normalized CSV batches, ECB retains SDMX XML, and constituent
ingest retains validated snapshots.

The `EDGAR_EVENTS` stream carries `sec.filing.>` subjects. Discovery
feeds selection. Automatic downloads use `sec.filing.selection.selected.>`.
The `edgar-requested-v1` consumer receives `sec.filing.requested.>` for
News. Earlier requests already queued with automatic selections remain
there and drain in their original order. Financial and ownership
completion events refer to retained submissions. An
on-demand download of a form outside both parsers ends at the cache.
See the [event definitions](../internal/edgar/events/nats.go).

See the [operator guide](../docs/index.md) for setup and startup commands.
