# Documentation maintenance

**Draft for [A5][task].** Use the [placement rule][placement] and
[review procedure][review] to choose the owner of a change.

## Choose the document

- Describe accepted inputs, behavior, output, errors and limitations
  under `docs/`. Link the specification from the [operator guide][index].
- Keep development steps and engineering decisions in `engineering/`.
  Link the guide from the [engineering index][eng]. Mark a draft with
  its scope, open question and review owner until accepted.
- Keep proposals in the [roadmap][road] and actionable work in the
  [backlog][tasks]. Separate target behavior from what exists today.
- Keep dated findings and evidence with the relevant review under
  `engineering/audits/`. For example, the [ownership specification][spec]
  describes current reports. The [evidence][evidence] links the preserved
  review, inputs and measurements from a specific run.

## Change or move a chapter

1. Identify who uses it and which command, route, schema or fixture
   establishes the claim. Compare the documented prerequisites, outcome
   and failure paths with that source. Check live or destructive examples
   statically unless execution was requested.
2. Split mixed material by owner. Before retiring a note, compare it
   with its replacement. Transfer unique behavior, unresolved decisions
   and provenance. Record the original path, replacement and reason in
   the relevant review. For example, the former ownership plan remains
   accessible through the [ownership audit][evidence].
3. If the status of a claim is unclear, preserve it with its source,
   mark the uncertainty and identify the decision needed. Keep it out
   of current instructions until verified.
4. Search for incoming links, reference definitions, scripts and build
   inputs. Resolve outgoing links relative to the new location. Check
   heading fragments and that line anchors still identify the intended
   evidence. Preserve dated claims when updating historical links.
5. Check both indexes and the [PDF chapter list][pdf]. Include each
   functional chapter once. Verify the order and paths, including new
   files. Run `bash -n scripts/docs-pdf.sh` for script changes. Syntax
   checking does not verify the rendered PDF.
6. Check [Markdown width][width] and run `git diff --check`. Record
   the verification limits with the change.

[task]: ../cleanup-plan.md#a5-extract-documentation-guidance
[placement]: ../AGENTS.md#documentation-placement
[review]: audits/documentation-audit-plan.md#current-review-procedure
[width]: ../AGENTS.md#markdown-width
[index]: ../docs/index.md
[eng]: README.md
[road]: ../roadmap/README.md
[tasks]: ../TODO.md
[spec]: ../docs/ownership-scope.md
[evidence]: audits/ownership/README.md
[pdf]: ../scripts/docs-pdf.sh#L73
