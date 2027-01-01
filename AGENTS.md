# Repository Instructions

## Implementation scope

Implement only explicitly requested functionality. Check the
[operating boundaries](#operating-boundaries) before editing. Within scope,
investigate, reproduce each bug, make the smallest readable fix and update
the related documentation and audit evidence. Leave extras as suggestions.

Reuse the existing workflow, code and types. Keep single-threaded workflows
simple. Get approval before introducing new abstractions. Add parallelism,
application-level locks or lock files only when explicitly requested.
Optimize only when the task or measured behavior calls for it.

Verify offline with disposable fixtures and task-owned test services.
Point `CHOP_DATA_DIR` at a fresh system temporary directory for the task.
Keep verification artifacts there and remove them when finished.

Keep persistent DDL in each store's current schema. Stamp new databases
with `PRAGMA user_version = 1`. Keep all stores on v1 unless the user
explicitly directs a version change. Do not add version checks, migrations
or legacy schema paths. The maintainer recreates application databases
and replays inputs after schema changes.

## Tests

Every test must justify its maintenance cost. Prioritize parsing, ingest,
financial accuracy, data integrity and recovery. Use realistic inputs with
independently known results. Reuse or extend existing tests first.
A new feature, a coverage target or a past audit finding alone cannot
justify a test.

Before adding or keeping a test, name a realistic failure in one sentence.
If the only justification is an elaborate hypothetical, delete the test.
Check the caller's result at the smallest useful boundary. Test the workflow
when a failure spans packages. Prefer temporary SQLite and `httptest`.
Group cases with shared setup and assertions. Skip tests of third-party
library behavior, routine wiring, trivial validation and generated internals.

Removing a redundant test is an improvement. See [test review criteria][tests].

## Database names

Use short, plural nouns for tables and lowercase snake_case for SQL names.
Omit the database name from table names when the database already gives the
context. Keep column names specific enough to read in a query. Use `id` for a
generic primary key and a name such as `security_id` for a foreign key.

## Markdown Width

Keep Markdown source lines at a maximum of 80 characters. This is the default
for all documentation and notes in this repository, including future edits.

Longer lines are exceptions, not the rule. Use them only when wrapping would
damage a table, URL, code block, command, or another fixed-format example.

When adding or updating prose, wrap it to 80 columns before finishing the
change.

## Documentation placement

Reserve `docs/` for functional specifications. Describe what the application
accepts, what it does and what users see, including errors and limitations.
Keep engineering guidance in `engineering/` and store audit evidence with
its review under `engineering/audits/`.

## Shell and Make Recipes

Use the simplest shell syntax in Bash scripts and Make recipes. Do not use
`if ... fi` blocks. Use `&&` or `||` for conditional execution.

Do not add `//nolint` to suppress lint warnings without permission.

## Operating boundaries

Get explicit approval before adding, removing or changing CLI commands,
flags, defaults, schemas, dependencies, configuration or business rules.
Approval can be part of the assignment. A queue entry or agreement on an
outcome alone does not authorize those changes.

Live imports, rebuilds, backups and changes to application data each need
an explicit request. Never drop, delete, reset or replace an application
database, directly or through a script or command.

Work on a task branch. Preserve unrelated work. Never commit to `master`,
merge, push or rewrite history. Leave review drafts uncommitted. Follow
the [audit handoff][batch] for unattended batches.

[batch]: engineering/audits/repository-audit-results.md#agent-handoff

## Engineering guidance

Use the [architecture guide][architecture] for service and package
responsibilities. See the [engineering index](engineering/README.md) for
the current guides and audit procedures.

When adding, modifying, reviewing or auditing anything under `cmd/`, read
and follow the [CLI specification](engineering/cli-rules.md).

For SQLite and sqlc work, see the
[database conventions](engineering/database-conventions.md).

For other changes, use the guides that apply to the task.

- For feature decisions, consult [design goals](engineering/design-goals.md)
  and [architecture rules](engineering/architecture-rules.md).
- For Go changes, follow [Go conventions](engineering/go-rules.md).
- For web requests and responses, follow the
  [HTTP handler guide](engineering/handler-rules.md).
- For changes to guides or notes, follow
  [documentation maintenance](engineering/documentation-rules.md).

### Reviews and audits

Use the [review strategy][strategy] for code reviews and audits. Start
with the diff or named scope and the files that define its contracts.
Check one failure mode per pass. Ground findings in source lines, local
impact and a reproduction or static check. For HTTP changes, consult the
[handler decision rule][http-checks].

Use the full procedures and report format only for explicit audits.
For every audit, follow the [audit reporting guide][reporting]. Save a
Markdown report with grouped, prioritized actions, rule and source links,
and verification steps. Recheck prior findings by ID. For each confirmed
bug, record the [verification results][safeguards] before and after the fix.

Choose the applicable [audit procedure](engineering/README.md#audits).

[reporting]: engineering/audits/README.md
[strategy]: engineering/audits/README.md#review-strategy
[tests]: engineering/audits/test-audit.md
[safeguards]: engineering/audits/README.md#regression-safeguards
[http-checks]: engineering/audits/handler-audit.md#decision-rule

[architecture]: engineering/architecture.md
