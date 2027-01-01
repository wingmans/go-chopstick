# Go conventions

Choose the simplest code that meets the current requirement. Keep feature
workflows sequential.

- Reuse ordinary functions and existing types. Pass clients, stores,
  writers and loggers explicitly. Keep settings out of context. Follow
  the [CLI contract][cli] for startup, output and error handling.
- Preserve the supervised roles and shutdown waits in [ingest][ingest]
  and [processing][process]. Add goroutines, synchronization or lock
  files only when [explicitly requested][scope].
- Preserve [transaction boundaries][transactions]. Register search and
  ownership company reports read a snapshot. Separate chart reads can
  see different commits. A calendar scan may miss concurrent inserts
  until its next run. These limits are tracked in [D1 and D2][reads].
- Use the [lint configuration][lint] for enabled checks and formatting.
  Check write, flush and cleanup errors even where linters exclude
  formatted writes. Preserve upstream JSON keys and verify them with
  [realistic input][wire] before changing field names.

## Readable workflows

Keep the main steps visible in one function, as in
[`Register.Reprocess`][replay]. Write them in execution order, separate
them with blank lines and return early on errors. Use comments to explain
why a decision matters.

Keep simple, single-use code inline. Extract a helper when it names a
distinct operation or rule, as [`matchesFiler`][filer] does for joint
filings. Avoid helpers that just forward arguments or shorten a function.
A little repetition is fine when it keeps independent workflows clear.

Prefer concrete types and the standard library. Introduce an interface
only when a current caller needs it.

## Tests

Write each [test](../AGENTS.md#tests) as a linear scenario. Show the input,
run the operation and check the result the caller sees. Keep helpers to a
minimum and define them as standalone functions.

## Before committing

Read the changed workflow from top to bottom. Can you follow it without
chasing calls across files? Remove unnecessary helpers, parameters, types
and code for hypothetical future requirements.

[replay]: ../internal/register/sic.go#L89
[filer]: ../internal/edgar/filing/workflow/reprocess.go#L85
[scope]: ../AGENTS.md#implementation-scope
[cli]: cli-rules.md#4-io-signals-and-exit-codes
[ingest]: ../internal/ingest/run.go#L83
[process]: ../internal/process/run.go#L90
[transactions]: database-conventions.md#provisioning-and-transaction-boundaries
[reads]: ../TODO.md#database-and-market
[lint]: ../.golangci.yml
[wire]: ../internal/register/sic_test.go#L15
