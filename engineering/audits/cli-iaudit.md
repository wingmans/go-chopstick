# CLI audit

Read [AGENTS.md](../../AGENTS.md) and use the
[CLI specification](../cli-rules.md) as the authority for CLI behavior.
Cite the applicable sections in findings.
Do not repeat the rules in the report.

## Scope and passes

Use the [review strategy](README.md#review-strategy). For a focused
review, select the changed command, its Kong declarations, defaults,
tests and callers. For a full audit, inventory both binaries, helpers
under `cmd/internal/` and directly invoked packages. Cover every section
of the CLI specification one command or shared helper at a time.

1. **Boundaries.** Trace a flag into its application operation. For live
   commands compare the [daemon messages][messages], [TCP exchange][tcp]
   and [ingest dispatch][dispatch]. Check dependency direction and where
   transport types stop. Look for policy duplicated by the CLI.
2. **Lifetimes.** Trace one failure path at a time, such as cancellation
   after dialing or shutdown while a worker is active. Check goroutine
   completion, resource cleanup and whether wrapping preserves the cause
   for `errors.Is` or `errors.As` through the command boundary.
3. **Regressions.** Recheck relevant [CLI findings][findings] against
   actual invocations in scripts and tests. Use a focused command test
   for each suspected change in precedence, output streams or exit status.
   Record arguments, relevant settings and observed results.

[messages]: ../../internal/ingest/daemon/commands.go
[tcp]: ../../internal/platform/transport/transport.go
[dispatch]: ../../internal/ingest/commands.go
[findings]: cli-iaudit-findings.md

## Report

Follow the [audit reporting guide](README.md). Update the
[CLI findings](cli-iaudit-findings.md) with a dated review covering
the three sections below.

### 1. Actionable findings

Group findings by command or shared responsibility. Use the common
findings table. Reference the finding ID in either supporting table
when a proposal addresses a finding.

### 2. Subcommand cleanup proposals

Include only justified cleanup proposals. Identify affected callers and
compatibility risks in the reason column.

| Current Command | Action (`Keep`/`Rename`/`Merge`/`Demote`) | Target Command / Flag | Reason |
|-----------------|-------------------------------------------|-----------------------|--------|

### 3. Hardcoded values missing overrides

List only values in `internal/` where a concrete operator need justifies
an override under the CLI specification. Use its naming conventions.

| Location (`file:line`) | Current Hardcoded Value | Proposed Flag & Env Var | Proposed Default |
|------------------------|-------------------------|-------------------------|------------------|
