# Chopstick ingest plan

## Proposed EDGAR ingest workflow

Make EDGAR ingest usable from `chop` with `chopd` and NATS stopped. Atom can
run in a terminal until interrupted. Index refresh, index import, and filing
downloads each run to completion and exit. Form processing and website
integration follow once this workflow is reliable.

### 1. Use one local feed

Use a versioned SQLite feed with one record per SEC accession. Atom and index
imports both write to it. Keep source provenance and let index records fill
missing archive metadata. Keep both sources independent of the constituent
set. Apply set, filing year, and form-type filters when selecting downloads.

`chop setup` creates the schema with NATS stopped. Commands that need the
feed stop with its path and the setup command if the database is missing.
For an incompatible schema, report the found and expected versions. Use
sqlc for feed queries. Develop and verify against a separate data directory.
The existing `feed.db` uses JetStream sequence numbers. Review the old feed
and pending Atom discoveries before switching paths. Any reset requires
explicit approval.

### 2. Run Atom and index acquisition

- `chop ingest atom` fetches immediately and then polls at the configured
  interval. It commits each successful response to the feed and reports how
  many filings were new or already known. Gateway failures are visible in
  the terminal. Ctrl-C stops the loop.
- `chop index refresh --latest` downloads the current index and retains it
  in the existing cache. It continues to produce the local master index.
- `chop index import --latest` reads the cached quarter and writes to the
  same feed synchronously. Keep the existing year and file selectors and
  dry run. Import in batches so rerunning after interruption reuses the
  committed rows. Report examined, added, and already known filings.
- `chop index status` reports the local index inventory and completed imports.

### 3. Download a filtered batch

`chop filings --download-only` uses the feed and the existing SEC downloader.
It accepts `--set`, `--year`, and repeatable `--form-type`. Reuse the cache and
gateway behavior. Show the resolved filters and report matching, cached,
downloaded, and failed filings. Keep per-filing detail under `--verbose` and
return a nonzero exit code when a batch has failures. `--noop` previews the
same selection without downloads.

Use `chop ingest status` to inspect the same filing scope against the raw
cache. Show discovered, downloaded, and missing filings, with the latest
filing date in scope. Keep the current Yahoo price report. The raw cache is
the source of truth for whether a submission has been downloaded.

### Operator workflow

Run setup once. Leave Atom running in one terminal and run finite work in
another terminal.

```bash
./bin/chop setup
./bin/chop ingest atom
```

```bash
./bin/chop index refresh --latest
./bin/chop index import --latest
./bin/chop filings --download-only --set sp500 --year 2026 --form-type S-1
```

Bash or cron can run the finite commands when needed.

### Acceptance before processing or website work

- Run setup, both discovery sources, and a small filtered download with
  `chopd` and NATS stopped. An Atom-only record is available for download
  immediately.
- Import the same index twice and overlap it with an Atom poll. Each
  accession appears once, with consistent filing identity and archive path.
- Compare the download preview, actual selection, and ingest status using
  the same filters. The missing count drops after a successful download.
- Interrupt an import and a download, then rerun each. Completed work is
  reused and partial downloads are excluded from coverage. Verify that a
  gateway failure is reported and a missing feed points to setup.
- Run the Go suite and lint. Review the old feed before retiring the daemon
  path. Move the existing viewers into the website in a separate step.

Implementation starts after approval.

## Previous phase · Ingest visibility and manual control

### Summary

Add a read-only `chop ingest status` command that answers two daily questions:
Are Yahoo prices current, and how many filings in my current EDGAR scope
still need downloading? The overview works with `chopd`, NATS, and the outbound
gateway stopped. Existing commands remain the entry points for detailed
inspection and manual runs.

### Implementation

- **Price freshness.** Use the existing Yahoo manifest and New York cutoff
  to determine the reporting scope and target date. Move a weekend reporting
  target back to Friday. Show the latest stored price date and counts of
  symbols current, behind, and without observations. Report possible gaps
  across the latest 10 weekdays through the target, counting dates from each
  symbol’s first stored observation onward. Label these as estimates because
  holidays and security-specific closures can look like gaps. Keep sync
  validation, watermarks, and repair behavior unchanged.
- **EDGAR coverage.** Use the current quarter, configured constituent set, and
  existing automatic financial and ownership form rules. Show local index
  freshness, the latest filing date represented, and counts of unique indexed
  filings, raw files present, and raw files missing. Reuse the existing index
  reader, selection rules, and raw-file path logic. Label this as local-index
  coverage. Live Atom activity and queue state remain available through the
  existing daemon commands.
- **Status output.** Keep the terminal overview compact and show its date and
  scope. Use local, read-only access. If an input is missing or unreadable,
  show the available section, identify the unavailable input, and return a
  nonzero exit code. Report stale data and suspected gaps as findings in a
  successfully generated report.
- **Yahoo logging and scheduling.** Move routine per-ticker fetch, store, and
  recovery messages to debug. Keep warnings, errors, and the end-of-run
  summary visible. Preserve current exit behavior and document that a
  successful sync can still leave ticker failures or pending work. Keep
  scheduling in Bash or cron and retain current `chopd` responsibilities.

### Verification

- Run the overview with the daemon, NATS, and gateway unavailable. Verify
  both sections from local fixtures and check that the command creates no
  data files or jobs.
- Cover weekend and cutoff boundaries, a symbol with no history, a possible
  weekday gap, and a missing market database. Verify that incomplete coverage
  remains distinct from an unavailable report.
- Cover EDGAR quarter boundaries, out-of-scope and duplicate filings,
  present and missing raw files, and a missing or stale index. Confirm that a
  stale source stays visible even when the download count is zero.
- Verify that a normal Yahoo run retains its summary and that debug logging
  exposes the per-ticker details. Run the existing Go tests.

### Roadmap

Defer browser viewers and new ingest filters. Phase 2 will refine processing
for forms, prices, FX, and rates through the same CLI, with sensible defaults,
explicit overrides, and visible stage status. Portfolios, simulations, and
backtesting follow once processing is reliable.
