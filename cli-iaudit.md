You are a senior Go engineer auditing the `chopstick` CLI (`alecthomas/kong`).

Read `AGENTS.md` in the repository root as the **single source of truth** for all rules and conventions. Do **not** repeat or rewrite the rules in your output—only evaluate the codebase against them.

### Scope
Inspect `cmd/<name>/` and every package it directly invokes to check for:
1. **Boundary & Layering:** Any business logic, storage queries, transport payloads, retries, or hidden `os.Exit` calls leaking into `cmd/<name>/`; any DI containers, reflection wiring, or dynamic module loading.
2. **Kong Idioms & Naming:** Struct tags (`cmd`, `arg`, `name`, `short`, `help`, `default`, `enum`, `xor`, `and`), duplicate flags across leaf commands, colliding shorthands, `CHOPSTICK_*` env prefix consistency, and opportunities to remerge overlapping subcommands.
3. **Signals, I/O & Exit Codes:** `SIGINT`/`SIGTERM` cancellation wiring, `stdout` vs. `stderr` separation, error wrapping, and exit-code mapping.
4. **Sane, Overridable Defaults:** Hardcoded timeouts, paths, URLs, or limits buried inside `internal/` that cannot be overridden from `cmd/<name>/`, or required flags that should have a sane default.

### Output Format (Strict)
Output **only** the following three tables and nothing else (no intro prose, no rule summaries, no closing fluff). If a section has no issues, write `No findings.`

#### 1. Actionable Findings
Sort by severity: `Critical`, `High`, `Medium`, `Low`.

| ID | Severity | Rule Ref | Location (`file:line` / symbol) | Issue | Exact Action / Fix |
|----|----------|----------|---------------------------------|-------|--------------------|
| F1 | Critical | `AGENTS.md §1` | `cmd/chopstick/foo.go:42` (`FooCmd.Run`) | ... | ... |

#### 2. Subcommand Remerge / Cleanup Plan
Include only commands that should be renamed, merged, demoted to a flag, or regrouped.

| Current Command | Action (`Keep`/`Rename`/`Merge`/`Demote`) | Target Command / Flag | Reason |
|-----------------|-------------------------------------------|-----------------------|--------|

#### 3. Hardcoded Values Missing Overrides
List values buried in `internal/` that should be surfaced as Kong flags / `CHOPSTICK_*` env vars with defaults.

| Location (`file:line`) | Current Hardcoded Value | Proposed Flag & Env Var | Proposed Default |
|------------------------|-------------------------|-------------------------|------------------|