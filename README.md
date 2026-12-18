# Chopstick

Chopstick is a local SEC EDGAR ingestion, processing, and inspection
application. It keeps source acquisition, durable pipeline work, domain
transformation, and HTTP presentation in one repository with explicit package
boundaries.

The repository builds three independent services and an operator CLI:

- `chop-ingest` discovers and downloads SEC filings and handles live commands.
- `chop-process` consumes filing events and maintains the SQLite views.
- `chop-web` serves the SQLite views and filing artifacts over HTTP.
- `chop` is the operator and local-data command-line interface.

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

Set a contact address in `EDGAR_USER_AGENT` in `.env`. The example uses
`EDGAR_SET=us-gaap`. For a fresh checkout with the default data root,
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
./bin/chop-ingest
./bin/chop-process
./bin/chop-web
```

Ingest and processing use JetStream. The web service reads the provisioned
views while the other services, NATS, and the gateway are stopped.

Use another terminal for operator commands:

```bash
./bin/chop doctor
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
`CHOPSTICK_DATA_DIR`, which defaults to `./data`.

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
- `internal/operator` owns the operator CLI and maintenance workflows.
- `internal/web` owns HTTP configuration, handlers, templates, and assets.
- `internal/platform` owns technical support; its `outbound` package is the
  only production external HTTP-client factory.

Start with the [operator guide](docs/index.md) or
[remaining work](TODO.md). See the [architecture guide](docs/architecture.md),
[outbound gateway guide](docs/outbound-gateway.md), and
[ECB ingest guide](docs/ecb-ingest.md) for details.
