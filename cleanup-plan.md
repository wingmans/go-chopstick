# Sprint 0 — Engineering documentation cleanup

## 1. Objective

Make it easy to find the rules that apply to a change, the evidence behind
them and the proposals still open for discussion. Keep application behavior,
schemas, lint settings and dependencies unchanged.

Reserve `docs/` for functional specifications by the end of this sprint.
Track the transition in [A5a](#a5a-keep-functional-specifications-in-docs).

Retire `zDocs/` by the end of this sprint. Incorporate useful material
into maintained documents, tools or tracked tasks. Delete superseded
copies after review. Do not create another catch-all archive.

Use **A0–A8** to track work. Step 2 is the documentation structure (A0).
A2 covers the design decisions that will eventually fill those pages.
Check an item only after verifying its outcome. Record the date, task ID,
evidence and commit when available in the [work log](#work-log).

## 2. Documentation structure

### A0. Establish the document locations

- [x] Identify the [operator guide](docs/index.md) and the description of
      [current architecture](docs/architecture.md) for the A5a review.
- [x] Collect existing guidance and audits in [engineering][index].
      Keep proposals in the separate [roadmap](roadmap/README.md).
- [x] Create the five draft guides listed below. Give each a purpose,
      links to current evidence and a review question.
- [x] Link the drafts from the engineering index and [AGENTS.md](AGENTS.md).
      Keep existing rules in force while drafts are under review.
- [x] Check local links, PDF inputs and Markdown formatting. Confirm the
      operator guide and draft engineering guidance remain distinct.

| Location | What belongs here | Task |
| --- | --- | --- |
| [Design goals][goals] | Application priorities and trade-offs | A2 |
| [Architecture rules][architecture] | Package boundaries and responsibility for decisions | A2 |
| [Go conventions][go] | Idiomatic Go conventions | A3 |
| [HTTP handlers][http] | HTTP responsibilities and shared rules | A4 |
| [Documentation maintenance][writing] | Maintaining guides, links and notes | A5 |
| [CLI rules](engineering/cli-rules.md) | Existing command conventions | A1 |
| [Database conventions](engineering/database-conventions.md) | Existing SQLite and sqlc conventions | A1 |
| [Audits](engineering/README.md#audits) | Procedures, findings and regression evidence | A6 |
| [Roadmap](roadmap/README.md) | Proposals for future work | A6 |
| [Repository instructions](AGENTS.md) | Mandatory instructions and task-specific links | A7 |
| [Backlog](TODO.md) | Actionable work outside this cleanup | A8 |
| [Historical notes](#a6a-retire-zdocs) | Review every remaining file and retire the directory | A6a |

## 3. Implementation checklist

### A1. Inventory current guidance

- [ ] Compare the repository instructions, architecture, CLI and database
      guides, lint configuration and audits. Record overlapping, conflicting
      or missing guidance in this plan with a source and target guide.
- [ ] Assign each open decision to A2–A6. Flag unresolved conflicts for
      review before promoting the affected rule.

### A2. Agree on design goals and architecture

- [x] Record the preference for a navigable [package hierarchy][packages]
      using the existing membership sources as an example.
- [x] Describe [feature ownership][features] and the direction of
      dependencies without prescribing extra packages or layers.
- [ ] Incorporate the maintainer's application goals and record how to
      resolve competing priorities in [design goals][goals].
- [ ] In [architecture rules][architecture], identify who owns acquisition,
      processing, persistence, reports, presentation and recovery.
- [ ] Trace one filing through those boundaries and one calculation shared
      by CLI and web. Verify both examples against the implementation.
      Record outstanding proposals separately from accepted decisions.

### A3. Agree on Go conventions

- [x] Record the prototype's sequential workflow and tolerance for stale
      web reads in the [Go guide][go].
- [ ] Check the short guide against [lint settings][lint] and the CLI
      rules. Keep only guidance needed for current work.

### A4. Extract handler guidance

- [ ] Use the [handler audit][handlers] to separate request handling and
      rendering from calculations, writes, workflow decisions and errors.
- [ ] Link a shared report rule and an HTTP error case in the
      [handler guide][http]. Verify both against the [regression tests][fixes].

### A5. Extract documentation guidance

- [ ] Use the [consolidation plan][documentation] to document how to
      verify behavior, update references and preserve ambiguous material.
- [ ] Show where a current guide, a draft and a retired note belong in the
      [documentation guide][writing]. Keep one-time cleanup tasks in the
      audit record.

### A5a. Keep functional specifications in docs

For each chapter, keep user-visible behavior, supported inputs, outputs,
business rules, errors and limitations. Split mixed chapters by subject.
Keep the functional index in `docs/index.md` and update incoming links and
the PDF chapter list as material moves.

- [x] Move nine CSV files, the accession list and the complete Duquesne
      inquiry to [ownership audit evidence][evidence]. Check the files
      against the originals and update the 11d preview command.
- [ ] Move package structure and technical architecture to engineering.
      Keep the service behavior visible to operators in the functional
      specifications. Update the architecture links in AGENTS.md and A6a.
- [ ] Move development, editor setup, recovery procedures and deployment
      instructions into engineering guides. Keep the CLI reference and
      documented command behavior in the functional specifications.
- [ ] Separate dated benchmarks, sizing, import measurements and incident
      reports from the EDGAR, News and Register specifications. Preserve
      the evidence under engineering and put proposals on the roadmap.
- [ ] Review the remaining feature guides for implementation details,
      test recipes and operational procedures. Verify that readers can
      still find each moved section through the appropriate index.

### A6. Reconcile audit and roadmap status

- [x] Link the [audit reporting guide][reporting] from AGENTS.md and all
      four audit procedures. Require prioritized Markdown findings and
      follow-up evidence across repeat audits.
- [x] Apply the [review strategy][strategy] to CLI, handler, database
      and documentation audits. Track one regression safeguard per
      confirmed bug.
- [x] Add [test review criteria][tests] and record the first proposed
      workflow review in [T4](TODO.md#t4-review-edgar-workflow-tests-follow-up).
- [x] Preserve the [SQLite and sqlc audit][sql] with its results and
      follow-up review. Link the two deferred checks to D1 and D2.
- [x] Move proposals, including cache work and [Graphviewer extraction][graph],
      to the [roadmap](roadmap/README.md). Link it from the repository README.
- [ ] Check each entry in the [engineering index][index] against its
      source. Preserve the CLI findings as deferred and the handler fixes
      as resolved.
- [ ] Check links to the ownership plan and review from the audit trail.
      Preserve historical context without reopening completed findings.

### A6a. Retire zDocs

The inventory below covers 27 files after the database audit move.
Paths are relative to `zDocs/` at `05c3d9b`. Review each group against
current code, tests and guides. Before checking a row, link the retained
material or record why the originals can be dropped in the work log.
Keep uncertain proposals open for a decision until resolved.

| Done | Files | Review and destination |
| --- | --- | --- |
| [ ] | `archive/corp-cal.md`, `unverified/zzz-corporate-calendar.md` | Preserve pilot evidence and source limitations in [Calendar](docs/calendar.md). Keep proposed work in C1–C3. |
| [ ] | `archive/daemon-pipeline-plan.md`, `unverified/plan2.md`, `unverified/architecture-diagram-to-be-v4.svg` | Check the [service boundaries](docs/architecture.md). Drop obsolete layouts and commands after reconciling useful decisions. |
| [ ] | `archive/ipo-spinoff.md`, `unverified/news-classification.md` | Verify [News](docs/news.md) covers candidate selection. Review classification ideas separately as proposals. |
| [ ] | `archive/ownership-plan.md`, `archive/ownership.md` | Check disclosure semantics and limitations against the [ownership guide](docs/ownership-scope.md). Preserve unique evidence and distinguish the root ownership plan. |
| [ ] | `archive/plan-register-indexes.md`, `archive/register.md`, `unverified/plan-register.md`, `unverified/register-consolidation-plan.md` | Reconcile identity, succession and membership dates with [Register](docs/register.md) and R1–R2. |
| [ ] | `archive/priority-queue.md` | Verify I1 retains serial download order, pacing, cache behavior and the acceptance scenario. |
| [ ] | `unverified/etf.md`, `unverified/providers.md` | Preserve verified source limitations in the [market guide](docs/market-inspection.md). Review provider proposals against RU1–RU4. |
| [ ] | `unverified/plan-multi-market.md` | Reconcile useful constraints with the [other exchanges roadmap][exchanges]. Keep expansion deferred until EDGAR reliability is established. |
| [ ] | `unverified/edgar-mirror-plan.md` | Compare offline replay and remote access proposals with the [cache roadmap](roadmap/cache-plan.md). Keep only distinct, relevant decisions. |
| [ ] | `unverified/return-tracking.md`, `unverified/viewer-spec.md` | Separate portfolio calculations from [Graphviewer][graph]. Review candidate features and discard obsolete routes. |
| [ ] | `unverified/taxonomy-tuner.md`, `unverified/taxonomy-validation-report.md` | Retain verified report behavior in [validation](docs/edgar/validation.md). Preserve proposed tuner evidence and review requirements under X2. |
| [ ] | `unverified/babushka.md`, `unverified/go-proxy-app-followup.md`, `unverified/man-page.MD` | Verify the HTMX fix, gateway requirements and current CLI references. Separate external requests from Chopstick work and remove obsolete examples. |
| [ ] | `browser-debug-check.mjs` | Move the browser check to `scripts/`, update [development instructions](docs/development.md#browser-smoke-check) and verify with `node --check`. |
| [ ] | `README.md` | Reconcile the index last. Replace incoming links, remove the index and retire the empty directory. |

Update links in TODO.md, the operator guides and engineering guidance as
each group moves. Preserve historical filenames as plain text where they
identify a source. Check for new, ignored or untracked files before removing
empty directories. Keep the review separate from any Git history rewrite.

### A7. Publish reviewed guidance

- [ ] After A1–A6, record the review outcome for each draft in the work
      log. Promote accepted guidance in the index and link it by task
      from AGENTS.md. Leave undecided proposals clearly marked.
- [ ] Verify a CLI, web, database and documentation change each point to
      the applicable guidance without triggering an unrelated audit.

### A8. Verify and close

- [ ] Confirm A5a is complete and every tracked file in `docs/` serves
      a functional specification. Check the contents as well as file types.
- [ ] Confirm every A6a row has a recorded outcome. Verify `zDocs/` is
      absent and no live links, scripts or build inputs depend on it.
      Check the final tree against the inventory, including files added
      since the baseline.
- [ ] Check local Markdown targets, anchors, PDF inputs and 80-column
      prose in changed files. Run `bash -n scripts/docs-pdf.sh` and
      `git diff --check`. Include new files in the Markdown checks.
- [ ] Compare the final inventory with A0. Link any remaining actionable
      chores in TODO.md and record the checks and remaining decisions here.

## 4. Review order

Keep the structure change separate. Review A1–A2 together, then A3, A4 and
A5 individually. Finish with A6–A8. Use the task IDs in commit subjects
so a change can be traced back to its checklist.

CLI fixes, cache implementation, unrelated refactors and Git history
rewrites stay outside this sprint.

## Work log

| Date | Task | Outcome and evidence | Revision |
| --- | --- | --- | --- |
| 2026-12-28 | A0 | Collected eight existing documents in the [engineering index][index] and updated the PDF input list. | Working tree based on `05c3d9b` |
| 2026-12-28 | A0 | Added five draft guides. Verified links from the plan, AGENTS.md and engineering index. Checked local links and anchors, Markdown width, all 30 PDF inputs, shell syntax and whitespace. | Working tree based on `05c3d9b` |
| 2026-12-28 | A6 | Moved the three SQLite audit records from `zDocs/archive/audit/` to [engineering audits][sql]. The rest of the archive awaits review. | Working tree based on `05c3d9b` |
| 2026-12-28 | A6a | Inventoried 27 remaining files. Final removal follows review and incorporation of useful content. | Working tree based on `05c3d9b` |
| 2026-12-28 | A5a | Moved the [ownership audit evidence][evidence] out of `docs/`. The remaining Markdown chapters still need a functional review. | Working tree based on `05c3d9b` |
| 2026-12-28 | A6 | Aligned CLI, HTTP, database and documentation reviews with the [shared report format][reporting]. Kept earlier results intact. | Working tree based on `05c3d9b` |
| 2026-12-28 | A6 | Added focused review passes, required evidence and regression safeguards to the [review strategy][strategy] and four audit procedures. | Working tree based on `05c3d9b` |
| 2026-12-28 | A3 | Narrowed the [Go guide][go] to current prototype needs. Left SQLite isolation and worker behavior unchanged. | Working tree based on `05c3d9b` |
| 2026-12-28 | A2 | Documented [package hierarchy][packages] and provider placement against the existing Go package tree. | Working tree based on `05c3d9b` |
| 2026-12-28 | A2, A6 | Recorded [feature ownership][features] and a [test audit][tests] with an EDGAR workflow pilot. No tests were removed. | Working tree based on `05c3d9b` |
| 2026-12-28 | A6 | Separated the [roadmap](roadmap/README.md) from engineering guidance and removed proposal and audit status lists from AGENTS.md. | Working tree based on `f42ce64` |

[index]: engineering/README.md
[reporting]: engineering/audits/README.md
[strategy]: engineering/audits/README.md#review-strategy
[evidence]: engineering/audits/ownership/README.md
[graph]: roadmap/graphviewer.md
[exchanges]: roadmap/other-exchanges.md
[sql]: engineering/README.md#audits
[goals]: engineering/design-goals.md
[architecture]: engineering/architecture-rules.md
[features]: engineering/architecture-rules.md#feature-ownership
[tests]: engineering/audits/test-audit.md
[packages]: engineering/architecture-rules.md#package-hierarchy
[go]: engineering/go-rules.md
[http]: engineering/handler-rules.md
[writing]: engineering/documentation-rules.md
[lint]: .golangci.yml
[handlers]: engineering/audits/handler-audit.md#decision-rule
[fixes]: engineering/audits/handler-audit-results.md
[documentation]: engineering/audits/documentation-audit-plan.md
