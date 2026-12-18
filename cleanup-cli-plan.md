# Go CLI and daemon refactoring plan

[Original brief](cleanup-cli.md)

**Guiding principle.** A CLI, a daemon and a unit test should be able to
use the same application package without the package knowing where its
configuration came from.

## Executable layout

Build `chop` and `chop-web`. Keep Kong in `cmd/`. Each invocation
owns its signal context and runs one command in the foreground.

- `chop ingest run` downloads filings through the gateway and queues
  work in JetStream. Processing can be stopped.
- `chop process run` drains queued work from retained files with
  ingest, the gateway and web stopped. Both workers need local JetStream.
- `chop-web` serves local data with both workers and JetStream stopped.
  New downloads from News require the ingest command endpoint.
- `chop constituents` replaces the standalone executable. Specify the
  operation explicitly, including `sync`.

## Implementation status

| Phase | Status | Remaining work |
| --- | --- | --- |
| 1. Capture CLI behavior | Complete | Maintain coverage for both entrypoints. |
| 2. Application contracts | Complete | Keep resource ownership and report destinations explicit. |
| 3. Configuration and outbound HTTP | Complete | Keep legacy names during rollout. |
| 4. Daemon migration | Complete | Keep worker processes independent. |
| 5. Operator migration | Complete | Keep all command parsing under `cmd/`. |
| 6. Compatibility rollout | Partial | Local launch checks passed. Verify deployed binaries and migrate remaining settings before retiring aliases. |
| 7. Boundary checks | Partial | The startup and HTTP guards are in place. Repository-wide lint still has unrelated findings. |

The [startup settings](cmd/internal/startup/environment.go) resolve names and
read project files. The [data directory](internal/platform/appdata/data.go)
is an explicit value. The [gateway client](internal/platform/outbound/client.go)
and health check take the same typed settings. Yahoo sync waits until a
request is necessary, so a replay or an already current batch works offline.

The [worker startup functions](cmd/chop/worker_startup.go) open the stores,
acquire the existing locks and check JetStream. Only ingest constructs a
gateway client and SEC request gate. Workers own their broker connections
and reconnect independently. The [viewer startup](cmd/internal/viewer/viewer.go)
opens the local site and passes the HTTP server to `web.Run`.

