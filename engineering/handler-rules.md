# HTTP handler responsibilities

**Draft for [A4][task].** This page will document where HTTP decisions
end and shared application behavior begins.

## Current examples

The [audit criteria](audits/handler-audit.md#decision-rule) distinguish
request parsing and response formatting from decisions that affect data
or calculations. Two resolved cases illustrate the boundary.

- [O5][ownership] moved corporate action interpretation into Register.
  The result affects investor comparisons across interfaces.
- [R1][calendar] distinguishes a missing event from an unavailable
  calendar. The handler maps those outcomes to HTTP 404 and 503.

## Decision for review

Which decisions are specific to a page, and which must produce the same
result through the CLI or a worker? Use the linked tests to check the
boundary when drafting the guidance.

[task]: ../cleanup-plan.md#a4-extract-handler-guidance
[ownership]: audits/handler-audit-results.md#follow-up-on-december-28
[calendar]: audits/handler-audit-results.md#handler-fixes
