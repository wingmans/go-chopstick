Audit and propose a refactoring plan for our Go CLI/daemon layout. Do not generate code or diff patches.

Current problem:
Our entrypoints are inconsistent across binaries, and startup/flag wiring has leaked into `internal/` instead of staying in `cmd/<name>/` (where `main` should parse flags/args, construct dependencies explicitly, and call a `Run(...)` entrypoint—keeping `internal/` free of CLI/flag parsing types).

Constraints & non-goals:
- Idiomatic Go: standard library first, explicit constructor wiring, no DI/injection containers, no reflection-heavy config magic, and no plugin/dynamic module loading.
- Convention-based layering is good enough for now until concrete pain forces an abstraction.
- Keep binary boundaries clear (e.g., separate CLI vs. daemon entrypoints and transport layers if applicable).

Questions to answer in the plan:
1. Inventory the current inconsistencies across `cmd/<name>/` and `internal/`:
   - Mixed flag libraries or subcommand styles across binaries (e.g., `flag`, `kong`, `cobra`, or inconsistent flag naming).
   - Leaked CLI dependencies inside `internal/` (packages importing flag-parsing libraries, accepting parser contexts/structs, or reading `os.Args` directly).
   - Scattered startup logic (config/env loading, logger setup, DB/client/transport construction, or signal wiring living in `internal/` helpers instead of `cmd/<name>/main.go`).
2. Define the exact target contract for `cmd/<name>` vs. `internal/`:
   - What stays in `cmd/<name>/main.go`: flag/env parsing, startup validation, explicit constructor wiring, `signal.NotifyContext`, calling `Run(...)`, and mapping errors to exit codes.
   - What `Run` takes and returns: `context.Context`, plain typed config/options structs (no parser structs), explicit I/O/dependency handles, returning `error`—never `os.Exit` or `log.Fatal` inside `internal/`.
   - Signal, shutdown, and exit-code propagation: keeping `os.Exit` at the top level so defers run on `SIGINT`/`SIGTERM` or failure, and keeping `Run` testable in-process.
3. Establish a single, explicit policy for environment variables:
   - Precedence rules: explicit CLI flags > environment variables > compiled defaults (and whether `kong` env tags or explicit boundary reads are allowed).
   - Parsing, normalization, and validation location: resolved at the `cmd/<name>` / startup boundary into typed options, never via silent `os.LookupEnv` calls deep in `internal/`.
   - Naming and scoping: consistent prefixes per binary/subsystem, deprecation handling, and avoiding implicit fallback to unrelated tool env vars.
   - Secrets, auth, and proxy boundaries: separating credential injection/env sourcing from logged config dumps and LLM/tooling contexts.
4. Give a phased cleanup order and static/test checks to prevent regression:
   - Sequencing: stabilize `Run` contracts first, extract/normalize flag & env parsing in `cmd/<name>/`, delete leaked `internal/` startup shims, then unify cross-binary conventions.
   - Compatibility & rollout: flag aliases, deprecation windows, and verification across both CLI and daemon binaries.
   - Static & automated guards: `go test`, import-boundary checks (e.g., flagging CLI-parser imports inside `internal/`), `go vet`/linters, and in-process `Run` tests covering flag/env precedence and signal cancellation.

Output format (keep it concise, no filler prose):
- **Inventory Table:** Markdown table with columns `File / Package | Category | Severity (boundary violation vs. style mismatch) | 1-line Fix`. Cite exact paths, imports, and symbols only.
- **Target Contract:** Bullet summary of `cmd/<name>/main.go` vs. `internal/` `Run(...)` boundaries and env-var precedence rules.
- **Breaking Risks:** Short bullet list of any flag, env var, or launch-command changes that could break scripts or deployments.
- **Migration Plan:** Ordered phases, each with a concrete "done when" verification check.