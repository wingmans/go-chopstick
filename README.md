# Chopstick

See the [daily cheat sheet](docs/cheat-sheet.md) for imports, workers and
the viewer.

Chopstick is a local SEC EDGAR ingestion, processing, and inspection
application. It keeps source acquisition, durable pipeline work, domain
transformation, and HTTP presentation in one repository with explicit package
boundaries.

The repository builds two executables, `chop` and `chop-web`. The CLI
runs operator commands and starts either worker as a foreground process.

- `chop ingest run` discovers and downloads filings and handles live commands.
- `chop process run` builds financial and ownership views from retained files.
- `chop-web` serves local views and filing artifacts over HTTP.

`chop forex` handles ECB exchange rates, and `chop prices` handles Yahoo
prices and corporate actions. Run [`chop constituents list`][constituents]
to see supported indexes and operations. `chop register` manages SEC
profiles and the corporate calendar.

[constituents]: docs/register.md#browse-stock-indexes

## Development

Install the pinned development tools and create the local environment file:

```bash
make deps
```

Set a contact address in `CHOP_SEC_USER_AGENT` in `.env`. The example uses
`CHOP_EDGAR_SET=us-gaap`. For a fresh checkout with the default data root,
install the pilot set before startup. Preserve any existing set file.

```bash
mkdir -p data/sets
cp -n golden/us-gaap.json data/sets/us-gaap.json
```

Provision the local dependencies:

```bash
make setup
```

`make setup` starts NATS and initializes the application databases and
JetStream resources. It also tries to start the outbound gateway.
Start these foreground services in separate terminals:

```bash
./bin/chop ingest run
./bin/chop process run
./bin/chop-web
```

Ingest can queue work while processing is stopped. Processing can drain
that queue with ingest, the gateway and the viewer stopped. Both workers
need local JetStream. The viewer can browse provisioned data with both
workers, NATS and the gateway stopped. A new download from News needs ingest.

Use another terminal for operator commands:

```bash
./bin/chop doctor check
./bin/chop status
./bin/chop failures list
```

Common source-code checks are:

```bash
make generate
make test
make lint
make build
```

All runtime databases, retained inputs, caches, and generated data live below
`CHOP_DATA_DIR`, which defaults to `./data`.

## Architecture

The main ownership rules are:

- `cmd` contains the executable entry points. Each application has a home
  under `internal`, with implementation packages nested under its own
  `internal` directory where Go should restrict imports to that application.
- `internal/ingest` owns source adapters, discovery, and acquisition.
- `internal/process` owns the financial and ownership workers.
- `internal/edgar` owns shared filing models, parsing, and JetStream events.
- `internal/edgar/filing/workflow` runs filing processing and persistence.
- `internal/ingest/forex` owns exchange-rate sync, replay, and storage.
- `internal/ingest/prices` owns prices and corporate actions.
- `internal/ingest/membership` builds index membership snapshots.
- `internal/constituents` owns the shared constituent model.
- `internal/register` stores profiles, securities, index membership,
  and calendar evidence.
- `internal/operator` owns operator workflows and maintenance.
- `internal/web` owns HTTP configuration, handlers, templates, and assets.
- `internal/platform` owns technical support; its `outbound` package is the
  only production external HTTP-client factory.

Start with the [operator guide](docs/index.md),
[engineering guidance](engineering/README.md), [roadmap](roadmap/README.md)
or [remaining work](TODO.md).
See the [architecture guide](engineering/architecture.md),
[outbound gateway guide](docs/outbound-gateway.md), and
[ECB ingest guide](docs/ecb-ingest.md) for details.
