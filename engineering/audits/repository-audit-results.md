# Repository audit · 2026-12-28

## Sprint 4 · 2026-12-28

At aaeaf52 the strict suite passed in all 53 tested packages, including
the new transport tests. Lint still exits nonzero. Comparing file names
and diagnostics across all four sprints found 25 unchanged baseline
issues and no new ones. The other ten baseline issues were fixed in
Sprint 1. The scoped portion of ENG-01 is complete. The remaining
categories and all findings outside the 32 requested IDs are deferred
from this work. The original policy questions below remain open.

Additional local checks at aaeaf52 passed. With two eligible symbols
and a cap of one, a temporary F21 fixture fetched one in a batch and
both in a sync. Kong parsed the exact P1 example with both sets.
Both binaries rejected an invalid environment log level, and an
explicit operator level overrode it. No live provider checks ran.

| ID | Status | Commit | Verification |
| --- | --- | --- | --- |
| F25 | Resolved | [ac432fc](https://github.com/wingmans/go-chopstick/commit/ac432fc) | TestCanceledRebuildPreservesFilesAndStream preserved a sentinel, analysis DB and retained message. A temporary overlay canceled after removing parsed and confirmed the remaining paths survived. |
| F27 | Resolved | [f610336](https://github.com/wingmans/go-chopstick/commit/f610336) | TestCanceledConsumerLeavesMixedBacklogForNextRun initially handled two valid events and left nothing. The next consumer now receives all four unstarted messages. Selection and ownership drains passed. |
| F9 | Resolved | [2ae81c2](https://github.com/wingmans/go-chopstick/commit/2ae81c2) | TestArtifactShutdownDrainsOrClosesHeldRequest confirms a short request finishes and a blocked socket closes with a reported five-second timeout. |
| F10 | Resolved | [aaeaf52](https://github.com/wingmans/go-chopstick/commit/aaeaf52) | Both loopback cancellation tests in internal/platform/transport failed before the fix. Both returned context.Canceled within one second across 20 runs after it. |

## Sprint 3 · 2026-12-28

Each probe below failed before its corresponding fix and passed after.
At a324020 the strict suite passed in all 52 tested packages. Lint
reported the same 25 remaining findings against the baseline of 35.
Concurrent edits to cleanup-plan.md and engineering/design-goals.md
were outside this work.

| ID | Status | Commit | Verification |
| --- | --- | --- | --- |
| EDGAR-01 | Resolved | [997a975](https://github.com/wingmans/go-chopstick/commit/997a975) | Probe A failed for 10-K and historical Form 4. TestSelectionRedeliversAfterRejectedPublish now observes a failed drain and exactly one correctly routed selection with the original ID after capacity returns. |
| EDGAR-02 | Resolved | [dd921ea](https://github.com/wingmans/go-chopstick/commit/dd921ea) | Probe B reused 20250131 and lost the dividend file. TestFailedReplacementCannotReusePriorProjection reads 20250201 in both SQLite views and JSON after retry, including forced replacement. Store rollback and warm reuse passed. |
| EDGAR-03 | Resolved | [a324020](https://github.com/wingmans/go-chopstick/commit/a324020) | Probe C processed B, reused it locally and recorded no worker failure. TestIndexedFilingRejectsWrongCachedAccession and TestExtractionRecordsWrongAccessionAsFailure now reject B and verify recovery or failure reporting. |
| TEST-01 | Resolved | [a324020](https://github.com/wingmans/go-chopstick/commit/a324020) | TestFilingWorkflowDownloadsFiltersAndReuses checks the selected key and FY2024 revenue 42 USD after first parse, warm reuse and forced processing, with one request. Canonical filer and arbitrary explicit filename checks passed. |

## Sprint 2 · 2026-12-28

At c88ee13 the strict suite passed in all 52 tested packages. Lint
reported the same 25 outstanding findings as Sprint 1, down from 35.
[c88ee13](https://github.com/wingmans/go-chopstick/commit/c88ee13)
includes the final formatting and lint adjustments. The verification
commands and scope limits below apply to all sprints.

| ID | Status | Commit | Verification |
| --- | --- | --- | --- |
| N2 | Resolved | [ed9c822](https://github.com/wingmans/go-chopstick/commit/ed9c822) | TestDownloadLookupFailuresNeverQueue covers plain and HTMX 404, closed store 500 and absent requester 503. |
| EDGAR-04 | Resolved | [11f9aa0](https://github.com/wingmans/go-chopstick/commit/11f9aa0) | Build reports one raw download before and after projection and zero without the source. |
| EDGAR-05 | Resolved | [bb65eab](https://github.com/wingmans/go-chopstick/commit/bb65eab) | Build requests empty and absent files. Directory and invalid parent yield source_error. |
| F3 | Resolved | [04c98f2](https://github.com/wingmans/go-chopstick/commit/04c98f2) | TestOperatorErrorSurvivesLogFiltering checks exit 1, empty stdout and one diagnostic at off, critical and info. |
| F15 | Resolved | [7165ba9](https://github.com/wingmans/go-chopstick/commit/7165ba9) | Resume default five, zero and negative before gateway, plus TestOwnershipResume. |
| F19 | Resolved | [bd764c0](https://github.com/wingmans/go-chopstick/commit/bd764c0) | TestFailureLimitBeforeDial checks omitted, 0, 1, 500 and 501. |
| F20 | Resolved | [5cc0373](https://github.com/wingmans/go-chopstick/commit/5cc0373) | TestIndexSelectionBeforeDial and a valid typed request over loopback passed. |
| F22 | Resolved | [109925b](https://github.com/wingmans/go-chopstick/commit/109925b) | Bad codes fail before gateway. Case normalization and override test passed. |
| F23 | Resolved | [fa759cc](https://github.com/wingmans/go-chopstick/commit/fa759cc) | TestIndexAndFilingPreviewsSkipGateway checks offline success and real gateway validation. |
| F32 | Resolved | [1a98ee4](https://github.com/wingmans/go-chopstick/commit/1a98ee4) | TestLogLevel checks bad environment and explicit and verbose precedence. |
| F2 | Resolved | [39aa36a](https://github.com/wingmans/go-chopstick/commit/39aa36a) | Web exit test covers wrapped and plain cancellation and independent close failure. Operator regression passed. |
| F24 | Resolved | [b4dedd3](https://github.com/wingmans/go-chopstick/commit/b4dedd3) | TestPreflightPreservesCauses and TestExecuteSyncReturnsErrorForTickerFailure check wrapped causes and both timeout identities. |
| F36 | Resolved | [56dfd42](https://github.com/wingmans/go-chopstick/commit/56dfd42) | Temporary Go overlay on TestBackfillAndRebuildReuseRetainedSubmission injected acquisition and bus close failures after success and failed discovery. ClassifyError preserved both plus the stage deadline. |
| TEST-02 | Resolved | [dd24341](https://github.com/wingmans/go-chopstick/commit/dd24341) | Isolated parser case failed with reused before the fix. All eight cases failed with validation disabled via overlay and passed normally. Warm reuse passed. |

## Sprint 1 · 2026-12-28

These updates supersede the original statuses only for the listed IDs.
All sprints use temporary local fixtures and leave roadmap and zDocs
changes alone. No live imports, rebuilds or end-to-end script runs.

At 9a56541 the strict UI suite passed in all 52 tested packages.
Each sprint uses CHOPSTICK_UI_WARNINGS_AS_ERRORS=true with
`go test -mod=readonly -count=1 ./...` and
`golangci-lint run --timeout=4m ./...`. Lint still fails with 25 of the
35 baseline findings. No new diagnostics remain.

| ID | Status | Commit | Verification |
| --- | --- | --- | --- |
| ENG-01 | Partial | [b775477](https://github.com/wingmans/go-chopstick/commit/b775477) | Register, membership, ownership and HTTP tests passed. Four unused, two order, three spacing and one length issue removed. Other categories excluded. |
| ENG-02 | Resolved | [b17047f](https://github.com/wingmans/go-chopstick/commit/b17047f) | Strict TestUISources passed. Both template branches use 24px, including the spacer via space-6. |
| DOC-03 | Resolved | [96d30f4](https://github.com/wingmans/go-chopstick/commit/96d30f4) | Compared make help with make -n lint. |
| F33 | Resolved | [f8ede98](https://github.com/wingmans/go-chopstick/commit/f8ede98), [9a56541](https://github.com/wingmans/go-chopstick/commit/9a56541) | Scanned 238 tags, sampled both help outputs and ran Kong tests. |
| F21 | Resolved | [5ad60a3](https://github.com/wingmans/go-chopstick/commit/5ad60a3) | Checked sync help and ran Sync and Batch tests. Limits unchanged. |
| P1 | Resolved | [ac1501b](https://github.com/wingmans/go-chopstick/commit/ac1501b) | Checked group help, parsed example with --help and ran TestPriceSetSelection. |
| M01 | Resolved | [cab193d](https://github.com/wingmans/go-chopstick/commit/cab193d) | bash -n and extracted refresh arguments passed with --noop, default and latest. |
| M02 | Resolved | [0abf6fe](https://github.com/wingmans/go-chopstick/commit/0abf6fe) | Same checks. Omitted year and 2016 worked, 2015 failed. Verified moved taxonomy input exists. |
| TEST-04 | Resolved | [f6d80bf](https://github.com/wingmans/go-chopstick/commit/f6d80bf) | TestIndexReader filters by form and CIK, checks EOF and rejects malformed rows. |
| DOC-02 | Resolved | [1979be1](https://github.com/wingmans/go-chopstick/commit/1979be1) | git show verified holders, investorActions and addEvent at 7331f7e lines 168, 15 and 72. |

## Original findings at c4b7d77

**Fix filing delivery and persistence first.** A selected filing can disappear
from the download workflow after a broker rejection. A different filing can
satisfy a request, and a failed replacement can appear complete on retry.
The end-to-end script bypasses the queue and checks only for a nonempty
table. Repair the checks before using them to judge an import.

| Decision | Evidence | First action |
| --- | --- | --- |
| Protect the handoff | EDGAR-01 · rejected publish, no pending work, successful drain | Keep the discovery available for redelivery. |
| Protect the stored result | EDGAR-02, EDGAR-03 · stale date or different accession after success | Verify the source before reuse and publish the completion marker last. |
| Make coverage trustworthy | EDGAR-04–06 · counts above 100%, empty files, joint filers | Check the expected accession and value with a small local fixture. |
| Restore validation | M01–M03 · retired options and an unrelated row can mask a miss | Repair the script invocations and replace the count gate. |
| Protect operator actions | CLI F1, F25, F2, F3 · deletion and misleading outcomes | Guard destructive steps and preserve failures. |
| Decide issuer policy | M04–M05 · current contract and P2 differ | Separate verified succession from conflicting evidence before changing writes. |

[Delivery](#edgar-delivery-and-persistence) ·
[Coverage](#coverage-and-validation) · [CLI](#cli-and-service-boundaries) ·
[Market](#market-identity-and-acquisition) ·
[HTTP](#http-routes-and-ownership) · [Database](#database-scorecard) ·
[Tests](#test-effectiveness) · [Guides](#engineering-and-documentation) ·
[Backlog](#backlog-reconciliation) · [Checks](#verification-record) ·
[Commit order](#suggested-commit-order)

## Scope and method

Reviewed `feat/cleanup` at `27749133180bdb9b13bff72810dbc5f7ff91e382`.
The branch matched `master`. No tracked changes at entry. An unrelated
untracked `add as a portfolio or set:.pl.pl` was excluded and left alone.
All findings describe this baseline. This consolidated report is the only
repository edit, so the area reports, index, tasks and drafts stay intact.

Followed the [review and reporting rules](README.md), [repository rules][repo]
and the area procedures, including [CLI review](cli-iaudit.md).
Evidence marked **probe** comes from isolated runs.
Other open findings are static traces unless a command result is given.
Proposed safeguards are work for the corresponding fix.
The dates and statuses here apply to this review. Historical IDs are local
to their area. The preliminary M numbers are distinct from TODO M1 and M2.

| Pass | Inventory and result |
| --- | --- |
| 1. Architecture | 678 tracked files, 75 Go packages, both executables and their import graph. See CLI F11–F14, F16, F35. |
| 2. Go simplicity | Traced repeated options, defaults, interfaces, helpers and lint results. See F30–F31 and engineering checks. |
| 3. Lifetimes | Followed service startup, delivery, cancellation, shutdown and cleanup. See EDGAR-01 and CLI F2, F9–F10, F15, F24, F25, F27, F36. |
| 4. CLI | Help, options, environment and dispatch for the command reference, both startup adapters, Make, Air and shell callers. |
| 5. HTTP | 28 site patterns and three nested viewer patterns. One new response defect. |
| 6. SQLite | Six stores, 49 persistent tables, four views, one temporary table and 158 sqlc queries. |
| 7. Ingestion | Discovery through persisted financial and ownership output, replay, price selection, forex, membership, Register and calendar boundaries. |
| 8. Specifications | Compared documented commands, reports, selection rules and limitations with code and fixtures. |
| 9. Tests | Full suite plus a case-level review of the financial filing workflow under T4 and selected adjacent regressions. |
| 10. Documentation | Classified 36 docs and 27 archive files, checked local references, PDF inputs, historical findings and 25 backlog tasks. |

### Status at a glance

- **New** · six reproduced EDGAR defects, HTTP N2, CLI F36, test gaps
  and engineering checks detailed below. No confirmed Critical finding.
- **Continuing** · the twelve preliminary items are mapped below.
  Five overlap the earlier CLI audit, two describe planned price policy.
  The CLI table covers all 30 original IDs with partial fixes separated.
- **Resolved or retained** · all 11 original handler fixes still pass
  their focused checks. All 27 original database actions were rechecked.
  D1 and D2 remain deferred. No previously resolved handler or store
  finding was reopened. The replacement failure is above the SQLite
  transaction and the News miss is distinct from the cache fix.
- **Limits** · workflow and contract review, no claim of line-by-line
  verification of all 427 Go files or individual review of every test.
  Generated internals, third-party assets, live data completeness, archive
  provenance and historical measurements were outside the probes. No live
  acquisition, production rebuild, backup, deletion or schema change.

## EDGAR delivery and persistence

[Handoff contract][arch] · [persistence][persist] · [transaction rules][db].
The ordinary discovery transaction and outbox passed their regression tests.
Selection has a separate publication boundary.

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| EDGAR-01 | High | Open | [Handoff][arch] · [`internal/ingest/edgar/selection.go:54`](../../internal/ingest/edgar/selection.go#L54) and [`internal/ingest/edgar/selection.go:87`](../../internal/ingest/edgar/selection.go#L87) → [`internal/edgar/events/consumer.go:132`](../../internal/edgar/events/consumer.go#L132) and [`internal/edgar/events/consumer.go:154`](../../internal/edgar/events/consumer.go#L154) | Probe A. One failed publish exhausts the single attempt. Selection supplies no failure store. Termination consumes the discovery, leaving nothing for download or manual retry. A drained stage returns success. | On publication failure use the existing interrupted handoff outcome so the consumer negatively acknowledges the discovery and returns the error. Keep the stable message ID. | Fail a selected publish, require a failed drain and redelivery, restore publishing and verify one selected accession. Also cover historical ownership. |
| EDGAR-02 | High | Open | [Persistence][persist] · [`internal/edgar/filing/workflow/persistence.go:25`](../../internal/edgar/filing/workflow/persistence.go#L25) → [`internal/edgar/filing/workflow/reuse.go:15`](../../internal/edgar/filing/workflow/reuse.go#L15) → [`internal/edgar/filing/store/store.go:126`](../../internal/edgar/filing/store/store.go#L126) | Probe B. The fresh fingerprint precedes compatibility writes and commit. A prior complete row still passes the status check, so retry reuses stale data and the worker can acknowledge it. | Invalidate prior reuse eligibility before replacing output, including forced processing. Publish the matching marker only after the view writes succeed. | Extend [retry test][retry] with an existing successful row. Fail the replacement, retry normally and read back the new date, JSON and dividend result. Keep warm reuse. |
| EDGAR-03 | High | Open | [Selection][selection] · [`internal/edgar/filing/workflow/workflow.go:165`](../../internal/edgar/filing/workflow/workflow.go#L165), [`internal/edgar/filing/workflow/local.go:150`](../../internal/edgar/filing/workflow/local.go#L150), [`internal/process/internal/edgar/extraction.go:39`](../../internal/process/internal/edgar/extraction.go#L39) → [`internal/edgar/filing/workflow/submission.go:53`](../../internal/edgar/filing/workflow/submission.go#L53) | Probe C. A cache path for A containing B is accepted. The header selects B for storage. The indexed operation returns success for A. The worker also omits this comparison. | Compare the selected accession with the parsed header before reuse or writes when the index or event supplies an accession. Keep explicit file parsing and canonical filer choice. | Swap two valid cached bodies. Require an error, no wrong projection and no successful acknowledgement. Correct the body and verify A and its value. |

### Minimal reproductions

**A · Interrupted selection.** A temporary Go overlay used
[the local JetStream fixture](../../cmd/chop/service_setup_test.go#L279).
Provision the test stream, set `MaxMsgs=1` and `DiscardNew`, and publish one
discovery for CIK `0000000123`, form `10-K`, filed `2025-01-31`. Run
`RunSelection` with this member and form enabled and `Drain=true`.
The broker rejected the second message with `maximum messages exceeded`.
The stage logged one failure, returned nil, and both durables reported zero
pending and zero awaiting acknowledgement. Download delivered zero.
This deliberately induced rejection establishes the error path. It does
not measure its frequency. The existing [transfer branch][transfer] shows
how the same consumer already handles a failed queue transfer.

**B · Replacement after success.** Start with the [small submission][small]
and `processingConfig`. Process once. Replace `dividend-view.json` with
a directory in the temporary fixture, change `FILED AS OF DATE` from
`20250131` to `20250201` and append a newline to change the size. The
second call failed writing the dividend file. Remove the obstruction and
call `ProcessSubmission` again without forcing. It returned `reused` with
no error. `LoadFilingView` returned `20250131` and the file was absent.
The old row surviving a failed replacement is correct. Reporting it as
updated is the failure.

**C · Known value and identity.** In a scratch data root with the current
analysis schema, use one master row and the corresponding cache basename.

```text
123|Example|10-K|2025-01-31|edgar/data/123/0000000123-24-000001.txt
```

Use the fixture header and FY2024 context in [test helpers][small]. Use
`us-gaap:Revenues` in `http://fasb.org/us-gaap/2024`, USD and value `42`.
Set the envelope and header accession to `0000000123-24-000002` (B)
inside the file named for `0000000123-24-000001` (A). Then run

```sh
chop filings --cik 123 --form-type 10-K
chop coverage --cik 123 --out report.json
```

The first command exited 0. SQLite had one row for B and zero for A.
The E2E predicate passed. After correcting the cached body, the same
command persisted A with FY2024 revenue 42 USD alongside B. Check the
selected keys and values, allowing unrelated historical rows to remain.

## Coverage and validation

[Report contract][validation] · [test review](test-audit.md) ·
[testing backlog][testing]. Each coverage probe used one expected row.

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| EDGAR-04 | High | Open | [Coverage][validation] · [`internal/edgar/filing/report/report.go:178`](../../internal/edgar/filing/report/report.go#L178) and [`internal/edgar/filing/report/report.go:186`](../../internal/edgar/filing/report/report.go#L186) | Probe C with a nonempty raw file and no view returned expected 1, downloaded 2, unparsed 1. Both raw availability and the downloaded case increment the count. | Count each available source once. | In [report tests][reports], expect downloaded 1 before and after projection, then 0 with just the projection. |
| EDGAR-05 | High | Open | [Coverage][validation] · [`internal/edgar/filing/report/inventory.go:57`](../../internal/edgar/filing/report/inventory.go#L57) and [`internal/edgar/filing/report/inventory.go:129`](../../internal/edgar/filing/report/inventory.go#L129) vs [`internal/edgar/sec/filings.go:367`](../../internal/edgar/sec/filings.go#L367) | Probe C with a zero-byte file and no row marked raw available, status downloaded, zero acquisition requests. Stat alone also accepts a directory. A needed fetch disappears. | Use the shared nonempty regular-file rule. Keep inspection errors distinct and retain usable projections without raw files. | Test empty, absent, nonregular, valid and unreadable inputs. Expect a filing request for an empty cache without a view. |
| EDGAR-06 | High | Open | [Canonical filer][persist] · [`internal/edgar/filing/report/inventory.go:70`](../../internal/edgar/filing/report/inventory.go#L70) vs [`internal/edgar/filing/workflow/submission_test.go:194`](../../internal/edgar/filing/workflow/submission_test.go#L194) | Probe C with A in both headers and FILER entries 456 then 123 saved A under 0000000456. Coverage for master CIK 123 reported parsed 0 and unparsed 1 despite the valid view. | Resolve an exact accession to its canonical stored filer on a CIK miss. Preserve the selected issuer in the report and handle ambiguous evidence explicitly. | Add a two-filer coverage case with known revenue. Both selections should find the same filing without attributing another accession to either. |
| M01 / T3 | High | Open | [CLI §3][cli] · [`scripts/edgar-e2e.sh:41`](../../scripts/edgar-e2e.sh#L41) vs [`cmd/chop/run.go:153`](../../cmd/chop/run.go#L153) | Both retired options fail in the current binary. The script stops before processing. | Use `index refresh --from-year` and conditional `--latest`. Stitching is automatic. | Exercise both argument lists against the parser in preview mode. |
| M02 / X1 | High | Open | [CLI §3][cli] · [`scripts/taxonomy-validation.sh:11`](../../scripts/taxonomy-validation.sh#L11), [`scripts/taxonomy-validation.sh:79`](../../scripts/taxonomy-validation.sh#L79) and [`cmd/chop/config.go:31`](../../cmd/chop/config.go#L31) | Same rejected options. Even with those removed, 2015 exits 1 with a 2016 minimum. | Use the current invocation and a supported default. | Check omitted year, 2016, latest and explicit 2015 rejection. Preserve later report generation. |
| M03 / T3 | High | Open | [T3][testing] · [`scripts/edgar-e2e.sh:68`](../../scripts/edgar-e2e.sh#L68) vs [`internal/edgar/filing/report/report.go:175`](../../internal/edgar/filing/report/report.go#L175) | Probe C. One unrelated row satisfies the only database assertion. A valid but empty selection can also leave that row untouched. | Derive expected accessions from the fixed input and compare them with persisted results. Include a known metric for the small fixture. | The B-only case must fail, A with wrong revenue must fail, A with 42 and unrelated B must pass. |

The [taxonomy script](../../scripts/taxonomy-validation.sh#L530) allows
partial runs and later generates coverage and lint reports. Its count
gate alone proves no selected result. Preserve its diagnostic purpose.
The [validation guide](../../docs/edgar/validation.md#regression-checks)
already warns about both scripts. Update that warning with the fixes.

## CLI and service boundaries

[Procedure](cli-iaudit.md) · [original 30 findings](cli-iaudit-findings.md)
· [CLI contract][cli]. All F numbers here refer to the CLI. Partial means
the remaining action is open. Priorities reflect current impact. F25 is
raised for deletion after cancellation. F2 is reduced because the operator
was fixed and the remaining web path is a static risk.

### Destructive commands, failures and shutdown

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| F1 / M06 | High | Open | [§3][cli] · [`cmd/chop/cli.go:185`](../../cmd/chop/cli.go#L185) → [`cmd/chop/run.go:349`](../../cmd/chop/run.go#L349) → [`internal/operator/artifacts.go:26`](../../internal/operator/artifacts.go#L26) | A matching manifest permits removal with no explicit confirmation. The [operator example, line 120](../../docs/edgar/index.md#document-inspection) also omits it. Raw and parsed inputs are outside this operation. | Require affirmative confirmation before removal. Reuse the rebuild convention and update the example. | In a temporary bundle, omitted and false must preserve files. True may remove only the matching bundle. |
| F25 | High | Open | [§§1,4][cli] · [`internal/operator/maintenance/backfill.go:154`](../../internal/operator/maintenance/backfill.go#L154) and [`internal/operator/maintenance/backfill.go:189`](../../internal/operator/maintenance/backfill.go#L189), [`internal/edgar/events/nats.go:136`](../../internal/edgar/events/nats.go#L136) | A valid confirmed call with an already cancelled context reaches local removal. The loops ignore subsequent cancellation and stream deletion omits the context. | Check before reset and between operations. Bind the stream call to the context. | A cancelled fixture must preserve a sentinel, analysis DB and stream. Check cancellation between steps too. Static only here. |
| F3 | High | Open | [§4][cli] · [`cmd/chop/main.go:97`](../../cmd/chop/main.go#L97) and [`internal/platform/ctxlog/ctxlog.go:99`](../../internal/platform/ctxlog/ctxlog.go#L99) | Probe · `chop --log=off parse --file=x.sql` and `--log=critical` both exited 1 with zero bytes on both streams. | Print the terminal operator error once independently of log filtering. | Assert exit 1, empty stdout and one stderr diagnostic at both levels and info. Preserve service stdout. |
| F2 / M07 | Medium | Partial | [§4][cli] · [`cmd/chop/main.go:91`](../../cmd/chop/main.go#L91) vs [`cmd/chop-web/main.go:72`](../../cmd/chop-web/main.go#L72) and [`cmd/internal/viewer/viewer.go:33`](../../cmd/internal/viewer/viewer.go#L33) | [Operator regression](../../cmd/chop/main_test.go#L561) passed. Web still ignores any joined error matching cancellation. If serving returns cancellation with a close error, the latter is hidden. No live occurrence established. | Apply the all-causes rule to web startup too. | Test cancellation alone, wrapped cancellation and a joined independent failure at the web exit boundary. |
| F9 | Medium | Open | [§4][cli] · [`internal/operator/artifacts.go:126`](../../internal/operator/artifacts.go#L126)–148 vs [`internal/web/webserver.go:43`](../../internal/web/webserver.go#L43) | Closing the standalone listener releases Serve before draining finishes. Shutdown error is discarded and a timeout has no force close. | Wait for shutdown, force close on timeout and return errors. | Cancel during a held request. Verify a short request completes and a blocked one times out. |
| F10 | Medium | Open | [§§1,4][cli] · [`internal/platform/transport/transport.go:36`](../../internal/platform/transport/transport.go#L36), [`internal/platform/transport/transport.go:61`](../../internal/platform/transport/transport.go#L61) and [`internal/platform/transport/transport.go:82`](../../internal/platform/transport/transport.go#L82) | Cancellation closes the listener but leaves accepted reads waiting up to 15 seconds. A client blocked after dialing waits for its deadline, normally five seconds. | Close active sockets on cancellation and return the context error. Stop callbacks on return. | Use idle loopback peers on each side and require prompt shutdown before the socket deadline. |
| F15 | Medium | Partial | [§§3–5][cli] · [`cmd/chop/workers.go:37`](../../cmd/chop/workers.go#L37) → [`internal/ingest/backfill.go:120`](../../internal/ingest/backfill.go#L120) → [`internal/edgar/events/consumer.go:53`](../../internal/edgar/events/consumer.go#L53) | Resume joins close failures. Explicit zero still reached gateway validation in a probe and nonpositive limits eventually become five, unlike workers. | Reject nonpositive attempts before client creation. | Omitted gives five. Zero and negative fail locally even with a bad gateway. Keep [resume](../../cmd/chop/ownership_resume_test.go#L29) passing. |
| F24 | Medium | Open | [§4][cli] · [`cmd/chop/prices.go:140`](../../cmd/chop/prices.go#L140), [`internal/operator/maintenance/setup.go:110`](../../internal/operator/maintenance/setup.go#L110) and [`internal/ingest/prices/run.go:257`](../../internal/ingest/prices/run.go#L257) | Formatting a preflight error loses the cause. Sync deadline returns only the incomplete sentinel. Callers cannot distinguish timeout from other failures. | Preserve underlying errors in reports and wrap both sync causes. | Assert `errors.Is` on a failed preflight and both timeout identities. |
| F27 / M11 | Medium | Open | [§4][cli] · [`internal/edgar/events/consumer.go:66`](../../internal/edgar/events/consumer.go#L66), [`internal/edgar/events/consumer.go:101`](../../internal/edgar/events/consumer.go#L101) and [`internal/edgar/events/consumer.go:121`](../../internal/edgar/events/consumer.go#L121) | A continuously ready queue avoids the idle cancellation check. Invalid dates, malformed messages and old filings are terminated or acknowledged before the next fetch. | Check cancellation before fetching and handling, retaining idle drain semantics. | Cancel with a nonempty mixed backlog. Require prompt return and unstarted deliveries available to the next consumer. |
| F36 | Medium | New, open | [§4][cli] · [`internal/operator/maintenance/backfill.go:67`](../../internal/operator/maintenance/backfill.go#L67) and [`internal/operator/maintenance/backfill.go:73`](../../internal/operator/maintenance/backfill.go#L73) vs [`internal/edgar/events/nats.go:204`](../../internal/edgar/events/nats.go#L204) | Finite backfill discards both bus drain and acquisition close errors. A successful stage sequence can underreport cleanup failures. Static risk, independent of F2 exit mapping. | Join the close results on the returning workflow as resume does. | Simulate a failed close with successful work, then failed work. Both causes must survive classification. |

### Arguments, output and settings

Probes used freshly built binaries in an empty working directory, scratch
`CHOP_DATA_DIR`, separate streams and no project `.env`. Bad gateway means
`CHOP_OUTBOUND_GATEWAY_URL=invalid`. Invalid daemon address means
`--command-address=invalid`. These probes failed before any remote request.

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| F6 | Medium | Partial | [§4][cli] · [`internal/edgar/sec/edgar.go:120`](../../internal/edgar/sec/edgar.go#L120), [`internal/operator/workflows.go:43`](../../internal/operator/workflows.go#L43) and [`internal/edgar/filing/workflow/summary.go:105`](../../internal/edgar/filing/workflow/summary.go#L105) | With `--log=off`, index refresh, filings and parse previews exited 0 silently. [Ownership](../../internal/operator/ownership.go#L27) printed counts. | Send requested plans and summaries to the output writer. | Assert nonempty stdout even at off for all four previews, with progress separate. |
| F7 | Medium | Open | [§4][cli] · [`cmd/chop/cli.go:82`](../../cmd/chop/cli.go#L82) → [`cmd/chop/daemon.go:94`](../../cmd/chop/daemon.go#L94) and [`internal/ingest/edgar/index.go:134`](../../internal/ingest/edgar/index.go#L134) → [`internal/ingest/commands.go:244`](../../internal/ingest/commands.go#L244) | Import reports acceptance. A quick dry run clears active progress without updating the last committed import. Its counts or error disappear from status. | Retain the last dry-run outcome separately from the last commit in daemon status. | Let the first status request arrive after completion. Check counts and failed-run diagnostics. |
| F8 | Medium | Open | [§4][cli] · [`cmd/chop/ingest.go:79`](../../cmd/chop/ingest.go#L79), [`internal/ingest/prices/selection.go:113`](../../internal/ingest/prices/selection.go#L113), [`internal/ingest/prices/reprocess.go:40`](../../internal/ingest/prices/reprocess.go#L40), [`internal/register/websites.go:109`](../../internal/register/websites.go#L109) and [`internal/register/calendar_sync.go:183`](../../internal/register/calendar_sync.go#L183) | Warnings, per-symbol progress and errors share stdout with results. The [price test](../../internal/ingest/prices/selection_test.go#L83) currently expects this. | Separate diagnostics from result rows and totals. | Capture both streams for partial replay, conflict and missing coverage. Update the existing assertion. |
| F18 / M09 | Medium | Open | [§5][cli] · [`cmd/chop/cli.go:198`](../../cmd/chop/cli.go#L198) vs [`internal/platform/outbound/client.go:18`](../../internal/platform/outbound/client.go#L18) | Both defaults bind 127.0.0.1 on port 8090. An active gateway prevents default standalone viewing. | Choose a distinct viewer default. Preserve `--address`. | Compare parsed defaults and verify a loopback override. Update the reference. |
| F19 | Medium | Open | [§§3,5][cli] · [`cmd/chop/daemon.go:18`](../../cmd/chop/daemon.go#L18) → [`internal/ingest/commands.go:281`](../../internal/ingest/commands.go#L281) | `failures list --limit=501` reached the invalid address. The daemon substitutes 50 above 500, silently truncating an explicit request. | Share the range and reject invalid explicit limits. | Check omitted, 0, 1, 500 and 501 before dialing. |
| F20 | Medium | Open | [§3][cli] · [`cmd/chop/daemon.go:79`](../../cmd/chop/daemon.go#L79) vs [`internal/ingest/edgar/index.go:52`](../../internal/ingest/edgar/index.go#L52) | Empty selection and `index import --file=f --latest` both reported a connection error with the invalid address. Server validation is later. | Validate exclusivity and ranges before dispatch as well as on receipt. | Use a valid selector in [transport test](../../cmd/chop/daemon_test.go#L55). Reject missing, conflicting and reversed selections before dialing. |
| F21 / M10 | Medium | Open | [§§3,5][cli] · [`cmd/chop/prices.go:42`](../../cmd/chop/prices.go#L42) and [`internal/ingest/prices/sync.go:106`](../../internal/ingest/prices/sync.go#L106), [`internal/ingest/prices/sync.go:141`](../../internal/ingest/prices/sync.go#L141) | Counter and timer restart per batch. Help suggests command-wide limits. [Market guide](../../docs/market-inspection.md#synchronization-and-coverage) already says per batch. | Clarify the two batch flags and whole-sync timeout. Keep behavior. | With two eligible symbols and cap one, fetch attempts one and sync can attempt both. |
| F22 | Medium | Open | [§§3,5][cli] · [`cmd/chop/forex.go:137`](../../cmd/chop/forex.go#L137) and [`internal/ingest/forex/config.go:26`](../../internal/ingest/forex/config.go#L26) | `forex export --currency=USA123` reached bad gateway validation. Nonempty is the only export code check. Output choices are checked after normalization. | Use `IsCurrencyCode` for both resolved codes. Keep normalized output choices compatible. | Assert invalid currency and denominator win over gateway errors. Keep case and explicit override cases. |
| F23 / M08 | Medium | Partial | [§§1,5][cli] · [`cmd/chop/run.go:141`](../../cmd/chop/run.go#L141) and [`cmd/chop/run.go:181`](../../cmd/chop/run.go#L181) vs [`cmd/chop/run.go:296`](../../cmd/chop/run.go#L296) | Bad gateway blocked `index refresh --noop` and `filings --cik 123 --noop`. Ownership preview succeeded with a local master. | Avoid resolving a client for both remaining offline previews. | Extend [ownership preview pattern](../../cmd/chop/config_test.go#L169) to both commands. Real downloads must still reject invalid settings. |
| F28 | Low | Open | [§3][cli] · [`cmd/chop/main.go:139`](../../cmd/chop/main.go#L139) and [`cmd/internal/startup/startup.go:23`](../../cmd/internal/startup/startup.go#L23) | `ingest run -help` exited 0. Prefixing `--verbose` exited 1 on `-e`. | Recognize worker aliases after global options. | Test both orders, values and the `--` terminator for each worker. |
| F29 | Low | Open | [§3][cli] · [`cmd/chop/daemon.go:115`](../../cmd/chop/daemon.go#L115), [`cmd/chop/register.go:71`](../../cmd/chop/register.go#L71) and [`cmd/chop/constituents.go:67`](../../cmd/chop/constituents.go#L67) | Invalid source and index `xyz` reached the bad gateway. Failure list and retry maintain separate stage rules. | Declare operation-specific choices at parse time. Retain domain validation. | Bad selections should fail before network setup. Keep repeated valid indexes and optional list stage. |
| F32 | Low | Open | [§5][cli] · [`cmd/internal/startup/startup.go:19`](../../cmd/internal/startup/startup.go#L19) → [`internal/platform/ctxlog/ctxlog.go:103`](../../internal/platform/ctxlog/ctxlog.go#L103) | `CHOP_LOG_LEVEL=oops` allowed `constituents list` to exit 0. `--log=oops` exited 1. | Validate the winning level. | Test malformed environment, valid explicit override and worker verbose precedence. |
| F33 | Low | Partial | [§3][cli] · [`cmd/chop/cli.go:76`](../../cmd/chop/cli.go#L76) and [`cmd/chop-web/main.go:21`](../../cmd/chop-web/main.go#L21) | Counted 226 of 238 production help tags ending in periods. Lowercase command-address text persists. The old 229 count is stale. | Normalize remaining tag text. | Rescan production tags and sample both help outputs. |

### Responsibility and simplicity

[Architecture](../../docs/architecture.md#source-tree) assigns diagnostic
and daemon rendering to the CLI at lines 32–35. [CLI §1][cli] explicitly
places report rendering in application packages. Apply the authoritative
CLI rule when reviewing commands. Reconcile that sentence under A1.
The [Go draft](../go-rules.md) does not impose additional rules.

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| F11 | Medium | Open | [§§1,4][cli] · [`cmd/chop/doctor.go:57`](../../cmd/chop/doctor.go#L57), [`cmd/chop/doctor.go:223`](../../cmd/chop/doctor.go#L223) and [`cmd/chop/doctor_repair.go:29`](../../cmd/chop/doctor_repair.go#L29) | Doctor owns scan, failure counting and repair policy. A cancelled verbose walk can traverse the rest of the tree. | Have maintenance own the cancellable scan and repair decision. | Cancel a directory walk and require prompt return. Keep dry-run output and no changes. |
| F13 | Medium | Open | [§1][cli] · [`cmd/chop/constituents.go:45`](../../cmd/chop/constituents.go#L45) and [`cmd/chop/constituents.go:102`](../../cmd/chop/constituents.go#L102), [`cmd/chop/register_calendar.go:33`](../../cmd/chop/register_calendar.go#L33) | Source capabilities, S&P enrichment and calendar membership are CLI policy. Calendar leaves already share one helper. | Place acquisition and scope decisions with the existing membership and Register operations. | Keep source-list, snapshot and set-plus-extra-CIK behavior across all three calendar commands. |
| F14 | Medium | Partial | [§1][cli] · [`cmd/chop/daemon.go:27`](../../cmd/chop/daemon.go#L27), [`cmd/chop/index_status.go:54`](../../cmd/chop/index_status.go#L54) and [`cmd/internal/viewer/viewer.go:46`](../../cmd/internal/viewer/viewer.go#L46) | [Status](../../internal/operator/status.go#L15) now delegates. Failure, index and download adapters still build protocol requests. Index rendering computes periods. | Put typed exchange beside daemon.Send and render reports in operator. | Exercise real loopback payloads and verify visible contiguous and gapped ranges. |
| F16 | Medium | Open | [§§1,4][cli] · [`cmd/chop/ingest.go:45`](../../cmd/chop/ingest.go#L45), [`cmd/chop/forex.go:63`](../../cmd/chop/forex.go#L63) and [`cmd/chop/register.go:89`](../../cmd/chop/register.go#L89) | Report assembly and unchecked writes in handlers allow a truncated report to look successful. | Pass report writers into existing operations and return write or flush errors. | Use a failing writer at each report boundary and compare normal totals. |
| F35 | Medium | Open | [§2][cli] · [`cmd/chop/main.go:70`](../../cmd/chop/main.go#L70), [`cmd/chop-web/main.go:69`](../../cmd/chop-web/main.go#L69), [`internal/operator/commands.go:177`](../../internal/operator/commands.go#L177) and [`internal/platform/ctxlog/ctxlog.go:51`](../../internal/platform/ctxlog/ctxlog.go#L51) | Logging depends on a context value. Without it a direct caller can send diagnostics to the process default. | Pass the logger explicitly along affected operation boundaries. | Run with a plain context and selected writer. Verify diagnostic destination. |
| F12 | Low | Partial | [§§1,2][cli] · [`cmd/chop/holders.go:20`](../../cmd/chop/holders.go#L20) → [`internal/register/ownership.go:238`](../../internal/register/ownership.go#L238) and [`internal/operator/holders.go:87`](../../internal/operator/holders.go#L87) | Shared preparation, analysis warnings and terminal rendering are in place. Verbose links still use the web viewer helper. The historical request for URL independence remains a design question. | Decide whether the shared URL helper is an approved dependency. Avoid duplicating URL rules. | [Parity](../../internal/web/site/ownership_integration_test.go#L317) passed. Keep normalized verbose links under either decision. |
| F30 | Low | Partial | [§3][cli] · [`cmd/chop/cli.go:38`](../../cmd/chop/cli.go#L38), [`cmd/chop/cli.go:57`](../../cmd/chop/cli.go#L57), [`cmd/chop/cli.go:76`](../../cmd/chop/cli.go#L76) and [`cmd/chop/cli.go:119`](../../cmd/chop/cli.go#L119) | Ownership date is shared. Historical scope, connection and selection fields still repeat. The set shorthand differs across commands. | Share only fields with matching semantics. Keep coverage without `--year` and confirmation local. | Compare command help, aliases and leaf defaults before and after. |
| F31 | Low | Open | [§5][cli] · [`cmd/chop/run.go:85`](../../cmd/chop/run.go#L85) vs [`internal/config/config.go:54`](../../internal/config/config.go#L54) and [`cmd/chop/prices.go:42`](../../cmd/chop/prices.go#L42) vs [`internal/ingest/prices/run.go:27`](../../internal/ingest/prices/run.go#L27) | Parallel path and price defaults can drift. Kong supplies 25 and 2h. Direct zero values leave the bounds disabled. | Source omitted defaults from the existing typed values and document deliberate zero. | Compare omitted and explicit zero limits and custom data roots. |

Of the original 30, **22 remain open and eight are partial**. The remaining
F12 question is lower priority than the resolved report parity problem.
No subcommand merges or renames are justified. Retain the existing group
defaults, service aliases, `-v`, exit codes and readiness message.

#### Previously proposed overrides

These five proposals from the [old review](cli-iaudit-findings.md) remain
conditional on needing a shared custom layout. The concrete issue is a
writer and reader using different paths. Keep current defaults. Decide on
each pair before adding flags or settings.

| Location | Current value | Candidate override | Default and check |
| --- | --- | --- | --- |
| [`internal/web/site/routes.go:29`](../../internal/web/site/routes.go#L29) | Root market file for charts, also used by ownership | `--market-db` / `CHOP_MARKET_DB` | `market.db`. Load the same custom prices in both readers. |
| [`internal/web/site/routes.go:29`](../../internal/web/site/routes.go#L29) | Root forex file | `--forex-db` / `CHOP_FOREX_DB` | `forex.db`. Show pairs from the selected store. |
| [`internal/web/site/routes.go:26`](../../internal/web/site/routes.go#L26) and [`internal/operator/workflows.go:38`](../../internal/operator/workflows.go#L38) | Fixed raw cache | Reuse `--filings-dir` / `CHOP_FILINGS_DIR` | `cache/filings`. Inspect and parse one custom-cache file. |
| [`internal/operator/workflows.go:36`](../../internal/operator/workflows.go#L36) and [`internal/operator/workflows.go:136`](../../internal/operator/workflows.go#L136) | Fixed parsed root | Reuse `--parsed-dir` / `CHOP_PARSED_DIR` | `parsed`. Share local output with the viewer. |
| [`cmd/chop/maintenance.go:48`](../../cmd/chop/maintenance.go#L48) and [`internal/config/config.go:54`](../../internal/config/config.go#L54) | Historical database defaults | Reuse `--polling-db`, `--analysis-db`, `--ownership-db` and matching `CHOP_*_DB` names for backfill | Root files of the same names. Verify a custom setup without touching default files. |

## Market identity and acquisition

The [market contract](../../docs/market-inspection.md) at line 31
specifies rejection for combined writes. Lines 138–140 allow metadata to
follow an issuer transition. [P2][prices] proposes different handling.
Treat these as policy work with high impact. No conclusion about the
legal issuer or transition date follows from the software probes.

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| M05 / P2 | High | Open decision | [P2][prices] · [`internal/ingest/prices/run.go:122`](../../internal/ingest/prices/run.go#L122) → [`internal/ingest/prices/internal/store/store.go:163`](../../internal/ingest/prices/internal/store/store.go#L163) → [`internal/ingest/prices/internal/store/sql/queries/prices.sql:15`](../../internal/ingest/prices/internal/store/sql/queries/prices.sql#L15) | Executing RegisterSecurity twice against the current schema changed SYY from 0000096021 to 0002134688. Registration precedes the network check. Even replay or repair can change attribution without a verified transition. | Guard an existing conflicting mapping at registration. Resolve R1 separately before permitting a succession. Preserve prices, actions and sync state. | Test both orders with stored rows and a failed fetch. Preserve the [XOM transition case](../../internal/ingest/prices/internal/store/store_test.go#L12) with explicit evidence. |
| M04 / P2 | High | Open change | [P2][prices] · [`internal/ingest/prices/selection.go:104`](../../internal/ingest/prices/selection.go#L104) and [`internal/ingest/prices/selection_test.go:92`](../../internal/ingest/prices/selection_test.go#L92) | The test confirms one conflicting ticker aborts even a sync filtered to an unaffected ticker. Read-only status already warns and checks coverage once. | For combined sync exclude conflicting symbols, warn and list skipped symbols. Decide separately whether other write commands retain rejection. | Both set orders, a repeated set, one unaffected symbol, no conflicting registration and an explicit final skip count. Keep status read-only. |
| P1 | Low | Open | [Prices backlog][prices] · [`cmd/chop/prices.go:14`](../../cmd/chop/prices.go#L14) and [`cmd/chop/prices.go:32`](../../cmd/chop/prices.go#L32) | `prices --help` omitted `--set` while individual commands expose it. | Explain repetition, name the four available sets and give the combined example. | Capture group help and parse the example offline. |

No further findings in the sampled forex and membership paths.
[Retained XML](../../internal/ingest/forex/forex_test.go#L109), [index
replay](../../internal/register/indexes_test.go#L48) and
[Russell history](../../cmd/chop/russell_test.go#L216) passed. These
fixtures cannot verify provider completeness or official effective dates.

## HTTP routes and ownership

[Handler decision rule](handler-audit.md#decision-rule) ·
[prior findings and route map](handler-audit-results.md#route-map).
Traced [viewer startup](../../cmd/internal/viewer/viewer.go#L16),
[site routing](../../internal/web/site/routes.go#L21), request logging
and [standalone serving](../../internal/operator/artifacts.go#L100).
Normal startup has 27 GET patterns and one POST. GET also covers HEAD.
Without polling, the embedded site omits three News patterns.
Generated templates and visual presentation were excluded from the
decision review. The local chart browser test passed. No live feed was used.

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| N2 | Medium | New, open | [Lookup contract][db] · [`internal/web/handlers/news/handlers.go:135`](../../internal/web/handlers/news/handlers.go#L135) vs [`internal/ingest/edgar/polling/store/store.go:90`](../../internal/ingest/edgar/polling/store/store.go#L90) | POST `/news/actions/download/{accession}`, requestDownload, divergent. Polling maps missing to `os.ErrNotExist`. News expects `sql.ErrNoRows`. A stale link becomes a server fault. | News should match the repository sentinel and return 404. Keep actual read errors at 500 and unavailable requesters at 503. | Extend [download test](../../internal/web/handlers/news/handlers_test.go#L200). Unknown accession must never enqueue. Verify plain and HTMX requests plus a closed store. |

**Probe for N2.** With the real temporary polling store from `newsRoutes`
and a non-nil requester, POST `0001193125-26-999999` with and without
`HX-Request: true`. Both responses were 500, `could not read filing`.
No download was requested. News intentionally detaches an accepted
download from request cancellation. The TCP wait is covered by CLI F10.

| Feature | Routes traced and handlers | Open | Resolved IDs, parity and verification |
| --- | --- | --- | --- |
| Filings | 9 · [dashboard, company, detail and API](../../internal/web/handlers/filings/handlers.go#L32), [raw and viewer](../../internal/web/handlers/filings/raw_handlers.go#L38) | 0 | F1 current bytes, F4 fallback diagnostics · [replacement and fallback](../../internal/web/handlers/filings/raw_handlers_test.go#L68). F2 exact ticker and F3 joint filters · [HTML and JSON](../../internal/web/handlers/filings/handlers_test.go#L438). Selection identical, fallback HTTP-only. |
| Charts | 2 · [page and plot](../../internal/web/handlers/charts/handlers.go#L23), [loader](../../internal/web/handlers/charts/series.go#L39) | 0 | C1 [currency notice](../../internal/web/handlers/charts/handlers_test.go#L404), C2 [aligned averages](../../internal/web/handlers/charts/handlers_test.go#L147) passed. HTTP-only display, calculations in chart. D1 deferred. |
| News | 3 · [index, slash and POST](../../internal/web/handlers/news/handlers.go#L47) | 1 | N1 [cache state](../../internal/web/handlers/news/handlers_test.go#L159) and [empty download recovery](../../internal/edgar/sec/filings_test.go) passed. Identical cache decision with downloader and ownership. Financial coverage differs under EDGAR-05. |
| Ownership | 3 · [directory, company, investor](../../internal/web/handlers/ownership/handlers.go#L39), [actions](../../internal/web/handlers/ownership/actions.go#L14) | 0 | O4 [holder parity](../../internal/web/site/ownership_integration_test.go#L317) identical with CLI. O5 [investor](../../internal/web/site/ownership_integration_test.go#L387) and [action rules](../../internal/register/investor_actions_test.go#L10) passed. Register owns interpretation. Investor presentation HTTP-only. |
| Register | 7 · [search, logos, SIC, calendar, evidence, indexes](../../internal/web/handlers/register/handlers.go#L34) | 0 | R1 [calendar statuses](../../internal/web/handlers/register/calendar_test.go#L135), R2 [partial ticker lookup](../../internal/web/handlers/register/handlers_test.go#L226) passed. HTTP-only mapping of shared outcomes. D2 deferred. |
| Status | 1 · [page](../../internal/web/handlers/status/handlers.go#L15) | 0 | No findings. HTTP-only rendering. |
| Static | 3 · [site](../../internal/web/site/routes.go#L42), [chart assets](../../internal/web/components/chart/chart.go#L27) | 0 | No findings in method and asset routing. |
| Shared viewer | 3 nested patterns · [files, assets and root](../../internal/web/components/artifactviewer/viewer.go#L143) | 0 | No additional decisions. Same mux, outer site GET constraint. Standalone lifecycle tracked once as CLI F9. |

The [seven ownership items](../../docs/ownership-review.md) retain their
recorded resolutions within their original scope. Items 1–3 have passing
[index evidence](../../internal/edgar/ownership/importer/coverage_test.go#L17),
[offline preview](../../cmd/chop/config_test.go#L169) and
[dated class tests](../../internal/edgar/ownership/store/holders_test.go#L147).
Items 4–5 map to O4–O5. For 6–7, [resume][resume] still exercises
failed resolution before acknowledgement. [Cancellation and close
failures](../../cmd/chop/main_test.go#L561) passed. These checks do not
establish December coverage or the outcome of the SEC inquiry.

## Database scorecard

[Procedure](database-audit.md) · [original](database-audit-results.md)
· [December 11 reconciliation][repeat] · [current conventions][db].
Counts below cover store violations only. M05 is a pending policy change.
EDGAR-02 concerns when the workflow authorizes reuse across files and
SQLite. The database transaction itself preserves the prior state.

| Category | Rating | High | Medium | Low | Result |
| --- | --- | --- | --- | --- | --- |
| Naming and DDL | Pass | 0 | 0 | 0 | Five original fixes retained. Natural and composite keys follow the approved conventions. |
| Model and constraints | Pass | 0 | 0 | 0 | Seven fixes, one superseded. Current persistent tables are strict. |
| sqlc and repositories | Pass | 0 | 0 | 0 | Seven fixes and one accepted decision. Compile and diff clean. |
| Connections and transactions | Pass for reviewed obligations | 0 | 0 | 0 open, 2 deferred | Four fixes and two decisions. D1 and D2 remain accepted stale-read risks. |

### Original 27 by position in the previous list

The [old report][repeat] has no individual IDs. The codes follow its order.
The 23 fixes retain their resolved status on the checks below. The three
design choices and superseded action have no new implementation work.

| IDs | Recheck and evidence |
| --- | --- |
| DB-N1–N5 | Tables, keys, indexes and checks, flags and dates, Go initialisms. Inspected [six configurations](../../sqlc.yaml) and schema inventory below. Current natural keys and state verbs supersede the older generic-ID and CRUD preferences. |
| DB-M1–M5 | Strict keys including [session](../../internal/edgar/ownership/store/sql/session.sql), [UTC text](../../internal/platform/sqlite/timestamp.go#L7) and [leases](../../internal/ingest/prices/internal/store/store_test.go#L78), [catalog CIK](../../internal/ingest/edgar/polling/store/discoveries.go#L57), [issuer-scoped children](../../internal/edgar/filing/store/store_test.go#L177) and value checks. Constraint cases passed in all applicable stores. |
| DB-M6 | Superseded. [Prices](../../internal/ingest/prices/internal/store/sql/schema.sql#L10) hold OHLC and volume directly. No separate bar trigger needed. |
| DB-M7–M8 | [Receipt time and nullable errors](../../internal/ingest/edgar/polling/store/sql/schema.sql#L16), [optional attempts](../../internal/register/sql/schema.sql#L65) and [units](../database-conventions.md#numeric-precision-and-units) retained. REAL rates and prices, decimal source text for reported values. |
| DB-Q1–Q5 | [Returned retry count](../../internal/ingest/edgar/polling/store/sql/queries/failures.sql#L4), query groups, verbs and named parameters checked. The 19 query files contain no positional question marks. Checked affected rows for discovery, enqueue, claim, individual repair and publication, including [missing targets](../../internal/ingest/edgar/polling/store/outbox.go#L64). |
| DB-Q6 | Accepted. [Bounded positions](../../internal/edgar/ownership/store/store.go#L551) and [reserved connection](../../internal/edgar/ownership/store/session.go#L15) retain the explicit accession conflict target. Batch and replay tests passed. |
| DB-Q7–Q8 | [Register preparation](../../internal/register/sic.go#L118), [forex binding](../../internal/ingest/forex/internal/store/store.go#L159), repository-owned lookup types and error identity retained. No outside package imported another store's dbgen. N2 is the caller mismatch. |
| DB-T1 | [SEC import](../../internal/register/sic.go#L289) commits the success marker with data. Both failed submissions and rejected SIC completion tests in [sic_test](../../internal/register/sic_test.go#L16) passed. |
| DB-T2 | Accepted. [WAL verification](../../internal/platform/sqlite/existing.go#L147) remains in setup. Normal opens use existing databases. [Forex tests](../../internal/ingest/forex/internal/store/schema_test.go#L11) passed. |
| DB-T3–T4 | [Ownership company](../../internal/edgar/ownership/store/company.go#L78), [Register search](../../internal/register/search.go#L171), [forex coverage](../../internal/ingest/forex/internal/store/sql/queries.sql#L1) and [market state](../../internal/ingest/prices/internal/store/sql/queries/sync.sql#L156) retain transaction or single-statement reads. Both [analysis rollback cases](../../internal/edgar/filing/store/store_test.go#L222) passed. |
| DB-T5 | Accepted. [Setup](../../internal/platform/sqlite/existing.go#L178) stamps v1. No new version check, inspection gate or migration. |
| DB-T6 | [Default pool](../../internal/platform/sqlite/existing.go#L120) one, [ownership](../../internal/edgar/ownership/store/store.go#L107) two. Writers enable foreign keys, busy timeout 5,000 ms. Static connection review and real store tests, no live PRAGMA inspection. |

### Store inventory and follow-ups

Driver [mattn/go-sqlite3](../../go.mod#L9) v1.14.52. SQLite scratch
connections applied each DDL with foreign keys enabled. All 49 persistent
tables were strict. No unexpected nullable primary keys or violations on
the empty schemas. Constraint and rollback evidence comes from the Go
fixtures. Generated bindings were compared with sqlc, not hand-audited.

| Schema | Tables | Queries | Boundary verified |
| --- | ---: | ---: | --- |
| [Analysis](../../internal/edgar/filing/store/sql/schema.sql) | 4 | 12 | Filing payload and dividend children commit together. |
| [Ownership](../../internal/edgar/ownership/store/sql/schema.sql) | 16 | 59 | Four additional views, source values, boolean constraints, coverage counts and replay. |
| [Polling](../../internal/ingest/edgar/polling/store/sql/schema.sql) | 4 | 21 | [Discovery and outbox](../../internal/ingest/edgar/polling/store/discoveries.go#L46) share a transaction. |
| [Forex](../../internal/ingest/forex/internal/store/sql/schema.sql) | 1 | 4 | Finite positive quote and pair/date identity. |
| [Market](../../internal/ingest/prices/internal/store/sql/schema.sql) | 5 | 19 | [Claim and repair](../../internal/ingest/prices/internal/store/store.go#L185), bar constraints and coverage. |
| [Register](../../internal/register/sql/schema.sql) | 19 | 43 | [Calendar transaction](../../internal/register/calendar_write.go#L24), JSON terms, dated histories and import attempts. |

The [later fixes](database-follow-ups.md#new-findings) still hold.
[Retry ordering](../../internal/ingest/edgar/polling/failures_test.go#L114)
and [published rows][published] passed. The [forex infinity check][finite]
passed. Nonnegative counters remain in polling, ownership and Register
DDL. [Calendar retries](../../internal/register/calendar_test.go#L193)
and reconciliation by [key](../../internal/register/calendar_write.go#L151)
preserve the earlier correction. Keep [D1 and D2][market] deferred until
mixed chart commits affect a user or a catalog scan needs a single
snapshot. No additional application lock is warranted.

## Test effectiveness

[Test procedure](test-audit.md) · [T4][testing].
The workflow suite covers important side effects, but a success count
alone misses the wrong accession. Probe C demonstrates the gap using
a source value independent of the production projection code.

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| TEST-01 / T4 | High | Open | [Tests][tests] · [`internal/edgar/filing/workflow/workflow_test.go:32`](../../internal/edgar/filing/workflow/workflow_test.go#L32) | A single request and a processed count can both be correct for the wrong filing. The fixture even uses `submission.txt` as an index basename. | Give indexed fixtures real accession basenames. Verify the projected key and FY2024 revenue on first run, reuse and forced parse. | Use C as the failing control. Preserve no-download assertions and keep explicit-file names arbitrary. |
| TEST-02 | Medium | Open | [Tests][tests] · [`internal/edgar/filing/workflow/submission_test.go:182`](../../internal/edgar/filing/workflow/submission_test.go#L182) → [`internal/edgar/filing/workflow/reuse.go:85`](../../internal/edgar/filing/workflow/reuse.go#L85) | All seven stale-result cases remove the fingerprint. Every case can pass even if identity and version checks disappear. | Isolate the sidecar miss. For damaged JSON cases keep a matching marker and omit the DB projection so the loader is reached. | Demonstrate that bypassing the corresponding validation breaks each rewritten case. Preserve documented warm SQLite reuse. |
| TEST-03 / T1 | Medium | Open | [Tests][tests] · [`internal/edgar/filing/normalize/view_golden_10q_2026_test.go:29`](../../internal/edgar/filing/normalize/view_golden_10q_2026_test.go#L29) and [`internal/edgar/filing/normalize/view_golden_10q_2026_test.go:85`](../../internal/edgar/filing/normalize/view_golden_10q_2026_test.go#L85) | 24 tracked files total 241,226,439 bytes. Five company passes plus one more scan parse the corpus repeatedly. Each test accepts one qualifying filing per issuer, so individual losses can go unnoticed. | Inventory expected accessions and unique cases before splitting small defaults from opt-in broad coverage. | Remove one expected quarter in a scratch fixture while retaining that issuer. Require failure, then restore and verify the pinned value. |
| TEST-04 | Low | Open | [Tests][tests] · [`internal/edgar/sec/index_reader_test.go:14`](../../internal/edgar/sec/index_reader_test.go#L14) | The skipped local scan opens `internal/data/master.tsv` from package cwd, prints rows and accepts zero matches. | Delete the print-only check after confirming the adjacent deterministic filter case covers the intended behavior. | [Reader test](../../internal/edgar/sec/index_reader_test.go#L52) already checks identity, date, path and EOF. Preserve it and the malformed-row case. |

### Case-level verdicts

[Workflow](../../internal/edgar/filing/workflow/workflow_test.go),
[submission](../../internal/edgar/filing/workflow/submission_test.go)
and [profile](../../internal/edgar/filing/workflow/profile_test.go)
references below use the package `internal/edgar/filing/workflow`.

| File and line | Test | Verdict | Failure caught or missed |
| --- | --- | --- | --- |
| workflow_test.go:32 | TestFilingWorkflowDownloadsFiltersAndReuses | Rewrite | Keep filter and request counts. Add TEST-01. |
| workflow_test.go:86 | TestFilingWorkflowAccessionList | Keep | A missing selection must fail before any request. Duplicates and co-filers cannot trigger extra requests. |
| workflow_test.go:142 | TestFilingWorkflowNoopLeavesMissingAndCompressedSourcesUntouched | Keep | Detects downloads, gzip normalization and output creation during preview. |
| workflow_test.go:194 | TestFilingWorkflowContinuesAfterDownloadFailure | Rewrite | Keep the failed-first case. Verify the surviving accession in SQLite and use matching filenames. |
| workflow_test.go:222 | TestProcessLocalFilingsProcessesAvailableUnprocessedRecords | Rewrite | Keep missing-source skip and repeat behavior. Read the surviving key and value too. |
| submission_test.go:42 | TestProcessingSummaryBoundsBatchFailure | Keep | Error aggregation must retain counts without unbounded examples. |
| submission_test.go:74 | TestProcessingReuseAndForce | Keep | Reuse must leave the parsed artifact untouched. Forced processing must refresh it. |
| submission_test.go:110 | TestProcessingRetriesCompatibilityViewWrite | Rewrite | First-time failure is covered. Add the pre-existing row case from B. |
| submission_test.go:140 | TestProcessingInvalidatesStaleResults | Rewrite | TEST-02 masks distinct causes with one common miss. |
| submission_test.go:194 | TestProcessingUsesCanonicalFilerAndRelativeSource | Keep | First filer outranks header CIK and accession prefix. Add EDGAR-06 in reporting. |
| submission_test.go:222 | TestProcessingNoop | Keep | Planned, reused and forced previews leave output untouched. |
| submission_test.go:256 | TestProcessingRetainsDiagnosticResults | Keep | Broken XML and references remain failures on reuse. |
| submission_test.go:287 | TestLocalProcessingContinuesAfterFailure | Keep | Bad local input cannot suppress a valid sibling. Cancellation stops work. |
| profile_test.go:11 | TestProcessSubmissionPublishesRegisterProfile | Keep | Reuse can restore missing Register evidence and preserve the correct profile. |
| [Selection](../../internal/ingest/edgar/selection_test.go#L8) | TestSelectionDecision | Keep | Form and membership policy. Add a separate delivery test for A. |
| [Commit](../../internal/edgar/filing/store/store_test.go#L246) | TestSaveViewsRollsBackDividendReplacementOnFilingError | Keep | A failed filing must preserve prior dividends. |
| [Parser](../../internal/edgar/parser/submission_reader_test.go#L383) | TestSubmissionMultipleInstancesKeepReferenceScopes | Keep | Independent XML instances must keep their fact references separate. |
| [Master scan](../../internal/edgar/sec/index_reader_test.go#L14) | TestReadMasterTSVByFormType | Delete candidate | TEST-04. The adjacent reader test proves the filtering result. |

No test was changed. Preserve distinct parser regressions, real SQLite,
local HTTP and queue fixtures. Require a failing control before replacing
any check. Keep [T2][testing] separate from fixture work.

## Engineering and documentation

[Documentation procedure](documentation-audit-plan.md#current-review-procedure)
· [cleanup plan][cleanup] · [engineering index](../README.md#audits).
The draft guides are proposals. Their unanswered questions do not count
as implementation violations.

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| ENG-01 | Medium | Open | [Lint target](../../Makefile#L69) · [`internal/register/model.go:94`](../../internal/register/model.go#L94), [`internal/register/submissions.go:24`](../../internal/register/submissions.go#L24), [`internal/web/handlers/register/handlers.go:66`](../../internal/web/handlers/register/handlers.go#L66) | Direct golangci-lint reported 35 issues. The target cannot pass as configured. Some reports concern SEC wire names or a path after canonical CIK validation. The diagnostic alone does not establish an exploitable defect. | Triage by behavior. Start with unused Register helpers, preserve actual SEC keys and review analyzer assumptions before changing contracts. | Rerun lint without fixes and the Register and HTTP suites. No suppression proposed. |
| ENG-02 | Low | Open | [Strict UI check](../../internal/web/site/uicheck_test.go#L11) · [`internal/web/site/static/css/chopstick.css:593`](../../internal/web/site/static/css/chopstick.css#L593) | Optional strict mode fails on the logo spacer width and height of 24px. Ordinary tests pass. | Use the existing spacing convention while preserving alignment. | Rerun the strict check and compare rows with and without logos. |
| DOC-01 / A1 | Medium | Open | [CLI §1][cli] vs [architecture lines 32–35](../../docs/architecture.md#source-tree) | Readers receive conflicting instructions about who renders reports. See CLI F11, F14 and F16. | Align the architecture description with approved CLI ownership when A2 is reviewed. | Trace status from command to operator and verify both guides agree. |
| M12 / A5a | Low | Open | [Placement][placement] · [architecture](../../docs/architecture.md), [development](../../docs/development.md), [benchmark](../../docs/edgar/json-benchmark.md), [PDF list](../../scripts/docs-pdf.sh#L74) | Operator chapters include engineering setup and dated investigations. PDF assembly imports them too. | Split according to the inventory below, preserving functional limits and evidence. | Check incoming links, anchors and PDF order together after each move. |
| DOC-02 | Low | Open | [Reporting](README.md) · [old O4 and O5](handler-audit-results.md#findings) lines 63–64 | Historical links target lines 168 and 72 past the ends of current ownership handlers and actions. The follow-up links still locate the fixes. | Preserve the original findings and pin references to available historical evidence or identify the old snapshot explicitly. | Verify line bounds as well as file existence, without rewriting the historical observation. |
| DOC-03 | Low | Open | [CLI §3][cli] · [`Makefile:24`](../../Makefile#L24) vs [`Makefile:70`](../../Makefile#L70) | Make help promises lint auto-fixes. The lint command lacks `--fix`. Generation is a separate prerequisite. | Describe the existing check accurately. | Compare `make help` with the lint recipe. Do not enable automatic edits as a documentation fix. |

### Architecture and draft decisions

- **A1–A2.** Keep [service ownership][arch]. Acquisition owns the raw file,
  processing owns projection, Register owns cross-store holder preparation
  and web owns presentation. Keep process and viewing independent of the
  gateway. The [startup guard](../../cmd/chop/boundary_test.go#L15),
  worker isolation and viewer-without-services tests passed. The remaining
  boundary issues are in the CLI table. Clarify which archive failures
  can yield partial answers before publishing the design goals.
- **A3.** The [Go draft](../go-rules.md) fits serial download and replay.
  [Ingest](../../internal/ingest/run.go#L36) waits for workers and imports.
  [Process](../../internal/process/run.go#L50) waits for both roles.
  [Price interfaces](../../internal/ingest/prices/sync.go#L31) represent
  real fetch and retained-batch behavior, exercised by [offline
  recovery](../../internal/ingest/prices/sync_test.go#L192). No additional
  abstraction or concurrency justified. [Lint](../../.golangci.yml)
  excludes some print errors, so a clean lint result alone would miss F16.
- **A4.** Use the holder decision and calendar status examples already in
  [handler guidance](../handler-rules.md). Include the N2 distinction
  between a repository miss and an operational failure.
- **A5.** Adopt a move check covering incoming links, anchors, source
  lines, PDF inputs and owner. The
  [maintenance draft](../documentation-rules.md) still asks which checks
  should become routine.
- **A6–A8.** Index totals agree with the historical reports. Carry the
  current statuses into future approved updates. Review draft decisions
  before publication. The 22 unchecked checklist steps and 14 archive
  rows are planning records, not 36 independent defects.

### A5a · disposition of all 36 docs

Names omit `.md`. This is a placement review. Detailed behavior checks
covered the workflows above. Dated research was not repeated.

| Group | Files | Proposed disposition |
| --- | --- | --- |
| Operator and feature guides (12) | index, cheat-sheet, cli-reference, calendar, ecb-ingest, market-inspection, news, outbound-gateway, ownership-corporate-actions, ownership-portfolios, ownership-scope, register | Keep acceptance, output, recovery hints and limitations. Extract developer-only material. |
| Root engineering (3) | architecture, development, templ-vscode | Move technical content to engineering and preserve setup requirements in the operator guide. |
| Root evidence (5) | ipo-spinoff-sizing, master-index-performance, ownership-plan, ownership-review, register-import-notes | Move dated evidence and closed tasks with the relevant review. Retain current behavior and provenance links. |
| Mixed (1) | russel | Keep supported ETF inputs and exclusions. Keep future membership decisions in RU1–RU4. |
| EDGAR specifications (10) | 10-K, 10-Q, 8-K, dividends, filing-view, index, parser-xbrl-reader, sec-xml-encoding, taxonomy, validation | Keep supported formats, commands, examples, diagnostics and limitations. Extract parser implementation notes. |
| EDGAR mixed (3) | data-quality, sec, taxonomy-linter | Keep current policy, source references and report semantics. Separate historical reviews and baseline evidence. |
| EDGAR evidence (2) | json-benchmark, xbrl-parsing-error-fix | Retain measurements and incident history under engineering. Keep the observable limitation in the parser specification. |

### A6a · archive and root notes

The [archive inventory](../../cleanup-plan.md#a6a-retire-zdocs) names all
27 files. The following groups cover the same files. These are proposed
destinations based on scope and incoming dependencies. Unique historical
evidence needs content comparison before deletion.

| Files, omitting extensions where clear | Disposition and retirement check |
| --- | --- |
| corp-cal, zzz-corporate-calendar, priority-queue | Calendar and C1–C3, serial priority scenario in I1. Replace TODO source links before retiring notes. |
| daemon-pipeline-plan, plan2, architecture-diagram-to-be-v4.svg, man-page.MD | Compare with current services and CLI. Retire outdated launch and schema examples after extracting any remaining decisions. |
| ipo-spinoff, news-classification | Keep candidate rules in News. Separate proposed classification from current behavior. |
| ownership-plan, ownership in archive | Preserve disclosure limitations and distinct evidence with the [ownership audit](ownership/README.md). Keep the separate active plan traceable. |
| plan-register-indexes, register, plan-register, register-consolidation-plan | Preserve identifier and effective-date questions under R1–R2. Retain existing Register snapshot rules. |
| etf, providers, plan-multi-market, edgar-mirror-plan | Record ETF gaps under RU1–RU4 and separate exchange and archive proposals under [roadmap][road]. |
| return-tracking, viewer-spec | Compare proposed calculations and routes with portfolio and Graphviewer proposals. |
| taxonomy-tuner, taxonomy-validation-report | Preserve the X2 evidence requirement and current validation output separately. Update incoming links. |
| babushka, go-proxy-app-followup | Keep local HTMX and gateway requirements separate from external project requests. |
| browser-debug-check.mjs, README | Script assumes local 8083 and macOS Chrome. Move it with its callers only after verification. Retire the index last. |

The root [catch-up note](../../sunday-29-12-todo.md) records completed
acquisition. O1 still needs an independent coverage window. The root
[CIK note](../../zz-Russel.md) is proposal material referenced by RU2.
Keep its provenance until reviewed. Neither file is an additional backlog.

## Backlog reconciliation

Keep one owner per task. Link work to the existing item when implementing
a fix. The following accounts for all 25 IDs without changing priorities
in the source backlog.

| Tasks | State and next verification |
| --- | --- |
| [P1, P2][prices] and [R1](../../TODO.md#register-and-ownership) | P1 confirmed. P2 depends on guardrails for combined and separate syncs. R1 needs dated SYY evidence and a decision about conflicting same-day snapshots. |
| [R2, O1, O2](../../TODO.md#register-and-ownership) | Official membership dates and legacy forms remain postponed. O1 awaits an archive covering 2026-12-31. Recheck both quarters after the unrestricted interval check. No replay inferred from this audit. |
| [RU1–RU4](../../TODO.md#russell-constituents) | Deferred until authoritative lists and reviewed identifier evidence exist. Compare additions and removals separately from weight changes before publishing validated revisions. ETF price selection alone proves no official coverage. |
| [M1, M2][market] | Weekday estimates and a seven-day heuristic in [market inspection](../../docs/market-inspection.md#synchronization-and-coverage) leave M1 open. Require a dated venue calendar before automatic repairs. M2 needs a decision on stale lists, delistings and invalid prices. |
| [D1, D2][market] | Deferred under the accepted read consistency policy. See database scorecard. |
| [I1](../../TODO.md#ingestion-and-calendar) | The [on-demand path](../../internal/ingest/on_demand.go) shares the downloader. Verify interactive ordering and retained pacing after delivery reliability is fixed. |
| [C1–C3](../../TODO.md#ingestion-and-calendar) | [Retrying incomplete work](../../internal/register/calendar_test.go#L193) does not establish a correction path for a completed extraction. C1 remains. Defer new evidence and automation until corrections preserve Register history. |
| [T3, T4, X1][testing] | T4 review and negative control supplied here. Incorporate EDGAR-03 and TEST-01 in T3. Update both callers together while preserving X1 diagnostic output. |
| [T1, T2][testing] | T1 follows verified workflow coverage. Keep history changes deferred until fixture replacement and separate coordination. |
| [X2][testing] | External tuner still proposed. Retain evidence and human review before any registry change. |
| [CLI1](../../TODO.md#in-the-future) | Defer new exit codes pending caller compatibility. F2 and F3 fit the existing 0/1 contract. |

The [roadmap][road] remains separate. Fault injection remains last,
after the backlog is clear and other roadmap items are implemented.
The isolated regression probes here add no infrastructure.

## Verification record

| Check | Result |
| --- | --- |
| Go 1.27.5, `go test -mod=readonly -count=1 -json ./...` | Passed. 461 top-level tests passed, four skipped. 52 packages ran tests, 23 had none. The service fixtures used temporary databases and local HTTP and JetStream only. |
| Same suite with `CHOPSTICK_UI_WARNINGS_AS_ERRORS=true` | One failing test, `TestUISources`, two dimensions under ENG-02. |
| `CHOP_CHART_BROWSER=1 go test -mod=readonly -count=1 -run '^TestChartInBrowser$' ./internal/web/components/chart` | Passed separately with a local page and isolated headless Chrome profile. |
| Other skips | `TestReadMasterTSVByFormType` lacked its local file. `TestCompanyOwnershipSample` and `TestSharesOutstandingSample` lacked opt-in sample data. No live substitutes. |
| `go list -mod=readonly ./...` and temporary builds of both binaries | Passed. Compared the 51 leaf help calls from the [reference](../../docs/cli-reference.md) with long flags. Checked forex start/end and price from aliases against Kong tags. Reviewed [Air](../../.air.toml), [Make](../../Makefile) and [startup](../../setup-dev.sh#L196) callers. |
| `.tools/bin/sqlc compile` and `.tools/bin/sqlc diff` | v1.31.1 compiled and produced no diff. Scratch DDL and polling diagnostic queries ran successfully. |
| `golangci-lint run --timeout=4m ./...` | v2.16.0 reported 35 issues across 13 linters. Eight JSON naming, five gosec, four unused and four maintainability reports account for 21. No automatic fixes. |
| Shell, archive and documentation | All 13 tracked shell files passed `bash -n`. `node --check zDocs/browser-debug-check.mjs` passed. All 30 PDF inputs exist. Checked nonarchive Markdown paths, heading targets and source line bounds. Two old out-of-range links under DOC-02. No PDF build or archived browser session. |
| Negative controls | Go overlays exercised EDGAR-01, EDGAR-02 and N2. Scratch CLI and SQLite fixtures exercised EDGAR-03–06, M03 and M05. Failures describe the reviewed baseline. No probe was added to the suite. |

### Decisions still needed

1. How should operators establish an issuer succession and amend an
   existing same-day snapshot? Until then, avoid inferring succession
   from feed order.
2. For joint filings, should an issuer-filtered report expose both the
   selected and canonical CIK? Preserve the accession in either case.
3. Which custom storage layouts need cross-command support, and may the
   terminal renderer use the shared viewer URL helper? These choices can
   wait for the respective CLI review.

## Suggested commit order

Each row is a reviewable change with its own verification. Where a row
lists independent fixes, keep separate commits per ID. Attach safeguards
to the corresponding fix and recheck the open finding before closing it.

| Order | Scope | Acceptance check |
| --- | --- | --- |
| 1 | EDGAR-01 · retain failed selection handoffs | Rejected publish fails the drain. Retrying delivers once. |
| 2 | EDGAR-02 · publish reuse eligibility after success | Replacement fixture B and existing rollback tests pass. |
| 3 | EDGAR-03 and TEST-01 · enforce indexed identity | Wrong body fails. Correct accession, FY2024 revenue and reuse pass. |
| 4 | EDGAR-04, EDGAR-05, EDGAR-06 · repair coverage | One file counts once, empty input requests acquisition and joint filers resolve correctly. |
| 5 | M01 and M02 · current index calls, then M03 · selected results | Parse both preview variants. Require a failing wrong-accession and wrong-value control. |
| 6 | F1 and F25 · explicit deletion and cancellation | Omitted confirmation and cancellation preserve temporary targets. |
| 7 | F3, F2, N2 · report failures at the correct boundary | Quiet diagnostics, joined exit status and absent News item regressions pass. |
| 8 | M05, M04, P1 · protect identity before changing combined sync | Resolve R1 policy first. Verify both orders, retained history and skipped ticker reporting. |
| 9 | F9, F10, F27, F36 · shutdown and cleanup | Held requests, idle sockets, busy queue and failed close cases pass. |
| 10 | Remaining CLI rows grouped by command | Preserve compatible aliases, precedence, help, streams and worker startup. |
| 11 | TEST-02–04, ENG-01–02 and documentation work | Isolate stale cases before pruning fixtures. Verify lint, strict UI, links and chapter ownership. |

[repo]: ../../AGENTS.md
[tests]: ../../AGENTS.md#tests
[placement]: ../../AGENTS.md#documentation-placement
[arch]: ../../docs/architecture.md#edgar-handoff
[cli]: ../cli-rules.md
[db]: ../database-conventions.md
[persist]: ../../docs/edgar/parser-xbrl-reader.md#persistence-and-reuse
[selection]: ../../docs/edgar/index.md#select-filings-by-accession
[small]: ../../internal/edgar/filing/workflow/test_helpers_test.go#L12
[transfer]: ../../internal/ingest/edgar/submission.go#L58
[retry]: ../../internal/edgar/filing/workflow/submission_test.go#L110
[reports]: ../../internal/edgar/filing/report/report_test.go#L19
[validation]: ../../docs/edgar/validation.md#expected-set-coverage
[repeat]: database-follow-ups.md#original-findings
[resume]: ../../cmd/chop/ownership_resume_test.go#L29
[market]: ../../TODO.md#database-and-market
[prices]: ../../TODO.md#prices-cli
[testing]: ../../TODO.md#testing-and-taxonomy
[cleanup]: ../../cleanup-plan.md
[road]: ../../roadmap/README.md
[published]: ../../internal/ingest/edgar/polling/store/schema_test.go#L11
[finite]: ../../internal/ingest/forex/internal/store/schema_test.go#L35
