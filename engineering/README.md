# Engineering

Start with the [repository instructions](../AGENTS.md) for development
work. The [operator guide](../docs/index.md) explains how to run Chopstick.

## Current guidance

- [Architecture](../docs/architecture.md) describes service boundaries,
  package responsibilities and the flow of filings through the system.
- [CLI rules](cli-rules.md) cover command structure, settings, compatibility,
  output and exit codes.
- [Database conventions](database-conventions.md) cover keys, units, sqlc,
  provisioning and transactions.

## Draft guides

The [cleanup plan](../cleanup-plan.md) tracks review and publication.
These drafts collect examples and open questions. Existing rules still
apply.

| Task | Guide | Review focus |
| --- | --- | --- |
| A2 | [Design goals](design-goals.md) | Application priorities and trade-offs |
| A2 | [Architecture rules](architecture-rules.md) | Where decisions belong |
| A3 | [Go conventions](go-rules.md) | Idioms, dependencies and tooling |
| A4 | [HTTP handlers](handler-rules.md) | HTTP and shared application behavior |
| A5 | [Documentation](documentation-rules.md) | Maintenance and historical notes |

## Audits

Use the [review strategy](audits/README.md#review-strategy) to scope
each pass and the [audit reporting guide](audits/README.md#audit-reports)
to prioritize findings and track regression checks across reviews.

Start with the [repository audit and agent handoff][handoff]. It orders
the open findings by dependency and links each chunk to its checks.

| Review | Status |
| --- | --- |
| [CLI](audits/cli-iaudit.md) | [December 29 recheck](audits/cli-iaudit-findings.md#december-29-recheck) covers both binaries. Start with F1. |
| [HTTP handlers](audits/handler-audit.md) | [Route review](audits/handler-audit-results.md#december-29-route-review) retains earlier fixes and tracks annual evidence under I4. |
| [Test effectiveness](audits/test-audit.md) | [Filing workflow and quarterly corpus](audits/test-audit-results.md) with case verdicts and follow-ups |
| [Ownership evidence](audits/ownership/README.md) | Dated coverage checks, valuation review and Duquesne SEC inquiry |
| [SQLite and sqlc](audits/database-audit.md) | [Store review](audits/database-follow-ups.md#december-29-store-review) tracks M05. The [repeat audit][repeat] accounts for all 27 [original findings][sql]. [D1][d1] and [D2][d2] remain deferred. |
| [Documentation](audits/documentation-audit-plan.md) | [Guidance, links and backlog](audits/documentation-audit-results.md) and [archive index](../zDocs/README.md) |

[handoff]: audits/repository-audit-results.md#agent-handoff
[sql]: audits/database-audit-results.md
[repeat]: audits/database-follow-ups.md#repeat-audit-on-2026-12-11
[d1]: ../TODO.md#d1-review-chart-consistency-postponed
[d2]: ../TODO.md#d2-review-catalog-consistency-postponed
