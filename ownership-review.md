# Ownership review · 2026-12-28

Items 1 and 2 are fixed. Resolve item 3 before moving the raw cache.

## A. Architecture and CLI

Reviewed the [architecture](docs/architecture.md), [CLI rules][rules],
ingest and history downloads, processing, replay, holder reports,
investor comparisons and the disclosure quality report. Unchecked items
are proposed changes.

### 1. Verify the period behind the holder coverage warning

- [x] Keep the partial warning when the available index cannot
  establish coverage through the following quarter.

Previously a requested end year could extend recorded coverage past the
last local publication. [Direct backfill][coverage] now checks the
master against cached quarterly archives before [holder reports][holders]
can use the new interval to clear the warning.

The [regression tests][coverage-tests] cover truncation, an omitted
publication, a missing first day, an absent archive, an early cutoff
and a complete window. Only the complete case cleared the warning.
A separate read-only check matched 573,082 local index rows starting
June 30, 2026. The last filing was dated December 23 and the SEC cutoff
was December 26. This check did not assess processing completeness.

### 2. Make the direct backfill preview independent of the gateway

- [x] Skip client construction for `--noop` and print the
  backfill summary to the operator's output writer.

[`ownershipBackfillCLI.Run`][backfill] now skips the gateway for the
[local preview][workflow]. [`runOwnership`][operator] writes counts
directly to stdout. With an invalid gateway URL, both default logging
and `--log error` returned the same one-row preview, empty stderr and
no database. The download path still rejected the invalid gateway.

### 3. Keep dated class evidence available after moving the cache

- [ ] **High before moving raw files.** Retain the verified Schedule
  class with its source accession during processing.

[`AddOutstanding` and `scheduleClass`][shares] reopen and parse the
original Schedule 13D/G to verify its class. A missing raw path can
remove a previously supported percentage even when the ownership and
financial records are unchanged. The shared security title can change
with later filings. It cannot substitute for dated evidence.

Reuse the existing Schedule parser and [beneficial report rows][schema].
Preserve the issuer, CUSIP and single-security checks. Keep ambiguous
classes unavailable. Financial facts still come from parsed 10-K/Q data.

**Verify** with a temporary cache. Compare both reports before and after
moving the raw Schedule, then add a later conflicting label. Earlier
class decisions and percentages should remain reproducible.

### 4. Unify holder report preparation

- [ ] **Medium.** Give the CLI and web one policy for missing or failed
  split lookups. Move terminal formatting into `internal/operator`.

The [CLI][cli] and [web handler][web] both load holders, fetch splits
and add outstanding shares. A Register error aborts the CLI report.
The web shows holdings with a warning. A missing Register file already
has [separate handling][splits]. The CLI also owns the table renderer
and imports a web component for filing links.

Reuse the existing report and calendar types. Keep startup and flags in
`cmd/chop`. Share the report preparation in a package both callers can
use without importing each other. Preserve valid shares on an unavailable
calendar, withhold changes and estimates, and propagate cancellation.

**Verify** matching rows, flags and percentages for an empty calendar,
missing file, read error, split and stale holding. Retain verbose links.

### 5. Move corporate action decisions out of the HTTP handler

- [ ] **Medium.** Keep source reads and HTTP warnings in the handler.
  Move event interpretation into a directly testable report function.

[`addEvent`][events] decides which milestones block comparisons, matches
split terms and identifies affected participants. [`ApplyActions`][actions]
handles eligibility, arithmetic and review precedence. Keep those
existing calculations. Avoid introducing a dependency from the ownership
store back to Register, which already imports that store.

**Verify** with the current action fixtures plus conflicting ratios,
cancelled events and merger participants. A matched split must apply
once. Keep the distinct [company and investor rules][corporate].

### 6. Keep retry records consistent with acknowledged downloads

- [ ] **Medium.** Test the failure window between a successful retry
  and clearing the previous download error.

The [download handler][submission] acknowledges the message before the
[shared consumer][consumer] resolves the previous failure. If resolution
fails after that acknowledgement, [resume][history] can report an
unresolved download after the queue drains. The source review identified
this risk. I did not reproduce it in a running worker.

