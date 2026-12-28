# Ownership catch-up

The June and September 2026 catch-up is complete. For another run use
the [terminal commands](cheat-sheet.md#optional-ownership-history)
and [verification steps](docs/ownership-scope.md#first-acquisition-checks).
For files already on disk, use [offline replay][replay].

## Completed work

- [x] 12c and 12d — Download and process the [selected history][run].
- [x] Review holder reports, history downloads and corporate actions.
      Track fixes in the [ownership review](ownership-review.md).
- [x] Consolidate the operating instructions and update the plan links.
- [x] Record the sent [Duquesne inquiry](docs/duquesne-13f/README.md).

## After processing

- [x] 13a — Verify Pershing, Berkshire and Duquesne against their filings.
- [x] 13b — Compare [June and September coverage](docs/ownership-13b-post.csv)
      with the [offline baseline](docs/ownership-13b.csv).
- [x] 14a.1 — Recheck suspected 1,000× value errors and amendments.
      See the [valuation audit](docs/ownership-14a1.csv).
- [x] 14c — Verify both cached [Handelsbanken filings][handelsbanken]
      without creating positions or inferring exits.

[handelsbanken]: ownership-plan.md#handelsbanken-parsing-errors
[replay]: docs/ownership-scope.md#replay-cached-filings
[run]: ownership-plan.md#steps-12c-and-12d--download-and-processing-2026-12-27
