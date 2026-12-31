# Test effectiveness audit

## CLI startup and filing previews

**38 · TEST-06a, TEST-06b, TEST-06c · 2026-12-31 · Resolved.**
Rechecked the [CLI baseline](#cli-test-baseline) at `8a3665d` using the
[test criteria](test-audit.md). The six original tests passed. Five
temporary Go overlays also passed. The revised tests rejected all five.

- **TEST-06a.** The [startup case][start38] now runs setup for polling
  and starts processing with invalid ingest settings and a missing custom
  analysis path. It caught exit 0, a wrong setup command and an unwanted
  database file. [The existing helper][exit38] requires exit 1 and empty
  stdout. The diagnostic must identify the path and `chop setup --analysis`.
- **TEST-06b.** [Index filtering][filter38] and [preview safety][noop38]
  already cover selection and cached submissions. The [CLI case][plan38]
  now catches a dropped CIK and a modified master index. Two issuers
  produce one planned filing for a match and zero for an unknown CIK.
- **TEST-06c.** Removed three name-only cases after verifying the existing
  checks for [backfill defaults][back38], [ingest status][ing38] and
  [artifact confirmation][clean38]. The other 24 cases still pass.

The temporary binary also reported each missing database before readiness
and preserved the entire preview tree. All 53 selected command tests and
three related SEC and workflow tests passed. Skipped 18 listener and
JetStream tests. Formatting and changed-line `wsl_v5` passed. No production
changes. Other CLI test proposals were outside this pass.

[start38]: ../../cmd/chop/workers_test.go#L14
[exit38]: ../../cmd/chop/main_test.go#L659
[filter38]: ../../internal/edgar/sec/index_reader_test.go#L11
[noop38]: ../../internal/edgar/filing/workflow/workflow_test.go#L234
[plan38]: ../../cmd/chop/config_test.go#L324
[back38]: ../../cmd/chop/main_test.go#L581
[ing38]: ../../cmd/chop/ingest_test.go#L124
[clean38]: ../../cmd/chop/main_test.go#L239

## Recovery across failed writes and restarts

**34 · TEST-08a, TEST-08b · 2026-12-31 · Resolved.** At `cd23eb4`, the
[outbox test][out34] accepted three independent Go overlays that marked
the wrong message published, changed the event ID or changed the payload.
It now catches each. After the first acknowledgment and second failure,
reopening SQLite and retrying delivers only the second accession with
its original event ID. The queue is then empty.

The [replacement test][replace34] previously accepted a write to SQLite
before JSON. It now catches the premature date `20250201` while dividend
output is blocked. The stored date stays `20250131` until a successful
retry. A failed forced replay keeps the last successful date.

All 37 polling, workflow and store tests passed offline. The tests used
temporary databases and a local publisher. No broker was involved.
Formatting and changed-line `wsl_v5` checks passed.

[out34]: ../../internal/ingest/edgar/polling/outbox_test.go#L38
[replace34]: ../../internal/edgar/filing/workflow/submission_test.go#L216

## Quarterly evidence and duplicate facts

**33 · TEST-07a, TEST-07b · 2026-12-31 · Resolved.** At `9523b44`, the
[quarterly test][q33] passed after independently changing USD to EUR,
the April report date to July or the selected issuer. It rejected an
incorrect amount. It now rejects all four changes.

The [duplicate test][dupe33] passed three temporary Go overlays that
kept the last fact, preferred the lower ID or ignored nil status. The
revised test rejected each. Both input orders yield 1000001 in summary
and balance sheet, ahead of rounded 1000000. A nil fact cannot displace
that exact amount.

All 36 parser and normalization tests selected offline passed. The
optional corpus was absent. Changed lines passed `wsl_v5` and formatting
checks. Production code and stored fixtures stayed unchanged.

[q33]: ../../internal/edgar/filing/normalize/view_golden_10q_2026_test.go#L16
[dupe33]: ../../internal/edgar/filing/normalize/view_test.go#L113

## Ratios across issuers

**32 · EDGAR-11 · 2026-12-31 · Resolved.** At `22c20f6`, the
[current ratio check][current32] returned 1.67x for current assets of
150 and current liabilities of 90 from different issuers in one instance.
It also returned 1.67x for matching numbers under different schemes.

[Ratio selection][scope32] now requires matching, nonempty XBRL entity
identifiers and schemes. All eight XML controls passed. The three valid
pairs retained 1.67x, including a pair in separate instances. The other
five kept both source amounts and omitted the ratio. Two further controls
with an empty identifier or missing scheme withheld the ratio as well.
The [equity fallback][equity32] retained the valid 0.67x result.
The six [liabilities checks](#liabilities-across-instances) still passed.

The [unit test fixture][page32] lacked issuer metadata. Adding its CIK and
scheme restored the 40.00% margin for USD. Unresolved units still suppress
the margin. Ran `go test -mod=readonly -count=1` on `./internal/edgar/parser`,
`./internal/edgar/filing/...` and `./internal/web/handlers/filings`.
All 102 selected tests passed. Changed Go lines passed `wsl_v5`. The
opt-in corpus and live NVIDIA smoke test were excluded. No live replay.

[current32]: ../../internal/edgar/filing/normalize/statements_test.go#L71
[scope32]: ../../internal/edgar/filing/normalize/statements.go#L308
[equity32]: ../../internal/edgar/filing/normalize/statements_test.go#L123
[page32]: ../../internal/web/handlers/filings/handlers_test.go#L451

## Liabilities across instances

**31 · EDGAR-10 · 2026-12-31 · Resolved.** At `f6c3883`, the
[Build regression][liability31] reproduced liabilities of 60 from
one issuer's total of 150 and another's equity of 90. Both documents
used the same context ID, USD and instant. The [selection check][guard31]
now requires one XBRL instance as well as one context. Both reported
amounts remain visible. Only the shared context produces 60.

Six temporary XML checks based on the [April excerpt][apr28] confirmed
the result, including separate instances for the same issuer, distinct
contexts within one instance and different currencies. All 101 selected
parser, filing and filing-page tests passed with `-mod=readonly -count=1`.
The opt-in corpus and live NVIDIA smoke test were excluded. Normalization
passed `wsl_v5`. No live replay. Existing stored views were untouched.

[liability31]: ../../internal/edgar/filing/normalize/statements_test.go#L9
[guard31]: ../../internal/edgar/filing/normalize/statements.go#L194

## Ingest and recovery baseline

**29 · TEST-08 · 2026-12-31 · `3f95f42`.** Reviewed EDGAR discovery
through publication, then local filing processing through SQLite, using
the [test criteria](test-audit.md) and [transaction rules][tx29]. Two
new gaps in existing tests. No persisted result defect reproduced.
The application and tests were clean and unchanged.

### Retry and persistence findings

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| TEST-08a | Medium | [Resolved](#recovery-across-failed-writes-and-restarts) | [Outbox][tx29] · [failure case][out34] · [publish loop](../../internal/ingest/edgar/polling/outbox.go#L34) | A single pending count cannot distinguish a lost second message from a repeated first message. | Extend the failure case to acknowledge A, reject B, reopen and retry. | Require B's accession and event ID on retry, then an empty queue. |
| TEST-08b | Medium | [Resolved](#recovery-across-failed-writes-and-restarts) | [Analysis][tx29] · [replacement case][replace34] · [write order](../../internal/edgar/filing/workflow/persistence.go#L61) | The test checks the stored replacement only after retry. Publishing the new amount before a failed JSON write could pass once retry repairs the state. | Read the existing projection immediately after the failed replacement. | Verify the old filing date before retry and retain the existing checks for the new date afterward. |

### Recovery controls

Used two [quarterly inputs](#parsing-and-normalization-baseline), A ending
in `000090` and B in `000137`. Inspected SQLite after closing and reopening.

- **Polling.** A malformed CIK on the second discovery left zero catalog
  and outbox rows. A, B, A queued two. A local publisher accepted A then
  rejected B. In a separate run it accepted B but canceled the context
  before the acknowledgment could be stored. After rediscovery in reverse
  order, only B remained pending in both runs. Retry sent only B with the
  original event ID. A second flush sent nothing. Both rows retained
  publication timestamps and no error. A consumer can see B twice when
  cancellation follows delivery. Broker deduplication was outside scope.
- **Analysis.** Ran `chop parse` with two explicit files in a temporary
  root. Missing A produced exit 1 and persisted B. Blocking the dividend
  JSON write for A left only B. Retry processed A and reused B. Repeating
  A twice with B reused three inputs. Forced replay processed two. Each
  successful run left exactly A and B with their expected USD totals.
  Changed A from 262372000000 to 262373000000 in a copy. The same blocked
  write preserved both old amounts. Retry changed only A.

### Recovery case verdicts

| Test and source | Verdict | Failure caught or change proposed |
| --- | --- | --- |
| [TestPublishFailureLeavesOutboxPending][out34] | Rewritten in 34 | Checks the retried accession, event ID and empty queue after restart. |
| [TestRecordDiscoveriesCreatesOneOutboxMessagePerAccession](../../internal/ingest/edgar/polling/outbox_test.go#L94) | Keep | Covers duplicate paths across CIKs and one publication per accession. |
| [TestOutboxPreservesAcknowledgedRows](../../internal/ingest/edgar/polling/store/schema_test.go#L11) | Keep | Late updates must preserve the stored acknowledgment. |
| [TestRetryWorkFailuresResetsBeforeDelivery](../../internal/ingest/edgar/polling/failures_test.go#L114) | Keep | A worker's new failure must survive the return from publication. |
| [TestFailedReplacementCannotReusePriorProjection](../../internal/edgar/filing/workflow/submission_test.go#L173) | Rewritten in 34 | Checks the previous date before retry for changed and forced inputs. |
| [TestSaveViewsRollsBackDividendReplacementOnFilingError](../../internal/edgar/filing/store/store_test.go#L246) | Keep | A failed filing write must preserve both dividend JSON and queryable rows. |
| [TestE2ECoverageRequiresTheSelectedAccession](../../internal/edgar/filing/workflow/submission_test.go#L473) and [TestLocalProcessingContinuesAfterFailure](../../internal/edgar/filing/workflow/submission_test.go#L537) | Keep | Rejects unrelated coverage and checks the surviving filing's revenue. |

Ran `go test -mod=readonly -count=1` on `./internal/ingest/edgar`,
its `polling/...` packages and the filing `workflow` and `store` packages.
All 61 selected tests passed, including the [M03 and TEST-05
checks](#selection-and-persistence), TEST-01 reuse and TEST-02 stale
results. Excluded the four Atom listener cases. No live service, broker
or full pipeline run. Other prior findings remain unverified.
[Proposals](../../TODO.md#code-and-test-reviews) await review.

[tx29]: ../database-conventions.md#provisioning-and-transaction-boundaries

## Parsing and normalization baseline

**28 · TEST-07 · 2026-12-31 · `3f95f42`.** Followed the
[test review](test-audit.md) from SEC submission through `ParseSubmission`
and `normalize.Build` to the summary, balance sheet and ratios. Two new
calculation defects and two test gaps. The application and tests were
clean and unchanged. No evidence about the prevalence in live filings.

### Calculations across issuers

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| EDGAR-10 | High | [Resolved](#liabilities-across-instances) | [Local IDs](../../docs/edgar/parser-xbrl-reader.md#L83) · [Shared instant](../../docs/edgar/filing-view.md#L90) · [statements.go:194](../../internal/edgar/filing/normalize/statements.go#L194) | Two documents reuse `c-15`. The view reported liabilities of 60 by subtracting another entity's equity. | Require the same source instance and instant context for both operands. | [Build regression][liability31]. Omit the derived row for the split case below. Preserve both source facts and the single-context result of 60. |
| EDGAR-11 | High | [Resolved](#ratios-across-issuers) | [Evidence](../design-goals.md#correctness-when-evidence-is-incomplete) · [selection](../../internal/edgar/filing/normalize/statements.go#L35) · [ratioValues](../../internal/edgar/filing/normalize/statements.go#L308) | Date and unit match across issuers. The view reported a current ratio of 1.67x even with distinct contexts in one document. | Check that the selected operands belong to the same entity before calculating the ratio. | [Build regression][current32]. Withhold the mixed ratio. Retain 1.67x for a valid pair. |

Used the [April excerpt][apr28] as a template. Kept the header, USD and
2025-04-30 instant. Replaced the asset facts with these synthetic inputs.
In each split pair CIK `0000104169` supplies 150 and `0000999999` supplies
90. Both XML instances parsed completely, with distinct entities and no
diagnostics. Neither entity supplied enough facts to derive either result.

| Pair of US GAAP facts | One context, one issuer | Separate instances, both `c-15` | Separate instances, `c-15` and `c-16` |
| --- | --- | --- | --- |
| LiabilitiesAndStockholdersEquity, StockholdersEquity | 60 | **60** | Omitted |
| AssetsCurrent, LiabilitiesCurrent | 1.67x | **1.67x** | **1.67x** |

Changing only the second measure to EUR suppressed both calculations.
Two unresolved unit references suppressed the ratio and produced two
diagnostics. This rechecks the unit protection in
[EDGAR-08](repository-audit-results.md#filing-identity-and-financial-evidence).
The entity defects are separate. No web or history check in this pass.

### Parser and normalization tests

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| TEST-07a | Medium | [Resolved](#quarterly-evidence-and-duplicate-facts) | [Source evidence](../../docs/edgar/filing-view.md#L60) · [quarterly check](../../internal/edgar/filing/normalize/view_golden_10q_2026_test.go#L33) | The right number survives a change in currency, header period or context entity. The assertion still passes. | Extend the two existing cases to check reporting date, USD and the entity of the selected fact. | Reuse the three controls below. Each should fail independently. |
| TEST-07b | Low | [Resolved](#quarterly-evidence-and-duplicate-facts) | [Test criteria](test-audit.md#review-one-risk-at-a-time) · [view_test.go:113](../../internal/edgar/filing/normalize/view_test.go#L113) | The order test supplies the winner last, with better precision and a lower ID. Always keeping the last fact passes. | Check the same two facts in both orders with precision and ID pointing to different winners. | Both orders must select the exact amount in the summary and statement. |

Read the raw XML independently with ElementTree. Matched header CIK and
report date to contexts, excluded segments and resolved measures by ID.

| Source | Instant | USD assets | Excluded alternative |
| --- | --- | --- | --- |
| [April][apr28] | 2025-04-30 | 262372000000 | US segment 150796000000 |
| [July][jul28] | 2025-07-31 | 270837000000 | Prior year 254440000000 |

Ran the unchanged quarterly test binary against temporary copies. It failed
when the total changed by a million, its instant moved back a year or only
the segment remained. It passed after each separate change to EUR, a July
header date or a different context CIK. These are assertion limits.
A second probe gave fact `a` value 1000000 with decimals -6 and fact `b`
value 1000001 with decimals INF. Both orders selected 1000001 in both views.

| Test and source | Verdict | Failure caught or change proposed |
| --- | --- | --- |
| [TestXBRLSourceValues](../../internal/edgar/parser/xbrl_reader_test.go#L12) | Keep | Detects precision loss and confusion between zero and nil. |
| [TestSubmissionMultipleInstancesKeepReferenceScopes](../../internal/edgar/parser/submission_reader_test.go#L383) | Keep | Checks distinct occurrences and the second document's identity. EDGAR-10 and EDGAR-11 arise downstream. |
| [TestLiabilitiesRequireOneInstanceAndContext][liability31] | Rewritten in 31 | Replaced both row-only checks with a filing view check that retains instance identity for EDGAR-10. |
| [TestQuarterlyAssetsUseCompanyTotalAtReportDate][q33] | Rewritten in 33 | Checks the amount, issuer, reporting date and unit with segment and prior-year alternatives. |
| [TestBuildSelectsDeterministicDuplicateFact](../../internal/edgar/filing/normalize/view_test.go#L11) | Keep | Compares summary and statement with a less preferred concept and a segment. |
| [TestBuildSelectsDuplicateFactIndependentOfEncounterOrder][dupe33] | Rewritten in 33 | Checks both orders through Build and tests nil handling separately. |

Ran `go test -mod=readonly -count=1` on `./internal/edgar/parser` and
`./internal/edgar/filing/normalize`. All 36 selected tests passed.
[TEST-03](#december-30-quarterly-fixtures) still runs both excerpts.
The 24-file opt-in corpus was absent and skipped. No downloads.
Other prior findings remain unverified. [Proposals][next28] await review.

[apr28]: ../../internal/edgar/filing/normalize/testdata/0000104169-25-000090.txt#L44
[jul28]: ../../internal/edgar/filing/normalize/testdata/0000104169-25-000137.txt#L37
[next28]: ../../TODO.md#code-and-test-reviews

## CLI test baseline

**27 · TEST-06 · 2026-12-31 · `3f95f42`.** Applied the
[test criteria](test-audit.md) to CLI parsing, previews, selection and
worker startup. Compared the
[prior CLI checks](cli-iaudit-findings.md#december-29-recheck) and
[command contract](../cli-rules.md). Two gaps and one cleanup opportunity.
No CLI defect reproduced. Other CLI findings remain unverified.
Reviewed a clean revision. No changes to code or tests.

### CLI findings

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| TEST-06a | Medium | [Resolved](#cli-startup-and-filing-previews) | [Startup](../cli-rules.md#5-settings-and-defaults) · [startup][start38] | A path alone satisfies the assertion. Losing the setup hint or reporting success at the process boundary would escape it. | Check one missing database through the executable in the existing startup workflow. | Require exit 1, the path, the matching setup command and no database creation. |
| TEST-06b | Medium | [Resolved](#cli-startup-and-filing-previews) | [Previews](../cli-rules.md#3-kong-and-command-compatibility) · [config_test.go:324](../../cmd/chop/config_test.go#L324) | The selected filing is the only row. Ignoring the CIK still gives one. Counting root entries misses writes under the cache. | Add a second issuer to the existing fixture and compare the retained input before and after. | Selecting one issuer must plan one filing and a missing issuer zero. Both preserve the cache. |
| TEST-06c | Low | [Resolved](#cli-startup-and-filing-previews) | [Duplication](test-audit.md#review-one-risk-at-a-time) · [main_test.go:25](../../cmd/chop/main_test.go#L25) | 21 of 27 cases stop at the command name. Some repeat stronger checks, while others protect aliases and defaults. | Trim only the three rows with named replacements. | Run the named replacements and preserve the unique invocations. |

### CLI case verdicts

| Test and line | Verdict | What to preserve or change |
| --- | --- | --- |
| [TestKongParsesCommandHierarchy](../../cmd/chop/main_test.go#L25) | Removed three rows in 38 | Plain `backfill` is parsed by [TestEnvironmentDefaultsReachKong](../../cmd/chop/main_test.go#L581). [TestIngestStatusReadsLocalCoverage](../../cmd/chop/ingest_test.go#L124) checks the selected set and report. [TestArtifactsCleanRequiresConfirmationAndMatchingManifest](../../cmd/chop/main_test.go#L239) executes cleanup with and without confirmation. Preserve default commands, aliases, repeated options and the doctor dry-run spelling. |
| [TestArtifactsCleanRequiresConfirmationAndMatchingManifest](../../cmd/chop/main_test.go#L239) | Keep | Checks both bundles, mismatches, false confirmation and preview despite confirmation. Retains the F1 safeguard. |
| [TestKongParsesPriceCommands](../../cmd/chop/main_test.go#L321) | Rewrite | Combine the three name-only rows with [TestPriceSetSelection](../../cmd/chop/main_test.go#L383). Keep repeated tickers, fetch limits and [omitted versus explicit zero](../../cmd/chop/config_test.go#L52). |
| [TestIngestRunFlags](../../cmd/chop/workers_test.go#L45) | Rewrite | Keep the valid date overriding an invalid environment value, separate database paths and zero interval rejection. Trim unrelated assignments. |
| [TestNoArgumentsSelectHelp and TestForexSelectsHelpWithoutSubcommand](../../cmd/chop/main_test.go#L561) | Rewrite | Check exit and actual help for no args, `forex` and `forex -?` together. The private argument slice could be correct while dispatch fails. |
| [TestProcessingSkipsIngestSettings][start38] | Rewritten in 38 | Checks startup with invalid ingest settings and a missing custom analysis path. |
| [TestIndexAndFilingPreviewsSkipGateway][plan38] | Rewritten in 38 | Verifies selection and retained bytes with logging off and an invalid gateway. |
| [TestOwnershipPreviewSkipsGateway](../../cmd/chop/config_test.go#L259) and [TestSetupInitializesOnlyTheSelectedEDGARDatabase](../../cmd/chop/setup_test.go#L10) | Keep | Preview leaves ownership absent. Explicit setup creates only the selected store. |

### CLI verification

In the [isolated checkout][guard27], generated the ignored templ output
needed to build the CLI. Ran `go test -mod=readonly -count=1` on
`./cmd/...` with the 18 listener and JetStream cases excluded. All 53
selected tests passed, including F1, F28, F29 and F31 checks. The case
verdicts cover the named risks. Other cases remain unclassified.

Used a temporary data path containing a space. Ran `chop process run --verbose`
on an empty root, after `chop setup --polling` and then after
`chop setup --analysis`. Each run exited 1 before readiness. Stderr named
the missing polling, analysis or ownership file and the corresponding
setup command. Each file stayed absent until explicit setup.
[Startup order](../../cmd/chop/worker_startup.go#L73) explains the sequence.

A temporary master index held one 10-K each for CIKs 123 and 456.
`chop filings --noop --log=off` with `--cik=123` and then `--cik=999`
reported one and zero planned filings. The tree and bytes were unchanged.
All three help invocations above returned usage on stdout and exit 0.
See the [CLI follow-up](#cli-startup-and-filing-previews) for TEST-06a–c.

[guard27]: repository-audit-results.md#isolated-execution-on-december-30

## December 30 quarterly fixtures

**23 · T1 / TEST-03 · 2026-12-30 · Resolved.** At `3ac94a9`, running
the ordinary quarterly check without the corpus reported 24 missing
files. All 24 passed after one extra newline changed the checksum of
a temporary copy of `0000104169-25-000090`. The 24 tracked submissions
totaled 241,226,439 bytes across AAPL, COST, MSFT, NVDA and WMT.

The [focused test][focused23] uses [two WMT excerpts][excerpts23]
totaling 3,028 bytes. In separate temporary copies, removing the
consolidated fact left only US segment assets in April and only the
prior year's balance in July. Both failed. Restoring the facts gave
262372000000 USD on April 30 and 270837000000 USD on July 31, 2025.

The [opt-in test][full23] checks all 24 [pinned accessions][manifest23]
against the parser's SHA-256 result. Header, period, unsegmented assets
and concept checks remain, including the COST and WMT exceptions.
A changed copy failed its checksum. An extra filing failed. Omitting
`0000104169-25-000090` still named the accession and April 30, 2025
with four other WMT filings present. All originals passed offline.

The [download script][fetch23] used a temporary loopback gateway. An
empty cache took 24 requests, a complete cache took zero and restoring
one missing file took one. A changed file failed without replacement.
The ordinary Go suite passed in 54 packages in an export with no cache.
The broad test, ownership samples, browser and real NVIDIA smoke check
skipped by default. Bash syntax, `wsl_v5` and `git diff --check` passed.
No live SEC access or history rewrite. See [run instructions][run23].

[focused23]: ../../internal/edgar/filing/normalize/view_golden_10q_2026_test.go#L16
[excerpts23]: ../../internal/edgar/filing/normalize/testdata/
[full23]: ../../internal/edgar/filing/normalize/view_golden_10q_2026_test.go#L53
[manifest23]: ../../golden/golden-10-Q-2026-results.json
[fetch23]: ../../scripts/fetch-10q-corpus.sh
[run23]: ../development.md#quarterly-regression-checks

## December 29 workflow review

Working tree on `7ac9ae6`, including pending decisions. See the
[run record](repository-audit-results.md#verification-on-december-29)
for scope, exclusions and test limits.

[Procedure](test-audit.md) ·
[Previous verdicts](repository-audit-results.md#case-level-verdicts)
· [T3 and T4](#selection-and-persistence) ·
[Handoff](repository-audit-results.md#agent-handoff)

Reviewed all 16 tests in the financial filing workflow and the two
quarterly corpus checks. Checked adjacent selection, reporting and worker
safeguards. The filing workflow and normalization packages passed.
The command package passed all 60 top-level tests in the December 29
rerun with local listeners enabled. Parser internals, live E2E and
manual review of every test elsewhere were outside T4.

### Selection and persistence

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| M03 / T3 | High | Resolved | [Expected population](../../docs/edgar/validation.md) · [scripts/edgar-e2e.sh:60](../../scripts/edgar-e2e.sh#L60), [internal/edgar/filing/report/report.go:162](../../internal/edgar/filing/report/report.go#L162) | The final check accepts any row. In memory, one unrelated accession passed the count while the selected accession returned zero. | Derive the expected accessions independently from the chosen master rows, set, forms and years. Check each against stored views and report misses. Handle joint filers with EDGAR-06. | Fixture with A expected and only B stored must fail naming A. Add A with known revenue 42 USD and retain B. Verify success. An empty population cannot prove a successful E2E run. |
| TEST-05 / T4 | Medium | Resolved | [Observable outcomes](../../AGENTS.md#tests) · [internal/edgar/filing/workflow/workflow_test.go:301](../../internal/edgar/filing/workflow/workflow_test.go#L301), [internal/edgar/filing/workflow/workflow_test.go:334](../../internal/edgar/filing/workflow/workflow_test.go#L334), [internal/edgar/filing/workflow/submission_test.go:374](../../internal/edgar/filing/workflow/submission_test.go#L374) | Continuation and local reuse tests check counts only. A valid neighboring row could satisfy a weaker check of nonempty storage. | Keep failure and reuse assertions. Reuse [checkRevenue](../../internal/edgar/filing/workflow/workflow_test.go#L33) on the surviving accession. Seed unrelated data in one case. | Demonstrate failure with the selected projection omitted while unrelated B remains, then pass on the good result. Preserve cancellation checks. |

**TEST-05 · 2026-12-29.** With only the unrelated projection present,
checkRevenue failed naming the missing accession. After processing the survivor
the continuation, local reuse and cancellation tests passed. Used temporary
fixtures only.

**M03 · 2026-12-29.** The old count accepted unrelated B.
TestE2ECoverageRequiresTheSelectedAccession now checks empty selection, missing
A with B present, and success with both stored and revenue 42 USD. Workflow and
report tests plus Bash syntax passed. Temporary SQLite and jq only, no live
E2E.

The SQL control used the current
[analysis schema](../../internal/edgar/filing/store/sql/schema.sql#L1),
one complete row for `0000000123-24-000001` and expected accession
`0000000123-24-000002`. The script's count was 1. The expected key
count was 0. This proves the predicate defect independently of download
and parser behavior. The
[fixture](../../internal/edgar/filing/workflow/test_helpers_test.go#L12)
uses the first accession with revenue 42. Reverse the two roles when
using that fixture for the implementation test.

### Quarterly corpus

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| TEST-03 / T1 | Medium | Resolved | [Test rules](../../AGENTS.md#tests) · [internal/edgar/filing/normalize/view_golden_10q_2026_test.go:29](../../internal/edgar/filing/normalize/view_golden_10q_2026_test.go#L29), [internal/edgar/filing/normalize/view_golden_10q_2026_test.go:99](../../internal/edgar/filing/normalize/view_golden_10q_2026_test.go#L99) | Both checks enumerate files that happen to exist. One remaining filing can satisfy the issuer check. The 24 files total 241,226,439 bytes and are parsed repeatedly. | Pin expected accessions, periods and distinctive values independently. Share one corpus traversal. Keep broad fixture relocation separate. | In an isolated fixture omit one expected quarter while retaining another for that issuer. Require the missing key, then restore and verify its known value. Do not delete fixtures or rewrite history. |

**TEST-03 · 2026-12-29.** The old submission check passed an isolated 23-file
overlay with four WMT siblings. TestGolden10Q2026ParsedCorpus now fails that
overlay only for 0000104169-25-000090 on 2025-04-30. The full normalize suite
passed, including assets of 262372000000 USD. The manifest pins SEC header
dates and raw unsegmented Assets values for all 24 accessions. Each file is
parsed once. No fixture removed or relocated.

### Case verdicts

Paths below use [workflow](../../internal/edgar/filing/workflow/) and
[normalize](../../internal/edgar/filing/normalize/). The proposed rewrites
retain distinct behavior. No deletion recommended.

| File and line | Test name | Verdict | Failure caught or missed | Reason and proposed change |
| --- | --- | --- | --- | --- |
| workflow_test.go:54 | TestFilingWorkflowDownloadsFiltersAndReuses | Keep | Wrong selected filing or unnecessary fetch | TEST-01 now checks the exact key and revenue on all three passes. |
| workflow_test.go:118 | TestIndexedFilingRejectsWrongCachedAccession | Keep | Cache A contains B | Both indexed callers reject B and recover after correction. |
| workflow_test.go:169 | TestFilingWorkflowAccessionList | Keep | Partial list performs downloads or wrong co-filer selected | Request path, no side effect and deduplication are observable promises. |
| workflow_test.go:225 | TestFilingWorkflowNoopLeavesMissingAndCompressedSourcesUntouched | Keep | Preview mutates cache | Retain absent and compressed cases. |
| workflow_test.go:278 | TestFilingWorkflowContinuesAfterDownloadFailure | Rewrite | Successful count with no usable survivor | TEST-05. Read surviving key and value. |
| workflow_test.go:307 | TestProcessLocalFilingsProcessesAvailableUnprocessedRecords | Rewrite | Wrong warm projection | TEST-05. Keep missing-file skip and inspect the stored view on both runs. |
| submission_test.go:44 | TestProcessingSummaryBoundsBatchFailure | Keep | Many errors flood the summary | Retain total, aggregation and example bound. |
| submission_test.go:76 | TestProcessingReuseAndForce | Keep | Warm read rewrites a file or ignores force | Keep timestamp and absolute path checks. Add the two-path case separately under EDGAR-07. |
| submission_test.go:112 | TestProcessingRetriesCompatibilityViewWrite | Keep | First publication fails and cannot retry | Distinct from replacing an existing projection. |
| submission_test.go:142 | TestFailedReplacementCannotReusePriorProjection | Keep | Prior successful view masks a failed replacement | Verify the updated stored output and recovery. |
| submission_test.go:216 | TestProcessingInvalidatesStaleResults | Keep | Invalid identity or version accepted | TEST-02 separates lost marker from invalid JSON with an empty projection. |
| submission_test.go:277 | TestProcessingUsesCanonicalFilerAndRelativeSource | Keep | Stores under selected co-filer or wrong root | Pair with coverage lookup under EDGAR-06. |
| submission_test.go:305 | TestProcessingNoop | Keep | Preview writes or skips a planned replacement | Check filesystem and repeat behavior. |
| submission_test.go:433 | TestProcessingRetainsDiagnosticResults | Keep | Reuse forgets an extraction error | See [I3 queue and dismissal checks](repository-audit-results.md#chunk-06-verification--2026-12-29). |
| submission_test.go:370 | TestLocalProcessingContinuesAfterFailure | Rewrite | Failure hides a missing second result | TEST-05. Preserve cancellation and check persisted revenue. |
| profile_test.go:11 | TestProcessSubmissionPublishesRegisterProfile | Keep | Reuse loses dated profile evidence | Checks public search results at two dates. |
| view_golden_10q_2026_test.go:13 | TestGolden10Q2026ParsedCorpus | Rewrite | Missing quarter | TEST-03. Keep issuer-specific concept exceptions. |
| view_golden_10q_2026_test.go:85 | TestGolden10Q2026SubmissionPath | Rewrite | Missing file bypasses the loop | TEST-03. Keep form, CIK and instant summary checks. |

TEST-01 and TEST-02 retain their recorded fixes. TEST-04's print-only
test remains removed. A focused run passed all seven deterministic
[index reader cases](../../internal/edgar/sec/index_reader_test.go).
The December 29 rerun passed all 30 top-level tests in the SEC package.
