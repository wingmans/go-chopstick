# Repository Instructions

## Implementation scope

Implement only explicitly requested functionality. Do not introduce additional
behavior, flags, tables, configuration, abstractions or convenience features
without prior approval. Record suggestions separately and leave implementation
to the maintainer's decision.

Make the smallest readable change that works through the existing workflow.
Reuse the project's existing code and types.
Avoid premature optimization and abstraction. Add either only when the current
requirement or measured behavior calls for it.

Keep single-threaded workflows simple. Add application-level locks or lock
files only when the user explicitly requests them.

Run live imports or rebuilds, and create backups, only when requested. Keep
verification artifacts in task-owned system temporary directories and remove
them when verification finishes.

SQLite databases are disposable. Keep persistent DDL in each store's current
schema. Stamp new databases with `PRAGMA user_version = 1`. Keep all stores
on v1 unless the user explicitly directs a version change. Apply schema
changes by recreating the database and replaying inputs. Do not add version
checks, migrations, or legacy schema paths.

## Tests

Before adding a test, state the realistic failure it should catch in one
sentence. A descriptive test name or table case can do this. Choose the
smallest boundary where the failure is observable. Assert a result the
caller relies on, using an expectation independent of the implementation.

Prefer real values, temporary SQLite databases and `httptest`. When a
failure spans packages, test the workflow. Avoid assertions about private
calls, mock wiring, trivial assignments or generated internals. Group
cases that share setup and assertions. Coverage alone never justifies a
test. See the [test review criteria](engineering/audits/test-audit.md).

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
bug, track a [regression safeguard][safeguards] through resolution.

Choose the applicable [audit procedure](engineering/README.md#audits).

[reporting]: engineering/audits/README.md
[strategy]: engineering/audits/README.md#review-strategy
[safeguards]: engineering/audits/README.md#regression-safeguards
[http-checks]: engineering/audits/handler-audit.md#decision-rule

[architecture]: engineering/architecture.md
