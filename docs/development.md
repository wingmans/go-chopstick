# Development and recovery

Start with the [checkout instructions](../README.md#development) and the
[operator guide](index.md). Use `make serve-dev` for Air reloads and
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

A destructive EDGAR rebuild recreates analysis and resets EDGAR work.
It can contact SEC for missing files. Keep local NATS and the gateway
running. Stop ingest and process, and stop web until the log reports
`starting backfill`. This example omits a separate 13F import.

```sh
./bin/chop rebuild edgar --confirm --set us-gaap --from-year 2022
```

Restart [the services](index.md#development). Run `chop failures list`.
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

## Browser smoke check

The [browser check](../zDocs/browser-debug-check.mjs) uses Node 22+,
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
