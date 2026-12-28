# Go conventions

**Draft for [A3][task].** Chopstick is a single-operator prototype.
Get the workflow working correctly before considering parallelism.

- Keep application workflows sequential. Use ordinary functions and the
  existing concrete types. Skip speculative factories and wrappers.
- Leave new goroutines, mutexes and application locks out of feature
  work. If a workflow cannot run safely that way, explain why and discuss
  the smallest change first.
- Let `chop-web` read while ingest runs. A page may show older data or
  combine separate reads from different commits. Keep SQLite's existing
  transactions and isolation. No shared application lock is needed.

See [implementation scope](../AGENTS.md#implementation-scope) and
[database transactions][transactions].

[task]: ../cleanup-plan.md#a3-agree-on-go-conventions
[transactions]: database-conventions.md#provisioning-and-transaction-boundaries
