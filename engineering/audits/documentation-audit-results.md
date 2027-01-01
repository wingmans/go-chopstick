# Documentation audit

## December 30 backlog review

**25 · ENG-03 · 2026-12-30.** At `3ce9ee5`, 14 of 34 tasks in `TODO.md`
were complete. I3 lacked its verified label. The engineering index
still called I4 outstanding and two decision notes still said the
implementations were open. The proposed code and test reviews had no IDs.

Linked the [verified tasks][verified25] to their checks and kept the
original 20 unfinished tasks in [TODO.md](../../TODO.md). The issuer
checks remain distinct from the open SYY decision. TEST-06 through TEST-08
and GO-01 cover review only.

The same inventory check now finds all 14 verified IDs in the audit and
all 35 outstanding steps under their original tasks. Local links, heading
fragments, the 26 PDF inputs, prose width and `git diff --check` passed.
No external links, PDF rendering or application behavior were tested.

[verified25]: repository-audit-results.md#backlog-reconciliation
[interactive25]: repository-audit-results.md#operator-improvements

## December 29 review

Working tree on `7ac9ae6`, including pending decisions. See the
[run record](repository-audit-results.md#verification-on-december-29)
for scope, exclusions and test limits.

[Procedure](documentation-audit-plan.md#current-review-procedure) ·
[Sprint 0](../../cleanup-plan.md) ·
[Earlier inventory](repository-audit-results.md#a5a--disposition-of-all-36-docs)
· [Handoff](repository-audit-results.md#agent-handoff)

### A1–A3 and DOC-01 · 2026-12-29

**Verified · chunk 14 on d961801.** The plan still placed failure
tables in the CLI. The [command](../../cmd/chop/daemon.go#L32) delegates
them to operator. Corrected the viewer startup owner and linked the
[assigned inventory](#a1-and-a3-inventory). The [Go guide][go-check]
now distinguishes supervised workers from routine sequential work and
preserves snapshot reads and upstream names. The active lock rule
requires an explicit request. A2 keeps intended retry behavior and
current behavior separate. No change to the paused implementation.

Local checks passed for holder rendering, position periods, split dates,
worker handoff, wrong accessions, broken output, golden detail and
unresolved units. Inspected the existing CLI, database and lint rules.
No external acquisition or change to those rules.

[go-check]: ../go-rules.md

### A4 and A5 · 2026-12-29

**Verified · chunk 15 on 1924f2c.** Both drafts ended in open prompts.
The [handler guide](../handler-rules.md) now identifies report ownership,
the status mappings for missing and unavailable data and the News queue
boundary. Seven local tests passed for O4, O5, calendar R1 and N2 using
temporary stores and HTTP recorders. The [move guide][moves] covers
current, draft and retired content, uncertain claims, provenance and
incoming links. Verified the ownership trail and chapter list. No
browser session, external requests or PDF build.

[moves]: ../documentation-rules.md

### Archive disposition

A6a covers the [14 groups](../../cleanup-plan.md#a6a-retire-zdocs) at
`05c3d9b` after the SQL audit move. For original wording and raw examples,
use `git show 05c3d9b:zDocs/<path>` with a path from that table. Three
proposals had already moved to the roadmap by `eab732a`.

1. The [calendar pilot](calendar-pilot.md) retains the 700/701 replay,
   missing proxy, Chevron, BAC and Linde evidence. Keep supplemental
   research under [C1–C3](../../roadmap/calendar.md).
2. The [service boundaries](../architecture.md) and [operator
   guide](../../docs/index.md) cover the workers and durable handoff.
   Retire the single-daemon proposal, old binaries and topology diagram.
3. [News](../../docs/news.md) covers candidate forms, amendments and
   review. Keep [classification](../../roadmap/news-classification.md)
   independent of discovery and acknowledgements.
4. [Ownership](../../docs/ownership-scope.md) and the separate retained
   [replay plan](ownership/ownership-plan.md) cover 13F amendments,
   insider balances and overlapping 13D/G groups. Keep unsupported
   filings separate from missing inputs. The
   [review](ownership/ownership-review.md) and O1 retain the limits on
   coverage. Retire the earlier dialogues.
5. [Register](../../docs/register.md) supersedes the proposed CLI and
   schema. Keep succession, listing and effective-date questions in the
   [R1–R2 notes](../../roadmap/register.md).
6. [I1][interactive25] retains serial acquisition,
   pacing, oldest interactive request first, cache hits and batch resume.
7. [Market inspection](../../docs/market-inspection.md) distinguishes
   holdings from official membership. Keep [provider evaluation][ru]
   open pending matched dates and reviewed identifiers.
8. [Multi-market](../../roadmap/plan-multi-market.md) retains exact values
   and lineage, subject to routine EDGAR reliability and v1 replay.
9. [Cache experiments](../../roadmap/cache-plan.md) retain mirror integrity
   and catalog reconstruction. Defer remote service design.
10. [Returns](../../roadmap/return-tracking.md) retains basket calculations
    and fixture checks. [Graphviewer](../../roadmap/graphviewer.md)
    separates rendering from possible application tabs. Drop old routes
    and downloader commands.
11. [Validation](../../docs/edgar/validation.md) describes current reports.
    Keep the [external tuner](../../roadmap/taxonomy-tuner.md), proposed
    evidence and human review in X2.
12. [Calendar swaps][swaps] and gateway setup supersede earlier examples.
    Keep
    [external ideas](../../roadmap/README.md#possible-work-in-other-projects)
    separate from [manual pages](../../roadmap/man-page.MD) for the two
    current binaries.
13. [Browser check](../../scripts/browser-debug-check.mjs) moved unchanged.
    See [environment assumptions](../development.md#browser-smoke-check).
14. The [engineering index](../README.md) and [roadmap](../../roadmap/README.md)
    replace the old index. Historical audit paths identify original inputs.

[ru]: ../../roadmap/register.md#provider-evaluation
[swaps]: ../development.md#calendar-filters-and-nested-pages

### A6 and A6a · 2026-12-29

**Verified · chunk 16 on eab732a.** The index still referenced the
archive. Rechecked the CLI dispositions and deferred CLI1, resolved
handler fixes and outstanding I4, test verdicts, ownership limits, SQL
follow-ups D1 and D2 and the documentation review. The SQL checklist
now points to the existing natural and composite key conventions.

No untracked or ignored archive files were present. Updated the incoming
links, reconciled the index last and verified the directory was absent.
Register, Register and News handlers, ownership store, membership with
both provider packages and outbound passed uncached. The browser script
passed `node --check` in both locations with identical contents. Checked
local links and build references. No browser, network imports or replay
against real data.

### A7 and A8 · 2026-12-29

**Verified · chunk 17 on 9e7455b.** Five reviewed guides still carried
draft labels. Published them in the [index](../README.md) and linked
each by task in [AGENTS](../../AGENTS.md). Traced a command flag,
HTTP response, SQLite key and chapter move to the CLI, handler, database
and documentation guides respectively. Full audit reporting still applies
only to explicit audits. The [work log](../../cleanup-plan.md#work-log)
records each outcome.

At `05c3d9b`, `docs/` held 36 Markdown files and 11 evidence files,
with 30 PDF inputs. Rechecked the [functional review](#documentation-batches)
against all 26 current chapters. They cover commands, accepted sources,
filing formats, reports, business rules and limitations. All 26 appear
once in the PDF list. Of 30 original archive files, three SQL records
moved earlier and [14 groups](#archive-disposition) account for the other
27. No remaining directory, active links, script or build dependencies.

Checked local Markdown destinations and anchors, changed prose width,
`bash -n scripts/docs-pdf.sh`, `node --check scripts/browser-debug-check.mjs`
and `git diff --check`. All 54 offline packages passed with the real
NVIDIA smoke test excluded. Ran only `wsl_v5` with the repository's
settings in a temporary config. Zero reports. Keep SEC wire names.
Other [ENG-01 diagnostics](repository-audit-results.md#engineering-checks)
were outside this rerun. No PDF rendering, browser or live imports.

### Guidance, operator instructions and links

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |
| DOC-04 / A6a | Medium | Resolved | [Move procedure](documentation-audit-plan.md#current-review-procedure) · [roadmap/plan-multi-market.md:130](../../roadmap/plan-multi-market.md#L130) | The staged move left eight definitions pointing outside the repository. From roadmap, two parent steps overshoot the root. | In the move owner's patch, change only the local prefixes at 130–131, 135–137 and 139–141 to `../`. Leave external sources intact. | Resolve every definition from its new parent and check all eight files. Recheck the index links when the move is final. |
| DOC-05 / A5 | Medium | Resolved | [docs/edgar/validation.md:64](../../docs/edgar/validation.md#L64) vs [scripts/edgar-e2e.sh:40](../../scripts/edgar-e2e.sh#L40), [scripts/taxonomy-validation.sh:11](../../scripts/taxonomy-validation.sh#L11), [scripts/taxonomy-validation.sh:79](../../scripts/taxonomy-validation.sh#L79), [scripts/taxonomy-validation.sh:523](../../scripts/taxonomy-validation.sh#L523) | The guide still warns of retired index options and a 2015 default. Both scripts use index refresh with 2016 and optional latest. This sends readers away from valid commands. | Correct the invocation and year note now. Keep the count warning until M03 is fixed. State the existing analysis DB prerequisite, which [internal/edgar/filing/workflow/persistence.go:102](../../internal/edgar/filing/workflow/persistence.go#L102) enforces. | Compare default, explicit year and latest arguments with [cmd/chop/config.go:31](../../cmd/chop/config.go#L31) and [cmd/chop/index.go:42](../../cmd/chop/index.go#L42). Use shell syntax checks and static argument inspection only. |
| M12 / A5a | Low | Resolved | [Placement](../../AGENTS.md#documentation-placement) · [docs/architecture.md:8](../architecture.md#L8), [docs/index.md:76](../../docs/index.md#L76), [docs/edgar/json-benchmark.md:1](json-benchmark.md#L1), [scripts/docs-pdf.sh:74](../../scripts/docs-pdf.sh#L74) | Engineering steps and dated measurements still share the operator chapters. | Work through the [36-file inventory](repository-audit-results.md#a5a--disposition-of-all-36-docs) in the batches below. Preserve user-visible behavior. | After each batch check incoming links, anchors, chapter list and ownership evidence. No deletion without reconciliation. |
| DOC-06 / A6 | Low | Resolved | [Reporting](README.md#follow-up-and-repeat-audits) · `TODO.md:16` at intake for [P1, T3 and X1][verified25] vs [Sprint 1](repository-audit-results.md#sprint-1--2026-12-28) | P1, the T3 invocation step and X1 still look undone. The old index also described the completed workflow review as a proposal. | The index now links this run. Reconcile just the proven steps in TODO, preserve M03 and TEST-05, and cross-link the dated CLI decisions. | Verify [cmd/chop/prices.go:22](../../cmd/chop/prices.go#L22), both script argument lists, T4 verdicts and the latest status for each historical ID. |

**M12 · 2026-12-29.** Checked the 36 original chapters in batches below.
Verified 26 PDF inputs, script syntax, local Markdown links, headings and line
ranges. Updated 21 stale audit links after the earlier implementations.
Historical line references were not exhaustively checked for symbol drift. No
PDF generated or archive retired.

**DOC-06 · 2026-12-29.** TestPriceSetSelection passed. Reconciled P1, T3, T4
and X1 against help, the Sprint 1 results, recorded case verdicts and the chunk
05 accession checks. Kept links to M03, TEST-05 and the CLI decisions. No new
exit code policy.

**DOC-05 · 2026-12-29.** The guide still claimed retired flags and 2015. Both
scripts passed bash -n and static checks for 2016, a FROM_YEAR override and
conditional --latest. Checked the CLI minimum and OpenExisting prerequisite.
M03 was verified in chunk 05. No acquisition or script execution.

**DOC-04 · 2026-12-29.** The move landed in 4ca1f1b. All eight local
definitions initially missed. Correcting the parent directory and following the
architecture move restored all eight. External URLs stayed unchanged. The
roadmap index links the proposal.

Initial scan covered 96 Markdown files and 1,151 local destinations.
Eight path misses, all in DOC-04. No additional broken local heading
or out-of-range line anchor found by the scanner. It checks conventional
inline and reference links and simple heading slugs. It cannot prove
that a live line still contains the intended symbol. All 30 PDF inputs
exist. No PDF build. A width screen flagged 16 non-table prose candidates
in [the Russell note](../../zz-Russel.md). Rewrap retained prose on move.

### A1 and A3 inventory

This section supplies the source, destination and owner for the two
[A1 steps](../../cleanup-plan.md#a1-inventory-current-guidance).
The [work log](../../cleanup-plan.md#work-log) controls decided policy.
Draft guides stay drafts through the review.

| Owner and target | Evidence, consequence and smallest action |
| --- | --- |
| A2 · [architecture](../architecture-rules.md#feature-ownership) | [docs/architecture.md:34](../architecture.md#L34) now agrees with [engineering/cli-rules.md:24](../../engineering/cli-rules.md#L24). DOC-01 resolved. A command can print a confirmation. Operator formats tables and reports. F11, F14 and F16 remain implementation work. F12 is settled by the [URL decision](repository-audit-results.md#f12-decision--2026-12-29). |
| A3 · [Go guide](../go-rules.md) | [engineering/go-rules.md:6](../../engineering/go-rules.md#L6) fits ordinary functions and existing interfaces such as [internal/ingest/prices/sync.go:31](../../internal/ingest/prices/sync.go#L31). Clarify sequential feature work preserves supervised roles and shutdown waits at [internal/ingest/run.go:38](../../internal/ingest/run.go#L38) and [internal/process/run.go:53](../../internal/process/run.go#L53). New application locks still require an explicit request under [AGENTS.md:12](../../AGENTS.md#L12). |
| A3 · [Go guide](../go-rules.md) | Link the lint configuration and CLI contract. [.golangci.yml:48](../../.golangci.yml#L48) excludes formatted writes and lines 24 and 41 disable error rules. A clean result cannot verify output, causes or cleanup required by [engineering/cli-rules.md:27](../../engineering/cli-rules.md#L27) and line 74. Keep explicit dependencies under CLI §2, including F35. |
| A3 · [Go guide](../go-rules.md) | [.golangci.yml:35](../../.golangci.yml#L35) is a comment. The active line check is 150 at line 79. Formatting tools are at 120–124. Markdown uses 80 columns under [AGENTS.md:47](../../AGENTS.md#L47). Avoid duplicating thresholds or treating disabled function limits as requirements. Preserve SEC field spellings at [internal/register/submissions.go:24](../../internal/register/submissions.go#L24). |
| A3 · [database conventions](../database-conventions.md#provisioning-and-transaction-boundaries) | [engineering/go-rules.md:11](../../engineering/go-rules.md#L11) allows some mixed reads. Preserve snapshot reads at [engineering/database-conventions.md:98](../../engineering/database-conventions.md#L98). Leave D1 and D2 deferred. The setup and v1 rules at [AGENTS.md:19](../../AGENTS.md#L19) stay in force. |
| A4 · [handlers](../handler-rules.md) | Apply the [decision rule](handler-audit.md#decision-rule). Replace the draft question with shared report ownership and HTTP-only response mapping. Verify O4, O5, calendar R1 and News N2 from the [route review](handler-audit-results.md#december-29-route-review). |
| A5 · [documentation](../documentation-rules.md) | Turn the review question at [engineering/documentation-rules.md:22](../../engineering/documentation-rules.md#L22) into a repeatable move check. Identify owner, current behavior, draft or historical status, incoming links, anchors, line targets and PDF entry. Keep one-off retirement work in A6a. |
| A6 · [database audit](database-audit.md) | The generic key checklist at [engineering/audits/database-audit.md:45](../../engineering/audits/database-audit.md#L45) can flag accepted natural keys. Point to the precedence rule at line 100 beside the checklist. Apply [engineering/database-conventions.md:5](../../engineering/database-conventions.md#L5) and line 53 before opening findings. |
| A6 · [index](../README.md#audits) | Preserve historical reports and link current rechecks. The original 11 handler fixes stand. The later News N2 fix and resolved CLI subset have independent dates. Check both incoming and outgoing ownership evidence links. |

**Original closure instructions.**
Record the inventory and assignments in the plan by linking
this section. Both A1 steps can then close. A3's comparison is complete.
Record it and clarify concurrency and explicit lock authority before
promotion. No new maintainer choice blocks these steps. Leave A4, A5,
A5a, A6, A6a, A7 and A8 open until their own checks pass.

### Documentation batches

**December 29 follow-up · M12.** The [inventory][chapters] covered 36
chapters. The [functional index](../../docs/index.md) and the PDF chapter
list now cover all 26 retained specifications. The [engineering index][eng]
links the extracted material. Checks included incoming and outgoing links
for the [completed run](../../sunday-29-12-todo.md), [plan][op], [seven
findings][or] and [evidence](ownership/README.md). O1 still requires its
separate coverage window.

| Batch | Disposition |
| --- | --- |
| Three technical guides | Moved architecture, development and editor setup to engineering. Moved gateway lifecycle and chart test instructions with development. Kept service availability, setup requirements and command behavior in the functional guide. |
| Five root and two EDGAR evidence chapters | Moved News sizing, import measurements, index benchmarks, ownership plan and review, JSON measurements and XBRL incidents under engineering/audits. Linked deferred index options from the roadmap. |
| Twelve feature guides and Russell | Kept user workflows and report rules. Split out calendar evidence, 13F processing, acquisition checks and Russell integration notes. Kept exclusions, conflict behavior and RU1–RU4 links. |
| Ten EDGAR guides and three mixed chapters | Kept form examples, parser limits, validation results, coverage rules and SEC references. Moved extraction outlines, encoding details and baseline evidence. Deferred profiles remain on the roadmap. |

[chapters]: repository-audit-results.md#a5a--disposition-of-all-36-docs
[eng]: ../README.md
[op]: ownership/ownership-plan.md#post-replay-validation
[or]: ownership/ownership-review.md

The following list records the original batch plan.

1. **Current instructions.** Move the technical portions of architecture,
   development and editor setup first. Keep setup prerequisites, service
   availability and limitations discoverable from the operator index.
   Update AGENTS, the engineering index and the PDF list together.
2. **Dated evidence.** Split the five root evidence chapters and two
   EDGAR evidence chapters identified in M12. Keep history accessible.
   Recheck [ownership](ownership/ownership-plan.md#post-replay-validation),
   [seven findings](ownership/ownership-review.md),
   [the completed run](../../sunday-29-12-todo.md) and
   [evidence](ownership/README.md). Later December verification in O1
   remains separate.
3. **Feature specifications.** Review the 12 operator guides, ten EDGAR
   specifications, Russell and three mixed EDGAR chapters. Keep behavior,
   errors and limitations. Preserve source policy and examples. Route
   implementation, measurements and proposals to their owners.
4. **Archive.** [A6a](../../cleanup-plan.md#a6a-retire-zdocs) lists 27
   original files in 14 groups. The index now has 24 under `zDocs/`.
   Three staged renames put `man-page.MD`, `plan-multi-market.md` and
   `return-tracking.md` in roadmap. Reconcile those destinations first.
   A rename is insufficient evidence of review. Leave the unrelated
   portfolio file and existing staged changes to their owner.
5. **Retirement and publication.** Track each former note against its
   A6a row. Check TODO sources, calendar, validation, development,
   the browser script and engineering references before retiring the
   index last. Preserve historical names in dated records. Review new,
   ignored and untracked files before any removal. Finish A7 and A8
   separately. No files were retired, relocated or deleted by this audit.

### Backlog coverage

**DOC-06 · 2026-12-29 · chunk 13.** Rechecked the previously unchecked
[P2 steps](repository-audit-results.md#price-selection) and
[I4 evidence](handler-audit-results.md#financial-evidence). The backlog
now separates verified behavior from the remaining summary, growth
and disclosure comparison requirements.

This table describes the entry snapshot. See the [completion register][done]
for later fixes. The [case verdicts](test-audit-results.md#case-verdicts)
record the T4 review.

[done]: repository-audit-results.md#completion-register

All 29 task headings at entry are accounted for here. These are task
statuses, separate from authorization to implement a change.

| Tasks | Disposition and revisit condition |
| --- | --- |
| P1, P2, R1 | Reconcile P1 under DOC-06. Implement M05 and M04 before any issuer reassignment. R1 needs dated evidence and maintainer approval. |
| R2, O1, O2 | Effective dates need authoritative evidence. O1 awaits coverage through December 31. Revisit O2 when legacy formats are prioritized. |
| RU1–RU4 | Remain postponed pending source coverage, identifiers and a validated comparison. |
| M1, M2, D1, D2 | Trading sessions need a venue calendar. Stale membership and invalid prices need policy. Revisit read consistency only on demonstrated need. |
| I1–I4 | Interactive priority remains backlog. I2, I3 and I4 are in the agent queue. |
| C1–C3 | Completed-event correction requires a controlled path. Supplemental sources and continuous acquisition remain postponed. |
| T1–T4 | TEST-03 and TEST-05 remain. T2 requires separate coordination after fixture work. T3 still needs M03. T4 has [case verdicts](test-audit-results.md#case-verdicts). |
| X1, X2, PF1, CLI1 | Reconcile X1. The tuner, portfolio design and exit-code changes need separate scope. Preserve current exit behavior. |

DOC-02 remains pinned to the prior snapshot. DOC-03 remains corrected at
[Makefile:24](../../Makefile#L24) and [line 69](../../Makefile#L69).
No historical findings were reopened.
