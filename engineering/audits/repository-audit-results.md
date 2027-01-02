# Repository audit

## Agent handoff

Use the [work plan][progress] for assignments and completion from 80
onward. The [earlier register](#completion-register) covers 01–79.
Keep SEC wire names intact and limit lint checks to `wsl_v5` for now.
Earlier lint counts describe the checks in effect at the time.

[progress]: ../../TODO.md

**Intake at 7ac9ae6.** The original order started with CLI F1 because
cleanup removed a temporary bundle without confirmation. The dated
entries below preserve their original findings. Recheck each ID against
the register before picking up work.

**31 actions in 10 original chunks.** Eight High, 17 Medium and six Low.
No Critical finding. Counts use one ID per action, including gaps
against recorded decisions. M06 and M09 are aliases. I2–I4 use their
existing backlog IDs. CLI IDs here are separate from the historical
HTTP IDs in the handler report.

The [Sprint 0 plan](../../cleanup-plan.md) stays documentation-only.
Implementation tasks below are separate assignments.

### Instructions for the next agent

Use this request for an unattended batch of defined chunks.

> Execute chunks NN through MM unattended. Follow AGENTS.md and
> the audit procedures. Make one local commit per completed chunk. Defer
> decisions requiring approval and continue with independent work. Report
> the results and outstanding decisions together at the end.

Read [AGENTS.md](../../AGENTS.md) and its [operating boundaries][limits].
Start in a clean, isolated checkout on a task branch. Check the branch,
starting commit and working tree. Use a sandbox that denies access to real
`data/`, credentials, local `.env` files and external networks. A separate
checkout alone cannot enforce those restrictions. Use temporary SQLite
databases and permitted local test listeners. Verify isolation with
[disposable markers][isolation] before running project code in a new
environment. Defer checks that cannot run within those limits.

Process only the assigned chunks, one at a time, in order.

1. Read the finding, its contract and dependencies. Check the [CLI rules]
   before command changes and [database conventions] for stores. Compare
   the proposed change with the approved scope before editing.
2. Reproduce each bug on current code before fixing it. Show the smallest
   failing case, then verify the caller-visible result after the fix.
   Run the relevant tests and checks. Avoid mass formatting and lint
   suppressions.
3. Record the date, IDs, before and after results and limits in the latest
   area entry. Mark the chunk complete in the [register][progress] only
   after verifying every ID.
4. Stage only this chunk. Review `git diff --cached` for changes outside
   the assignment, especially CLI, schema, dependency and configuration
   changes. Run `git diff --cached --check`. Commit once with the chunk
   number and all finding IDs in the message. Continue automatically.

Resolve routine failures within scope. If a decision or a required check
still blocks a chunk, record the blocker and leave the chunk unchecked and
uncommitted. Keep partial edits out of later chunks. Skip dependent work
and continue with the next independent chunk without waiting for a reply.

Report each chunk's result, checks and commit hash if completed. Group
open decisions with the evidence, impact, options and recommendation.

[limits]: ../../AGENTS.md#operating-boundaries
[isolation]: #isolated-execution-on-december-30
[CLI rules]: ../cli-rules.md
[database conventions]: ../database-conventions.md

### Ordered work

Each ID has one finding row with a source, correction and acceptance
check in this report or its linked area. Arrows show dependencies.
Chunk 05 needs the joint filing lookup from 03. Coordinate 07 and 08
where the same command writes a report.

| Chunk | Scope and order | Evidence and completion check |
| --- | --- | --- |
| 01 | **High** · F1 | [CLI safety](cli-iaudit-findings.md#safety-and-settings). Temporary bundle survives absent or false confirmation. Matching confirmed removal only. |
| 02 | **High** · M05 → M04 | [Registration](database-follow-ups.md#issuer-identity) then [selection](#price-selection). Both set orders and separate runs preserve stored identity. Unaffected symbols finish. No SYY change. |
| 03 | **High** · EDGAR-06, EDGAR-07 | [Filing identity](#filing-identity-and-financial-evidence). One joint accession resolves from either CIK. Alternating explicit inputs cannot reuse the wrong stored view. |
| 04 | **High** · EDGAR-08, I4 | [Derived values](#filing-identity-and-financial-evidence) and [history](handler-audit-results.md#financial-evidence). Reject unverifiable operands, show evidence and both sources on conflict. |
| 05 | **High then Medium** · M03, TEST-05 | [Validation](test-audit-results.md#selection-and-persistence). Follow EDGAR-06 for joint filings. An unrelated stored row must never prove success. |
| 06 | **Medium** · EDGAR-09, I3 → I2 | [Recovery](#processing-and-recovery). Identify blocked output, preserve review through ACK, then handle transient delays. Verified after the dismissal decision. |
| 07 | **Medium** · F16 → F6, F8, F7, F35 | [CLI results](cli-iaudit-findings.md#operator-results-and-diagnostics). Test failed output, silent logging, separated streams, completed previews and caller-selected logging. |
| 08 | **Medium then Low** · F11, F13, F14, F18, F28, F29, F30, F31 | [Command ownership](cli-iaudit-findings.md#command-ownership) and [settings](cli-iaudit-findings.md#safety-and-settings). Coordinate writer changes with 07. Preserve compatibility and current storage paths. |
| 09 | **Medium** · TEST-03, ENG-01 | [Corpus](test-audit-results.md#quarterly-corpus) and [lint](#engineering-checks). Prove an omitted quarter fails. Triage remaining diagnostics by behavior. No corpus deletion. |
| 10 | **Medium then Low** · DOC-04, DOC-05, DOC-06, M12 | [Documentation review](documentation-audit-results.md#guidance-operator-instructions-and-links). Coordinate the staged move with its owner. Reconcile the two scripts, statuses and chapter ownership. Follow [A1–A8](../../cleanup-plan.md#3-implementation-checklist) for publication. |

#### Completion register

**2027-01-02.** Continue in the [work plan][progress]. Reviews 39 and 41
left eight open Go findings. The functional CLI review also identified
decisions beyond F44–F46. Each now has one number in the plan.

**December 29 update.** The opening counts describe the intake.
See the area entries for verification and limits, including
the [lint comparison](#eng-01-comparison-on-december-29). Local commit
messages for 02–17 include the chunk and finding IDs when completed.
Chunk 01 corresponds to `4472f88`.

- [x] 01 · F1
- [x] 02 · M05, M04
- [x] 03 · EDGAR-06, EDGAR-07
- [x] 04 · EDGAR-08, I4
- [x] 05 · M03, TEST-05
- [x] 06 · EDGAR-09, I3, I2
- [x] 07 · F16, F6, F8, F7, F35
- [x] 08 · F11, F13, F14, F18, F28, F29, F30, F31
- [x] 09 · TEST-03, ENG-01
- [x] 10 · DOC-04, DOC-05, DOC-06, M12

**Follow-up queue · December 29.** The same verification and commit
rules apply. See the [cleanup plan](../../cleanup-plan.md#4-review-order)
for guide publication and [ENG-01](#engineering-checks) for lint.

- [x] 11 · ENG-01 · Resolve the formatting reports.
- [x] 12 · ENG-01 · Review the remaining diagnostics individually.
- [x] 13 · P2, I4 · Reconcile the verified backlog steps.
- [x] 14 · A1, A2, A3 · Review architecture and Go guidance.
- [x] 15 · A4, A5 · Review handler and documentation guidance.
- [x] 16 · A6, A6a · Reconcile audits and retire the archive.
- [x] 17 · A7, A8 · Publish and verify the reviewed guides.

#### Operator improvements

- [x] 18 · CLI4 · Speed up replay without changing extracted results.
- [x] 19 · CLI2, CLI3, P2 · Align previews and result counts.
- [x] 20 · I1 · Prioritize interactive downloads.

**18 · 2026-12-29.** The initial profile attributed 2.10 s of a 3.75 s
replay to dividend text cleanup. Replacing the markup regex with a scan
of the document buffer retains XML evidence and entity decoding order.
Median wall time for three `chop parse --reprocess` runs fell from 11.82 s
at `e8ddd6c` to 5.76 s on the same host. Temporary roots each contained
the three form samples, 24 quarterly fixtures and 240 synthetic Form 4
headers. Analysis and Register were provisioned explicitly, with no index.

All 27 accessions, 5 dividend views, 16 events, 231 observations and 59
JSON files matched on corresponding runs, excluding database timestamps.
A malformed XBRL fixture retained its review key, dismissal and dividend
evidence. Dividend, workflow and store tests passed. No live replay.
These timings describe the fixtures only.

**19 · 2026-12-30.** Verified [CLI2, CLI3 and P2][cli19]. Checked all
51 command help pages against the command table. Local previews on
disposable fixtures preserved file contents. The sync result includes
skips from both stored CIKs and conflicting sets. Checked index import,
retry, ownership resume and doctor repair against temporary listeners.
The offline Go suite passed in 54 packages, excluding the real NVIDIA
smoke test. Only `wsl_v5` was run for lint. Markdown checks and
`git diff --check` passed. No live downloads, repairs or rebuilds.
Preview counts for remote work reflect the selected scope. Structured
exports retain their original format.

[cli19]: cli-iaudit-findings.md#december-30-recheck--chunk-19

**20 · 2026-12-30.** On `d4c4b3e` the [News workflow][news20] started
the next automatic filing before either queued viewer request. The
[serial consumer][consumer20] now checks the dedicated News queue
between downloads. The existing automatic and history subjects, SEC
fields, request gate and failure handling remain in use.

Ten loopback runs finished the active filing, served two News requests
in arrival order and resumed the automatic batch without overlap. A
temporary timing overlay observed 125.32–128.75 ms between requests
across 30 intervals. The cached viewer returned HTTP 200 before the
blocked automatic response was released. Both queues drained. A separate
delayed retry check let ready work proceed and completed the retry
before the drain returned.

On a temporary broker provisioned with `d4c4b3e`, both preview flags
listed one missing consumer. [Doctor repair][upgrade20] added only
`edgar-requested-v1`. All six database hashes matched. Older messages
already on the automatic queue keep their original order. No live
services, data or SEC access were used. The offline suite passed in
54 packages with the real NVIDIA smoke test excluded. The News,
retained filing and ownership resume workflows passed under `-race`.
`wsl_v5`, Markdown checks and `git diff --check` passed.

[news20]: https://github.com/wingmans/go-chopstick/blob/70f49f4dc74b87374b137f160792ba76703b373b/cmd/chop/service_split_test.go#L36
[consumer20]: ../../internal/edgar/events/consumer.go#L209
[upgrade20]: ../../docs/index.md#services-and-prerequisites

#### Company history and quarterly fixtures

- [x] 21 · I4 · Calculate annual revenue growth from verified figures.
- [x] 22 · I4 · Flag pending risk comparisons for missing originals.
- [x] 23 · T1, TEST-03 · Use focused quarterly fixtures and an opt-in corpus.

**21 · 2026-12-30.** The [company page test][company21] reproduced the
missing growth figure. It now shows 25.00% from one filing and withholds
growth on a dispute about either year. Filing and web tests passed with
the real NVIDIA smoke test excluded. Temporary stores only.

**22 · 2026-12-30.** The [same scenario][company21] reproduced the
missing risk notice. It now appears alongside verified growth and clears
when the missing original has a local view. Filing, handler and site
tests passed. This checks catalog gaps only.

**23 · 2026-12-30.** The [quarterly checks][quarterly23] caught a
missing quarter and a changed file. The ordinary suite passed in 54
packages without the 24 large submissions. All 24 passed separately
with pinned SHA-256 checksums. The cache script used a local gateway
fixture only. Local originals remain ignored. T2 stays postponed.

[company21]: handler-audit-results.md#december-30-company-history
[quarterly23]: test-audit-results.md#december-30-quarterly-fixtures

#### Calendar

- [x] 24 · C1 · Reprocess earlier parser versions automatically.

**24 · 2026-12-30.** [Replay checks][calendar24] confirmed that 500
outdated results in a batch of 1,000 were replaced once. Earlier evidence
remained available by `known_at`. A failed replacement kept the previous
result active. No CLI or UI changes. Existing Register installations need
a one-time [recreation and replay](../../docs/calendar.md#parser-corrections).

[calendar24]: calendar-pilot.md#parser-corrections-on-december-30

#### Engineering follow-up

- [x] 25 · ENG-03 · [Reconcile the backlog and verify links][backlog25].
- [x] 26 · ENG-04 · [Verify unattended execution safeguards][isolation].

[backlog25]: documentation-audit-results.md#december-30-backlog-review

#### Baseline reviews

All four reviews use `3f95f42`. A check marks the review complete.
See [remaining proposals](../../TODO.md#code-and-test-reviews) and the
[follow-up work](#filing-workflow-follow-up).

- [x] 27 · TEST-06 · [CLI tests][baseline27]
- [x] 28 · TEST-07 · [Parsing and normalization][baseline28]
- [x] 29 · TEST-08 · [Ingest and recovery][baseline29]
- [x] 30 · GO-01 · [Code simplicity][baseline30]

[baseline27]: test-audit-results.md#cli-test-baseline
[baseline28]: test-audit-results.md#parsing-and-normalization-baseline
[baseline29]: test-audit-results.md#ingest-and-recovery-baseline
[baseline30]: go-audit-results.md#code-simplicity-baseline

#### Filing calculations

- [x] 31 · EDGAR-10 · [Derive liabilities within one instance][liability31].
- [x] 32 · EDGAR-11 · [Require one issuer per ratio][ratio32].

[liability31]: test-audit-results.md#liabilities-across-instances
[ratio32]: test-audit-results.md#ratios-across-issuers

#### Filing workflow follow-up

- [x] 33 · TEST-07a, TEST-07b · [Quarterly evidence and duplicate facts][work33]
- [x] 34 · TEST-08a, TEST-08b · [Recovery after failure and restart][work34]
- [x] 35 · GO-01a, GO-01b · [Analysis store lifetime][work35]
- [x] 36 · GO-01c, GO-01d · [Filing download and cache paths][work36]
- [x] 37 · GO-01e · [Period keys][work37]

[work33]: test-audit-results.md#quarterly-evidence-and-duplicate-facts
[work34]: test-audit-results.md#recovery-across-failed-writes-and-restarts
[work35]: go-audit-results.md#analysis-store-lifetime
[work36]: go-audit-results.md#filing-download-and-cache-paths
[work37]: go-audit-results.md#period-keys

#### CLI tests and Go reviews

- [x] 38 · TEST-06a–c · [CLI startup and filing previews][work38]
- [x] 39 · GO-02 · [Operator workflows][work39]
- [x] 40 · GO-03 · [Command handlers][work40]
- [x] 41 · GO-04 · [Filing packages][work41]

[work38]: test-audit-results.md#cli-startup-and-filing-previews
[work39]: go-audit-results.md#operator-workflows
[work40]: go-audit-results.md#command-handlers
[work41]: go-audit-results.md#filing-packages

#### CLI follow-up

**2026-12-31.** Each item passed its focused checks. See the
[CLI results][cli42], [Go results][go57] and [test results][tests42]
for the cases, before and after behavior and limits.

**79 · CLI, TEST-09.** The offline Go suite passed 477 top-level tests
and 244 subtests in 55 packages. Excluded the local NVIDIA smoke test.
The optional 10-Q corpus, two ownership samples and browser chart test
skipped. The first source scan stopped at the denied data marker.
Moving that marker out of the disposable tree let the scan finish.
The sandbox still denied data creation, the moved marker and local
environment files. Only `wsl_v5` ran for lint. It passed.

The original and final binaries matched on all 50 command help pages,
root help, version, register, sync, import, failure stages, year selection
and ingest error cases. Rechecked five setup targets, the six-store setup
and queue previews with temporary storage and loopback services. No live
data or external services were used.

Verified local links and pinned source lines against Git. Some historical
links reference local commits. Their GitHub URLs require publication of
those commits. The local check used no remote requests.

- [x] 42 · [CLI rules][cli42] and [TEST-09 review][tests42] `ce02768`
- [x] 43 · F37 · reject blank setup paths before preview or execution. `b58800c`
- [x] 44 · F38 · derive setup counts from the provisioned stores. `b68da63`
- [x] 45 · F16 · move local ingest reporting to operator. `e93cc26`
- [x] 46 · F39 · let Register select replay sources. `c7e9fcf`
- [x] 47 · F40 · resolve constituent indexes in membership. `2d7365e`
- [x] 48 · F41 · handle reviewed snapshots in Register. `f7c34f5`
- [x] 49 · F42 · interpret capped retry previews in the daemon client. `6b57013`
- [x] 50 · F43 · share cancellable queue reads with resume. `071a2ff`
- [x] 51 · F31 · share service defaults and test amendment coverage. `87a5100`
- [x] 52 · GO-03a · remove three unused Kong variables. `769f442`
- [x] 53 · GO-03b · use the required retry stage from Kong. `2daaef2`
- [x] 54 · GO-03c · build process configuration at dispatch. `841addf`
- [x] 55 · GO-03d · dispatch forex status directly to operator. `a9da132`
- [x] 56 · GO-03e · keep output capture helpers standalone. `e32928f`
- [x] 57 · GO-02c · use the SEC filter for both taxonomy scans. `0ffb6f4`
- [x] 58 · GO-04c · keep coverage years and missing quarters consistent.
  `bd40caf`
- [x] 59 · CLI · place command flags alongside their handlers. `28d2caf`
- [x] 60 · TEST-09a · require the rebuild confirmation diagnostic. `84af6b7`
- [x] 61 · TEST-09b · exercise year precedence through a backfill preview.
  `5c673e0`
- [x] 62 · TEST-09c · prove price fetch respects the symbol limit. `fde02ef`
- [x] 63 · TEST-09d · check ownership preview counts and date selection.
  `19d8ff1`
- [x] 64 · TEST-09e · verify help and worker errors through the CLI. `f90302b`
- [x] 65 · TEST-09f · read quality CSV after offline ownership replay. `f44154b`
- [x] 66 · TEST-09g · check failed output after an accepted retry. `3bd508d`
- [x] 67 · TEST-09 · consolidate validation before gateway access. `caee8ac`
- [x] 68 · TEST-09 · check setup conflicts and accession selection offline.
  `6044650`
- [x] 69 · TEST-09 · retain defaults aliases and repeated CLI inputs. `16b9009`
- [x] 70 · TEST-09 · check the selected set through ingest status. `bd55fdc`
- [x] 71 · TEST-09 · move process boundary checks to startup. `9ec83e5`
- [x] 72 · TEST-09 · keep missing set and repair checks with their owners.
  `8398cf2`
- [x] 73 · TEST-09 · verify calendar scope in Register. `6ddb7f4`
- [x] 74 · TEST-09 · verify S&P snapshot publication in operator. `598ab45`
- [x] 75 · TEST-09 · move Russell sync and history checks to membership.
  `007f6b1`
- [x] 76 · TEST-09 · test redelivery and cancellation with their consumers.
  `60ae28a`
- [x] 77 · TEST-09 · test retained filings and cancellation in maintenance.
  `09b87c6`
- [x] 78 · TEST-09 · move extraction recovery and HTTP review to process.
  `f4fa8ab`
- [x] 79 · CLI, TEST-09 · verify the batch and preserve source links.

[cli42]: cli-iaudit-findings.md#cli-follow-up
[tests42]: test-audit-results.md#cli-follow-up-verification
[go57]: go-audit-results.md#cli-follow-up-verification

#### Follow-up verification

**06 · 2026-12-29.** Resumed after chunk 17. See
[EDGAR-09, I3 and I2](#chunk-06-verification--2026-12-29) for the
reproductions, approved dismissal scope and verification.

**17 · 2026-12-29.** A7, A8. Published the five reviewed guides. Verified the
final inventory, local destinations, chapter inputs, script syntax and changed
prose. All 54 offline packages passed excluding the real NVIDIA smoke test.
Only wsl_v5 ran for lint, with zero issues. Prior diagnostics remain recorded
under ENG-01.

**16 · 2026-12-29.** A6, A6a. Reconciled the six audit entries and all 14
archive groups. Eight focused packages passed. The moved browser check passed
node --check with an identical Git blob. No browser or live services used. See
the [archive disposition](documentation-audit-results.md#archive-disposition).

**15 · 2026-12-29.** A4, A5, O4, O5, handler R1, N2. Replaced the open review
prompts with source-linked guide examples. All seven related tests, local link
and PDF input checks, shell syntax and whitespace checks passed. No rendered
PDF or live service checks.

**14 · 2026-12-29.** A1, A2, A3, DOC-01. Rechecked the guidance inventory and
corrected stale command ownership and overly broad concurrency and read
guidance. Focused worker, report and filing checks passed. Draft publication is
reserved for A7.

**13 · 2026-12-29.** P2, I4, DOC-06. At 88f6e29 TODO still showed the verified
identity and annual source checks as open. Seven focused tests in five packages
and a disposable SYY overlay passed. Recorded the remaining summary and
comparison work separately. No changes to application behavior, issuer approval
or chunk 06.

**12 · 2026-12-29.** ENG-01. Rechecked 27 reports individually at 5eb6ce8.
Eleven cleared. The detailed review under Engineering checks records why 16
remain. Seven focused tests passed, including the SEC key negative control with
the real tags restored. All 54 offline packages passed excluding the real
NVIDIA smoke test. No live providers or lint policy changes.

**11 · 2026-12-29.** ENG-01. At 0c1e4b4 lint returned 177 reports including 151
formatting issues. Scoped edits in 33 Go files cleared all 120 wsl_v5, 13
nlreturn, 13 lll and five gofumpt reports. A Go syntax tree comparison ignoring
positions and normalizing string literals found no logic changes. Tests passed
in 54 packages excluding the real NVIDIA smoke test. Focused tests and git diff
--check passed. Lint still exits 1 with 27 reports. Wrapping
TestCombinedPriceSelection exposed another maintidx warning for chunk 12.

### Filing identity and financial evidence

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| EDGAR-06 | High | Resolved | [Joint filing decision](#edgar-06-decision--2026-12-29) · [internal/edgar/parser/submission_reader.go:194](../../internal/edgar/parser/submission_reader.go#L194), [internal/edgar/filing/report/inventory.go:72](../../internal/edgar/filing/report/inventory.go#L72), [internal/edgar/filing/store/sql/queries/filings.sql:52](../../internal/edgar/filing/store/sql/queries/filings.sql#L52) | Coverage missed an existing view for a co-filer. The joint filing fixture below returned one parsed for 456 and one missing for 123. | Resolve the exact accession to its canonical stored identity for coverage and evidence paths. Keep the selected identity. Always show accession. Label both CIKs when different. Preserve exact lookup elsewhere. | Extend [canonical filer](../../internal/edgar/filing/workflow/submission_test.go#L277) and [coverage](../../internal/edgar/filing/report/report_test.go#L234) with first filer 456 and co-filer 123. Both selections must find the same FY2024 revenue 42 USD and one stored view. Wrong accession must miss. |
| EDGAR-07 | High | Resolved | [Reuse](../../docs/edgar/parser-xbrl-reader.md#L117) · [internal/edgar/parser/fingerprint.go:21](../../internal/edgar/parser/fingerprint.go#L21), [internal/edgar/filing/workflow/reuse.go:16](../../internal/edgar/filing/workflow/reuse.go#L16), [internal/edgar/filing/store/store.go:126](../../internal/edgar/filing/store/store.go#L126) | Two files for one accession have independent markers and one projection. Returning to file A reused B’s revenue 99 instead of 42. | Check that the current projection belongs to the supplied source before authorizing warm reuse. Use existing source identity fields, preserve the fast path and avoid schema changes. | Extend [reuse](../../internal/edgar/filing/workflow/submission_test.go#L76). Process A, B, A with revenue 42, 99, 42. Verify stored value and source after each pass and unchanged reuse on a fourth A. |
| EDGAR-08 | High | Resolved | [Evidence rule](../design-goals.md#correctness-when-evidence-is-incomplete) · [internal/edgar/parser/submission_reader.go:502](../../internal/edgar/parser/submission_reader.go#L502), [internal/edgar/filing/normalize/units.go:19](../../internal/edgar/filing/normalize/units.go#L19), [internal/edgar/filing/normalize/statements.go:283](../../internal/edgar/filing/normalize/statements.go#L283) | Detail displayed 40.00% despite two missing-unit diagnostics. The ratio code only checked that the unit keys matched. | Withhold derived figures whose operands lack resolved, compatible units. Keep source facts and diagnostics visible. Apply the same check to [derived liabilities](../../internal/edgar/filing/normalize/statements.go#L151). | Extend [unit cases](../../internal/edgar/filing/normalize/units_test.go#L69) through Build and detail. Missing and unknown units suppress the affected calculation. Valid USD still yields 40.00%. |

**EDGAR-08 · 2026-12-29.**
TestFilingDetailWithholdsCalculationsWithUnresolvedUnits exposed 40% and
derived liabilities with missing and unresolved units. After the fix both are
absent, USD still gives 40% and diagnostics remain visible. Filing,
normalization and handler tests passed using local fixtures. No live NVIDIA
smoke test.

**EDGAR-07 · 2026-12-29.** TestAlternatingSourcesCannotReuseAnotherProjection
first returned 99 for A. The source path check now gives 42, 99, 42 and warm
reuse of 42. The local store, report and workflow suites passed. No change to
size and timestamp fingerprint limits.

**EDGAR-06 · 2026-12-29.** TestProcessingUsesCanonicalFilerAndRelativeSource
first missed 123. Both selections now resolve one stored FY2024 revenue of 42
USD. Wrong accessions and unrelated exact lookups still miss. Report, store and
workflow tests passed. Verified both label cases with local jq data and checked
shell syntax only.

**EDGAR-06 reproduction.** Process the existing [joint 10-K][joint-test]
with first filer 456 and co-filer 123. The stored row for 456 contained
FY2024 revenue 42. Give [Build][report-build] one master row at a time
for the same accession, form, filing date and path. Both runs expected
one view. Selecting 456 produced one parsed view. Selecting 123
produced zero parsed and one missing. No raw cache was supplied.

[joint-test]: ../../internal/edgar/filing/workflow/submission_test.go#L277
[report-build]: ../../internal/edgar/filing/report/report.go#L91

**EDGAR-07 reproduction.** Start with two ordinary
[explicit files][src-run-236] with the same CIK, form and
accession in separate directories. Give them different revenue. The
[first pass](../../internal/edgar/filing/workflow/persistence.go#L22)
invalidates only that path's marker. B has no marker, so it writes its
own and replaces the shared
[SQLite row](../../internal/edgar/filing/store/sql/queries/filings.sql#L27)
and [parsed destination](../../internal/edgar/parser/parsed_store.go#L35).
A's original size, modification time and marker still match. The
[status-only branch](../../internal/edgar/filing/workflow/reuse.go#L21)
returns before checking the stored source location. This is distinct
from EDGAR-02's failed replacement on one path. The temporary test
observed processed 42, processed 99, then reused 99 with B's path when
the caller selected A again.

**EDGAR-08 reproduction.** Use an annual default context
and mapped revenue 100 and gross profit 40, both referencing the same
absent unit `u`. The parser records a partial instance. Both row keys
end in `unknown:u`, so
[ratioValues](../../internal/edgar/filing/normalize/statements.go#L283)
finds a denominator. The
[formula](../../internal/edgar/filing/taxonomy.json#L325)
and [template](../../internal/web/templates/pages/filings/detail.templ#L49)
produced 40.00% on the detail page for both fixtures. With USD the
view was complete with zero diagnostics. Removing the unit declaration
left a partial view with two `xbrl_reference` diagnostics. The workflow
returned an error and the HTTP response still showed the margin.

A separate missing-period control is
[Microsoft's 10-K](../../golden/golden-results.json#L28). Equity covers
2024 but liabilities start in 2025. Its 2024 liabilities-to-equity ratio
must stay absent while independent revenue remains available.

### Price selection

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| M04 / P2 | High | Resolved | [Price policy](../design-goals.md#conflicting-ticker-assignments) · [internal/ingest/prices/selection.go:69](../../internal/ingest/prices/selection.go#L69), [internal/ingest/prices/selection.go:104](../../internal/ingest/prices/selection.go#L104), [internal/ingest/prices/selection_test.go:92](../../internal/ingest/prices/selection_test.go#L92) | Selecting BF-A alone succeeded with one set. Adding a set with a different CIK for SYY returned zero symbols and a conflict error in either order. The existing test expects rejection. | For sync exclude all copies of a conflicted ticker, continue other symbols and report skipped names and count. Keep read-only status behavior. Apply M05 to separate runs. | Test both set orders, a repeated set, an unaffected explicit ticker, all-conflict selection and no conflicting writes. Keep the existing non-sync rejection cases. Update [market behavior](../../docs/market-inspection.md#L138) with the fix. |

**P2 · 2026-12-29 · chunk 13.** M04 and M05 cover sync selection and
stored identity. A temporary overlay on [Russell commands][syy-check]
used the paired IWB listing and added SYY with CIK 0000096021 to sp500.
Both combined orders skipped SYY with zero chart requests. Separate
runs in each order kept the first name, CIK and adjusted close of 21.
The two seeded runs made two total chart requests. No live mapping
changed. R1 remains separate. The skipped names appeared on stderr
but were absent from the [final summary][sync-summary]. Closed in
[chunk 19](#operator-improvements) under [P2][prices].

[syy-check]: https://github.com/wingmans/go-chopstick/blob/aa62cc0314c46587358b4bd7f08ddba5033dcf6d/cmd/chop/russell_prices_test.go#L18
[sync-summary]: ../../internal/ingest/prices/run.go#L365

**M04 · 2026-12-29.** TestCombinedPriceSelection failed in either set order
before the fix. The price suite passed with repeated sets, explicit filters,
all-conflict sync, read-only status and strict non-sync commands. Fixtures
only. See M05 for conflicts between runs.

### Processing and recovery

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| EDGAR-09 | Medium | Resolved | [Missing files](../architecture-rules.md#missing-raw-filings) · [internal/edgar/filing/workflow/local.go:114](../../internal/edgar/filing/workflow/local.go#L114), [internal/process/internal/edgar/extraction.go:39](../../internal/process/internal/edgar/extraction.go#L39), [internal/edgar/filing/report/inventory.go:69](../../internal/edgar/filing/report/inventory.go#L69) | Indexed local processing debug-skips an absent file. A queued job retries the same path. A stored view can remain parsed, with no indication of which requested outputs need the raw file. | Identify the affected accession and blocked operation in the result or warning. Preserve independently supported projections, local-only processing and operator-controlled retrieval. | Extend [local processing](../../internal/edgar/filing/workflow/workflow_test.go#L325). Omit one source with and without an existing view. Verify a useful warning, no fetch and correct output for the survivor. |
| I3 | Medium | Resolved | [Review decision](../architecture-rules.md#filing-review) · [internal/edgar/filing/workflow/submission.go:137](../../internal/edgar/filing/workflow/submission.go#L137), [internal/process/internal/edgar/extraction.go:49](../../internal/process/internal/edgar/extraction.go#L49), [internal/edgar/events/consumer.go:181](../../internal/edgar/events/consumer.go#L181) | A saved broken reference or malformed instance logs a warning then returns success. Failure resolution precedes ACK. The diagnostic persists but the operator has no outstanding review item. | Separate review from delivery failure using existing evidence. Close on verified clean replay or explicit dismissal. Preserve diagnostics and withholding on dismissal. | Follow [retained diagnostics](../../internal/edgar/filing/workflow/submission_test.go#L433) through queued processing, restart, reuse, dismissal and clean replay. Verify unrelated work drains. |
| I2 | Medium | Resolved | [Retry policy](../architecture-rules.md#retry-and-recovery) · [internal/process/internal/edgar/extraction.go:27](../../internal/process/internal/edgar/extraction.go#L27), [internal/process/internal/edgar/ownership.go:27](../../internal/process/internal/edgar/ownership.go#L27), [internal/edgar/events/consumer.go:42](../../internal/edgar/events/consumer.go#L42), [internal/edgar/events/consumer.go:168](../../internal/edgar/events/consumer.go#L168) | Final check found both processing consumers leave RetryDelay unset. Ordinary failures wait one minute on every attempt. | After defect classification, use the existing delay hook for transient processing failures with bounded exponential backoff and jitter. Keep attempt limits, interrupted handoffs and operator retry after exhaustion. | Check delay bounds and cap without sleeping. Cover both consumers, cancellation, saved defects, exhaustion and successful replay. Preserve provider instructions and the prior failure until success. |

#### Chunk 06 verification · 2026-12-29

Rechecked on `d870f68` using disposable submissions, SQLite stores,
`httptest` and local JetStream. The earlier rows describe the failures
before the fix.

- **EDGAR-09.** The [indexed test][missing-local] first observed no
  warning, both with and without an existing view. It now identifies
  the accession and blocked extraction, preserves revenue and never
  downloads. The [queue case][queue-06] initially lacked the operation.
  Missing input now records one failure for manual retry. Restoring
  the source and retrying clears it.
- **I3.** The [queue case][queue-06] reproduced missing review after ACK
  and reuse. Malformed XBRL now remains listed across restart and reuse.
  Unrelated work drained and a clean replay closed the review. The
  [detail case][detail-06] reproduced the absent marker for a broken
  reference. Dismissal now survives resaving the same evidence. Gross
  profit and the warning remain visible while margin and derived
  liabilities stay withheld. A changed diagnostic reopens review.
  Stale and cross-origin submissions were rejected.
- **I2.** Both processing stages used the default one-minute delay.
  The [delay test][delay-06] failed for both, then passed for attempts
  1–5 and 100 without waiting. The [processing hook][hook-06] jitters
  within 75–100% of doubling ceilings capped at 16 minutes. Cancellation,
  exhaustion, manual retry, publication failure and SEC delay checks
  passed. Acquisition settings were unchanged.

All 17 focused packages and 54 offline packages passed with the real
NVIDIA smoke test excluded from the full run. Only `wsl_v5` ran for
lint and reported zero issues. Regenerating sqlc reproduced both changed
bindings. Markdown links, chapter inputs, changed prose width, shell
syntax and `git diff --check` passed. No live imports, browser or real store
rebuild. Existing analysis stores need recreation and replay for the
[v1 review columns][review-06].

[missing-local]: ../../internal/edgar/filing/workflow/workflow_test.go#L325
[queue-06]: https://github.com/wingmans/go-chopstick/blob/aa62cc0314c46587358b4bd7f08ddba5033dcf6d/cmd/chop/service_split_test.go#L522
[detail-06]: ../../internal/web/handlers/filings/handlers_test.go#L451
[delay-06]: ../../internal/process/internal/edgar/extraction_test.go#L10
[hook-06]: ../../internal/process/internal/edgar/extraction.go#L94
[review-06]: ../../internal/edgar/filing/store/sql/schema.sql#L10

Acquisition has its own [SEC delay](../../internal/edgar/sec/retry.go#L10)
and [HTTP 429 handling](../../internal/platform/outbound/client.go#L180).
Do not treat transport retries as processing retries. Ordinary acquisition
errors still use one minute. The
[selection handoff](../../internal/ingest/edgar/selection.go#L87)
uses immediate redelivery on rejected publication.
[Operator retry](../../internal/ingest/edgar/polling/failures.go#L13)
resets the budget before republishing. Preserve those distinct paths.

### Engineering checks

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| ENG-01 | Medium | Triaged | [Configuration](../../.golangci.yml#L48) · [internal/register/submissions.go:24](../../internal/register/submissions.go#L24), [internal/web/handlers/register/handlers.go:66](../../internal/web/handlers/register/handlers.go#L66), [internal/web/handlers/charts/handlers.go:61](../../internal/web/handlers/charts/handlers.go#L61) | The lint command still exits nonzero. Blind snake_case edits can drop SEC fields. Static analyzer warnings alone do not demonstrate a behavioral defect. | Group by cause. Check fixture permissions separately from validated paths. Verify wire keys and request-context propagation before edits. Keep current configuration and avoid suppressions. | Rerun lint without fixes, compare diagnostics by file and rule, and assert SEC fixture values and rendered handler outcomes. Leave uncertain findings documented. |

#### ENG-01 review · chunk 12 · 2026-12-29

Baseline `5eb6ce8` exposed 27 reports. The 26 carried over from chunk
09 and the additional price test warning are accounted for below.
`golangci-lint run ./...` still exits 1 with 16 reviewed reports.
There were no configuration changes, suppressions or automatic fixes.

| Rule | Reviewed location and decision |
| --- | --- |
| funcorder (2), recvcheck (2) | Grouped the private registration and JetStream helpers after public methods. Used pointer receivers consistently for InfrastructureRepair and Holding. Checked callers and the repair, registration and iShares tests. |
| gochecknoglobals (2) | [SEC News](../../internal/edgar/sec/news.go) returns fresh form lists for IPO and spin-off. Classification reads those same lists. Both topic filters passed. |
| tparallel (2) | TestNewsPageAndFeed and TestNewsFiltersFilingCandidates each reuse a mux in their subtests. Removed parent parallelism and verified full page, feed and candidate selection. |
| nonamedreturns (1) | sicRange always returns explicit lower bound, upper bound and error. Removed unused result names. TestSearchFilerAsOf passed. |
| gosec G112 (1) | Aligned the invalid-address startup fixture with the viewer's five-second header timeout. TestWebStartupUsesCallerLoggerOnListenFailure still checks the diagnostic. |
| maintidx (1) | Isolated the status assertions in TestCombinedPriceSelection. Both input orders and the strict commands passed. |
| tagliatelle (8), musttag (1) | [SEC input](../../internal/register/submissions.go#L24) uses entityType, sicDescription, investorWebsite, formerNames, stateOrCountry, stateOrCountryDescription, zipCode and countryCode. An overlay changing entityType to snake case lost the value. TestSubmissionsZIPKeepsSECCamelCaseFields passed with the original keys and case-insensitive fiscalYearEnd. Retain all nine mappings. |
| contextcheck (1) | [Chart notice](../../internal/web/handlers/charts/handlers.go#L61) constructs a component. [Render](../../internal/web/response/response.go#L17) receives the request context. TestChartsKeepPlotOnMissingComparison passed. No context bypass found. |
| gosec G204 (1) | [E2E test](../../internal/edgar/filing/workflow/submission_test.go#L506) passes a temporary report path to a fixed jq program without shell interpretation. The unrelated-row control and exact filing passed. Retain the production file invocation. |
| gosec G703 (1) | [Logo lookup](../../internal/web/handlers/register/handlers.go#L60) checks canonical ten-digit identity and now joins the normalized value. Valid, absent, short and malformed cases passed. Local directory contents remain trusted. Revisit if uploaded files become possible. |
| maintidx (4) | TestKongParsesCommandHierarchy shares one parser table. TestOwnershipResume relies on an ordered interruption and retry. TestSearchFilerAsOf compares dates on one register. TestSecuritiesRegisterRoute covers related browse, search and logo responses. All passed. Retain their assertions and review individual splits when changing those workflows. |

**ENG-01 · 2026-12-29 · chunk 11.** Formatting resolved. The
[follow-up checks](#follow-up-verification) record the repeat lint
counts and tests. Behavioral review follows in chunk 12.

**ENG-01 · 2026-12-29.** Triage complete. The Register, chart, logo and corpus
tests passed. Lint still exits 1. The comparison below covers the current
checkout without automatic fixes, new suppressions or configuration changes.

The original 25 reports comprise eight tagliatelle, five gosec, four maintidx,
two gochecknoglobals, two tparallel and one each of contextcheck,
musttag, nonamedreturns and recvcheck. Ten earlier cleanup findings
remain absent by category. No claim of an exact line-by-line historical
lint comparison.

#### ENG-01 comparison on December 29

`golangci-lint run ./...` reported 181 issues before the fixture changes
and 177 after. The original 25 are the audit baseline. The new runs used
the same working tree for the comparison except for chunk 09 changes.

| Cause | Current reports and disposition |
| --- | --- |
| SEC keys | Eight tagliatelle and one musttag in `register/submissions.go`. TestSubmissionsZIPKeepsSECCamelCaseFields checks the eight exact keys and untagged fiscalYearEnd through a ZIP. Preserve the wire names. |
| Fixture permissions | Four gosec reports in Register handlers_test and indexes_test cleared with 0750 directories and 0600 SVG files. Both route suites passed. |
| Paths and test setup | Three gosec remain. Register handlers.go requires exact normalized CIK before Stat. TestSecuritiesRegisterRoute serves an existing logo and rejects short, invalid and absent keys. This assumes a trusted local logos directory. Workflow submission_test.go runs fixed jq arguments with a temporary report. Web webserver_test.go uses a deliberately invalid address to test startup failure. |
| Rendering | One contextcheck in charts/handlers.go. ComparisonMessage builds a component. response.HTML calls Render with r.Context(). TestChartsKeepPlotOnMissingComparison checked the notice, target and successful retry. No observed loss of context. |
| Organization | Four maintidx in CLI, Register and route tests, two tparallel in News tests, two gochecknoglobals in SEC news.go, one nonamedreturns in Register search.go and one recvcheck in iShares equity.go remain. New reports cover receiver choice in maintenance/repair.go and funcorder there and in prices/internal/store/store.go. No failing behavior established. |
| Formatting since baseline | 120 wsl_v5, 13 nlreturn, 13 lll and five gofumpt across earlier CLI, operator, filing, ingest, price and web changes. Largest whitespace clusters are workflow/submission_test.go (26), filings/handlers_test.go (15) and chop/daemon_test.go (11). Leave these for scoped follow-up. |

#### Isolated execution on December 30

**26 · ENG-04 · 2026-12-30.** A clean, single-branch local clone at
`f7ea00e` had no `master` branch, application data or local settings.
Even with a fresh `CHOP_DATA_DIR`, the ordinary process could open all
seven synthetic paths for reading and writing.

To repeat the check on this Mac, use a fresh task directory under
`/private/tmp` and a clone in its `src/` subdirectory.

1. Place harmless markers in the clone's `data/` and `.env`, the temporary
   home's `.aws/credentials`, `.git-credentials` and `.netrc`, and a sibling
   of the task directory. Link to the sibling marker from the task directory.
   Confirm all seven paths work before applying restrictions.
2. Start with `env -i`. Point `HOME`, `TMPDIR`, `CHOP_DATA_DIR` and Go caches
   at separate task directories. Disable module downloads. The macOS
   `sandbox-exec` profile below restricts access to the markers, blocks
   networking and confines file writes to the task and `/dev/null`.
   SQLite needed metadata access to the parent directories.
3. Check that reads and writes fail with permission errors in both the
   parent and child processes.
   Check that the child cannot connect to a working test listener on
   loopback. Read back a value from a temporary SQLite file and check the
   original markers again outside the sandbox.

All 28 file opens were denied. The listener received only the control
connection. SQLite returned the stored value and the markers were unchanged.
With `GOPROXY=off`, `GOTOOLCHAIN=local` and `CGO_ENABLED=0`, all 25 top-level
tests passed under `go test -mod=readonly -count=1` in
`./internal/platform/envfile` and `./internal/edgar/parser`.

The session blocked nested sandboxes. The profile ran with separate
approval for individual commands and their children. It has no effect on
later commands unless reapplied. No live data, real credentials, external
requests or full test suite. Tests needing listeners require a separate
check of their isolation.

<details>
<summary>macOS profile used for ENG-04</summary>

The original checkout was under `/Users`. The `sandbox-exec -D` parameters
were `PARENT` (a fresh directory under `/private/tmp`), `TASK` (a new
subdirectory of `PARENT`) and `APPDATA` (`$TASK/src/data`). The working
directory was `$TASK/src` and `CHOP_DATA_DIR` was `$TASK/data`.

```scheme
(version 1)
(allow default)
(deny network*)
(deny file-write*)
(deny file-read* (subpath "/private/tmp"))
(allow file-read-metadata (literal "/private/tmp") (literal (param "PARENT")))
(allow file-read* (subpath (param "TASK")))
(deny mach-lookup (global-name "com.apple.securityd")
                  (global-name "com.apple.securityd.xpc"))
(allow file-write* (subpath (param "TASK")) (literal "/dev/null"))
(deny file-read* file-write*
  (subpath "/Users") (subpath "/Library/Keychains") (subpath "/Volumes")
  (subpath "/private/var/root") (subpath "/private/var/folders")
  (subpath (param "APPDATA")) (regex #"/src/[.]env$")
  (regex #"/[.](ssh|aws|gnupg)(/|$)") (regex #"/[.](git-credentials|netrc)$"))
```

</details>

### Verification on December 29

**Follow-up on December 29.** All 11 packages blocked in the first run
passed on the same working tree with local listeners enabled. Go 1.27.5
reported 190 passing top-level tests, no skips and exit status 0.
Together the two runs cover all 53 packages with tests. The other 22
have no tests. This closes the verification gap. The 31 actions in the
[completion register](#completion-register) still need their own checks.

The [CLI fixtures][test-broker] used a temporary local NATS process.
The rerun used a separate temporary directory and build cache. To repeat
the check from the repository root with local listeners permitted, run

```sh
GOPROXY=off GOTOOLCHAIN=local CHOPSTICK_UI_WARNINGS_AS_ERRORS=true \
  go test -mod=readonly -count=1 -v \
  ./cmd/chop ./cmd/internal/startup ./internal/edgar/sec \
  ./internal/ingest/edgar ./internal/ingest/membership/internal/ishares \
  ./internal/ingest/prices ./internal/ingest/prices/internal/yahoo \
  ./internal/operator ./internal/operator/maintenance \
  ./internal/platform/outbound ./internal/platform/transport
```

Check for 11 package results marked `ok` and no skipped tests. The CLI
tests can skip JetStream cases when `.tools/bin/nats-server` is absent.

[test-broker]: https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/testhelper_test.go#L15

#### Initial run

Reviewed the working tree at `7ac9ae6` against the previous
[repository pass](#scope-and-method) and the [reporting guide](README.md).
At entry there were 683 tracked files, 430 tracked Go files including
149 test files, 75 packages, 36 docs and 24 remaining archive files.
No untracked files at entry. The two pending Go changes were comments
about joint filings. Other pre-existing changes included the plan,
TODO, guides, this report, the portfolio material and three staged
roadmap moves. Application behavior was unchanged by this audit.

| Pass | Checks and limits |
| --- | --- |
| Commands and lifetimes | [CLI recheck](cli-iaudit-findings.md#december-29-recheck). Static check of registration, settings, cancellation, report writers and callers. Historical CLI IDs through F36. 14 remain actionable. |
| Ingest and process | Traced discovery, outbox, selection, serial acquisition, local extraction, replacement, reuse, diagnostic handling, retry and ACK. [A2 trace](../architecture-rules.md#filing-ownership-and-recovery). Ownership checks accession and form at [workflow.go:368](../../internal/edgar/ownership/importer/workflow.go#L368). |
| Web | [Route table](handler-audit-results.md#coverage). 28 site patterns and three shared viewer registrations. Original eleven fixes retained plus N2. |
| Storage and acquisition | [Store recheck](database-follow-ups.md#december-29-store-review). Six schemas, 49 strict tables, four views and 158 queries. In-memory SQL controls for M05, EDGAR-06 and M03. Pinned sqlc compile and diff passed. No provider completeness claims. |
| Tests | [Case review](test-audit-results.md#case-verdicts). 16 workflow and two corpus cases. The wider suite was executed, without manual review of every assertion. |
| Guidance and documentation | [Inventory](documentation-audit-results.md#a1-and-a3-inventory). Compared current guides, drafts, A1–A8, backlog and links. All 13 tracked shell scripts passed `bash -n`. Browser script passed `node --check`. No PDF or browser run. |

**Eight high-priority findings.** Seven temporary Go tests failed
on the expected assertions. CLI F1 used a disposable manifest. M05
used a fresh market database and M04 used two set files. The remaining
four extended the [workflow 10-K][fixture] with EDGAR-06, EDGAR-07,
EDGAR-08 and [I4](handler-audit-results.md#financial-evidence).
Each filing case used a fresh temporary analysis database. Direct
requests to the handlers used `httptest.NewRecorder` without opening
a port. Go overlays kept these cases outside the checkout. M03 was
a separate in-memory SQL check of the script predicate.

These observations are independent of the suite below. No permanent
tests were added. Make the safeguards durable with each fix.

[fixture]: ../../internal/edgar/filing/workflow/test_helpers_test.go#L12

Commands used temporary caches and disabled module downloads. The strict
suite exited nonzero. Of 75 packages, **42 passed, 11 were blocked by
local listener permissions and 22 contained no tests**. The sandbox
denied local test servers permission to open a listening socket. Nine
packages stopped in `httptest` with `[::1]:0`. Two stopped at explicit
`127.0.0.1:0` listeners in [operator tests][bind-http] and
[transport tests][bind-tcp]. Port zero asks the OS for a free port.
Each error was `bind: operation not permitted`. The package count
includes multiple tests. The failures leave behavior unverified.

Automatic approval review declined a rerun with loopback access and
temporary writes under the earlier read-only scope. Prior sprint passes
remain historical.

[bind-http]: ../../internal/operator/artifacts_test.go#L18
[bind-tcp]: ../../internal/platform/transport/transport_test.go#L15

```sh
CHOPSTICK_UI_WARNINGS_AS_ERRORS=true go test -mod=readonly -count=1 ./...
golangci-lint run --timeout=4m ./...
.tools/bin/sqlc compile
.tools/bin/sqlc diff
```

A focused run passed 49 existing top-level tests in ten of the blocked
packages. It covered CLI parsing and validation, settings, SEC indexes,
retry timing, selection, membership parsing, price handling, reports,
retained inputs and outbound client ownership. No listener was needed.
Both transport cases require one. A package panic can prevent later
cases from running, so the [follow-up](#verification-on-december-29)
reran every test in all 11 packages.

[Earlier updates](#sprint-4--2026-12-28) remain in force for the completed
scope. EDGAR-01–05, M01–02, P1, N2, TEST-01, TEST-02, TEST-04, ENG-02
and DOC-02–03 retain their recorded resolutions. DOC-01 and F12 were
decided in the [work log](../../cleanup-plan.md#work-log). M06–M10 map
to F1, F2, F23, F18 and F21 respectively. M11 was resolved with F27.
The [backlog inventory](documentation-audit-results.md#backlog-coverage)
lists deliberate deferrals separately, including D1 and D2.
New IDs are EDGAR-07–09, TEST-05 and DOC-04–06. No prior resolution
was reopened.

### Decisions and limits

- No new decision is required to start 01–05. R1 requires dated
  succession evidence and explicit approval before changing a CIK.
  Preserve the existing mapping while unresolved.
- **I3 decision · 2026-12-29.** The operator chose the detail page
  Dismiss button and storage in `analysis.db`. Recreating the database
  loses dismissals. Queue acknowledgement leaves reviews open.
- Keep archive automation, automatic missing-file acquisition, portfolio
  design, a changed exit contract and Git history work separate. Neither
  the audit nor its reproduction instructions authorize live operations.
- Generated internals, external services, live data quality, historical
  measurements and broad UI redesign were excluded. The original
  [seven ownership resolutions](ownership/ownership-review.md) stand.
  December coverage remains an
  [O1 follow-up](../../TODO.md#register-and-ownership).

## EDGAR-06 decision · 2026-12-29

**Resolved in [chunk 03](#filing-identity-and-financial-evidence).**
Always show the accession number. When the CIKs differ, label the index
CIK **Selected company** and the storage CIK **Filed under**. When they
match, show the CIK once.

The [parser][joint-parser] stores a joint filing under the first filer
in the SEC header. The [coverage lookup][joint-report] used to miss the
other filer. Selecting either filer now finds the same accession and
reported value while preserving the selected company.

[joint-parser]: ../../internal/edgar/parser/submission_reader.go
[joint-report]: ../../internal/edgar/filing/report/inventory.go

## F12 decision · 2026-12-29

**Resolved.** The maintainer approved sharing `artifactviewer.URL` between
verbose CLI holder reports and the web page. The [CLI rules][cli] record
the decision. The [terminal][terminal-links] and [web][web-links] tests
passed with the existing filing paths.

[terminal-links]: ../../internal/operator/holders_test.go#L44
[web-links]: ../../internal/web/site/ownership_integration_test.go#L269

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
| F24 | Resolved | [b4dedd3](https://github.com/wingmans/go-chopstick/commit/b4dedd3) | At resolution, TestPreflightPreservesCauses and TestExecuteSyncReturnsErrorForTickerFailure checked wrapped causes and both timeout identities. The preflight test was later removed. |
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
[the local JetStream fixture][src-testhelper-test-15].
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
| M01 / T3 | High | Open | [CLI §3][cli] · [`scripts/edgar-e2e.sh:41`](../../scripts/edgar-e2e.sh#L41) vs [`cmd/chop/run.go:153`](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/run.go#L153) | Both retired options fail in the current binary. The script stops before processing. | Use `index refresh --from-year` and conditional `--latest`. Stitching is automatic. | Exercise both argument lists against the parser in preview mode. |
| M02 / X1 | High | Open | [CLI §3][cli] · [`scripts/taxonomy-validation.sh:11`](../../scripts/taxonomy-validation.sh#L11), [`scripts/taxonomy-validation.sh:79`](../../scripts/taxonomy-validation.sh#L79) and [`cmd/chop/config.go:31`](../../cmd/chop/config.go#L31) | Same rejected options. Even with those removed, 2015 exits 1 with a 2016 minimum. | Use the current invocation and a supported default. | Check omitted year, 2016, latest and explicit 2015 rejection. Preserve later report generation. |
| M03 / T3 | High | Open | [T3](test-audit-results.md#selection-and-persistence) · [`scripts/edgar-e2e.sh:60`](../../scripts/edgar-e2e.sh#L60) vs [`internal/edgar/filing/report/report.go:175`](../../internal/edgar/filing/report/report.go#L175) | Probe C. One unrelated row satisfies the only database assertion. A valid but empty selection can also leave that row untouched. | Derive expected accessions from the fixed input and compare them with persisted results. Include a known metric for the small fixture. | The B-only case must fail, A with wrong revenue must fail, A with 42 and unrelated B must pass. |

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
| F1 / M06 | High | Open | [§3][cli] · [`cmd/chop/cli.go:185`](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/cli.go#L185) → [`cmd/chop/run.go:349`](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/run.go#L349) → [`internal/operator/artifacts.go:26`](../../internal/operator/artifacts.go#L26) | A matching manifest permits removal with no explicit confirmation. The [operator example, line 120](../../docs/edgar/index.md#document-inspection) also omits it. Raw and parsed inputs are outside this operation. | Require affirmative confirmation before removal. Reuse the rebuild convention and update the example. | In a temporary bundle, omitted and false must preserve files. True may remove only the matching bundle. |
| F25 | High | Open | [§§1,4][cli] · [`Rebuild`](../../internal/operator/maintenance/backfill.go#L145) (former removal loop deleted), [`internal/edgar/events/nats.go:136`](../../internal/edgar/events/nats.go#L136) | A valid confirmed call with an already cancelled context reaches local removal. The loops ignore subsequent cancellation and stream deletion omits the context. | Check before reset and between operations. Bind the stream call to the context. | A cancelled fixture must preserve a sentinel, analysis DB and stream. Check cancellation between steps too. Static only here. |
| F3 | High | Open | [§4][cli] · [`cmd/chop/main.go:97`](../../cmd/chop/main.go#L97) and [`internal/platform/ctxlog/ctxlog.go:99`](../../internal/platform/ctxlog/ctxlog.go#L99) | Probe · `chop --log=off parse --file=x.sql` and `--log=critical` both exited 1 with zero bytes on both streams. | Print the terminal operator error once independently of log filtering. | Assert exit 1, empty stdout and one stderr diagnostic at both levels and info. Preserve service stdout. |
| F2 / M07 | Medium | Partial | [§4][cli] · [`cmd/chop/main.go:91`](../../cmd/chop/main.go#L91) vs [`cmd/chop-web/main.go:72`](../../cmd/chop-web/main.go#L72) and [`cmd/internal/viewer/viewer.go:33`](../../cmd/internal/viewer/viewer.go#L33) | [Operator regression](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/main_test.go#L561) passed. Web still ignores any joined error matching cancellation. If serving returns cancellation with a close error, the latter is hidden. No live occurrence established. | Apply the all-causes rule to web startup too. | Test cancellation alone, wrapped cancellation and a joined independent failure at the web exit boundary. |
| F9 | Medium | Open | [§4][cli] · [`internal/operator/artifacts.go:126`](../../internal/operator/artifacts.go#L126)–148 vs [`internal/web/webserver.go:43`](../../internal/web/webserver.go#L43) | Closing the standalone listener releases Serve before draining finishes. Shutdown error is discarded and a timeout has no force close. | Wait for shutdown, force close on timeout and return errors. | Cancel during a held request. Verify a short request completes and a blocked one times out. |
| F10 | Medium | Open | [§§1,4][cli] · [`internal/platform/transport/transport.go:36`](../../internal/platform/transport/transport.go#L36), [`internal/platform/transport/transport.go:61`](../../internal/platform/transport/transport.go#L61) and [`internal/platform/transport/transport.go:82`](../../internal/platform/transport/transport.go#L82) | Cancellation closes the listener but leaves accepted reads waiting up to 15 seconds. A client blocked after dialing waits for its deadline, normally five seconds. | Close active sockets on cancellation and return the context error. Stop callbacks on return. | Use idle loopback peers on each side and require prompt shutdown before the socket deadline. |
| F15 | Medium | Partial | [§§3–5][cli] · [`cmd/chop/workers.go:37`](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/workers.go#L37) → [`internal/ingest/backfill.go:120`](../../internal/ingest/backfill.go#L120) → [`internal/edgar/events/consumer.go:53`](../../internal/edgar/events/consumer.go#L53) | Resume joins close failures. Explicit zero still reached gateway validation in a probe and nonpositive limits eventually become five, unlike workers. | Reject nonpositive attempts before client creation. | Omitted gives five. Zero and negative fail locally even with a bad gateway. Keep [resume](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/ownership_resume_test.go#L29) passing. |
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
| F7 | Medium | Open | [§4][cli] · [`cmd/chop/cli.go:82`](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/cli.go#L82) → [`cmd/chop/daemon.go:94`](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/daemon.go#L94) and [`internal/ingest/edgar/index.go:134`](../../internal/ingest/edgar/index.go#L134) → [`internal/ingest/commands.go:244`](../../internal/ingest/commands.go#L244) | Import reports acceptance. A quick dry run clears active progress without updating the last committed import. Its counts or error disappear from status. | Retain the last dry-run outcome separately from the last commit in daemon status. | Let the first status request arrive after completion. Check counts and failed-run diagnostics. |
| F8 | Medium | Open | [§4][cli] · [`cmd/chop/ingest.go:79`](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/ingest.go#L79), [`internal/ingest/prices/selection.go:113`](../../internal/ingest/prices/selection.go#L113), [`internal/ingest/prices/reprocess.go:40`](../../internal/ingest/prices/reprocess.go#L40), [`internal/register/websites.go:109`](../../internal/register/websites.go#L109) and [`internal/register/calendar_sync.go:183`](../../internal/register/calendar_sync.go#L183) | Warnings, per-symbol progress and errors share stdout with results. The [price test](../../internal/ingest/prices/selection_test.go#L83) currently expects this. | Separate diagnostics from result rows and totals. | Capture both streams for partial replay, conflict and missing coverage. Update the existing assertion. |
| F18 / M09 | Medium | Open | [§5][cli] · [`cmd/chop/cli.go:198`](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/cli.go#L198) vs [`internal/platform/outbound/client.go:18`](../../internal/platform/outbound/client.go#L18) | Both defaults bind 127.0.0.1 on port 8090. An active gateway prevents default standalone viewing. | Choose a distinct viewer default. Preserve `--address`. | Compare parsed defaults and verify a loopback override. Update the reference. |
| F19 | Medium | Open | [§§3,5][cli] · [`cmd/chop/daemon.go:18`](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/daemon.go#L18) → [`internal/ingest/commands.go:281`](../../internal/ingest/commands.go#L281) | `failures list --limit=501` reached the invalid address. The daemon substitutes 50 above 500, silently truncating an explicit request. | Share the range and reject invalid explicit limits. | Check omitted, 0, 1, 500 and 501 before dialing. |
| F20 | Medium | Open | [§3][cli] · [`cmd/chop/daemon.go:79`](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/daemon.go#L79) vs [`internal/ingest/edgar/index.go:52`](../../internal/ingest/edgar/index.go#L52) | Empty selection and `index import --file=f --latest` both reported a connection error with the invalid address. Server validation is later. | Validate exclusivity and ranges before dispatch as well as on receipt. | Use a valid selector in [transport test](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/daemon_test.go#L55). Reject missing, conflicting and reversed selections before dialing. |
| F21 / M10 | Medium | Open | [§§3,5][cli] · [`cmd/chop/prices.go:42`](../../cmd/chop/prices.go#L42) and [`internal/ingest/prices/sync.go:106`](../../internal/ingest/prices/sync.go#L106), [`internal/ingest/prices/sync.go:141`](../../internal/ingest/prices/sync.go#L141) | Counter and timer restart per batch. Help suggests command-wide limits. [Market guide](../../docs/market-inspection.md#synchronization-and-coverage) already says per batch. | Clarify the two batch flags and whole-sync timeout. Keep behavior. | With two eligible symbols and cap one, fetch attempts one and sync can attempt both. |
| F22 | Medium | Open | [§§3,5][cli] · [`cmd/chop/forex.go:103`](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/forex.go#L103) and [`internal/ingest/forex/config.go:26`](../../internal/ingest/forex/config.go#L26) | `forex export --currency=USA123` reached bad gateway validation. Nonempty is the only export code check. Output choices are checked after normalization. | Use `IsCurrencyCode` for both resolved codes. Keep normalized output choices compatible. | Assert invalid currency and denominator win over gateway errors. Keep case and explicit override cases. |
| F23 / M08 | Medium | Partial | [§§1,5][cli] · [`cmd/chop/run.go:141`](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/run.go#L141) and [`cmd/chop/run.go:181`](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/run.go#L181) vs [`cmd/chop/run.go:296`](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/run.go#L296) | Bad gateway blocked `index refresh --noop` and `filings --cik 123 --noop`. Ownership preview succeeded with a local master. | Avoid resolving a client for both remaining offline previews. | Extend [ownership preview pattern](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/config_test.go#L169) to both commands. Real downloads must still reject invalid settings. |
| F28 | Low | Open | [§3][cli] · [`cmd/chop/main.go:139`](../../cmd/chop/main.go#L139) and [`cmd/internal/startup/startup.go:23`](../../cmd/internal/startup/startup.go#L23) | `ingest run -help` exited 0. Prefixing `--verbose` exited 1 on `-e`. | Recognize worker aliases after global options. | Test both orders, values and the `--` terminator for each worker. |
| F29 | Low | Open | [§3][cli] · [`cmd/chop/daemon.go:88`](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/daemon.go#L88), [`cmd/chop/register.go:45`](../../cmd/chop/register.go#L45) and [`cmd/chop/constituents.go:39`](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/constituents.go#L39) | Invalid source and index `xyz` reached the bad gateway. Failure list and retry maintain separate stage rules. | Declare operation-specific choices at parse time. Retain domain validation. | Bad selections should fail before network setup. Keep repeated valid indexes and optional list stage. |
| F32 | Low | Open | [§5][cli] · [`cmd/internal/startup/startup.go:19`](../../cmd/internal/startup/startup.go#L19) → [`internal/platform/ctxlog/ctxlog.go:103`](../../internal/platform/ctxlog/ctxlog.go#L103) | `CHOP_LOG_LEVEL=oops` allowed `constituents list` to exit 0. `--log=oops` exited 1. | Validate the winning level. | Test malformed environment, valid explicit override and worker verbose precedence. |
| F33 | Low | Partial | [§3][cli] · [`cmd/chop/cli.go:76`](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/cli.go#L76) and [`cmd/chop-web/main.go:21`](../../cmd/chop-web/main.go#L21) | Counted 226 of 238 production help tags ending in periods. Lowercase command-address text persists. The old 229 count is stale. | Normalize remaining tag text. | Rescan production tags and sample both help outputs. |

### Responsibility and simplicity

[Architecture](../architecture.md#source-tree) assigns diagnostic
and daemon rendering to the CLI at lines 32–35. [CLI §1][cli] explicitly
places report rendering in application packages. Apply the authoritative
CLI rule when reviewing commands. Reconcile that sentence under A1.
The [Go draft](../go-rules.md) does not impose additional rules.

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| F11 | Medium | Open | [§§1,4][cli] · [`internal/operator/maintenance/doctor.go:40`](../../internal/operator/maintenance/doctor.go#L40), [`internal/operator/maintenance/doctor.go:167`](../../internal/operator/maintenance/doctor.go#L167) and [`internal/operator/maintenance/repair.go:87`](../../internal/operator/maintenance/repair.go#L87) | Doctor owns scan, failure counting and repair policy. A cancelled verbose walk can traverse the rest of the tree. | Have maintenance own the cancellable scan and repair decision. | Cancel a directory walk and require prompt return. Keep dry-run output and no changes. |
| F13 | Medium | Open | [§1][cli] · [`internal/ingest/membership/sources.go:40`](../../internal/ingest/membership/sources.go#L40) and [`internal/operator/constituents.go:28`](../../internal/operator/constituents.go#L28), [`cmd/chop/register_calendar.go:33`](../../cmd/chop/register_calendar.go#L33) | Source capabilities, S&P enrichment and calendar membership are CLI policy. Calendar leaves already share one helper. | Place acquisition and scope decisions with the existing membership and Register operations. | Keep source-list, snapshot and set-plus-extra-CIK behavior across all three calendar commands. |
| F14 | Medium | Partial | [§1][cli] · [`cmd/chop/daemon.go:27`](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/daemon.go#L27), [`internal/operator/index_status.go:63`](../../internal/operator/index_status.go#L63) and [`cmd/internal/viewer/viewer.go:46`](../../cmd/internal/viewer/viewer.go#L46) | [Status](../../internal/operator/status.go#L15) now delegates. Failure, index and download adapters still build protocol requests. Index rendering computes periods. | Put typed exchange beside daemon.Send and render reports in operator. | Exercise real loopback payloads and verify visible contiguous and gapped ranges. |
| F16 | Medium | Open | [§§1,4][cli] · [`cmd/chop/ingest.go:45`](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/ingest.go#L45), [`cmd/chop/forex.go:63`](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/forex.go#L63) and [`internal/operator/register.go:11`](../../internal/operator/register.go#L11) | Report assembly and unchecked writes in handlers allow a truncated report to look successful. | Pass report writers into existing operations and return write or flush errors. | Use a failing writer at each report boundary and compare normal totals. |
| F35 | Medium | Open | [§2][cli] · [`cmd/chop/main.go:70`](../../cmd/chop/main.go#L70), [`cmd/chop-web/main.go:69`](../../cmd/chop-web/main.go#L69), [`internal/operator/commands.go:177`](../../internal/operator/commands.go#L177) and [`internal/platform/ctxlog/ctxlog.go:51`](../../internal/platform/ctxlog/ctxlog.go#L51) | Logging depends on a context value. Without it a direct caller can send diagnostics to the process default. | Pass the logger explicitly along affected operation boundaries. | Run with a plain context and selected writer. Verify diagnostic destination. |
| F12 | Low | Partial | [§§1,2][cli] · [`cmd/chop/holders.go:20`](../../cmd/chop/holders.go#L20) → [`internal/register/ownership.go:238`](../../internal/register/ownership.go#L238) and [`internal/operator/holders.go:87`](../../internal/operator/holders.go#L87) | Shared preparation, analysis warnings and terminal rendering are in place. Verbose links still use the web viewer helper. The historical request for URL independence remains a design question. | Decide whether the shared URL helper is an approved dependency. Avoid duplicating URL rules. | [Parity](../../internal/web/site/ownership_integration_test.go#L317) passed. Keep normalized verbose links under either decision. |
| F30 | Low | Partial | [§3][cli] · [`cmd/chop/cli.go:38`](../../cmd/chop/cli.go#L38), [`cmd/chop/cli.go:57`](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/cli.go#L57), [`cmd/chop/cli.go:76`](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/cli.go#L76) and [`cmd/chop/cli.go:119`](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/cli.go#L119) | Ownership date is shared. Historical scope, connection and selection fields still repeat. The set shorthand differs across commands. | Share only fields with matching semantics. Keep coverage without `--year` and confirmation local. | Compare command help, aliases and leaf defaults before and after. |
| F31 | Low | Open | [§5][cli] · [`cmd/chop/run.go:85`](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/run.go#L85) vs [`internal/config/config.go:54`](../../internal/config/config.go#L54) and [`cmd/chop/prices.go:42`](../../cmd/chop/prices.go#L42) vs [`internal/ingest/prices/run.go:27`](../../internal/ingest/prices/run.go#L27) | Parallel path and price defaults can drift. Kong supplies 25 and 2h. Direct zero values leave the bounds disabled. | Source omitted defaults from the existing typed values and document deliberate zero. | Compare omitted and explicit zero limits and custom data roots. |

Of the original 30, **22 remain open and eight are partial**. The remaining
F12 question is lower priority than the resolved report parity problem.
No subcommand merges or renames are justified. Retain the existing group
defaults, service aliases, `-v`, exit codes and readiness message.

#### Storage path decision

**Decided 2026-12-29.** Keep the current database and cache paths for all
five cases from the [old review](cli-iaudit-findings.md). Revisit a path
override only when two commands need to share a custom location.

| Location | Current value | Candidate override | Default and check |
| --- | --- | --- | --- |
| [`internal/web/site/routes.go:29`](../../internal/web/site/routes.go#L29) | Root market file for charts, also used by ownership | `--market-db` / `CHOP_MARKET_DB` | `market.db`. Load the same custom prices in both readers. |
| [`internal/web/site/routes.go:29`](../../internal/web/site/routes.go#L29) | Root forex file | `--forex-db` / `CHOP_FOREX_DB` | `forex.db`. Show pairs from the selected store. |
| [`internal/web/site/routes.go:26`](../../internal/web/site/routes.go#L26) and [`internal/operator/workflows.go:38`](../../internal/operator/workflows.go#L38) | Fixed raw cache | Reuse `--filings-dir` / `CHOP_FILINGS_DIR` | `cache/filings`. Inspect and parse one custom-cache file. |
| [`internal/operator/workflows.go:36`](../../internal/operator/workflows.go#L36) and [`internal/operator/workflows.go:136`](../../internal/operator/workflows.go#L136) | Fixed parsed root | Reuse `--parsed-dir` / `CHOP_PARSED_DIR` | `parsed`. Share local output with the viewer. |
| [`cmd/chop/maintenance.go:48`](https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/maintenance.go#L48) and [`internal/config/config.go:54`](../../internal/config/config.go#L54) | Historical database defaults | Reuse `--polling-db`, `--analysis-db`, `--ownership-db` and matching `CHOP_*_DB` names for backfill | Root files of the same names. Verify a custom setup without touching default files. |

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
[Russell history][src-russell-test-216] passed. These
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

The [seven ownership items](ownership/ownership-review.md) retain their
recorded resolutions within their original scope. Items 1–3 have passing
[index evidence](../../internal/edgar/ownership/importer/coverage_test.go#L17),
[offline preview][src-config-test-169] and
[dated class tests](../../internal/edgar/ownership/store/holders_test.go#L147).
Items 4–5 map to O4–O5. For 6–7, [resume][resume] still exercises
failed resolution before acknowledgement. [Cancellation and close
failures][src-main-test-561] passed. These checks do not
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
DDL. [Calendar retries](../../internal/register/calendar_test.go#L248)
and reconciliation by [key](../../internal/register/calendar_write.go#L187)
preserve the earlier correction. Keep [D1 and D2][market] deferred until
mixed chart commits affect a user or a catalog scan needs a single
snapshot. No additional application lock is warranted.

## Test effectiveness

[Test procedure](test-audit.md) · [T4](test-audit-results.md#case-verdicts).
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
| DOC-01 / A1 | Medium | Open | [CLI §1][cli] vs [architecture lines 32–35](../architecture.md#source-tree) | Readers receive conflicting instructions about who renders reports. See CLI F11, F14 and F16. | Align the architecture description with approved CLI ownership when A2 is reviewed. | Trace status from command to operator and verify both guides agree. |
| M12 / A5a | Low | Open | [Placement][placement] · [architecture](../architecture.md), [development](../development.md), [benchmark](json-benchmark.md), [PDF list](../../scripts/docs-pdf.sh#L74) | Operator chapters include engineering setup and dated investigations. PDF assembly imports them too. | Split according to the inventory below, preserving functional limits and evidence. | Check incoming links, anchors and PDF order together after each move. |
| DOC-02 | Low | Open | [Reporting](README.md) · [old O4 and O5](handler-audit-results.md#findings) lines 63–64 | Historical links target lines 168 and 72 past the ends of current ownership handlers and actions. The follow-up links still locate the fixes. | Preserve the original findings and pin references to available historical evidence or identify the old snapshot explicitly. | Verify line bounds as well as file existence, without rewriting the historical observation. |
| DOC-03 | Low | Open | [CLI §3][cli] · [`Makefile:24`](../../Makefile#L24) vs [`Makefile:70`](../../Makefile#L70) | Make help promises lint auto-fixes. The lint command lacks `--fix`. Generation is a separate prerequisite. | Describe the existing check accurately. | Compare `make help` with the lint recipe. Do not enable automatic edits as a documentation fix. |

### Architecture and draft decisions

- **A1–A2.** Keep [service ownership][arch]. Acquisition owns the raw file,
  processing owns projection, Register owns cross-store holder preparation
  and web owns presentation. Keep process and viewing independent of the
  gateway. The [startup guard][src-boundary-test-15],
  worker isolation and viewer-without-services tests passed. The remaining
  boundary issues are in the CLI table. Clarify which archive failures
  can yield partial answers before publishing the design goals.
- **A3.** The [Go draft](../go-rules.md) fits serial download and replay.
  [Ingest](../../internal/ingest/run.go#L99) waits for workers and imports.
  [Process](../../internal/process/run.go#L98) waits for both roles.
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

[TODO.md](../../TODO.md) tracks unfinished work. The following 14 tasks
had passed their checks by December 30. The original checklists remain
available in `3ce9ee5:TODO.md`.

| Verified tasks | Evidence |
| --- | --- |
| P1 · Price set help | [Sprint 1](#sprint-1--2026-12-28) |
| P2 · Skip conflicting tickers and report them | [Issuer guard](database-follow-ups.md#issuer-identity), [selection](#price-selection) and [summary][cli19] |
| I1 · Interactive download priority | [Chunk 20](#operator-improvements) |
| I2 · Processing retries, I3 · Filing review and dismissal | [Chunk 06](#chunk-06-verification--2026-12-29) |
| I4 · Annual sources, growth and risk comparison warnings | [Financial evidence](handler-audit-results.md#financial-evidence) and [chunks 21–22][company21] |
| C1 · Parser corrections during replay | [Chunk 24][calendar24] |
| T1 · Focused quarterly fixtures | [Chunk 23][quarterly23] |
| T3 · Selected accessions, T4 · Filing workflow tests | [Verification](test-audit-results.md#selection-and-persistence) and [case verdicts](test-audit-results.md#case-verdicts) |
| X1 · Taxonomy validation script | [Sprint 1](#sprint-1--2026-12-28) |
| CLI2 · Previews, CLI3 · Counts, CLI4 · Replay performance | [Chunks 18–19](#operator-improvements) |

### Original backlog

The table below records the earlier 25-task inventory. Use the
[completion register][progress] for subsequent decisions and checks.

| Tasks | State and next verification |
| --- | --- |
| [P1, P2][prices] and [R1](../../TODO.md#register-and-ownership) | P1 confirmed. P2 depends on guardrails for combined and separate syncs. R1 needs dated SYY evidence and a decision about conflicting same-day snapshots. |
| [R2, O1, O2](../../TODO.md#register-and-ownership) | Official membership dates and legacy forms remain postponed. O1 awaits an archive covering 2026-12-31. Recheck both quarters after the unrestricted interval check. No replay inferred from this audit. |
| [RU1–RU4](../../TODO.md#russell-constituents) | Deferred until authoritative lists and reviewed identifier evidence exist. Compare additions and removals separately from weight changes before publishing validated revisions. ETF price selection alone proves no official coverage. |
| [M1, M2][market] | Weekday estimates and a seven-day heuristic in [market inspection](../../docs/market-inspection.md#synchronization-and-coverage) leave M1 open. Require a dated venue calendar before automatic repairs. M2 needs a decision on stale lists, delistings and invalid prices. |
| [D1, D2][market] | Deferred under the accepted read consistency policy. See database scorecard. |
| [I1](#operator-improvements) | The [on-demand path](../../internal/ingest/on_demand.go) shares the downloader. [Chunk 20](#operator-improvements) verified interactive ordering, retained pacing and batch resume. |
| [C1–C3](../../TODO.md#ingestion-and-calendar) | [Chunk 24][calendar24] verified corrections and historical reports. C2 and C3 remain postponed. |
| [T3, T4, X1](#backlog-reconciliation) | T4 review and negative control supplied here. Incorporate EDGAR-03 and TEST-01 in T3. Update both callers together while preserving X1 diagnostic output. |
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

### Issuer approval decision

**Decided 2026-12-29.** [M05](database-follow-ups.md#issuer-identity)
and [M04](#price-selection) verified the guards in chunk 02. The SYY
issuer decision remains open under R1. During development, the
maintainer must approve every change to an existing ticker's CIK after
verification of the issuer change and effective date. Until approval,
preserve the mapping, warn and skip that ticker during price sync.
Continue syncing unaffected tickers. Track M04 and M05 under [P2][prices].

Keep rejecting conflicting snapshots for the same date. During development,
the operator corrects the dated archive file manually and rebuilds Register
from the cache. See [Register snapshot rules][snapshots].

**Evidence agreed 2026-12-29.** Require a filing or official notice that
names both companies, confirms the succession and gives the effective date.
The shared accessions alone leave [SYY](../../TODO.md#register-and-ownership)
unresolved. Verify the evidence before requesting maintainer approval.

[snapshots]: ../../docs/register.md#comparing-snapshots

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
[arch]: ../architecture.md#edgar-handoff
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
[resume]: https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/ownership_resume_test.go#L29
[market]: ../../TODO.md#database-and-market
[prices]: #backlog-reconciliation
[testing]: ../../TODO.md#testing-and-taxonomy
[cleanup]: ../../cleanup-plan.md
[road]: ../../roadmap/README.md
[published]: ../../internal/ingest/edgar/polling/store/schema_test.go#L11
[finite]: ../../internal/ingest/forex/internal/store/schema_test.go#L35

[src-run-236]: https://github.com/wingmans/go-chopstick/blob/aa62cc0314c46587358b4bd7f08ddba5033dcf6d/cmd/chop/run.go#L236
[src-testhelper-test-15]: https://github.com/wingmans/go-chopstick/blob/8a3665d4e738e8d6c2a5a89eb261f58546c25ac5/cmd/chop/testhelper_test.go#L15
[src-russell-test-216]: https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/russell_test.go#L216
[src-config-test-169]: https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/config_test.go#L169
[src-main-test-561]: https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/main_test.go#L561
[src-boundary-test-15]: https://github.com/wingmans/go-chopstick/blob/7ac9ae61d00c1a69b4bbb2242133f3a460a10bb8/cmd/chop/boundary_test.go#L15
