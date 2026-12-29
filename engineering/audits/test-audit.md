# Test effectiveness audit

Start with a diff or one user workflow. Use the [testing rules][rules]
and the [review strategy][strategy]. Read the feature contract and any
past findings before reading the assertions.

## Review one risk at a time

1. **Value.** Name a plausible defect in one sentence. What wrong result
   would make this test fail? Check the expectation against an independent
   source such as a filing, a known calculation or a documented response.
   Flag tests that repeat the implementation or check only an assignment.
2. **Coupling.** Would renaming a helper or changing call order break the
   test while preserving the promised result? Prefer the exported API,
   command, HTTP response or persisted data. Test generated SQL and templ
   behavior through their callers. Skip tests of generated code itself,
   plain data containers, pass-through wrappers and unreachable branches.
3. **Dependencies.** Replace mock choreography with a real value, a
   temporary database or an HTTP fixture where simpler. An interaction
   matters when it is itself a promise, such as no downloads during
   offline replay. Check the replayed result too.
4. **Duplication and gaps.** Combine cases with identical setup and
   assertions into a small table. Look for a realistic failure that passes
   all the isolated tests. Exercise that path through the fewest components
   that can reproduce it. Reserve end-to-end tests for complete workflows.

## Examples in Chopstick

| Failure | Useful boundary |
| --- | --- |
| Two XBRL instances merge facts or lose document identity | Keep the focused [parser test][parser]. |
| A cached filing is downloaded again on the second run | Check both the processed result and upstream request count in the [filing workflow][workflow]. |
| The CLI and web disagree on a missing split calendar | Compare the warning in both outputs using the [temporary database fixture][parity]. |
| A filing is missing but unrelated old rows make the run look successful | Compare the expected and actual accessions for the selected run. See [T3][t3]. |

## Focused review prompt

> Review the tests in this diff for one named failure mode. Ignore style
> and coverage percentages. For each test, identify the defect it catches
> and the observable result. Flag tautologies, brittle setup and duplicate
> checks. Identify any gap that needs a workflow test. Give a verdict and
> cite the test that preserves useful behavior if recommending deletion.

| File and line | Test name | Verdict | Failure caught or missed | Reason and proposed change |
| --- | --- | --- | --- | --- |

- **Keep** when the test catches a distinct failure at a useful boundary.
- **Rewrite** when the failure matters but the assertion would miss it,
  or when equivalent behavior breaks the test. Specify the better check.
- **Delete** only when there is no meaningful behavior to protect or a
  named replacement already proves it. Preserve unique regression cases.

For a formal audit, save the verdicts in `test-audit-results.md` beside
this procedure. Use the [shared report format][report] for prioritized
actions and link them by ID to the verdicts. Report missing tests as
gaps. Propose changes during review and leave the suite intact.

When implementing an approved rewrite, demonstrate that the replacement
fails on a known bad case and passes on the correct result before removing
the original. Use isolated fixtures. Record any unverified claim.

[rules]: ../../AGENTS.md#tests
[strategy]: README.md#review-strategy
[report]: README.md#audit-reports
[parser]: ../../internal/edgar/parser/submission_reader_test.go#L383
[workflow]: ../../internal/edgar/filing/workflow/workflow_test.go#L32
[parity]: ../../internal/web/site/ownership_integration_test.go#L317
[t3]: ../../TODO.md#t3-strengthen-edgar-end-to-end-tests-verified
