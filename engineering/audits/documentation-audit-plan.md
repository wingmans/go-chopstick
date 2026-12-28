# Repository documentation audit and consolidation

**Historical plan.** The retention instructions below applied to the
original consolidation. [Cleanup task A6a][retire] supersedes them
and tracks retirement of `zDocs/`.

[retire]: ../../cleanup-plan.md#a6a-retire-zdocs

## Current review procedure

Use the [review strategy](README.md#review-strategy). Start with the
changed claims or named chapters, incoming references and the exact
code, tests or configuration that govern those claims.

1. **Ownership.** Check one claim against its governing specification
   and implementation. Identify whether a mismatch needs a documentation
   fix, a code fix or a decision about intended behavior.
2. **Workflow.** Trace one documented operation through its prerequisites,
   effects and failure paths. Check examples against Kong flags, routes
   or schema definitions. Use static checks for live or destructive steps.
3. **Regressions.** Recheck earlier findings, renamed links and PDF inputs.
   Cite both the document and implementation lines. Show a failing
   example or static check, such as a missing target or unsupported flag.

Follow the [audit reporting guide](README.md) and write
`engineering/audits/documentation-audit-results.md`. Group actions by
feature or guide. Treat the remaining sections as the original record.

## Summary

Consolidate maintained documentation under `docs/` and move the existing
backlog from `.docs/01-overview/todo.md` to a single root `TODO.md`. Use the
code, tests, configuration, and schemas as the source of truth. Retire
superseded notes only after preserving their useful content.

The inventory covers 18 files in `zDocs/`, the legacy `.docs/` tree, current
guides, root-level notes, and package-local documentation. Five notes already
moved from the root into `zDocs/` match their tracked originals. Preserve
these working-tree changes when reconciling the inventory.

Keep accurate, well-organized documentation untouched. Never delete an
ambiguous note. Leave it in place or move it to `zDocs/unverified/`, explain
the uncertainty, and flag it in the final report.

## Documentation structure

- `README.md` — Correct service responsibilities and link to the guides.
- `docs/index.md` — Maintain the operator guide and provide navigation to
  all maintained documentation.
- `docs/architecture.md` — Correct startup dependencies, service boundaries,
  storage, and event flows.
- `engineering/database-conventions.md` — Incorporate verified SQLite and sqlc
  decisions from the audits.
- `docs/register.md` — Consolidate identity, profiles, associations,
  membership history, and replay.
- `docs/calendar.md` — Document extraction, evidence, reconciliation,
  historical queries, and CLI usage.
- `docs/news.md` — Explain candidate discovery, on-demand downloads, IPOs,
  and spin-offs.
- `docs/ownership-scope.md` — Expand ownership semantics, parser support,
  acquisition policies, and coverage limitations.
- `docs/edgar/` — Consolidate ingestion, parsing, form references, dividends,
  taxonomy, and validation material.
- `docs/development.md` — Consolidate development reset, setup, replay, and
  troubleshooting procedures.
- `TODO.md` — Maintain the single verified backlog.

### Corrections established by the audit

- Web opens polling, analysis, and ownership at startup. Market, Forex, and
  Register open when needed.
- Processing has financial and ownership workers. News reads the polling
  catalog.
- Ownership supports structured Forms 3, 4, 5, 13F, and Schedule 13D/G.
  Automatic master-index discovery has narrower eligibility rules.
- News discovers six IPO and spin-off candidate forms, including a 90-day
  startup reconciliation window.
- Full Register replay includes retained SEC snapshots, filing profiles,
  calendar events, and constituent history.
- Remove instructions for the retired curated Register import, lookup, and
  export CLI commands.
- Replace obsolete `chopd` commands, old package paths, nested SEC cache
  paths, obsolete index flags, and outdated Go requirements.
- Repair the three filing-reference links using their verified matching
  accessions under `golden/formtypes/`.
- Preserve the SQLite v1 recreation-and-replay policy.
- Correct the documentation PDF input list in `scripts/docs-pdf.sh` to
  match the reorganized guides.

## Note disposition

The following paths are relative to `zDocs/`. Retain technical decisions,
trade-offs, constraints, and dated evidence. Remove conversational phrasing.

### Calendar, News, and Register

- `corp-cal.md` — Merge implemented behavior and dated verification results
  into Calendar. Capture deferred work.
- `ipo-spinoff.md` — Merge into News and retain relevant SEC references.
- `plan-register-indexes.md` — Merge snapshot and identity rules into
  Register. Capture the effective-date follow-up.
- `priority-queue.md` — Transfer the missing behavior and acceptance
  criteria to the backlog.
- `register.md` — Extract the identifier hierarchy, historical identity,
  calendar behavior, and useful examples.
- `plan-register.md` — Merge applicable design decisions. Preserve
  unresolved expansion proposals.
- `register-consolidation-plan.md` — Merge verified identity and storage
  decisions. Preserve unresolved enrichment proposals.
- `zzz-corporate-calendar.md` — Extract relevant supplemental-source
  research and preserve unresolved proposals.

### Ownership and database audits

The original paths below identify the source notes. The [SQL audit],
[results] and [follow-ups] now live in this directory.

[SQL audit]: database-audit.md
[results]: database-audit-results.md
[follow-ups]: database-follow-ups.md

- `ownership.md` — Extract disclosure semantics, historical limitations,
  and distinctions between ownership families.
- `ownership-plan.md` — Merge implemented decisions and capture verified
  remaining work.
- `audit/zzz-audit-results.md` — Retire superseded findings after checking
  them against current code.
- `audit/zzz-database-follow-ups.md` — Merge implemented safeguards and
  capture deferred consistency issues.
- `audit/zzz-sql-audit.md` — Remove the historical audit prompt after
  reconciliation.

### Unverified proposals and supporting assets

- `plan2.md` — Preserve under `unverified/` because the standalone
  ingestion proposal conflicts with the current architecture.
- `plan-multi-market.md` — Preserve under `unverified/` pending confirmation
  of the future provider design.
- `man-page.MD` — Preserve under `unverified/` because the proposed daemon
  no longer exists.
- `architecture-diagram-to-be-v4.svg` — Preserve under `unverified/` as a
  historical proposal containing obsolete storage components.
- `browser-debug-check.mjs` — Retain as a verification resource and
  document its assumptions.

### Legacy documentation and root files

Move useful reference chapters from `.docs/`, merge duplicate architecture
and operating instructions, and preserve ambiguous proposals concerning the
mirror service, portfolio returns, provider selection, and taxonomy tooling.

- Merge `cheat-sheet.md` into development operations.
- Merge the verified HTMX incident from `babushka.md` into development
  troubleshooting.
- Preserve dated measurements from `ipo-spinoff-sizing.md` alongside the
  News documentation.
- Preserve historical measurements from `register-import-notes.md` and
  separate proposed changes from implemented behavior.
- Leave `list.html` untouched. It contains an unrelated Vercel checkpoint
  response.

## Verified TODO backlog

Group entries by area. Give each entry an action, one of the three allowed
statuses, its original source path, and a link to retained context where
available. Keep historical source paths identifiable after retiring notes.

### Ingestion and calendar

- **missing** — Prioritize queued interactive downloads while preserving
  serial acquisition and SEC pacing. Finish the active download, serve GUI
  requests in arrival order, then resume automatic downloads. Cached filings
  should open immediately. Source `zDocs/priority-queue.md`.
- **postponed** — Add supplemental issuer and official event sources with
  retained evidence. Source `zDocs/corp-cal.md`.
- **postponed** — Integrate calendar discovery and acquisition into the
  continuous pipeline. Source `zDocs/corp-cal.md`.
- **partial** — Provide a controlled way to correct previously completed
  extractions. Source `zDocs/corp-cal.md`.

### Register and ownership

- **postponed** — Record official index membership effective dates
  separately from observation dates. Source `zDocs/plan-register-indexes.md`.
- **partial** — Complete unvalidated Schedule 13D/G issuer-selection recall
  checks. Source `docs/ownership-scope.md`.
- **postponed** — Reassess legacy unstructured Schedule 13D/G parsing.
  Source `zDocs/ownership-plan.md`.
- **postponed** — Reassess automatic Forms 3/5 and separate 13F acquisition
  policy. Source `docs/ownership-scope.md`.

### Database and market

- **postponed** — Revisit consistent market chart reads during concurrent
  synchronization. Source `zDocs/audit/zzz-database-follow-ups.md`.
- **postponed** — Revisit snapshot consistency across polling catalog
  pagination. Source `zDocs/audit/zzz-database-follow-ups.md`.
- **missing** — Validate missing sessions against trusted exchange
  calendars. Source `docs/market-inspection.md`.

### Testing and taxonomy

- **partial** — Replace the large normal-test filing corpus with focused
  fixtures and opt-in regression coverage. Source `.docs/01-overview/todo.md`.
- **postponed** — Coordinate removal of the large historical fixture corpus
  from Git history after replacement. Source `.docs/01-overview/todo.md`.
- **partial** — Strengthen E2E expected-set validation and update obsolete
  index invocation flags. Sources `.docs/01-overview/todo.md` and
  `scripts/edgar-e2e.sh`.
- **partial** — Align the validation script with the current index CLI.
  Source `scripts/taxonomy-validation.sh`.
- **missing** — Build the external evidence-based tuner and human-reviewed
  patch workflow. Source `.docs/05-taxonomy/taxonomy-tuner.md`.

Exclude completed work such as JSON taxonomy reporting, calendar historical
cutoffs, index snapshot replay, ownership amendment views, and resolved
database audit findings. Keep speculative proposals outside the backlog
unless implementation evidence or explicit postponement establishes their
status.

## Verification and final report

- Check Markdown links, reference definitions, image destinations, heading
  anchors, and repository-relative source references.
- Validate commands against Kong definitions, Make targets, environment
  configuration, schemas, and registered HTTP routes.
- Verify that the PDF script references existing documentation inputs
  without installing dependencies.
- Check Markdown source width against the repository's 80-column rule,
  allowing the documented fixed-format exceptions.
- Run `git diff --check` and reconcile the resulting file inventory against
  the initial working tree.
- Confirm every original note has a disposition and every TODO has a
  valid status and source.
- Report files kept, updated, consolidated, moved, deleted, and preserved
  as ambiguous. Include brief reasons and the final TODO inventory.

This work excludes application behavior changes, schema changes, live
imports, rebuilds, backups, and Git history changes.

Never delete any file from `zDocs/`. Processed and obsolete notes go to
`zDocs/archive/`; ambiguous notes (where it is unclear whether a feature or
decision was intentional or abandoned) stay in place or move to
`zDocs/unverified/` and get flagged in the final report.

Ensure all internal links and references remain valid after moving, renaming, or
archiving files.
