# Go conventions

**Draft for [A3][task].** Keep each feature workflow sequential unless
there is an established need for concurrency.

- Reuse ordinary functions and existing types. Pass clients, stores,
  writers and loggers explicitly. Keep settings out of context. Follow
  the [CLI contract][cli] for startup, output and error handling.
- Preserve the supervised roles and shutdown waits in [ingest][ingest]
  and [processing][process]. Discuss new goroutines or synchronization
  before adding them. Application locks and lock files require an
  explicit user request under [implementation scope][scope].
- Preserve [transaction boundaries][transactions]. Register search and
  ownership company reports read a snapshot. Separate chart reads can
  see different commits. A calendar scan may miss concurrent inserts
  until its next run. These limits are tracked in [D1 and D2][reads].
- Use the [lint configuration][lint] for enabled checks and formatting.
  Check write, flush and cleanup errors even where linters exclude
  formatted writes. Preserve upstream JSON keys and verify them with
  [realistic input][wire] before changing field names.

[task]: ../cleanup-plan.md#a3-agree-on-go-conventions
[scope]: ../AGENTS.md#implementation-scope
[cli]: cli-rules.md#4-io-signals-and-exit-codes
[ingest]: ../internal/ingest/run.go#L39
[process]: ../internal/process/run.go#L53
[transactions]: database-conventions.md#provisioning-and-transaction-boundaries
[reads]: ../TODO.md#database-and-market
[lint]: ../.golangci.yml
[wire]: ../internal/register/sic_test.go#L15
