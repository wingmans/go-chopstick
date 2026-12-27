# Repository Instructions

## Implementation scope

Implement the requested behavior with the smallest readable change that works
through the existing workflow. Reuse the project's existing code and types.
Keep changes to flags, tables, configuration, and abstractions to what the
request requires. Ask before adding optional features or expanding the scope.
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

## Shell and Make Recipes

Use the simplest shell syntax in Bash scripts and Make recipes. Do not use
`if ... fi` blocks. Use `&&` or `||` for conditional execution.

do not add //nolint to suppress linting warnigs unless given permission


## CLI Rules

When adding, modifying, reviewing or auditing anything under `cmd/`, read
and follow the [CLI specification](docs/cli-rules.md).
