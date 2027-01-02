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
      [current architecture](engineering/architecture.md) for the A5a review.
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

- [x] Compare the repository instructions, architecture, CLI and database
      guides, lint configuration and audits. Record overlapping, conflicting
      or missing guidance in this plan with a source and target guide.
- [x] Assign each open decision to A2–A6. Flag unresolved conflicts for
      review before promoting the affected rule.

The [guidance inventory][inventory] links each source, conflict and
target. A2 owns report boundaries and design decisions. A3 covers
sequential work, explicit dependencies and snapshot reads. A4 owns
the HTTP examples, A5 the move checklist and A6 key precedence and
status links. [Chunk 06][backoff] verified processing backoff after
the guide review. D1 and D2 remain deferred.

[inventory]: engineering/audits/documentation-audit-results.md#a1-and-a3-inventory

#### Report rendering (DOC-01, A2)

**Guidance resolved.** The [CLI rules][cli-boundary] and the
[architecture guide][source-tree] agree that commands
may print one-line confirmations. `internal/operator` formats tables and
multi-line reports.

The [status command][status-cmd] passes its output stream to
[operator.Status][status-report]. The same command file prints the count
for `chop failures retry` and delegates the list table to
`operator.WriteFailures`. See F11, F14 and F16 in the [audit][doc01].

#### Holder filing links (F12, A2)

**Resolved.** Keep using `artifactviewer.URL` in verbose holder reports.
The [CLI rules][cli-boundary] allow this dependency so both views link
to the same filing.

### A2. Agree on design goals and architecture

- [x] Record the preference for a navigable [package hierarchy][packages]
      using the existing membership sources as an example.
- [x] Describe [feature ownership][features] and the direction of
      dependencies without prescribing extra packages or layers.
- [x] Record the maintainer's five-year [design goals][goals] and the
      preference for correctness when evidence is incomplete.
- [x] Agree when [comparative figures][comparatives] in a later filing
      can support a calculation and how to identify their source.
- [x] Agree how to display [conflicting figures][conflicts] and which
      calculations to withhold pending verification.
- [x] Record [offline operation and recovery][offline] for acquisition,
      processing and the viewer.
- [x] Record the long-term goal to keep downloading locally during an
      archive outage and archive the files when storage returns.
- [x] Record who decides when to retrieve [missing raw filings][missing]
      during development and the longer-term automation goal.
- [x] Record [retry and recovery][retry] for temporary failures and
      operator review for repeatable input defects.
- [x] Agree on [filing review][filing-review] closure after a clean replay
      or explicit dismissal. Dismissal preserves the evidence warning.
- [x] Record the preference for simple [report calculations][calculations]
      and the maintainer's role in deciding design trade-offs.
- [x] Record that the package owning a report coordinates reads across
      stores. Verify the [holder report][examples] in the CLI and web.
- [x] Record [local-first data access][outbound] and the requirement to
      route all external HTTP requests through the shared Docker proxy
      with provider-specific throttling rules.
- [x] Identify who owns [acquisition, processing, storage and recovery][edgar].
- [x] Trace one filing through those boundaries and verify it against the
      implementation. Separate the [current retry behavior][retry] from
      the agreed policy and longer-term proposals.

### A3. Agree on Go conventions

- [x] Record the prototype's sequential workflow and tolerance for stale
      web reads in the [Go guide][go].
- [x] Check the short guide against [lint settings][lint] and the CLI
      rules. Keep only guidance needed for current work.

### A4. Extract handler guidance

- [x] Use the [handler audit][handlers] to separate request handling and
      rendering from calculations, writes, workflow decisions and errors.
- [x] Link a shared report rule and an HTTP error case in the
      [handler guide][http]. Verify both against the [regression tests][fixes].

### A5. Extract documentation guidance

- [x] Use the [consolidation plan][documentation] to document how to
      verify behavior, update references and preserve ambiguous material.
- [x] Show where a current guide, a draft and a retired note belong in the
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
- [x] Move package structure and technical architecture to engineering.
      Keep the service behavior visible to operators in the functional
      specifications. Update the architecture links in AGENTS.md and A6a.
- [x] Move development, editor setup, recovery procedures and deployment
      instructions into engineering guides. Keep the CLI reference and
      documented command behavior in the functional specifications.
- [x] Separate dated benchmarks, sizing, import measurements and incident
      reports from the EDGAR, News and Register specifications. Preserve
      the evidence under engineering and put proposals on the roadmap.
- [x] Review the remaining feature guides for implementation details,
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
      workflow review in [T4][verdicts].
- [x] Preserve the [SQLite and sqlc audit][sql] with its results and
      follow-up review. Link the two deferred checks to D1 and D2.