**Verify** by seeding a failed historical accession, retrying it and
interrupting failure resolution. Require recovery without another
upstream download or duplicate holdings. If reproduced, clear the
failure after durable publication and before acknowledgement. Preserve
the existing rule that transferring queued work keeps its failures.

### 7. Preserve failures when closing resources

- [ ] **Lower priority.** Follow the [worker startup pattern][startup]
  for close errors in [resume][resume], [history downloads][history],
  [holders][cli] and [quality][quality]. Current deferred calls discard
  those errors. Preserve the original failure as well as cleanup errors.

**Verify** cancellation and a failing close together. A failed cleanup
must remain observable without hiding the original cause.

### Boundaries worth keeping

- [Selection][selection] routes automatic batch history separately.
  [Submission][submission] reuses the downloader and publishes the
  retained filing before acknowledging the selection. The [resume
  test][resume-test] covers interruption and the scheduled download path.
- [Processing][processing] consumes local files and retries failed
  outcomes. [Save][save] commits the filing and portfolio refresh in one
  transaction. Keep this guarantee in the [batch design][batch].
- [Investor][investor] and [holder][holders] reads use stored valuation
  decisions. [Quality evidence][evidence] can expand peer details without
  changing the decision. Keep validation out of report requests.

## B. Documentation cleanup

- [x] Make the [ownership guide](docs/ownership-scope.md) the starting
  point for commands, report interpretation and coverage limitations.
- [x] Keep terminal examples in the [cheat sheet][terminals]. Replace
  duplicate steps in the [catch-up checklist](sunday-29-12-todo.md)
  with links. Use the queue names shown by `chop status`.
- [x] Separate the historical selection measurements from current
  instructions. Correct the [backlog](TODO.md#register-and-ownership)
  links and distinguish replay from acquiring older history.
- [x] Document the remaining Schedule dependency in the
  [portfolio guide](docs/ownership-portfolios.md) and record the
  operator's [30:08 full replay baseline][baseline].

### After the next changes

- [x] Update the coverage and preview notes alongside the CLI tests.
- [ ] Before accepting a replay speedup, compare the same input set,
  report outputs, database size and timings against the baseline.
  Check index coverage separately from the processed count.

[terminals]: cheat-sheet.md#optional-ownership-history
[baseline]: ownership-plan.md#full-replay-baseline
[consumer]: internal/edgar/events/consumer.go#L177
[rules]: docs/cli-rules.md
[coverage]: internal/edgar/ownership/importer/coverage.go#L127
[coverage-tests]: internal/edgar/ownership/importer/coverage_test.go
[holders]: internal/edgar/ownership/store/holders.go#L63
[backfill]: cmd/chop/run.go#L276
[workflow]: internal/edgar/ownership/importer/workflow.go#L120
[operator]: internal/operator/ownership.go#L20
[shares]: internal/edgar/ownership/store/shares.go#L210
[schema]: internal/edgar/ownership/store/sql/schema.sql#L179
[cli]: cmd/chop/holders.go#L24
[web]: internal/web/handlers/ownership/handlers.go#L168
[splits]: internal/register/ownership.go#L234
[events]: internal/web/handlers/ownership/actions.go
[actions]: internal/edgar/ownership/store/actions.go
[corporate]: docs/ownership-corporate-actions.md
[startup]: cmd/chop/worker_startup.go#L41
[resume]: cmd/chop/workers.go#L36
[history]: internal/ingest/backfill.go#L111
[quality]: cmd/chop/quality.go#L20
[selection]: internal/ingest/edgar/selection.go#L81
[submission]: internal/ingest/edgar/submission.go
[resume-test]: cmd/chop/ownership_resume_test.go
[processing]: internal/process/internal/edgar/ownership.go
[save]: internal/edgar/ownership/store/store.go#L179
[batch]: ownership-plan.md#replay-step-5b--bounded-batch-design
[investor]: internal/edgar/ownership/store/investor.go#L205
[evidence]: internal/edgar/ownership/store/quality.go#L150
