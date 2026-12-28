# Documentation maintenance

**Draft for [A5][task].** This page will cover how to keep documentation
current and how to handle superseded material.

## Current references

- [Documentation placement](../AGENTS.md#documentation-placement) reserves
  `docs/` for functional specifications. The [ownership specification][spec]
  describes what users see. Its [audit evidence][evidence] records what a
  particular verification run found.
- The [operator guide](../docs/index.md) covers current behavior. The
  [PDF script](../scripts/docs-pdf.sh) lists the published chapters.
- The [engineering index](README.md) lists guidance and audits.
- The [roadmap](../roadmap/README.md) collects proposals for future work.
  The [backlog](../TODO.md) tracks actionable tasks.
- The [archive index](../zDocs/README.md) records where earlier notes
  went. The [consolidation plan][audit] describes the original review.
- [Markdown width](../AGENTS.md#markdown-width) covers prose and
  fixed-format exceptions.

## Decision for review

Which checks from the original consolidation should apply to routine
edits? Consider moving a guide that has incoming links, a PDF entry and
historical references.

[task]: ../cleanup-plan.md#a5-extract-documentation-guidance
[audit]: audits/documentation-audit-plan.md#verification-and-final-report
[spec]: ../docs/ownership-scope.md
[evidence]: audits/ownership/README.md
