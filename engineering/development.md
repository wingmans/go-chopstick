# Development and recovery

Start with the [checkout instructions](../README.md#development) and the
[operator guide](../docs/index.md). Use `make serve-dev` for Air reloads and
[the pinned Templ executable](templ-vscode.md) for editor diagnostics.
Build, test and lint targets generate Templ and sqlc output. Check
generated diffs before committing. For error classification and wrapped
causes see [xerr](../internal/platform/xerr/readme.md).

## Preview a development reset

Run these previews from the repository root. Stop users of databases
before replacing them.

```sh
bash reset-dev.sh --noop
bash setup-dev.sh --noop
```

[Reset](../reset-dev.sh) with `--confirm` stops and resets local NATS,
removes the six application databases and sidecars, the stitched master
and import state, and the parsed, validation and temporary directories.
It keeps quarterly indexes, ZIPs, raw filings, Register and forex inputs,
constituent archives and sets, and Yahoo batches. JetStream has its own
`index.db` under `data/nats/`. Avoid a recursive database deletion.

[Development setup](../setup-dev.sh) without `--noop` builds the binaries,
starts local NATS, provisions storage, runs doctor, and replays Register,
S&P 500 prices, and forex. It uses `us-gaap` for the current UTC year,
allows ten minutes for backfill, then runs a targeted calendar replay
including four additional CIKs. It starts the workers in the background
and uses Ghostty on macOS for web. See `data/logs/setup-dev-*/` for logs.
Have the named sets available and the gateway running for network work.

## Manual replay from 2022

For a longer history use this sequence separately from the setup script.
After a reset, run `make setup` and ensure the `us-gaap` and `sp500` sets
are available. Each store can also be initialized independently with
`chop setup` and its target flag. The first three commands use local
retained inputs.

```sh
./bin/chop register reprocess
./bin/chop prices reprocess --set sp500
./bin/chop forex reprocess
```

EDGAR rebuild resets queued work and failure records and replays history
into existing databases. Use `chop setup` for any missing database. Keep
local NATS and the gateway running for missing inputs. Stop ingest and
process. Web can stay up. This example omits a separate 13F import.

```sh
./bin/chop rebuild edgar --confirm --set us-gaap --from-year 2022
```

Restart [the services][services-and-prerequisites]. Run `chop failures list`.
Offline replay cannot restore missing inputs. For example, one
S&P 500 cache held 502 of 503 symbols and lacked HUBB. A subsequent
`chop prices sync --set sp500 --max-symbols 0` can fill missing coverage
and update watermarks. Register sync can fetch a new full submissions ZIP.

## Calendar filters and nested pages

The bundled HTMX client can send `HX-Target: section#calendar-results`.
A check for only the bare ID once let a full page replace the results,
duplicating the header, sidebar, and form on every filter. The
[handler](../internal/web/handlers/register/calendar.go) accepts either
header. The [form](../internal/web/templates/pages/register/calendar.templ)
uses `hx-target` for the destination and `hx-select` to extract just
`#calendar-results` even if a full page comes back.

For a regression check, submit two filters and verify that there is
one results section, one form, and the same sidebar DOM node after each
swap. Exercise both header formats and a missing header. A plain GET
should still return a complete page for shared URLs.

## Quarterly regression checks

The ordinary suite uses [two small submissions][quarterly-samples] to
distinguish consolidated assets from a segment or a prior year. It also
keeps the single full 10-Q in `golden/formtypes/`.

For the five-company check, use a dedicated directory containing the
24 [pinned submissions][quarterly-manifest] as `<accession>.txt`.
From the repository root, run this offline check with an absolute path.

```bash
CHOP_10Q_DOWNLOAD=0 CHOP_10Q_CORPUS="$PWD/golden/10q-2026" \
  go test -mod=readonly -count=1 -run '^TestGolden10Q2026ParsedCorpus$' \
  ./internal/edgar/filing/normalize
```

The test rejects missing or extra submissions, changed SHA-256 checksums
and mismatched filing details, assets or expected concepts.

To download missing files and run the check, start the
[gateway](../docs/outbound-gateway.md) and export `CHOP_SEC_USER_AGENT`
with contact information. Supply gateway credentials through the
`CHOP_OUTBOUND_GATEWAY_USER` and `CHOP_OUTBOUND_GATEWAY_PASS` environment
variables when required. The script reads exported settings only.
`CHOP_OUTBOUND_GATEWAY_URL` overrides the default local gateway.

```bash
bash scripts/fetch-10q-corpus.sh
```

The [script](../scripts/fetch-10q-corpus.sh) sets `CHOP_10Q_DOWNLOAD=1`
for this run. It uses the ignored `golden/10q-2026/` cache unless
`CHOP_10Q_CORPUS` names another directory. It leaves existing files in
place, including any with a checksum mismatch. Inspect those files before
replacing them.

[quarterly-samples]: ../internal/edgar/filing/normalize/testdata/
[quarterly-manifest]: ../golden/golden-10-Q-2026-results.json

## Browser smoke check

The [browser check](../scripts/browser-debug-check.mjs) uses Node 22+,
headless Chrome, and a running site at `http://127.0.0.1:8083`. Set
`CHROME_BIN` outside the default macOS installation. It assumes a 2026
filing with a ticker, AAPL prices, and specific dashboard selectors and
stylesheets. It checks Filings, News and Charts. Treat failures involving
changed markup or fixture data as needing investigation.

## Documentation PDF

`make docs-pdf` assembles the maintained chapters into
`edgar-project-guide.pdf`. The [script](../scripts/docs-pdf.sh) uses
Homebrew to install missing Pandoc or BasicTeX dependencies. Use `OUTPUT`
for another destination.

## Local services

Follow the [checkout instructions](../README.md#development) to install
tools and the pilot set before provisioning local dependencies.

```bash
make setup
```

Start each service in its own terminal:

```bash
./bin/chop ingest run
./bin/chop process run
./bin/chop-web
```

When upgrading, run `make build` and update launch scripts. Replace
`chop-ingest` and `chop-process` with the worker commands above. Replace
the old `constituents` executable with `chop constituents` and include
the operation, for example `chop constituents sync`. Existing worker log
and lock filenames stay the same.

Use `chop status` to query a running ingest worker. Use `chop ingest status`
to inspect local coverage while the worker is stopped.

For web development, install Air and run `make serve-dev` in place of
`./bin/chop-web`. Air regenerates Templ output and restarts the site when
Go, template, or asset files change. Open `http://127.0.0.1:8083/` with the
default web settings.

Use `make nats-status`, `make nats-stop`, and `make nats-reset` to inspect or
manage the project-local development instance. Reset requires NATS to be
stopped.

`make setup` starts local NATS, runs `./bin/chop setup` to create all
application databases and JetStream resources, and tries to start the
outbound gateway. Repeat setup after a local reset. With externally managed
NATS, run `./bin/chop setup` against the configured server.

## Chart development

The reusable control in `internal/web/components/chart` accepts ordered OHLCV
bars, daily prices, daily rates, or a pair of aligned series for comparison. It
renders the time-range picker from the ranges and URLs supplied by the host
page. Each `<price-chart>` element initializes when added to the page and
cleans up when removed.

Set `--price-chart-primary`, `--price-chart-reference`, or
`--price-chart-height` on an ancestor in the host stylesheet to theme the
chart. The artifact viewer has its own stylesheet and uses
`--viewer-text`, `--viewer-surface`, and `--viewer-accent` for theming.

Run the chart interaction test with Chrome or Chromium installed locally:

```bash
CHOP_CHART_BROWSER=1 go test ./internal/web/components/chart -run TestChartInBrowser
```

## Make targets

Make targets cover source-code lifecycle operations and the local NATS and
outbound-gateway infrastructure. Application administration and data
workflows belong to the executables rather than Make.

## Custom data roots

For a custom root, export `CHOP_DATA_DIR` before using Make or development
scripts. Those scripts read the shell environment and default to `data/`.
Check the target directory with `bash reset-dev.sh --noop` before a reset.

## Development lifecycle

The gateway source checkout defaults to:

```text
../go-proxy-app/throttling
```

Override `CHOP_GATEWAY_DIR` when the checkout is elsewhere. Manage it with:

```bash
make gateway-start
make gateway-status
make gateway-stop
make gateway-reset
```

`make gateway-reset` replaces the local credentials and rebuilds the proxy.
No gateway username or password needs to be configured manually.

`make gateway-stop` leaves the container in place. `make gateway-start`
reuses it when the policy and image tag match. A new container can use an
existing local image.

## Gateway clients

Production callers supply gateway-backed clients to provider packages.
Tests can supply a local fixture client. SEC download code no longer
creates a client when the caller omits one.

## Verification

The `go-proxy-app` test policy uses `example.com`; automated rate-limit tests
do not generate a burst against SEC. Before running a real workflow, use
`make gateway-status` to confirm that the gateway container is healthy.

[services-and-prerequisites]: ../docs/index.md#services-and-prerequisites
