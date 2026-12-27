Audit the Chopstick CLI as a senior Go engineer.

Read [AGENTS.md](AGENTS.md) and use the [CLI specification](docs/cli-rules.md)
as the authority for CLI behavior. Cite the applicable sections in findings.
Do not repeat the rules in the report.

### Scope

Inspect all executables and shared helpers under `cmd/` and every package
they directly invoke. Check each section of the CLI specification. Verify
compatibility claims against tests and callers. Distinguish violations
from optional cleanup ideas and deferred changes.

### Output Format (Strict)

Output only the following three tables. If a section has no issues, write
`No findings.`

#### 1. Actionable Findings

Sort findings by severity from `Critical` through `High`, `Medium` and `Low`.

| ID | Severity | Rule Ref | Location (`file:line` / symbol) | Issue | Exact Action / Fix |
|----|----------|----------|---------------------------------|-------|--------------------|
| F1 | Critical | `docs/cli-rules.md §1` | `cmd/chop/foo.go:42` (`FooCmd.Run`) | ... | ... |

#### 2. Subcommand Remerge / Cleanup Plan

Include only justified cleanup proposals. Identify affected callers and
compatibility risks in the reason column.

| Current Command | Action (`Keep`/`Rename`/`Merge`/`Demote`) | Target Command / Flag | Reason |
|-----------------|-------------------------------------------|-----------------------|--------|

#### 3. Hardcoded Values Missing Overrides

List only values in `internal/` where a concrete operator need justifies
an override under the CLI specification. Use its naming conventions.

| Location (`file:line`) | Current Hardcoded Value | Proposed Flag & Env Var | Proposed Default |
|------------------------|-------------------------|-------------------------|------------------|
