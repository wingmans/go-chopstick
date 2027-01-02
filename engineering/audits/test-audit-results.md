# Test effectiveness audit

## CLI test review

**2027-01-01 · TEST-09 follow-up.** Removed the remaining tests and
output capture helpers from `cmd/chop`. The executable now has no local
tests. This supersedes the earlier retention advice for that package.
The [operator test](../../internal/operator/ingest_test.go#L18) caught
an incorrect download count in a disposable copy. The CLI test checked
which set appeared in each heading and missed the count.

The removed tests also caught a dropped index preview flag and selection
of the wrong database schema. Those CLI decisions and confirmation checks
no longer have direct regression tests. The offline Go suite passed
after removal. Only `wsl_v5` ran for lint on the affected packages.

**2027-01-01 · Workflow ownership.** Applying the [CLI test rule][scope]
left 14 tests in `cmd/chop`. The [startup test][startup] now calls
`process.Run` with only the analysis database missing. It caught a change
that initialized an empty database and continued to the broker. With
`OpenExisting` restored, the worker returned the missing file error, path
and setup command and left the file absent.

The ownership [replay][replay] and [resume][resume] tests caught skipped
history and an acknowledged download after a failed ledger update. The
[handoff test][handoff] caught a missing 8-K publication. It drains retained
work after the download job closes. It does not restart a running service.

The [membership test][members] checks which duplicate holding wins. The
[price test][fetch] uses two generic symbols and caught an ignored limit.
The [operator test][quality] checks CSV content. These tests no longer
check CLI flag forwarding. Removed `TestNewsCandidateSeedAndOnDemandDownload`
and its check of manual download priority.

The affected packages and `wsl_v5` passed with disposable data and local
JetStream. The queue tests skip when the test broker is unavailable.

[scope]: ../cli-rules.md#tests
[startup]: ../../internal/process/run_test.go
[replay]: ../../internal/edgar/ownership/replay_test.go
[resume]: ../../internal/edgar/ownership/resume_test.go
[handoff]: ../../internal/process/handoff_test.go
[members]: ../../internal/ingest/membership/russell_history_test.go
[fetch]: ../../internal/ingest/prices/run_test.go#L348
[quality]: ../../internal/operator/quality_test.go

**2026-12-31 · After TEST-09.** Removed four tests from `cmd/chop`, leaving
20. `TestConstituentsListOffline` duplicated the operator's table. A one-time
run of `chop constituents list` with an invalid gateway listed all four
indexes, exited successfully and left the temporary data directory empty.

Both `TestPriceSyncLimits` and the old ingest test passed with the timeout
disabled in a disposable checkout. The [ingest test][sync-timeout] now
uses the configured timeout. It caught the fault and passed 20 runs with
the timeout restored. Both packages and `wsl_v5` passed.

`TestForexExportFlagsOverrideEnvironment` and
`TestCommandDefaultsAliasesAndRepeatedFlags` stopped before dispatch. An
offline export preview confirmed that an empty start date cleared the
environment value (F22).

Both tests in [main_test.go][cli-main-79] now call `Run`.
In a disposable checkout, bypassing confirmation deleted a test bundle
(F1). Routing errors through the logger hid the diagnostic with logging
off (F3). Both tests caught their respective faults. The unchanged CLI
passed the package tests and `wsl_v5`.

[sync-timeout]: ../../internal/ingest/prices/run_test.go#L428

## CLI follow-up verification

**2026-12-31 · TEST-09 resolved.** The [batch register][batch09] lists
the verified commits. Of 63 top-level command tests, 19 were removed or
consolidated and 21 moved to their owners. Splitting the viewer port and
price limits left 24 tests in [cmd/chop](../../cmd/chop/), including the
four protected workflows. Test files there fell from 4,190 to 1,982 lines.
The [shared fixtures](../../internal/testhelper/) serve tests only.
Neither executable depends on them.

The [confirmation and previews][cli-config-79],
[price limit][cli-price-79],
[help][cli-workers-79],
[CSV][cli-csv-79] and
[retry diagnostic][cli-retry-79] caught the temporary
faults described below.

[batch09]: repository-audit-results.md#cli-follow-up
[cli-main-79]: https://github.com/wingmans/go-chopstick/blob/9ad3e607e6b4298ef4ee18fce8ea7a0e742f3959/cmd/chop/main_test.go#L72
[cli-config-79]: https://github.com/wingmans/go-chopstick/blob/9ad3e607e6b4298ef4ee18fce8ea7a0e742f3959/cmd/chop/config_test.go#L101
[cli-workers-79]: https://github.com/wingmans/go-chopstick/blob/9ad3e607e6b4298ef4ee18fce8ea7a0e742f3959/cmd/chop/workers_test.go#L94
[cli-retry-79]: https://github.com/wingmans/go-chopstick/blob/9ad3e607e6b4298ef4ee18fce8ea7a0e742f3959/cmd/chop/daemon_test.go#L77
[cli-listener-79]: https://github.com/wingmans/go-chopstick/blob/9ad3e607e6b4298ef4ee18fce8ea7a0e742f3959/cmd/chop/daemon_test.go#L95
[cli-assertion-79]: https://github.com/wingmans/go-chopstick/blob/9ad3e607e6b4298ef4ee18fce8ea7a0e742f3959/cmd/chop/daemon_test.go#L122
[cli-import-79]: https://github.com/wingmans/go-chopstick/blob/9ad3e607e6b4298ef4ee18fce8ea7a0e742f3959/cmd/chop/daemon_test.go#L15
[cli-price-79]: https://github.com/wingmans/go-chopstick/blob/9ad3e607e6b4298ef4ee18fce8ea7a0e742f3959/cmd/chop/russell_prices_test.go#L20
[cli-csv-79]: https://github.com/wingmans/go-chopstick/blob/9ad3e607e6b4298ef4ee18fce8ea7a0e742f3959/cmd/chop/ownership_replay_test.go#L54

**60 · TEST-09a · 2026-12-31.** The old combined rejection test accepted a
missing set. The new check fails when an overlay bypasses confirmation. The set
is absent and the year invalid, so neither path ran a rebuild. Checked the
specific filter and form errors with their previews.

**61 · TEST-09b · 2026-12-31.** Replaced manual configuration reconstruction
with one-issuer previews for an explicit year over an invalid environment value
and for inherited settings. The test caught an overlay ignoring the explicit
year at dispatch. Ingest still checks forms, NATS, date precedence, distinct
stores and interval rejection.

**62 · TEST-09c · 2026-12-31.** Replaced price command-name and repeated-set
checks with the two-set workflow. It selects IWB and SMMD, requests one chart
and still verifies adjusted price, dividend and the two SYY positions. Ignoring
the cap failed the fetch assertion. Omitted and zero sync limits are checked
separately from the viewer address.

**63 · TEST-09d · 2026-12-31.** The preview now distinguishes the one leap-day
filing from both filings in the year. Sending the preview to the wrong stream
failed the test. The checks cover the missing store, gateway error, conflicting
selectors, status date and invalid dates without downloading filings.

**64 · TEST-09e · 2026-12-31.** Checked actual root, forex, constituents and
worker usage, worker versions and the rejected flags under invalid settings. An
overlay returning success without help failed the combined test. Removed three
redundant tests of arguments and help.

**65 · TEST-09f · 2026-12-31.** The replay workflow now reads the June value
issue as CSV and checks its accession. Suppressing CSV at dispatch failed the
workflow. Removed the flag-only check. The replay used the bundled Duquesne
filings and a temporary store.

**66 · TEST-09g · 2026-12-31.** The listener accepts a retry and a closed
output file fails. Ignoring the write error failed the test. It makes no claim
about a second attempt. Consolidated invalid-address checks and moved range
conflicts to the selection validator. Both suites passed locally.

**67 · TEST-09 · 2026-12-31.** Consolidated invalid currency, index, replay and
retry choices. Each must give the specific input error with a broken gateway.
Listing now checks the four indexes on actual stdout and an unchanged temporary
root. Resume passed against the local broker.

**68 · TEST-09 · 2026-12-31.** Conflicting setup targets leave the temporary
directory empty. A repeated accession selects one of two issuers and matches
its CIK. A malformed second line names the file and line. The price workflow
checks source conflicts before fetching. Removed generic parser and private map
checks.

**69 · TEST-09 · 2026-12-31.** Reduced the 24-case parser table to defaults,
aliases and repeated inputs. Focused checks passed for the four implicit
subcommands, repeated selections, previews, confirmation, worker help and
daemon validation. The command inventory is covered by the binary help
comparison.

**70 · TEST-09 · 2026-12-31.** Replaced a private path comparison with ingest
status using a temporary market store. Both Yahoo and EDGAR report the chosen
set over a missing default. Source conflicts fail at the CLI. Invalid names and
missing manifests are checked in prices.

**71 · TEST-09 · 2026-12-31.** Moved the application source scan, its alias
control and the joined cancellation test to startup. The scan now walks
../../../internal. The alias control and the classification checks preserve
coverage of process access and cleanup failures.

**72 · TEST-09 · 2026-12-31.** Config preserves the missing file cause.
Operator reports the requested set, setup hint and blocked repair with a
settings error and no polling file. CLI precedence remains covered by backfill
previews. No repairs ran.

**73 · TEST-09 · 2026-12-31.** Register now checks that a named set and two
extra issuers survive normalization together. A malformed extra CIK fails even
alongside a valid one. Used a local set file. No calendar sync or replay ran.

**74 · TEST-09 · 2026-12-31.** The operator test calls SyncConstituents using a
loopback gateway. It checks 500 members, repeat imports, an incomplete
directory, export and the unchanged snapshot after an identity conflict. The
Russell price workflow still passed.

**75 · TEST-09 · 2026-12-31.** The membership cases call SyncRussell directly
with local gateway responses. They cover fund choice and request counts,
ambiguous identities, partial failures, revisions, unchanged files and
tampering. Only the synthetic holdings and paths are shared with the CLI price
workflow. No application helper was exported.

**76 · TEST-09 · 2026-12-31.** Moved the two broker cases to selection and
events. Rejected publication leaves annual and ownership events eligible. The
next consumer receives four messages after cancellation. Tests share one
internal loopback broker fixture with a fresh storage directory per run. No
deployed service or storage was used.

**77 · TEST-09 · 2026-12-31.** The maintenance tests run backfill and rebuild
against disposable stores, cached inputs, a loopback upstream and a temporary
broker. Both retain the Atom-only discovery. Cancellation preserves the cached
file, existing analysis contents and stream. No operator data was accessed.

**78 · TEST-09 · 2026-12-31.** Both process checks now exercise DrainExtraction
through the public package. They retain the wrong accession failure, unrelated
progress, review after reopening the HTTP handler, retry and recovery. The
service drain case remains in cmd/chop. Used only temporary stores, broker and
local requests.

## CLI test ownership

**TEST-09 · 2026-12-31 · Review at `6ed7cc2`.** Used the approved
[CLI responsibilities][rules09] in the working tree, the
[test criteria](test-audit.md) and the
[review strategy](README.md#review-strategy). Reviewed all 63 top-level
tests in `cmd/chop` and their helpers. Of the 19 test files,
[one][src-testhelper-test-15] only starts a temporary broker.

**Start with the rebuild check.** It passed even when a temporary variant
skipped confirmation. The test accepted a missing set as proof that the
guard worked. The current command refused the request correctly.

| Recommendation | Tests | What would change |
| --- | ---: | --- |
| [Keep](#keep-at-the-cli) | 9 | Each caught a specific fault in this review. |
| [Protect the workflow](#protect-the-workflow) | 4 | Retain the full scenario while reviewing service boundaries. |
| [Rewrite](#rewrite-around-observable-results) | 20 | Replace weak assertions or combine cases with the same outcome. |
| [Move](#move-to-the-owner) | 21 | Keep useful behavior with the package that owns it. |
| [Retire](#retire-after-consolidation) | 9 | Retire the standalone test once the named workflow covers its useful cases. |

These recommendations cover existing functions. No tests changed. The
seven new findings describe gaps in the tests. The simulated faults ran
in temporary Go overlays. The production code stayed unchanged.

### Proposed reduction after the production review

**2026-12-31 · Estimate at `6ed7cc2`.** Of the 63 top-level tests, 19 could
retire as standalone functions and 21 could move to their owners. That
would leave 23 in `cmd/chop`, including the four cross-package workflows.
A move saves no test code by itself. Keep any case whose replacement
cannot demonstrate the original failure.

Start with the [nine retirements](#retire-after-consolidation). Fold
nine of the [20 rewrites](#rewrite-around-observable-results) into the
existing checks below. Keep cases with different setups separate.

| Standalone tests to fold in | Existing check to extend | Result to keep |
| --- | --- | --- |
| TestServiceFlagsAfterGlobalOptions | TestWorkerHelpVersionAndInvalidFlags | Both workers still show help after logging flags. |
| TestOwnershipFilingDate | TestOwnershipPreviewSkipsGateway and TestIngestRunFlags | The date selects the expected filings. A financial year alone leaves ownership history disabled. |
| TestFailureLimitBeforeDial | TestIndexSelectionBeforeDial | Invalid input wins over the bad daemon address. Rename the combined test accordingly. |
| TestForexExportValidatesCodesBeforeGateway, TestResumeValidatesAttemptsBeforeGateway | TestInvalidSyncChoicesBeforeGateway | Bad input fails before any client or queue connection. |
| TestRussellRejectsFlagsBeforeFetch | TestInvalidSyncChoicesBeforeGateway | Preserve the reason for rejecting unsupported options before any fetch. |
| TestKongRejectsInvalidArguments | TestSetupInitializesOnlyTheSelectedEDGARDatabase and TestRussellPriceCommands | Conflicting targets leave no files. Conflicting price sources start no fetch. Drop generic Kong rejection checks. |
| TestReadAccessions | TestIndexAndFilingPreviewsSkipGateway | Check the selected filing and malformed line diagnostic. |
| TestTypedCommandsRejectInvalidCombinations | TestHistoricalFlagsOverrideInvalidEnvironment and TestIndexAndFilingPreviewsSkipGateway | Require the specific confirmation or selection error. An unrelated failure passed the old rebuild check (TEST-09a). |

The last retirement depends on [F31][defaults09]. Once the CLI inherits
the supported forms, use a known amendment with the default settings in
[TestIngestStatusReadsLocalCoverage][src-ingest-test-21].
Then retire TestConfigDefaultFinancialFormsIncludeAmendments. Comparing
two values from the same function would miss a form lost at the source.

For comparison, [Topaz's command tree][topaz09] at `933665d` contains
66 production Go files and [one test file][wellknown09] with three tests
for HTTP and TLS behavior. Its [template script][script09] exercises the
binary and [CI][ci09] runs service tests separately. This was a source
comparison. No Topaz code was run.

[defaults09]: cli-iaudit-findings.md#shared-defaults
[topaz09]: https://github.com/aserto-dev/topaz/tree/933665dc34e98f30ce90ab51cf5c46bd9065d1e3/topaz/cmd
[wellknown09]: https://github.com/aserto-dev/topaz/blob/933665dc34e98f30ce90ab51cf5c46bd9065d1e3/topaz/cmd/access/wellknown_test.go
[script09]: https://github.com/aserto-dev/topaz/blob/933665dc34e98f30ce90ab51cf5c46bd9065d1e3/scripts/templates-test.sh
[ci09]: https://github.com/aserto-dev/topaz/blob/933665dc34e98f30ce90ab51cf5c46bd9065d1e3/.github/workflows/ci.yaml#L87-L105

### Safety and selection

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| TEST-09a | Medium | Resolved | [Confirmation][args09] · [guard](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/maintenance.go#L43) · [test](https://github.com/wingmans/go-chopstick/blob/6ed7cc28ce03723dfa2f12a65f8122c4715028b5/cmd/chop/main_test.go#L552) | All 46 offline tests passed after bypassing confirmation. The rebuild case accepted missing `sets/golden.json` instead. The probe would stop before client creation. | Require the confirmation error for a parsed, unconfirmed rebuild. Never run a rebuild to prove this. | The narrower assertion passed on current code and failed on the bypass. Keep the fixture offline with a missing set. |
| TEST-09b | Medium | Resolved | [Precedence][env09] · [dispatch](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/maintenance.go#L15) · [test](https://github.com/wingmans/go-chopstick/blob/6ed7cc28ce03723dfa2f12a65f8122c4715028b5/cmd/chop/config_test.go#L161) | All 46 passed when backfill ignored the explicit year at dispatch. With an invalid environment year, the binary preview changed from exit 0 to 1. | Exercise `backfill --noop` on the existing one-member set. | Checking success, set, 2024 and one selected issuer caught the fault. |
| TEST-09c | Medium | Resolved | [Explicit limits][env09] · [fetch](../../cmd/chop/prices.go#L168) · [fixture](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/russell_prices_test.go#L119) | Dropping the fetch symbol cap passed all 46 and the Russell price workflow. One eligible ticker cannot exceed a cap of one. | Use IWB and SMMD with `--max-symbols=1` in the existing fetch. | The local gateway saw one request on current code and a second chart request in the faulty version. |

### Output and diagnostics

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| TEST-09d | Medium | Resolved | [Previews][io09] · [test](https://github.com/wingmans/go-chopstick/blob/6ed7cc28ce03723dfa2f12a65f8122c4715028b5/cmd/chop/config_test.go#L259) | Discarding the [preview output](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/run.go#L318) left stdout empty. All 46 offline tests passed. | Check the result alongside the existing file check. | Requiring one planned filing passed normally and rejected the empty preview. |
| TEST-09e | Low | Resolved | [Help][args09] · [tests](https://github.com/wingmans/go-chopstick/blob/6ed7cc28ce03723dfa2f12a65f8122c4715028b5/cmd/chop/main_test.go#L561) | All 46 passed when bare `chop` and `chop forex` returned zero without help. The tests only call the argument helper. | Check actual usage in one table covering both commands and `forex -?`. | The table passed normally and rejected both blank results. |
| TEST-09f | Low | Resolved | [CSV][io09] · [dispatch](../../cmd/chop/quality.go#L29) · [test](https://github.com/wingmans/go-chopstick/blob/6ed7cc28ce03723dfa2f12a65f8122c4715028b5/cmd/chop/main_test.go#L605) | Ignoring CSV after parsing passed all 46 offline tests. | Read CSV from the CLI using the existing replay fixture. Leave field calculations to the operator test. | The June 2026 value report included accession `0001536411-26-000006`. The faulty version failed CSV decoding. |
| TEST-09g | Low | Resolved | [Write errors][io09] · [listener][cli-listener-79] · [assertion][cli-assertion-79] | The test caught a discarded write error. It accepted a second retry attempt because the listener had closed. The second request never reached a receiver. | Name the test for reporting failed output after an accepted retry. | Retain the broken writer case. A claim about exactly one attempt would require an observer that can receive another request. |

### Keep at the CLI

| Test | File and line | Evidence and recommendation |
| --- | --- | --- |
| TestInvalidSyncChoicesBeforeGateway | [config_test.go:35](https://github.com/wingmans/go-chopstick/blob/6ed7cc28ce03723dfa2f12a65f8122c4715028b5/cmd/chop/config_test.go#L35) | Bypassing index validation exposed the broken gateway. Only this test failed among the 46 offline cases (F29). |
| TestConfigDefaultFinancialFormsIncludeAmendments | [config_test.go:136](https://github.com/wingmans/go-chopstick/blob/6ed7cc28ce03723dfa2f12a65f8122c4715028b5/cmd/chop/config_test.go#L136) | Removing amendments from the CLI defaults dropped three forms. Keep while [the CLI](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/config.go#L41) and [filing forms](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/internal/edgar/filing/forms/forms.go#L11) have independent lists. |
| TestIndexAndFilingPreviewsSkipGateway | [config_test.go:324](https://github.com/wingmans/go-chopstick/blob/6ed7cc28ce03723dfa2f12a65f8122c4715028b5/cmd/chop/config_test.go#L324) | Dropping the CIK selected both issuers. The two previews require one match and zero matches, and the master must stay intact (F23, TEST-06b). |
| TestSubmitIndexImportSendsTypedRequest | [index import test][cli-import-79] | Forcing the outgoing dry-run field to false failed against the local receiver. This protects the command-to-daemon handoff (F20). |
| TestForexExportFlagsOverrideEnvironment | [forex_test.go:17](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/forex_test.go#L17) | Treating an explicit empty start date as absent brought back the environment date. The caller needs to be able to clear it (F22). |
| TestArtifactsCleanRequiresConfirmationAndMatchingManifest | [main_test.go:239](https://github.com/wingmans/go-chopstick/blob/6ed7cc28ce03723dfa2f12a65f8122c4715028b5/cmd/chop/main_test.go#L239) | Bypassing confirmation removed a disposable bundle on omission and false. The [artifact check](../../internal/edgar/artifacts/artifacts_test.go#L60) only sees a request to remove it (F1). |
| TestOperatorErrorSurvivesLogFiltering | [main_test.go:650](https://github.com/wingmans/go-chopstick/blob/6ed7cc28ce03723dfa2f12a65f8122c4715028b5/cmd/chop/main_test.go#L650) | Routing errors through the logger hid the diagnostic under quiet settings. Only this test failed among the 46 offline cases (F3). |
| TestSetupInitializesOnlyTheSelectedEDGARDatabase | [setup_test.go:10](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/setup_test.go#L10) | Routing analysis setup to ownership created the wrong schema at the requested path. The command exited successfully. |
| TestProcessingSkipsIngestSettings | [workers_test.go:14](https://github.com/wingmans/go-chopstick/blob/6ed7cc28ce03723dfa2f12a65f8122c4715028b5/cmd/chop/workers_test.go#L14) | Substituting the polling setup hint for analysis made this fail. It also requires exit 1, the configured path and no implicit database creation (TEST-06a). |

### Protect the workflow

Keep these in place while they use real command or worker startup. Moving
them requires preserving the same observable behavior across packages.

| Test | File and line | Evidence and recommendation |
| --- | --- | --- |
| TestOwnershipReplayOffline | [ownership_replay_test.go:10](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/ownership_replay_test.go#L10) | Two offline replays recover old and current filings and 65 positions despite an ownership cutoff and unusable services. Reuse the populated store for TEST-09f. |
| TestOwnershipResume | [ownership_resume_test.go:29](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/ownership_resume_test.go#L29) | Interrupted resume must publish before resolving the failure, preserve live work and eventually store the holding. Runs the actual resume command and ingest startup. |
| TestNewsCandidateSeedAndOnDemandDownload | [service_split_test.go:36](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/service_split_test.go#L36) | Seeding candidates must avoid automatic downloads. A viewer request must get priority over queued work. Exercises ingest startup and the web viewer. |
| TestServicesDrainRetainedFilingsAfterIngestStops | [service_split_test.go:225](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/service_split_test.go#L225) | After ingest stops, processing must drain retained financial and ownership work. The viewer must still serve cached data. Exercises both worker startup paths. |

### Rewrite around observable results

| Test | File and line | Evidence and recommendation |
| --- | --- | --- |
| TestServiceFlagsAfterGlobalOptions | [config_test.go:18](https://github.com/wingmans/go-chopstick/blob/6ed7cc28ce03723dfa2f12a65f8122c4715028b5/cmd/chop/config_test.go#L18) | Fold the working `--log info process run -help` and ingest cases into the worker help check. Bypassing argument conversion broke them (F28). Avoid comparing private argument slices. |
| TestViewerAndPriceDefaults | [config_test.go:52](https://github.com/wingmans/go-chopstick/blob/6ed7cc28ce03723dfa2f12a65f8122c4715028b5/cmd/chop/config_test.go#L52) | Separate the viewer port conflict (F18) from omitted versus explicitly unlimited price settings (F31). Drop unrelated path assignments. |
| TestHistoricalFlagsOverrideInvalidEnvironment | [config_test.go:161](https://github.com/wingmans/go-chopstick/blob/6ed7cc28ce03723dfa2f12a65f8122c4715028b5/cmd/chop/config_test.go#L161) | Use the real backfill preview. The test rebuilds the config with the right year even when dispatch passes the wrong one (TEST-09b). |
| TestOwnershipFilingDate | [config_test.go:211](https://github.com/wingmans/go-chopstick/blob/6ed7cc28ce03723dfa2f12a65f8122c4715028b5/cmd/chop/config_test.go#L211) | Keep the distinction between financial history and ownership start dates. Exercise date overrides through a preview. [TestSettingPriority](../../cmd/internal/startup/environment_test.go#L67) already checks generic precedence. |
| TestOwnershipPreviewSkipsGateway | [config_test.go:259](https://github.com/wingmans/go-chopstick/blob/6ed7cc28ce03723dfa2f12a65f8122c4715028b5/cmd/chop/config_test.go#L259) | Assert the planned filing count and the absent store. The invalid gateway case also needs the gateway diagnostic (TEST-09d). |
| TestConstituentsListOffline | [constituents_test.go:16](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/constituents_test.go#L16) | Capture the one command invocation. Require the four available indexes offline and no writes. Calling the formatter separately misses an empty CLI result. |
| TestRetryReportsBrokenOutputAfterOneRequest | [daemon_test.go:77](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/daemon_test.go#L77) | Keep the failed-write check (F16). The listener closes after one accept. Limit the claim to what the test proves (TEST-09g). |
| TestFailureLimitBeforeDial | [daemon_test.go:131](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/daemon_test.go#L131) | Keep a rejected limit and an accepted boundary before dialing (F19). Group with the invalid command-address cases. Avoid pinning the network library's error wording. |
| TestIndexSelectionBeforeDial | [daemon_test.go:149](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/daemon_test.go#L149) | Retain one invalid selection before connecting (F20). Put conflicting and reversed ranges beside [TestConfigRequiresOneSelection](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/internal/ingest/edgar/index_test.go#L39), which only covers an empty selection. |
| TestForexExportValidatesCodesBeforeGateway | [forex_test.go:143](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/forex_test.go#L143) | Fold invalid currency and denomination into TestInvalidSyncChoicesBeforeGateway with a broader test name. Require the input error before any gateway error (F22). |
| TestKongParsesCommandHierarchy | [main_test.go:25](https://github.com/wingmans/go-chopstick/blob/6ed7cc28ce03723dfa2f12a65f8122c4715028b5/cmd/chop/main_test.go#L25) | Of 24 cases, 18 stop at the command name. Retain defaults, documented aliases, repeated inputs and script invocations. Retire ordinary name checks where a workflow already invokes the command. |
| TestIngestSetManifest | [main_test.go:413](https://github.com/wingmans/go-chopstick/blob/6ed7cc28ce03723dfa2f12a65f8122c4715028b5/cmd/chop/main_test.go#L413) | Keep unsafe paths and missing sets with [SetManifestPath](../../internal/ingest/prices/selection.go#L19). Check the selected set through ingest status. Retain conflicting source rejection. |
| TestKongRejectsInvalidArguments | [main_test.go:455](https://github.com/wingmans/go-chopstick/blob/6ed7cc28ce03723dfa2f12a65f8122c4715028b5/cmd/chop/main_test.go#L455) | Prioritize conflicting setup targets and price sources. Drop generic parser rejection like an unknown command. Check that ambiguous setup leaves storage untouched. |
| TestReadAccessions | [main_test.go:481](https://github.com/wingmans/go-chopstick/blob/6ed7cc28ce03723dfa2f12a65f8122c4715028b5/cmd/chop/main_test.go#L481) | Use the existing two-issuer preview with a repeated accession and malformed input. Require the correct selection or a diagnostic with the source line. Avoid comparing a private map. |
| TestTypedCommandsRejectInvalidCombinations | [main_test.go:524](https://github.com/wingmans/go-chopstick/blob/6ed7cc28ce03723dfa2f12a65f8122c4715028b5/cmd/chop/main_test.go#L524) | Require the confirmation diagnostic before configuration (TEST-09a). Keep conflicting file and form diagnostics. Drop duplicate limit and extension checks once covered. |
| TestResumeValidatesAttemptsBeforeGateway | [main_test.go:707](https://github.com/wingmans/go-chopstick/blob/6ed7cc28ce03723dfa2f12a65f8122c4715028b5/cmd/chop/main_test.go#L707) | Fold nonpositive attempts into the invalid-gateway table. Preserve the default of five only where it controls retry behavior (F15). |
| TestRussellPriceCommands | [russell_prices_test.go:18](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/russell_prices_test.go#L18) | Use two eligible tickers with a cap of one (TEST-09c). Preserve both SYY holdings, one price listing, the adjusted price and dividend. |
| TestRussellRejectsFlagsBeforeFetch | [russell_test.go:158](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/russell_test.go#L158) | Retain zero requests for unsupported flag combinations. Exercise both shorthand and long forms only where spelling is part of the contract. |
| TestIngestRunFlags | [workers_test.go:45](https://github.com/wingmans/go-chopstick/blob/6ed7cc28ce03723dfa2f12a65f8122c4715028b5/cmd/chop/workers_test.go#L45) | Keep the date override, separate store paths and rejected zero interval. The long list of copied fields obscures which input won. |
| TestWorkerHelpVersionAndInvalidFlags | [workers_test.go:90](https://github.com/wingmans/go-chopstick/blob/6ed7cc28ce03723dfa2f12a65f8122c4715028b5/cmd/chop/workers_test.go#L90) | Combine with service flag compatibility. Require actual help or version output despite bad settings. An invalid flag must report that flag, since a startup error also exits 1. |

### Move to the owner

Move the assertions with the behavior. Retain a test here when a move
would require exporting a private helper, copying the worker setup or
losing the cross-package failure. Check fixture paths and shared helpers
before moving any file.

| Test | File and line | Evidence and recommendation |
| --- | --- | --- |
| TestInternalStartupBoundaries | [boundary_test.go:15](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/boundary_test.go#L15) | Move with its companion to `cmd/internal/startup`. It scans application Go files for process access. Adjust the scan root and verify it still covers top-level `internal/`. |
| TestStartupGuardRecognizesAliases | [boundary_test.go:96](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/boundary_test.go#L96) | Move with the scan. A clean tree alone would pass if the scan silently stopped detecting aliased imports. |
| TestConfigurationReportsMissingSet | [config_test.go:152](https://github.com/wingmans/go-chopstick/blob/6ed7cc28ce03723dfa2f12a65f8122c4715028b5/cmd/chop/config_test.go#L152) | Check a missing named set through [Config.LoadConstituentSet](../../internal/config/config.go#L76). Preserve the missing-file cause. |
| TestConstituentsSyncPublishesRegisterSnapshot | [constituents_sync_test.go:21](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/constituents_sync_test.go#L21) | Exercise [SyncConstituents](../../internal/operator/constituents.go#L31) with the local gateway. Preserve 500 members, repeat imports and the prior snapshot on identity conflict. |
| TestConstituentsRegisterCommands | [constituents_test.go:55](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/constituents_test.go#L55) | Extend [TestIndexImportAndReplay](../../internal/register/indexes_test.go#L48) with the Nasdaq fixture. Compare the restored members after offline replay. File existence alone misses empty output. |
| TestCalendarScopeKeepsSetMembersAndExplicitIssuers | [constituents_test.go:100](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/constituents_test.go#L100) | Test [NewCalendarScope](../../internal/register/calendar_sync.go#L33) in Register. Check the set plus both explicit issuers and rejection of a malformed extra CIK. |
| TestDirectSyncRejectsImportOnlyAndUnsupportedIndexes | [constituents_test.go:122](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/constituents_test.go#L122) | Test [SyncOptions.Validate](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/internal/ingest/membership/sources.go#L19) in membership. The direct call distinguishes import-only and unsupported indexes without invoking a command. |
| TestDoctorRepairDryRunReportsSettingsSeparately | [doctor_test.go:13](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/doctor_test.go#L13) | Exercise DoctorRepair in `internal/operator` with a settings error. Preserve the requested set, recovery hint, blocked repair and absent database. |
| TestForexStatusListsStoredPairsAndDateRanges | [forex_test.go:45](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/forex_test.go#L45) | Move the two-pair summary, date gaps, filter and broken writer to `internal/operator` with [GO-03d][cli09]. |
| TestForexReprocessFindsAllPairsInCache | [forex_test.go:107](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/forex_test.go#L107) | Exercise ForexReprocess in `internal/operator` with both cached pairs. Verify both persisted currencies. |
| TestIngestStatusReadsLocalCoverage | [ingest_test.go:21](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/ingest_test.go#L21) | Move with [the report](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/ingest.go#L45) once its owner is settled. Preserve selected listings, cutoff, partial failure, missing storage and failed output (F16). |
| TestCancellationWithCleanupFailure | [main_test.go:629](https://github.com/wingmans/go-chopstick/blob/6ed7cc28ce03723dfa2f12a65f8122c4715028b5/cmd/chop/main_test.go#L629) | Move the joined-error check to [startup](../../cmd/internal/startup/startup.go#L49). Preserve both cancellation and a close failure through classification (F2). |
| TestRussellSync | [russell_test.go:68](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/russell_test.go#L68) | Exercise the sync operation in `internal/ingest/membership` with the fake gateway. Keep request counts, chosen funds, share classes and unresolved identities. |
| TestRussellFailureIsolation | [russell_test.go:175](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/russell_test.go#L175) | Keep with fund sync in `internal/ingest/membership`. An empty directory publishes nothing. A failed first fund still allows the second to publish. |
| TestRussellVersionHistory | [russell_test.go:216](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/russell_test.go#L216) | Move to [SyncRussell](../../internal/ingest/membership/russell.go#L27) in membership. Retain unchanged timestamps, distinct versions, revisions that restore an older digest and tamper rejection. |
| TestSelectionRedeliversAfterRejectedPublish | [selection_test.go:16](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/selection_test.go#L16) | Exercise selection in `internal/ingest/edgar`. Rejected publication must leave both annual and ownership events eligible for redelivery (EDGAR-01). |
| TestCanceledConsumerLeavesMixedBacklogForNextRun | [selection_test.go:101](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/selection_test.go#L101) | Exercise Consume in `internal/edgar/events`. After cancellation the next consumer must receive all four outstanding messages (F27). |
| TestBackfillAndRebuildReuseRetainedSubmission | [service_rebuild_test.go:25](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/service_rebuild_test.go#L25) | Move to `internal/operator/maintenance`. Both paths must import the cached submission and preserve the Atom-only discovery without fetching it (F36). |
| TestCanceledRebuildPreservesFilesAndStream | [service_rebuild_test.go:131](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/service_rebuild_test.go#L131) | Move with rebuild. Cancellation must preserve the file, nonempty analysis file and retained stream message (F25). |
| TestExtractionRecordsWrongAccessionAsFailure | [service_split_test.go:547](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/service_split_test.go#L547) | Exercise DrainExtraction in `internal/process`. The failure must identify the requested accession when cached content belongs to another filing (EDGAR-03). |
| TestExtractionDrainsPastDefectsAndKeepsReviewAfterRestart | [service_split_test.go:592](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/service_split_test.go#L592) | Keep the restart case with `internal/process` if the review response can run there. Preserve unrelated progress, review across restart, retry and successful recovery. Keep the HTTP evidence. |

### Retire after consolidation

Each row names the proposed replacement. Demonstrate the same failure
there before deleting a unique case. An existing passing test alone
does not prove equivalent protection.

| Test | File and line | Evidence and recommendation |
| --- | --- | --- |
| TestConfigFromEnvironment | [config_test.go:106](https://github.com/wingmans/go-chopstick/blob/6ed7cc28ce03723dfa2f12a65f8122c4715028b5/cmd/chop/config_test.go#L106) | Fold year and set precedence into TestHistoricalFlagsOverrideInvalidEnvironment and explicit form selection into TestIngestRunFlags. Drop incidental field checks. Preserve any live path or address override at the consuming command. |
| TestOwnershipDateFlags | [config_test.go:285](https://github.com/wingmans/go-chopstick/blob/6ed7cc28ce03723dfa2f12a65f8122c4715028b5/cmd/chop/config_test.go#L285) | Fold date selection into TestOwnershipFilingDate and TestOwnershipPreviewSkipsGateway. Preserve status and the date/year conflict before retiring the pointer checks. |
| TestConstituentsUnsupportedOperations | [constituents_test.go:83](https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/constituents_test.go#L83) | A gateway failure can satisfy the same exit check. Fold into TestInvalidSyncChoicesBeforeGateway and TestRussellRejectsFlagsBeforeFetch. Keep the mixed-index and replay rejection reasons. |
| TestKongParsesPriceCommands | [main_test.go:321](https://github.com/wingmans/go-chopstick/blob/6ed7cc28ce03723dfa2f12a65f8122c4715028b5/cmd/chop/main_test.go#L321) | Consolidate repeated tickers and batch bounds in TestRussellPriceCommands. Three cases only check the command name. The fetch row accepts a lost cap at dispatch (TEST-09c). |
| TestPriceSetSelection | [main_test.go:383](https://github.com/wingmans/go-chopstick/blob/6ed7cc28ce03723dfa2f12a65f8122c4715028b5/cmd/chop/main_test.go#L383) | Fold both sets into TestRussellPriceCommands once it proves members from both survive. Today it checks success for several commands. Preserve repeated-set compatibility across all five (P1). |
| TestNoArgumentsSelectHelp | [main_test.go:561](https://github.com/wingmans/go-chopstick/blob/6ed7cc28ce03723dfa2f12a65f8122c4715028b5/cmd/chop/main_test.go#L561) | Fold bare invocation into TestWorkerHelpVersionAndInvalidFlags, renamed for general help. Check the usage output (TEST-09e). |
| TestForexSelectsHelpWithoutSubcommand | [main_test.go:570](https://github.com/wingmans/go-chopstick/blob/6ed7cc28ce03723dfa2f12a65f8122c4715028b5/cmd/chop/main_test.go#L570) | Use the same help table for `forex` and `forex -?`. The argument slice can be correct while stdout stays empty (TEST-09e). |
| TestEnvironmentDefaultsReachKong | [main_test.go:581](https://github.com/wingmans/go-chopstick/blob/6ed7cc28ce03723dfa2f12a65f8122c4715028b5/cmd/chop/main_test.go#L581) | Fold omitted flags into TestHistoricalFlagsOverrideInvalidEnvironment. Retain the selected set, year and broker override. Keep the plain backfill invocation covered (TEST-06c). |
| TestOwnershipQualityCLI | [main_test.go:605](https://github.com/wingmans/go-chopstick/blob/6ed7cc28ce03723dfa2f12a65f8122c4715028b5/cmd/chop/main_test.go#L605) | Use TestOwnershipReplayOffline for the CLI export and [TestOwnershipQualityEvidence](../../internal/operator/quality_test.go#L16) for field values and issue filtering (TEST-09f). |

### Verification and limits

- Ran `go test -mod=readonly -count=1` on `./cmd/chop` in two disjoint
  runs. All 46 tests with networking blocked and all 17 with local test
  listeners passed. Also ran 23 related tests in the owning packages.
  Used a disposable checkout, test-owned data and temporary brokers.
  No live data, external services or production rebuilds.
- Ran the 46 offline tests separately for each fault in TEST-09a–f.
  Each variant passed all 46. Temporary changes to existing cases
  passed on unchanged code and caught all six faults. The price check
  used a local gateway. Other probes were focused. The complete
  repository suite was outside this review.
- Rechecked [TEST-06a–c](#cli-startup-and-filing-previews). The setup
  hint and CIK probes failed as expected. The 24 remaining hierarchy
  cases passed. The earlier three removals stand. This review changes
  the [previous verdict](#cli-case-verdicts) for ownership preview
  because TEST-09d exposed a missed result. [GO-03d and GO-03e][cli09]
  remain open. Settle the capture helper's callers before editing it.
- [F1, F18 and F28–31][safety09], [F2, F3, F15, F19, F20, F22 and F23][s209],
  [EDGAR-01 and EDGAR-03][s309], [F25 and F27][s409] retain their existing
  status. This run checked the related CLI cases. It did not reproduce
  every historical failure. Other prior findings remain unverified.

[rules09]: ../cli-rules.md#1-thin-cli-boundary-cmdname
[args09]: ../cli-rules.md#3-kong-and-command-compatibility
[io09]: ../cli-rules.md#4-io-signals-and-exit-codes
[env09]: ../cli-rules.md#5-settings-and-defaults
[cli09]: cli-iaudit-findings.md#report-and-test-ownership
[safety09]: cli-iaudit-findings.md#safety-and-settings
[s209]: repository-audit-results.md#sprint-2--2026-12-28
[s309]: repository-audit-results.md#sprint-3--2026-12-28
[s409]: repository-audit-results.md#sprint-4--2026-12-28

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

[start38]: https://github.com/wingmans/go-chopstick/blob/397412d865c6f9425a6f015c5ddcc4d65147fc8d/cmd/chop/workers_test.go#L14
[exit38]: https://github.com/wingmans/go-chopstick/blob/397412d865c6f9425a6f015c5ddcc4d65147fc8d/cmd/chop/main_test.go#L659
[filter38]: ../../internal/edgar/sec/index_reader_test.go#L11
[noop38]: ../../internal/edgar/filing/workflow/workflow_test.go#L234
[plan38]: https://github.com/wingmans/go-chopstick/blob/397412d865c6f9425a6f015c5ddcc4d65147fc8d/cmd/chop/config_test.go#L324
[back38]: https://github.com/wingmans/go-chopstick/blob/397412d865c6f9425a6f015c5ddcc4d65147fc8d/cmd/chop/main_test.go#L581
[ing38]: https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/ingest_test.go#L124
[clean38]: https://github.com/wingmans/go-chopstick/blob/397412d865c6f9425a6f015c5ddcc4d65147fc8d/cmd/chop/main_test.go#L239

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
| TEST-06b | Medium | [Resolved](#cli-startup-and-filing-previews) | [Previews](../cli-rules.md#3-kong-and-command-compatibility) · [config_test.go:324](https://github.com/wingmans/go-chopstick/blob/3f95f42a9e47e1240fa060d9acfc95d15b9fe802/cmd/chop/config_test.go#L324) | The selected filing is the only row. Ignoring the CIK still gives one. Counting root entries misses writes under the cache. | Add a second issuer to the existing fixture and compare the retained input before and after. | Selecting one issuer must plan one filing and a missing issuer zero. Both preserve the cache. |
| TEST-06c | Low | [Resolved](#cli-startup-and-filing-previews) | [Duplication](test-audit.md#review-one-risk-at-a-time) · [main_test.go:25](https://github.com/wingmans/go-chopstick/blob/3f95f42a9e47e1240fa060d9acfc95d15b9fe802/cmd/chop/main_test.go#L25) | 21 of 27 cases stop at the command name. Some repeat stronger checks, while others protect aliases and defaults. | Trim only the three rows with named replacements. | Run the named replacements and preserve the unique invocations. |

### CLI case verdicts

| Test and line | Verdict | What to preserve or change |
| --- | --- | --- |
| [TestKongParsesCommandHierarchy](https://github.com/wingmans/go-chopstick/blob/3f95f42a9e47e1240fa060d9acfc95d15b9fe802/cmd/chop/main_test.go#L25) | Removed three rows in 38 | Plain `backfill` is parsed by [TestEnvironmentDefaultsReachKong](https://github.com/wingmans/go-chopstick/blob/3f95f42a9e47e1240fa060d9acfc95d15b9fe802/cmd/chop/main_test.go#L581). [TestIngestStatusReadsLocalCoverage](https://github.com/wingmans/go-chopstick/blob/3f95f42a9e47e1240fa060d9acfc95d15b9fe802/cmd/chop/ingest_test.go#L124) checks the selected set and report. [TestArtifactsCleanRequiresConfirmationAndMatchingManifest](https://github.com/wingmans/go-chopstick/blob/3f95f42a9e47e1240fa060d9acfc95d15b9fe802/cmd/chop/main_test.go#L239) executes cleanup with and without confirmation. Preserve default commands, aliases, repeated options and the doctor dry-run spelling. |
| [TestArtifactsCleanRequiresConfirmationAndMatchingManifest](https://github.com/wingmans/go-chopstick/blob/3f95f42a9e47e1240fa060d9acfc95d15b9fe802/cmd/chop/main_test.go#L239) | Keep | Checks both bundles, mismatches, false confirmation and preview despite confirmation. Retains the F1 safeguard. |
| [TestKongParsesPriceCommands](https://github.com/wingmans/go-chopstick/blob/3f95f42a9e47e1240fa060d9acfc95d15b9fe802/cmd/chop/main_test.go#L321) | Rewrite | Combine the three name-only rows with [TestPriceSetSelection](https://github.com/wingmans/go-chopstick/blob/3f95f42a9e47e1240fa060d9acfc95d15b9fe802/cmd/chop/main_test.go#L383). Keep repeated tickers, fetch limits and [omitted versus explicit zero](https://github.com/wingmans/go-chopstick/blob/3f95f42a9e47e1240fa060d9acfc95d15b9fe802/cmd/chop/config_test.go#L52). |
| [TestIngestRunFlags](https://github.com/wingmans/go-chopstick/blob/3f95f42a9e47e1240fa060d9acfc95d15b9fe802/cmd/chop/workers_test.go#L45) | Rewrite | Keep the valid date overriding an invalid environment value, separate database paths and zero interval rejection. Trim unrelated assignments. |
| [TestNoArgumentsSelectHelp and TestForexSelectsHelpWithoutSubcommand](https://github.com/wingmans/go-chopstick/blob/3f95f42a9e47e1240fa060d9acfc95d15b9fe802/cmd/chop/main_test.go#L561) | Rewrite | Check exit and actual help for no args, `forex` and `forex -?` together. The private argument slice could be correct while dispatch fails. |
| [TestProcessingSkipsIngestSettings][start38] | Rewritten in 38 | Checks startup with invalid ingest settings and a missing custom analysis path. |
| [TestIndexAndFilingPreviewsSkipGateway][plan38] | Rewritten in 38 | Verifies selection and retained bytes with logging off and an invalid gateway. |
| [TestOwnershipPreviewSkipsGateway](https://github.com/wingmans/go-chopstick/blob/3f95f42a9e47e1240fa060d9acfc95d15b9fe802/cmd/chop/config_test.go#L259) and [TestSetupInitializesOnlyTheSelectedEDGARDatabase](https://github.com/wingmans/go-chopstick/blob/3f95f42a9e47e1240fa060d9acfc95d15b9fe802/cmd/chop/setup_test.go#L10) | Keep | Preview leaves ownership absent. Explicit setup creates only the selected store. |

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
[Startup order](../../internal/process/run.go#L51) explains the sequence.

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

[src-testhelper-test-15]: https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/testhelper_test.go#L15
[src-ingest-test-21]: https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/ingest_test.go#L21