The [service tests](cmd/chop/service_split_test.go) exercise these startup
paths with temporary databases, a local broker and a fixture gateway.
Artifact, ownership and taxonomy reports take an explicit writer. A taxonomy
output path still selects a file. Exit code changes remain
[postponed](TODO.md#in-the-future).

### Compatibility rollout

Local checks with temporary binaries covered both sets of environment
names, ingest status, processing after ingest stopped and the viewer with
the broker stopped. The
[startup tests](cmd/internal/startup/environment_test.go) cover alias
priority and deprecation warnings.

Before removing aliases, verify that each installed `chop` accepts both
`ingest run --help` and `process run --help`. Follow the
[configuration guide](docs/index.md#configuration) to migrate settings.
Check the data root for all three services, the broker for both workers
and the listener addresses for ingest and web. Verify that startup logs
contain no deprecated keys.

## Original inventory

The paths and findings in this table describe the pre-migration layout.

| File / Package | Category | Severity | 1-line Fix |
| --- | --- | --- | --- |
| `cmd/chop/main.go` | `cli.Run(os.Args[1:])` | Boundary violation | Own parsing, startup and dispatch in `cmd/chop/`. |
| `cmd/chop-ingest/main.go` | `configure`, `config.FromEnvironment` | Boundary violation | Validate ingest settings after applying flags. |
| `cmd/chop-process/main.go` | `configure`, `config.Defaults` | Boundary violation | Resolve process settings and construct stores locally. |
| `cmd/chop-web/main.go` | `configure`, `web.Defaults` | Boundary violation | Resolve HTTP settings and construct the application locally. |
| `cmd/ingest/constituents/main.go` | `run`, implicit `sync` | Style mismatch | Preserve legacy invocations during migration to `chop constituents`. |
| `internal/platform/servicecli/service.go` | `Run`, `flag.FlagSet`, `os.Args`, `signal.NotifyContext` | Boundary violation | Move parsing, signal registration and exit handling into the three daemon entrypoints. |
| `internal/operator/cli/main.go` | `newParser`, `runCommand`, `*kong.Context`, `Run` | Boundary violation | Move Kong, logging and runtime construction to `cmd/chop/`. |
| `internal/operator/cli/cli.go` | `cli`, `loggingCLI`, `kong.VersionFlag` | Boundary violation | Keep parser tags and subcommands in the executable. |
| `internal/operator/cli/run.go` | `commandRuntime`, `commandDefaultsFromEnvironment`, `environmentValue` | Boundary violation | Resolve options once for the selected operation. |
| `internal/operator/cli/maintenance.go` | `historicalConfig`, `infrastructureOptions.config` | Boundary violation | Apply explicit settings before validating or loading sets. |
| `internal/operator/cli/doctor.go` | `printInfrastructureSettings`, `LOGLEVEL` | Boundary violation | Report the effective log level. |
| `internal/operator/cli/forex.go` | `flagEnvOrDefault`, `firstForexValue`, `outbound.NewClient` | Boundary violation | Resolve ECB options and construct the client at startup. |
| `internal/operator/cli/prices.go` | `--bootstrap-from`, `--from` | Style mismatch | Document the canonical flag and preserve its alias. |
| `internal/config/config.go` | `FromEnvironment`, `ConfigForSet`, `Defaults` | Boundary violation | Keep typed defaults and validation independent of process state. |
| `internal/platform/envfile/envfile.go` | `Load`, `os.LookupEnv`, `os.Setenv` | Boundary violation | Read files at startup without mutating the process environment. |
| `internal/platform/appdata/data.go` | `Root`, `Path`, `CHOPSTICK_DATA_DIR` | Boundary violation | Pass a resolved root or explicit paths. |
| `internal/platform/ctxlog/ctxlog.go` | `New`, `logLevelEnvironment` | Boundary violation | Accept a level and output writer. |
| `internal/platform/outbound/client.go` | `NewClient`, `gatewayCredentialsFromEnvironment`, `gatewayURLFromEnvironment` | Boundary violation | Pass resolved gateway settings to the constructor. |
| `internal/platform/outbound/check.go` | `CheckGateway`, `envfile.Load` | Boundary violation | Share the client's resolved gateway settings. |
| `internal/ingest/prices/setup.go` | `gatewayError`, `os.Getenv` | Boundary violation | Pass safe gateway details to diagnostics. |
| `internal/operator/internal/maintenance/setup.go` | `infrastructureFlags`, `os.Getenv` | Boundary violation | Generate hints from resolved settings and their source. |
| `internal/ingest/run.go` | `Run`, `checkJetStream`, `transport.NewServer` | Boundary violation | Wire process resources at startup and retain worker supervision in `Run`. |
| `internal/process/run.go` | `Run`, `runRole`, `events.Connect` | Boundary violation | Separate startup checks and stores from per-worker connections. |
| `internal/web/webserver.go` | `Defaults`, `value`, `site.Open`, `Run` | Boundary violation | Pass the configured HTTP application into the serving loop. |
| `internal/operator/artifacts.go` | `runArtifacts`, `serveArtifacts` | Boundary violation | Accept an output writer. |
| `internal/operator/ownership.go` | `printOwnershipStatus` | Boundary violation | Pass a writer for status output. |
| `internal/operator/taxonomy.go` | `writeTaxonomyJSON`, `writeTaxonomyText` | Boundary violation | Pass the destination explicitly. |
| `internal/operator/cli/cli.go` and `internal/platform/servicecli/service.go` | `--verbose`, `--log` | Style mismatch | Preserve report verbosity and debug logging separately during rollout. |

## Target contract

### Executables

- Each `cmd/<name>/main.go` owns arguments, environment resolution,
  startup validation, logging, signal registration and exit codes.
  Keep larger command families in adjacent files in the same package.
- Use Kong for flags, help and version handling in every binary. Keep
  the operator command tree, worker subcommands and web flags. Convert
  parser models to typed options and call constructors explicitly.
  Keep Kong bindings, dependency containers, dynamic modules and
  reflection-based configuration loaders out of application wiring.
- Construct only the dependencies needed by the selected operation.
  Help, version and offline commands must work without network access.
- Use `signal.NotifyContext` for SIGINT and SIGTERM. A returning startup
  function owns deferred cleanup. Only the outermost `main` calls
  `os.Exit` after that function returns.

### Typed configuration

| Owner | Target configuration | Scope |
| --- | --- | --- |
| `internal/ingest` | `ingest.Config` | Discovery scope, polling interval and retry limits |
| `internal/process` | `process.Config` | Processing paths and worker settings |
| `internal/web` | `web.Config` | HTTP listener, read models and ingest endpoint |
| `internal/ingest/prices` | `prices.Config` | Selected sets, symbols, dates and batch limits |
| `internal/edgar/sec` | `sec.Config` | Quarterly index download options |
| `internal/platform/outbound` | `outbound.Config` | Gateway address and authentication |

- Split the shared `internal/config.Config` as each service migrates.
  Reuse existing package types and create a separate `config.go` only
  when it improves readability.
- Resolve settings once per invocation. Pass small options by value and
  treat them as immutable. Restart daemons to pick up changes.
- Pass options directly to a finite operation such as `prices.Run`.
  A long-lived service can retain its options in a constructor and
  accept a context when it starts. Small helpers take just the values
  they use.
- Pass open stores, HTTP clients, NATS connections and loggers separately
  from settings. For example, keep the database path in configuration
  and give the service the open store. Preserve the shared SEC request
  gate when moving `sec.Config.RequestGate` out of configuration.
- Reserve `context.Context` for cancellation, deadlines and request
  metadata. Keep configuration and service dependencies out of it.

### Application and transport

- Keep `ingest.Run`, `process.Run` and `web.Run`. Accept
  `context.Context` first, plain typed options, explicit dependency
  handles, a logger and any required I/O writers. Return `error`.
  Finite operator commands may return typed results and an error.
- Keep process-lifetime resources with the startup function. Keep worker
  reconnections, transactions and request-scoped resources with their
  owners. Avoid passing a general dependency container through the app.
- Keep the JSON command protocol in `internal/ingest/daemon/commands.go`,
  TCP transport in `internal/platform/transport/transport.go` and worker
  supervision in `internal/platform/workers`.
- On cancellation, stop accepting work, cancel workers and wait for
  handlers and imports before closing their resources. Preserve the
  five-second HTTP shutdown deadline and forced close on timeout.
- Keep parser contexts, process exits and fatal logging out of
  `internal/`. Preserve shutdown errors even when cancellation occurs.

### Environment policy

Resolve only the settings relevant to the selected command. For each
setting, use the first explicitly supplied value in this order.

1. CLI flag, including explicit zero or false values.
2. Process environment.
3. Local `.env`.
4. `run/outbound-gateway.env` under the data root, for gateway keys only.
5. Compiled default.

Read files into startup-local settings without calling `os.Setenv`.
Distinguish omitted flags from explicit empty, zero and false values.
Normalize and validate the winning value, then check cross-field rules.
Keep actions such as `--confirm`, `--reprocess` and `--dry-run` and
one-off selections such as `--ticker` explicit on the command line.

Kong environment tags are acceptable for ordinary non-secret settings
where tests prove the precedence above. Kong v1.16.1 parses tagged values
in `Value.Reset` before `Context.Apply` applies flags. A malformed integer
can therefore block a valid override. Resolve typed, aliased and sensitive
settings explicitly in `cmd/`. For example, a valid `--from-year` must
win even when `CHOP_EDGAR_FROM_YEAR` is malformed.

### Environment names

Use `CHOP_` for shared settings and a subsystem prefix for settings
with a single owner. All NATS clients share `CHOP_NATS_URL`. The ingest
daemon and its callers share `CHOP_INGEST_COMMAND_ADDRESS`.

| Canonical name | Legacy aliases in priority order |
| --- | --- |
| `CHOP_DATA_DIR` | `CHOPSTICK_DATA_DIR` |
| `CHOP_LOG_LEVEL` | `LOG_LEVEL`, `LOGLEVEL` |
| `CHOP_NATS_URL` | `EDGAR_NATS_URL` |
| `CHOP_INGEST_COMMAND_ADDRESS` | `CHOP_COMMAND_ADDRESS` |
| `CHOP_WEB_ADDRESS` | `EDGAR_HTTP_ADDRESS`, `EDGAR_FILINGS_ADDRESS`, `EDGAR_NEWS_ADDRESS` |
| `CHOP_EDGAR_SET` | `EDGAR_SET` |
| `CHOP_EDGAR_FROM_YEAR` | `EDGAR_FROM_YEAR` |
| `CHOP_EDGAR_FORM_TYPES` | `EDGAR_FORM_TYPES` |
| `CHOP_SEC_USER_AGENT` | `EDGAR_USER_AGENT` |
| `CHOP_SEC_BASE_URL` | `EDGAR_BASE_URL` |
| `CHOP_FOREX_CURRENCY` | `ECB_CURRENCY` |
| `CHOP_FOREX_CURRENCY_DENOM` | `ECB_CURRENCY_DENOM` |
| `CHOP_FOREX_START_PERIOD` | `ECB_START_PERIOD` |
| `CHOP_FOREX_END_PERIOD` | `ECB_END_PERIOD` |
| `CHOP_FOREX_OUTPUT` | `ECB_OUTPUT` |

Within each source, prefer the canonical name, then the documented
aliases. Warn once per deprecated key without printing its value. Ignore
unrelated tool variables. Preserve the commands each setting applies to.

### Outbound HTTP and secrets

- Keep `CHOP_OUTBOUND_GATEWAY_URL`, `CHOP_OUTBOUND_GATEWAY_USER` and
  `CHOP_OUTBOUND_GATEWAY_PASS` unchanged. Resolve the data root before
  reading the generated gateway file. Require a complete credential pair
  when authentication is configured.
- Construct `outbound.Config` with `GatewayURL`, `Username` and `Password`.
  Pass the same settings to `outbound.NewClient` and
  `outbound.CheckGateway`. Keep timeouts specific to each client.
  Give provider packages a standard `*http.Client`.
- Keep request forwarding, authentication, HTTP 429 retries and health
  checks in `internal/platform/outbound`. The gateway enforces the
  [destination allowlist and aggregate rate limits](infra/outbound.rules).
  All external HTTP traffic, including SEC, Yahoo and iShares, must pass
  through the gateway. Reject direct fallback.
- Keep secrets out of CLI flags, help, configuration dumps, diagnostics,
  tool output and LLM prompts. Redact credentials in URLs and errors.
  Offline operations must remain usable without gateway credentials.

### Proposed exit codes

Preserve existing codes until a separately announced compatibility change.

| Outcome | Code |
| --- | ---: |
| Success, help, version or graceful daemon shutdown | 0 |
| Runtime or infrastructure failure | 1 |
| Invalid arguments or configuration | 2 |
| CLI interrupted by SIGINT | 130 |
| CLI terminated by SIGTERM | 143 |

Retain the triggering signal at the executable boundary to distinguish
130 from 143. Context cancellation alone cannot identify the signal.

## Breaking risks

- The CLI imports `internal/operator/maintenance`. Nesting it under a
  second `internal` directory would prevent this import.
- Kong handles help and version through its exit callback. Keep exit
  decisions in `main` so in-process tests can exercise both paths.
  Preserve default subcommands, repeated flags, aliases and output streams.
- Go's `flag` accepts both `-address` and `--address`. Check deployed
  daemon invocations for single-dash long flags before switching to Kong.
  Preserve supported spellings during the compatibility window.
- Preserve `-v` for version. Daemon `--verbose` enables debug logging,
  while `chop --verbose` expands reports. Keep `--log` explicit.
- Preserve `EDGAR_HTTP_ADDRESS`, `EDGAR_FILINGS_ADDRESS` and
  `EDGAR_NEWS_ADDRESS` in their existing fallback order during rollout.
  Keep `CHOP_COMMAND_ADDRESS` separate from the web listener.
- Use `chop constituents sync` in older scripts that omitted the verb.
  Preserve the `starting processing` readiness
  message consumed by `setup-dev.sh`.
- Check `Makefile`, `.air.toml`, `setup-dev.sh`, `scripts/edgar-e2e.sh`
  and `scripts/taxonomy-validation.sh` before changing launch contracts.

## Migration acceptance criteria

1. **Capture current behavior.** Record command names, defaults, aliases,
   output streams and exit codes.
   **Done when** both binaries have compatibility tests for help,
   version, invalid input and representative invocations.
2. **Stabilize application contracts.** Expose maintenance workflows
   in `internal/operator/maintenance`. Define package-owned options and separate
   reporting from application work. Pass explicit dependencies and writers.
   **Done when** in-process tests construct typed options and dependencies
   directly, then run and cancel operations without CLI parsing, process
   exits, environment variables or configuration files.
3. **Normalize configuration.** Move settings resolution to startup.
   Introduce canonical names and aliases. Pass typed gateway settings
   to client construction and health checks. Update `.env.example`.
   **Done when** tests cover precedence across sources and aliases,
   explicit empty, zero and false values, invalid shadowed values,
   redaction, gateway authentication and offline commands.
4. **Migrate daemons to Kong.** Use `chop-web`, `chop process run`
   and `chop ingest run`. Remove
   `internal/platform/servicecli` after the last migration.
   **Done when** each daemon passes its flag compatibility tests, starts
   with isolated resources and exits cleanly on SIGINT and SIGTERM.
   Verify cleanup after startup failure and cancellation during work.
5. **Migrate the operator CLI.** Move Kong declarations and dispatch to
   `cmd/chop/`, including all constituent operations.
   **Done when** compatibility tests pass, `internal/operator/cli` is
   gone and no Kong imports or parser types remain under `internal/`.
6. **Retire compatibility shims.** Update launch scripts, development
   tooling and documentation. Retain environment aliases during rollout.
   **Done when** supported launch workflows pass with canonical names and
   no script depends on a retired command, variable or exit code.
7. **Enforce boundaries.** Follow the AST checks in
   [outbound compliance tests](internal/platform/outbound/compliance_test.go).
   Reject CLI parser imports, direct environment access, signal
   registration, `os.Args`, `os.Exit` and fatal logging in production
   `internal/` packages. Reject imports from application code into `cmd/`.
   **Done when** the guards catch intentional violations, gateway tests
   prove there is no direct fallback, and `go test ./...`, `go vet ./...`
   and `golangci-lint run` pass.
