# Chopstick Architecture

Chopstick runs EDGAR acquisition, processing, and HTTP presentation as
independent foreground services. Raw filings are the data handoff. JetStream
delivers durable acquisition outcomes and selection decisions, and SQLite
stores the views served by web.

## Source tree

The executables share one Go module. Nested `internal` directories let Go
enforce each app's private implementation boundary.

- `cmd/chop-ingest` wires `internal/ingest`. The `edgar`, `forex`, `prices`,
  and `membership` packages sit alongside each other under `ingest`.
  `internal/ingest/edgar` owns Atom, quarterly-index import, reconciliation,
  selection, submission acquisition, and the polling store. Setup and
  processing access the polling database through ingest's API.
  `internal/ingest/membership` acquires index membership snapshots, using the
  shared set model in `internal/constituents`.
- `internal/ingest/daemon` defines the commands and JSON payloads used by
  `chop`, `chop-web`, and `chop-ingest`. `internal/platform/transport`
  handles the TCP exchange.
- `cmd/chop-process` wires `internal/process` for financial extraction,
  ownership processing, and news projection. The workers are private to
  processing. The operator runs backfill through the ingest and process APIs.
  Financial extraction and operator filing commands share the submission
  workflow in `internal/edgar/filing/workflow`.
- `cmd/chop-web` starts `internal/web`, which configures and runs the HTTP
  server. The `site` package assembles its routes and owns the read-only
  analysis, news, and ownership stores.
- `cmd/chop` starts `internal/operator/cli`. The operator's private
  maintenance package provisions stores, checks dependencies, and coordinates
  EDGAR backfill and rebuild. The CLI renders diagnostic and daemon reports.
  `internal/ingest/forex` selects pairs, resolves date windows, and runs sync
  and reprocess, reporting each completed pair to the CLI.
- `internal/edgar/events` owns the shared JetStream contract and bindings.
  The rest of `internal/edgar` contains the shared SEC client, parsers,
  models, and stores. `internal/platform` contains infrastructure support.

The web directories are siblings under `internal/web`.

```text
internal/web/
├── webserver.go   HTTP lifecycle and startup checks
├── site/          Router, read-only stores, shared assets
├── handlers/      HTTP handlers grouped by feature
├── templates/     Shared shell, feature pages, and partials
├── components/    Chart and artifact viewers with their own assets
└── response/      HTML, JSON, and HTMX response helpers
```

The filing inspector and `chop artifacts serve` both open bundles through the
artifact viewer component. The dashboard reads filing summaries from SQLite,
and company history reads the issuer's annual filing payloads. The Charts page
loads the chart's own stylesheet and script. HTMX swaps the plot panel within
that page.

## EDGAR handoff

Atom and index discoveries deduplicate by accession in `polling.db`.
`polling/store` owns SQLite connections and writes each new accession and its
outbox message in one transaction. `polling` normalizes discoveries, publishes
pending messages, and queues retries. The store marks outbox rows published
after JetStream acknowledges them.
The existing discovery, selection, financial download, financial extraction,
and news consumers retain their subject filters and durable names.

Ingest finalizes the raw file before publishing a successful acquisition
outcome. Financial extraction consumes the existing downloaded event.
Ownership acquisition keeps the existing ownership discovery cursor and
publishes acquisition outcomes to a separate durable consumer. Processing
reads local raw files and records ownership download failures from the
outcome event.

Processing writes the financial and ownership views and builds news from
both selected and skipped events. It commits output before acknowledging
work. The existing failure ledger remains in `polling.db`, and ingest uses
a read-only ownership lookup to preserve the completed-filing check.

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
databases only.

- `chop-ingest` requires polling, ownership, and news.
- `chop-process` requires polling, analysis, ownership, and news.
- `chop-web` requires analysis, ownership, news, market, forex, and Register.

EDGAR setup, backfill, and rebuild take the maintenance lock exclusively.
Live services share that lock and hold a separate exclusive lock per role.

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

The web service opens its databases read-only.
Its filings, ownership, news, and status pages use the existing routes.
The viewer reads local files and generates disposable bundles. The news
download action forwards the accession over local TCP to ingest, which
publishes the on-demand selection event.

SEC submissions and index ZIPs are retained. Atom XML is transient. Yahoo
retains normalized CSV batches, ECB retains SDMX XML, and constituent
ingest retains validated snapshots.

See the [operator guide](index.md) for setup and startup commands.
