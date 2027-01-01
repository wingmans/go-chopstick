# Ownership review · 2026-12-28

All seven items are fixed. The [post-replay validation][validation]
covers the rebuilt database and both report interfaces.

## A. Architecture and CLI

Reviewed the [architecture](../../architecture.md), [CLI rules][rules],
ingest and history downloads, processing, replay, holder reports,
investor comparisons and the disclosure quality report.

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

- [x] Retain the verified Schedule
  class with its source accession during processing.

Processing [checks the parsed Schedule][class] and stores its class on
the [beneficial report][schema]. [Holder reports][holders] select the
evidence separately for each quarter. [Outstanding shares][shares] still
come from parsed 10-K/Q data. The original Schedule is needed for the
filing viewer and replay.

The [regression tests][class-tests] cover conflicting labels, mismatched
issuers and securities, and a replacement with multiple CUSIPs. In a
temporary 13G fixture, moving the raw cache and then adding a conflicting
Schedule after quarter end left the CLI output and web holder section
unchanged. Both showed 1.2340% for Class A and withheld the Class B row's
percentage.

### 4. Unify holder report preparation

- [x] Prepare split warnings, share changes and denominators once for
  both the CLI and the web.

The [CLI][cli] and [company handler][web] call the same [Register
method][splits]. Missing or empty calendars leave a warning. Read errors
also log the cause. Each case preserves holdings and exact counts and
withholds changes and estimates that need split history. Cancellation
propagates to the caller. [Terminal rendering][print] includes the same
warnings and keeps verbose filing links.

The [parity tests][parity] check missing, empty and broken calendars,
a split, a cancellation and a stale holding. The [share count tests][counts]
cover exact and estimated denominators. The [live comparison][validation]
checked Amazon and both Alphabet securities.

### 5. Move corporate action decisions out of the HTTP handler

- [x] Keep source reads and warnings in the [handler][event-source].
  Reconcile market and SEC evidence in [Register][events].

[ApplyActions][actions] still controls eligibility, arithmetic and review
precedence. [Action tests][event-tests] cover milestones, both merger
participants, multiple symbols and quarter boundaries. The [investor
page test][parity] verifies that a matching split adjusts the comparison
once, conflicting ratios withhold the change and a cancelled SEC event
leaves the market split intact. The [company and investor rules][corporate]
remain distinct.

### 6. Keep retry records consistent with acknowledged downloads

- [x] Resolve the earlier failure after durable publication and before
  acknowledging the delivery.

The [resume test][resume-test] reproduced the issue with local JetStream
and SQLite. A [test trigger][trigger] blocked only the update that marked
the retry resolved. Previously the next resume found an empty queue and
reported one failed historical download.

The [shared consumer][consumer] now acknowledges successful work after
the handler returns and any previous failure clears. If that update
fails, it requests redelivery and returns the error. A transfer to the
history queue still leaves the failure for the receiving worker.

The fixture verifies that the acquisition event is already published
when the update fails. Resuming uses the cached file. The three selected
filings produce three processing messages, and the retried Form 4
produces one holding of 42 shares.

### 7. Preserve failures when closing resources

- [x] Join cleanup errors with the original error in [resume][resume],
  [history downloads][history], [holders][cli] and [quality][quality],
  following the [worker startup pattern][startup].

The [CLI][shutdown] treats cancellation as a clean shutdown only when
all causes are cancellations. The [regression test][shutdown-test]
checks ordinary cancellation, a simulated close error joined to a
cancelled operation, and a close error returned after cancellation.
Both causes remain available to the caller when they occur together.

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

- [x] Make the [ownership guide](../../../docs/ownership-scope.md) the starting
  point for commands, report interpretation and coverage limitations.
- [x] Keep terminal examples in the [cheat sheet][terminals]. Replace
  duplicate steps in the [catch-up checklist](../../../sunday-29-12-todo.md)
  with links. Use the queue names shown by `chop status`.
- [x] Separate the historical selection measurements from current
  instructions. Correct the [backlog](../../../TODO.md#register-and-ownership)
  links and distinguish replay from acquiring older history.
- [x] Document the sources for holder percentages in the
  [portfolio guide](../../../docs/ownership-portfolios.md) and record the
  operator's [30:08 full replay baseline][baseline].

### After the next changes

- [x] Update the coverage and preview notes alongside the CLI tests.
- [x] Compare the same input set, report outputs, database size and
  timings against the baseline. Record [index coverage][validation]
  separately from the processed count.

[terminals]: ../../../docs/cheat-sheet.md#optional-ownership-history
[baseline]: ownership-plan.md#full-replay-baseline
[consumer]: ../../../internal/edgar/events/consumer.go#L174
[rules]: ../../cli-rules.md
[coverage]: ../../../internal/edgar/ownership/importer/coverage.go#L127
[coverage-tests]: ../../../internal/edgar/ownership/importer/coverage_test.go
[holders]: ../../../internal/edgar/ownership/store/holders.go#L65
[backfill]: ../../../cmd/chop/ownership.go#L50
[workflow]: ../../../internal/edgar/ownership/importer/workflow.go#L120
[operator]: ../../../internal/operator/ownership.go#L20
[shares]: ../../../internal/edgar/ownership/store/shares.go#L210
[class]: ../../../internal/edgar/ownership/store/shares.go#L285
[class-tests]: ../../../internal/edgar/ownership/store/holders_test.go#L147
[schema]: ../../../internal/edgar/ownership/store/sql/schema.sql#L179
[validation]: ownership-plan.md#post-replay-validation
[cli]: ../../../cmd/chop/holders.go#L20
[web]: ../../../internal/web/handlers/ownership/handlers.go#L107
[splits]: ../../../internal/register/ownership.go#L238
[print]: ../../../internal/operator/holders.go
[parity]: ../../../internal/web/site/ownership_integration_test.go#L317
[counts]: ../../../internal/edgar/ownership/store/shares_test.go
[event-source]: ../../../internal/web/handlers/ownership/actions.go
[events]: ../../../internal/register/investor_actions.go
[event-tests]: ../../../internal/register/investor_actions_test.go
[actions]: ../../../internal/edgar/ownership/store/actions.go
[corporate]: ../../../docs/ownership-corporate-actions.md
[startup]: ../../../internal/ingest/run.go#L46
[resume]: ../../../cmd/chop/workers.go#L37
[history]: ../../../internal/ingest/backfill.go#L112
[quality]: ../../../cmd/chop/quality.go#L21
[selection]: ../../../internal/ingest/edgar/selection.go#L81
[submission]: ../../../internal/ingest/edgar/submission.go
[resume-test]: ../../../internal/edgar/ownership/resume_test.go
[trigger]: ../../../internal/edgar/ownership/resume_test.go#L158
[shutdown]: ../../../cmd/chop/main.go#L110
[shutdown-test]: ../../../cmd/internal/startup/startup_test.go#L40
[processing]: ../../../internal/process/internal/edgar/ownership.go
[save]: ../../../internal/edgar/ownership/store/store.go#L179
[batch]: ownership-plan.md#replay-step-5b--bounded-batch-design
[investor]: ../../../internal/edgar/ownership/store/investor.go#L205
[evidence]: ../../../internal/edgar/ownership/store/quality.go#L150
