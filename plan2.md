# Phase 1 · Ingest visibility and manual control

## Summary

Add a read-only `chop ingest status` command that answers two daily questions:
Are Yahoo prices current, and how many filings in my current EDGAR scope
still need downloading? The overview works with `chopd`, NATS, and the outbound
gateway stopped. Existing commands remain the entry points for detailed
inspection and manual runs.

## Implementation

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

## Verification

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

## Roadmap

Defer browser viewers and new ingest filters. Phase 2 will refine processing
for forms, prices, FX, and rates through the same CLI, with sensible defaults,
explicit overrides, and visible stage status. Portfolios, simulations, and
backtesting follow once processing is reliable.
