# Ownership catch-up

The June and September 2026 catch-up is complete. For another run use
the [terminal commands](docs/cheat-sheet.md#optional-ownership-history)
and [verification steps](docs/ownership-scope.md#first-acquisition-checks).
For files already on disk, use [offline replay][replay].

## Completed work

- [x] 12c and 12d — Download and process the [selected history][run].
- [x] Review holder reports, history downloads and corporate actions.
      Track fixes in the [ownership review][ownership-review].
- [x] Consolidate the operating instructions and update the plan links.
- [x] Record the sent [Duquesne inquiry][duquesne-review].

## After processing

- [x] 13a — Verify Pershing, Berkshire and Duquesne against their filings.
- [x] 13b — Compare [June and September coverage][ownership-13b-post]
      with the [offline baseline][ownership-13b].
- [x] 14a.1 — Recheck suspected 1,000× value errors and amendments.
      See the [valuation audit][ownership-14a1].
- [x] 14c — Verify both cached [Handelsbanken filings][handelsbanken]
      without creating positions or inferring exits.

[handelsbanken]: engineering/audits/ownership/ownership-plan.md#handelsbanken-parsing-errors
[replay]: docs/ownership-scope.md#replay-cached-filings
[run]: engineering/audits/ownership/ownership-plan.md#steps-12c-and-12d--download-and-processing-2026-12-27

[duquesne-review]: engineering/audits/ownership/duquesne-13f/README.md
[ownership-13b-post]: engineering/audits/ownership/ownership-13b-post.csv
[ownership-13b]: engineering/audits/ownership/ownership-13b.csv
[ownership-14a1]: engineering/audits/ownership/ownership-14a1.csv

[ownership-review]: engineering/audits/ownership/ownership-review.md
