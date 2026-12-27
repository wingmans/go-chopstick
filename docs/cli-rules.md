# Chopstick CLI Rules (Go + Kong)

When adding, modifying, or reviewing any subcommand in `chopstick`:

## 1. Thin CLI Boundary (`cmd/<name>`)
- The CLI entrypoint and Kong wiring live in `cmd/<name>/` (e.g., `cmd/chopstick/`).
- `cmd/<name>` is **strictly responsible for**:
  1. Parsing and validating flags/args via `alecthomas/kong` and binding shared dependencies (`kong.Bind(...)`).
  2. Signal/cancellation lifecycle (`SIGINT`/`SIGTERM` -> `context.Context` cancellation, graceful shutdown bounds).
  3. Invoking application/service packages and mapping returned errors to OS exit codes (`os.Exit`).
- **No implementation logic in `cmd/<name>`:** Do not put business logic, SQL/storage queries, network/RPC payloads, formatting engines, or state mutations inside `cmd/` files or `Run(...)` bodies beyond thin delegation.

## 2. Structure, Layering & No DI Frameworks
- Organize by convention and explicit layering—good enough until proven otherwise.
- **No** dependency-injection containers/frameworks, reflection-based service locators, or dynamic plugin/module loading.
- Wire dependencies explicitly in `cmd/<name>` and pass them into constructors/functions or via `kong.Bind(...)`.
- Avoid package-level mutable globals for clients, DB handles, or loggers.

## 3. Kong Idioms & "Chopstick Style"
- Use `alecthomas/kong` struct tags as the single source of truth for flags, args, help text, and validation (`enum`, `xor`, `and`, `required`). Do not mix in a second flag parser.
- Embed shared options (e.g., `--config`, `--verbose`, `--json`, `--dry-run`) on the root `CLI` struct or shared structs rather than duplicating them across leaf subcommands.
- Keep naming predictable (kebab-case commands/flags, consistent `CHOPSTICK_` env prefix, no colliding shorthands). Before adding a new subcommand, check whether it should be remerged as a flag or action under an existing group.

## 4. I/O, Signals & Exit Codes
- Primary output (especially `--json` / structured data) goes to `stdout`; diagnostics, progress, and errors go to `stderr`.
- Wrap errors with context (`fmt.Errorf("...: %w", err)`) in lower layers; map sentinel/domain errors to explicit exit codes in `cmd/<name>`.
- Every `cmd`, `flag`, and `arg` needs a concise `help` tag (sentence case, no trailing period). Destructive actions require explicit confirmation or `--force` / `--yes`.

## 5. Sane, Overridable Defaults
- **Works out of the box:** Every command should run sensibly with minimal or zero flags wherever possible (e.g., sensible default timeouts, host/port, output format, config path).
- **Clear override precedence:** Support overriding defaults in standard Kong order:
  1. CLI flags (highest priority)
  2. Environment variables (`CHOPSTICK_*`)
  3. Config file (when applicable)
  4. Hardcoded sane defaults in Kong `default:"..."` tags (lowest priority)
- **No magic/hidden overrides:** Do not hardcode values deep inside `internal/` packages that cannot be changed from `cmd/<name>`. Define defaults once at the CLI/config boundary and pass the resolved values down explicitly.
- **Zero-value safety:** If a config struct is constructed directly in tests without Kong parsing, document or apply the same defaults explicitly so behavior stays predictable.