- [x] Move proposals, including cache work and [Graphviewer extraction][graph],
      to the [roadmap](roadmap/README.md). Link it from the repository README.
- [x] Check each entry in the [engineering index][index] against its
      source. Preserve resolved CLI and handler fixes and identify
      deferred decisions separately.
- [x] Check links to the ownership plan and review from the audit trail.
      Preserve historical context without reopening completed findings.

### A6a. Retire zDocs

The inventory below covers 27 files after the database audit move.
Paths are relative to `zDocs/` at `05c3d9b`. Review each group against
current code, tests and guides. Before checking a row, link the retained
material or record why the originals can be dropped in the work log.
Keep uncertain proposals open for a decision until resolved.

See the [disposition record][retired] for outcomes in table order.

[retired]: engineering/audits/documentation-audit-results.md#archive-disposition

| Done | Files | Review and destination |
| --- | --- | --- |
| [x] | `archive/corp-cal.md`, `unverified/zzz-corporate-calendar.md` | Preserve pilot evidence and source limitations in [Calendar](docs/calendar.md). Keep proposed work in C1–C3. |
| [x] | `archive/daemon-pipeline-plan.md`, `unverified/plan2.md`, `unverified/architecture-diagram-to-be-v4.svg` | Check the [service boundaries](engineering/architecture.md). Drop obsolete layouts and commands after reconciling useful decisions. |
| [x] | `archive/ipo-spinoff.md`, `unverified/news-classification.md` | Verify [News](docs/news.md) covers candidate selection. Review classification ideas separately as proposals. |
| [x] | `archive/ownership-plan.md`, `archive/ownership.md` | Check disclosure semantics and limitations against the [ownership guide](docs/ownership-scope.md). Preserve unique evidence and distinguish the root ownership plan. |
| [x] | `archive/plan-register-indexes.md`, `archive/register.md`, `unverified/plan-register.md`, `unverified/register-consolidation-plan.md` | Reconcile identity, succession and membership dates with [Register](docs/register.md) and R1–R2. |
| [x] | `archive/priority-queue.md` | Verify I1 retains serial download order, pacing, cache behavior and the acceptance scenario. |
| [x] | `unverified/etf.md`, `unverified/providers.md` | Preserve verified source limitations in the [market guide](docs/market-inspection.md). Review provider proposals against RU1–RU4. |
| [x] | `unverified/plan-multi-market.md` | Reconcile useful constraints with the [other exchanges roadmap][exchanges]. Keep expansion deferred until EDGAR reliability is established. |
| [x] | `unverified/edgar-mirror-plan.md` | Compare offline replay and remote access proposals with the [cache roadmap](roadmap/cache-plan.md). Keep only distinct, relevant decisions. |
| [x] | `unverified/return-tracking.md`, `unverified/viewer-spec.md` | Separate portfolio calculations from [Graphviewer][graph]. Review candidate features and discard obsolete routes. |
| [x] | `unverified/taxonomy-tuner.md`, `unverified/taxonomy-validation-report.md` | Retain verified report behavior in [validation](docs/edgar/validation.md). Preserve proposed tuner evidence and review requirements under X2. |
| [x] | `unverified/babushka.md`, `unverified/go-proxy-app-followup.md`, `unverified/man-page.MD` | Verify the HTMX fix, gateway requirements and current CLI references. Separate external requests from Chopstick work and remove obsolete examples. |
| [x] | `browser-debug-check.mjs` | Move the browser check to `scripts/`, update [development instructions](engineering/development.md#browser-smoke-check) and verify with `node --check`. |
| [x] | `README.md` | Reconcile the index last. Replace incoming links, remove the index and retire the empty directory. |

Update links in TODO.md, the operator guides and engineering guidance as
each group moves. Preserve historical filenames as plain text where they
identify a source. Check for new, ignored or untracked files before removing
empty directories. Keep the review separate from any Git history rewrite.

### A7. Publish reviewed guidance

- [x] After A1–A6, record the review outcome for each draft in the work
      log. Promote accepted guidance in the index and link it by task
      from AGENTS.md. Leave undecided proposals clearly marked.
- [x] Verify a CLI, web, database and documentation change each point to
      the applicable guidance without triggering an unrelated audit.

### A8. Verify and close

- [x] Confirm A5a is complete and every tracked file in `docs/` serves
      a functional specification. Check the contents as well as file types.
- [x] Confirm every A6a row has a recorded outcome. Verify `zDocs/` is
      absent and no live links, scripts or build inputs depend on it.
      Check the final tree against the inventory, including files added
      since the baseline.
- [x] Check local Markdown targets, anchors, PDF inputs and 80-column
      prose in changed files. Run `bash -n scripts/docs-pdf.sh` and
      `git diff --check`. Include new files in the Markdown checks.
- [x] Compare the final inventory with A0. Link any remaining actionable
      chores in TODO.md and record the checks and remaining decisions here.

## 4. Review order

Keep the structure change separate. Review A1–A2 together, then A3, A4 and
A5 individually. Finish with A6–A8. Use the task IDs in commit subjects
so a change can be traced back to its checklist.

CLI fixes, cache implementation, unrelated refactors and Git history
rewrites stay outside this sprint.

## Work log

**December 29, 2026 · audit chunk 17.** A0–A8 complete. See the
[publication checks][publication] and [remaining tasks](TODO.md).
Chunk 06 was paused at publication. Price summaries, annual comparisons, issuer
approval, ownership coverage and the two consistency reviews remain
separate work. The roadmap retains proposed changes.

[publication]: engineering/audits/documentation-audit-results.md#a7-and-a8--2026-12-29

**December 29, 2026 · audit chunk 10.** [M12 and DOC-04–06][m12]
record the functional chapter review, link repairs and verified backlog
steps. The 26 functional chapters are indexed in the PDF input list.
The [engineering index](engineering/README.md) links the extracted guides
and evidence. The ownership links retain the historical seven findings
and the separate O1 coverage question. No archive retirement, new policy
or draft promotion. A6a, A7 and A8 remain separate.

[m12]: engineering/audits/documentation-audit-results.md#documentation-batches

| Date | Task | Outcome and evidence | Revision |
| --- | --- | --- | --- |
| 2026-12-29 | A8 · 17 | Verified task links, 26 functional chapters and PDF inputs, archive retirement, changed Markdown and script syntax. See [evidence][publication]. | Based on `9e7455b` |
| 2026-12-29 | A7 · 17 | Published [Go conventions][go] with worker and snapshot exceptions. Published [handlers][http] for HTTP boundaries and [documentation][writing] for placement and move checks. | Reviews `1924f2c` and `eab732a` |
| 2026-12-29 | A7 · 17 | Published [design goals][goals] as priorities and [architecture rules][architecture] for shared decisions. Pending retry changes remain explicit. | Review `1924f2c` |
| 2026-12-29 | A6, A6a · 16 | Reconciled six reviews and [14 archive groups][retired]. Eight packages and the moved script syntax check passed. No remaining archive dependencies. | `9e7455b` |
| 2026-12-29 | A4–A5 · 15 | [HTTP][http] and [document moves][writing] checked against the handler regressions, ownership evidence and PDF inputs. | `eab732a` |
| 2026-12-29 | A1–A3 · 14 | [Inventory][inventory] assigned. Verified holder preparation, worker shutdown, filing evidence, CLI output and the two read consistency limits. | `1924f2c` |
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
| 2026-12-28 | A2 | Recorded the maintainer's [five-year goals][goals], including research, operational reliability and learning. Trade-offs and architecture remain under review. | Working tree based on `997a975` |
| 2026-12-28 | A2 | Agreed to [warn and withhold](engineering/design-goals.md#correctness-when-evidence-is-incomplete) until missing inputs can be retrieved, parsed and verified. | Working tree based on `7ac9ae6` |
| 2026-12-28 | A2 | Recorded [offline operation and recovery][offline]. Polling retries automatically. Downloads that exhaust their retry budget still need operator action. | Working tree based on `7ac9ae6` |
| 2026-12-28 | A2 | Agreed to [keep downloading locally][offline] and archive later. The development cache and archive share a disk. | Working tree based on `7ac9ae6` |
| 2026-12-28 | A2 | Agreed on [operator review of missing filings][missing] during development. Automatic requests are a future goal. | Working tree based on `7ac9ae6` |
| 2026-12-28 | A2 | Recorded [report calculation guidance][calculations] and maintainer ownership of design trade-offs. Verified that CLI and web share the holder percentage calculation. | Working tree based on `7ac9ae6` |
| 2026-12-28 | A2 | Agreed on [report ownership][features]. Traced both entry points through Register to the shared [holder calculation][examples]. | Working tree based on `7ac9ae6` |
| 2026-12-28 | A2 | Confirmed [local-first data access][outbound] and the shared Docker proxy for all external HTTP requests. Verified the provider limits in [the proxy rules](infra/outbound.rules). | Working tree based on `7ac9ae6` |
| 2026-12-29 | A2 | Agreed on [backoff for temporary failures][retry]. Processing still uses a fixed delay. | Working tree based on `7ac9ae6` |
| 2026-12-29 | A2 | Deferred [processing backoff][backoff] until the audit's final review so we can check which retry paths remain. | Working tree based on `7ac9ae6` |
| 2026-12-29 | A2 | Agreed on [filing review][filing-review]. Dismissing a defect leaves dependent calculations withheld. | Working tree based on `7ac9ae6` |
| 2026-12-29 | A2 | Accepted [verified comparative figures][comparatives] with visible sources. Comparing disclosures still requires both filings. | Working tree based on `7ac9ae6` |
| 2026-12-29 | A2 | Agreed to show the older verified figure with a [conflict warning][conflicts] and identify both filings. | Working tree based on `7ac9ae6` |
| 2026-12-29 | A2 | Deferred [historical portfolio simulation](roadmap/portfolio.md) design and implementation until after the repository audit. | Working tree based on `7ac9ae6` |
| 2026-12-29 | A2 | Traced [a Microsoft 10-K][edgar] from discovery to display. Verified the local filing page, handoffs, failed replacement, retry and shared holder calculation with focused tests. | Working tree based on `7ac9ae6` |
| 2026-12-29 | A1, A2 | Resolved [DOC-01](#report-rendering-doc-01-a2). Verified the output boundary against `chop status` and `chop failures retry`. | Working tree based on `7ac9ae6` |
| 2026-12-29 | A1, A2 | Approved the shared viewer helper for [F12](#holder-filing-links-f12-a2). Verified CLI and web filing links. | Working tree based on `7ac9ae6` |
| 2026-12-29 | A2 | Agreed on [joint filing labels][joint-filing] and documented both CIKs in code. EDGAR-06 remains open. | Working tree based on `7ac9ae6` |
| 2026-12-29 | A1 | Kept the current [storage paths][storage-paths] for all five CLI proposals. | Working tree based on `7ac9ae6` |
| 2026-12-29 | A2 | Recorded [maintainer approval][cik-approval] for every change to an existing ticker's CIK during development. M04 and M05 remain open. | Working tree based on `7ac9ae6` |
| 2026-12-29 | A2 | Kept same-day snapshot rejection. Documented [manual correction and replay](docs/register.md#comparing-snapshots) for R1. | Working tree based on `7ac9ae6` |
| 2026-12-29 | A2 | Agreed on [issuer succession evidence][cik-approval]. SYY verification and approval remain open under R1. | Working tree based on `7ac9ae6` |

[cik-approval]: engineering/design-goals.md#conflicting-ticker-assignments
[storage-paths]: engineering/audits/repository-audit-results.md#storage-path-decision
[joint-filing]: engineering/audits/repository-audit-results.md#edgar-06-decision--2026-12-29
[index]: engineering/README.md
[cli-boundary]: engineering/cli-rules.md#1-thin-cli-boundary-cmdname
[status-cmd]: cmd/chop/status.go
[status-report]: internal/operator/status.go
[doc01]: engineering/audits/repository-audit-results.md
[reporting]: engineering/audits/README.md
[strategy]: engineering/audits/README.md#review-strategy
[evidence]: engineering/audits/ownership/README.md
[graph]: roadmap/graphviewer.md
[exchanges]: roadmap/other-exchanges.md
[sql]: engineering/README.md#audits
[goals]: engineering/design-goals.md
[comparatives]: engineering/design-goals.md#comparative-figures-in-later-filings
[conflicts]: engineering/design-goals.md#conflicting-figures
[offline]: engineering/design-goals.md#offline-operation-and-recovery
[missing]: engineering/architecture-rules.md#missing-raw-filings
[retry]: engineering/architecture-rules.md#retry-and-recovery
[filing-review]: engineering/architecture-rules.md#filing-review
[backoff]: engineering/audits/repository-audit-results.md#processing-and-recovery
[verdicts]: engineering/audits/test-audit-results.md#case-verdicts
[calculations]: engineering/architecture-rules.md#report-calculations
[architecture]: engineering/architecture-rules.md
[edgar]: engineering/architecture-rules.md#filing-ownership-and-recovery
[features]: engineering/architecture-rules.md#feature-ownership
[outbound]: engineering/architecture-rules.md#external-data-access
[examples]: engineering/architecture-rules.md#current-examples
[tests]: engineering/audits/test-audit.md
[packages]: engineering/architecture-rules.md#package-hierarchy
[go]: engineering/go-rules.md
[http]: engineering/handler-rules.md
[writing]: engineering/documentation-rules.md
[lint]: .golangci.yml
[handlers]: engineering/audits/handler-audit.md#decision-rule
[fixes]: engineering/audits/handler-audit-results.md
[documentation]: engineering/audits/documentation-audit-plan.md

[source-tree]: engineering/architecture.md#source-tree
