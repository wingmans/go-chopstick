# Review strategy and audit reporting

## Review strategy

Start a review with the requested Git diff and its base revision, or a
named list of packages, routes, commands or documents. Include relevant
untracked files when reviewing a working tree. Identify the exact files
and sections that define expected behavior, including unchanged contracts
and affected callers. Examples include Kong tags, daemon messages, SQL
queries, schemas, templates and [repository instructions](../../AGENTS.md).

For a full audit, inventory the requested area first. Divide it into
small workflows. For each workflow, run separate passes as applicable.
Give each pass one question that can be answered with evidence.

| Pass | Questions to choose from |
| --- | --- |
| Boundaries and ownership | Who owns this decision? Does a new import create a cycle or expose transport or generated types to application code? |
| State and lifetimes | What happens on cancellation, partial failure or retry? Who closes each resource, waits for each goroutine or acknowledges a delivery? |
| Invariants and regressions | Which promise or prior finding could this change break? Does the existing check still exercise that path? |

Split independent risks into separate passes. Follow a call outside the
selected files when necessary to prove the behavior. Record the limit of
the review and distinguish pre-existing issues from changes in the diff.

### Prompt for one pass

> Review [diff or named scope] against [contract files and sections].
> Check [one failure mode] along [caller to outcome]. Recheck [finding ID
> or invariant]. Cite file and line, explain the effect in Chopstick and
> provide a minimal reproduction or static check. Identify untested paths.

For each finding, link the relevant rule and cite `path:line` at the
reviewed revision. Include expected and actual behavior plus a minimal
failing example, focused test or reproducible static check. A static
check can trace an input through specific branches to a wrong result.
Explain how a caller, persisted value or user-visible result is affected.
Label an unproven risk and state what evidence is missing. Omit generic
style advice already covered by [golangci-lint](../../.golangci.yml).

## Regression safeguards

Reproduce each confirmed bug before fixing it. Run the same check after
the fix and record both results in the finding. The reproduction may be
temporary. Retain a regression test when the likelihood or impact of
recurrence justifies it. Reuse or extend an existing check first.

| Failure | Safeguard |
| --- | --- |
| A repeatable source pattern | A configured `golangci-lint` check or a focused Go AST check when the existing checks cannot express the rule. |
| Observable behavior | A focused `go test` case that fails on the defect and passes after the fix. |
| A decision that needs human judgment | A three-line **Non-negotiables** table in AGENTS.md with a header, separator and one row giving the rule, review check and source finding. |

When a lasting safeguard is warranted, propose it during the audit and
verify it with the authorized fix. On repeat audits, check that it still
catches the failure. Record any check that could not be run.

## Audit reports

Every explicit audit produces a Markdown report, even when the review
finds no issues. Link the report in the response. Routine diff reviews
use the same evidence standard and can report directly in the conversation.

## Where to write

Keep one results file per area in `engineering/audits/`. Add a dated
section above earlier runs. Preserve previous evidence and decisions.

| Area | Results file | Compare against |
| --- | --- | --- |
| CLI | [cli-iaudit-findings.md](cli-iaudit-findings.md) | [CLI rules](../cli-rules.md) |
| HTTP handlers | [handler-audit-results.md](handler-audit-results.md) | [Handler criteria](handler-audit.md#decision-rule) and shared application behavior |
| SQLite and sqlc | [database-follow-ups.md](database-follow-ups.md) | [Database conventions](../database-conventions.md) and the [original findings](database-audit-results.md) |
| Documentation | `documentation-audit-results.md` | [Current review procedure](documentation-audit-plan.md#current-review-procedure) and the documented behavior under review |
| Tests | `test-audit-results.md` | [Test audit](test-audit.md), feature contracts and previous regressions |
| Other areas | `<area>-audit-results.md` | Applicable specification, rules and tests |

Link new reports from the [engineering index](../README.md#audits).
Use [AGENTS.md](../../AGENTS.md) and the current approved guidance on
each run. Where an old checklist conflicts with a current rule, record
the difference. Keep draft proposals and optional improvements separate
from confirmed violations.

## What to record

1. Record the date, commit, relevant uncommitted changes, scope, exclusions
   and checks performed. Link the procedure and previous review if available.
2. Summarize new, still open, reopened, resolved and deferred findings.
   Identify previous findings outside this run's scope as unverified.
3. Group findings by feature or responsibility. Order groups by their
   highest open priority and findings within each group by priority.
4. Record one independently verifiable action per finding. Include the
   [review evidence](#review-strategy), smallest corrective action and
   [verification steps](#regression-safeguards) for confirmed bugs.

Use this table for each group. Add area-specific columns where useful.

| ID | Priority | Status | Rule and source lines | Evidence and impact | Action | Safeguard, verification and follow-up |
| --- | --- | --- | --- | --- | --- | --- |

Use **Critical** for immediate risk of serious harm or data loss,
**High** for incorrect results or broken workflows, **Medium** for
credible risks or inconsistent behavior, and **Low** for local cleanup.
Explain the priority through the impact.

If a group is clean, write “No findings” and identify the checks that
passed. Record skipped checks explicitly. A skipped check cannot establish
that a finding is resolved.

## Follow-up and repeat audits

- Recheck previous findings against the current implementation, then
  inspect the full requested scope for new issues. Reuse the original
  ID for the same issue, including a regression. Give new findings the
  next unused ID in that area. Qualify IDs by area in cross-references.
  For older reports without IDs, assign each issue an ID on first review
  and link its original section.
- Start findings as **Open**. Update the latest entry when addressed.
  Mark **Resolved** only after recording the verification result and
  linking the test, fix or decision. Include a commit when available.
- Mark a recurring defect **Reopened** and link the earlier resolution.
  For **Deferred**, record the reason and when to reconsider it. Link
  longer-term work to [TODO.md](../../TODO.md) by task ID and link back
  from that task to the finding.
- Record the date of each status change and preserve the original finding.
  When a rule changes, cite the decision that supersedes the old rule.
  Report unresolved questions separately from proposed fixes.
