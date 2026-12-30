# Test effectiveness audit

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
· [T3 and T4](../../TODO.md#testing-and-taxonomy) ·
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
