# Chopstick CLI Rules (Go + Kong)

This document is the authoritative CLI specification for implementation,
review and audits. It covers all of `cmd/`, including `cmd/chop`,
`cmd/chop-web` and `cmd/internal/`, and the application interfaces they
call. When a CLI convention changes, update it here.

## 1. Thin CLI Boundary (`cmd/<name>`)

Start with [main.go](../cmd/chop/main.go) for process startup and
[cli.go](../cmd/chop/cli.go) for the command tree. A reviewer should be
able to follow a command from its flags to the application call and see
where the result goes.

### Executable

- Define the commands, arguments, flags and help. Check syntax and flag
  combinations. Resolve settings in [precedence order](#5-settings-and-defaults)
  and pass typed values to the selected operation.
- Create the root context, register SIGINT and SIGTERM, configure logging
  and select output destinations. Dispatch the command and map its result
  to an exit code.
- For worker commands, call the service's `Run` function with the context,
  typed configuration and logger. Return its error to the dispatcher.
- Keep `chop ingest run` and `chop process run` independent. Processing and
  local viewing must work without the gateway. Help, version and offline
  commands must work without network access or gateway credentials.
- A command may print a one-line confirmation using a returned result,
  such as the number of failures requeued. Pass the selected writer to
  `internal/operator` for tables and multi-line reports. Propagate write
  and flush errors in both cases.

### Application packages

If the web UI or a worker would need to repeat a decision, put it in the
[feature package](architecture-rules.md#feature-ownership).

- The feature validates business rules, selects records, coordinates the
  workflow and calculates results, including financial values and preview
  counts. For example, the CLI parses `--from-year`. The feature decides
  which filings qualify.
- Application packages own queries, data changes, transactions, protocol
  payloads, retries and recovery. Workers own reconnections and supervision.
  Request handlers own request-scoped resources.
- Each service owns its startup requirements and resource lifetime.
  [Ingest](../internal/ingest/run.go) and
  [processing](../internal/process/run.go) acquire their locks, open
  existing stores and check JetStream before starting workers. They
  release resources on startup failure and shutdown.
- In verbose holder reports, `internal/operator` uses the web viewer's
  [artifactviewer.URL](../internal/web/components/artifactviewer/links.go)
  so the CLI and web share CIK normalization and filing paths.

### Tests

Keep a test in `cmd/<name>` only if it protects a specific
[CLI decision](#executable). If the same failure matters to a direct
caller, test it in the package that owns the behavior. For example,
`process.Run` must return an actionable error for a missing database.
The executable maps that error to stderr and exit status 1.

## 2. Structure and wiring

- Keep related commands in adjacent files. Use `cmd/internal/` for shared
  executable concerns such as environment loading and signal handling.
  Call the feature directly when a wrapper would only forward arguments.
- Use explicit constructors and ordinary Go functions. Limit Kong bindings
  to command dispatch. Keep parser types, process environment access,
  `os.Args`, signal registration, `os.Exit` and fatal logging out of the
  repository's top-level `internal/` tree.
- Application entrypoints take `context.Context` first and return an error.
  Finite operations may also return typed results. Pass plain typed options
  separately from open stores, clients, loggers and output writers.
  Keep settings and service dependencies out of the context.
- Reuse existing types and package boundaries. Avoid mutable global clients,
  database handles and loggers. Do not use dependency injection containers,
  reflection-based configuration loaders, service locators or plugins.

## 3. Kong and command compatibility

- Use `alecthomas/kong` in both binaries. Declare commands, arguments, flags,
  help and simple constraints in tags. Use `enum`, `xor`, `and` and
  `required` where they express the constraint. Validate remaining
  combinations after resolving settings. Do not add a second parser.
- Embed shared options where their meaning and defaults match. Use
  kebab-case names and unique shorthands within each command. Give each
  command, argument and flag concise sentence-case help without a trailing
  period. Require explicit confirmation for destructive actions.
- Consider an existing group or flag before adding a command. Preserve
  default subcommands, repeated flags, aliases, supported single-dash
  service flags and `-v` for version. Service `--verbose` selects debug
  logging even with `--log`. Operator `--verbose` expands reports.
- Group defaults apply only with no flags or only global flags. Put
  action flags after the explicit subcommand. Use explicit commands
  in scripts, examples and recovery messages.
- When a selector repeats, combine the selections or return an error.
  Never silently discard an earlier selection. For example, price commands
  combine repeated `--set` values. Commands that take one set reject a
  second occurrence, including a shorthand.
- Use `--noop` for finite commands that can preview changes or network
  work. Use `-n` when available. Preserve `--dry-run` for doctor repair
  and index import, including the ingest `dry_run` field. A preview must
  skip writes even with confirmation. Keep read-only reports flag-free
  when their normal operation already shows the requested information.
- Before changing commands, flags, launch conventions or output streams,
  check callers in the Makefile, Air configuration, `setup-dev.sh` and
  `scripts/`. Cover affected invocations with compatibility tests and
  document any required deployment changes.
- Keep [cli.txt](../cli.txt) in help order. Update it in the same change
  as any `chop` command, argument, flag, alias or default it describes.
  Check affected entries against `--help` and the
  [CLI reference](../docs/cli-reference.md).

## 4. I/O, signals and exit codes

- Send operator results to stdout or the requested file. Keep diagnostics,
  errors and progress on stderr and out of structured output. Preserve
  worker and web logs on stdout and the `starting processing` readiness
  message used by `setup-dev.sh`.
- End finite text results with a count and the unit counted. Give
  previews a planned count when known. Label selected targets and
  asynchronous requests distinctly from completed results. Keep JSON,
  CSV and TSV parseable and honor report file destinations.
- Use `signal.NotifyContext` for SIGINT and SIGTERM. Stop accepting work,
  cancel workers and wait for handlers and imports before closing stores.
  Give HTTP servers five seconds to shut down, then force close on timeout.
- Wrap errors with context and preserve causes and cleanup failures, even
  during cancellation. Capture Kong's exit callback for in-process tests.
  Only the outermost `main` calls `os.Exit` after deferred cleanup runs.
- Map errors to exit status at the executable boundary. Preserve the
  existing 0/1 contract, including zero for graceful service shutdown.
  [Exit code changes](../TODO.md#in-the-future) remain deferred pending a
  separate compatibility review.

## 5. Settings and defaults

- Only explicit `chop setup` may create application databases. Never delete
  databases during replay or repair. When a required database is missing,
  exit with status 1 and report its path and the matching setup command.
- Use `CHOP_*` names. Share `CHOP_DATA_DIR` and `CHOP_NATS_URL` across
  callers. Use a subsystem prefix for settings with one owner, such as
  `CHOP_INGEST_COMMAND_ADDRESS`. Ignore retired names. Resolve only the
  selected command's settings without mutating the process environment.
- For each setting, take the first supplied value in this order.

  1. Explicit CLI flag
  2. Process environment
  3. Local `.env`
  4. `<data>/run/outbound-gateway.env` for gateway keys only
  5. Compiled default

- Distinguish omission from explicit empty, zero and false values. Validate
  the winning value. A valid `--from-year` must override a malformed
  `CHOP_EDGAR_FROM_YEAR`. Resolve typed or sensitive settings explicitly at
  startup. Use Kong environment tags only for non-secret settings with
  tested precedence. Keep actions and one-off selections such as
  `--confirm`, `--noop` and `--ticker` explicit on the command line.
- After parsing and resolving settings, validate only the selected
  command's configuration. Reuse the same validation for preview and
  execution before opening resources. Reject an explicitly blank database
  path. Stores must still check paths when opening them.
- Define defaults once in typed package defaults or Kong tags. Reuse typed
  defaults when constructing the parser. Document or test zero-value
  behavior for callers that bypass Kong. Provide sensible defaults where
  possible. Expose overrides for operator needs. Internal constants alone
  do not justify new flags or environment variables.
- Resolve the data root before loading gateway credentials. Require both
  username and password when using authentication. Keep secrets out of
  flags, help, configuration dumps and diagnostics. Redact credentials
  in URLs, logs and errors. Use the same `outbound.Config` for
  gateway checks and clients. Route all external HTTP requests through
  the [gateway](../docs/outbound-gateway.md) with no direct fallback.
