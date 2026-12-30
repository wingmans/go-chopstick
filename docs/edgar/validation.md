# Filing validation

## Local reports

Use a named set installed under `data/sets/`. For the default pilot copy
[us-gaap.json](../../golden/us-gaap.json) into that directory if absent.
Run from the repository root after provisioning and processing the filings.

## Expected-Set Coverage

The separate `chop coverage` command compares selected master-index records
with local downloaded filings and materialized filing views in `analysis.db`:

```text
chop coverage --set us-gaap --form-type 10-K \
  --from-year 2022 --to-year 2025
```

It writes `data/validation/coverage-report.json` by default. The report keeps
these states separate:

- `missing`: a master record has no local filing;
- `downloaded`: the filing exists but has no usable parsed view;
- `parsed`: the normalized filing view exists in `analysis.db`;
- `parsed_error`: the parsed view exists but cannot be loaded;
- `source_error`: the local filing path cannot be inspected.

Each entry identifies the accession and selected company (`cik`). For a
joint filing stored under another filer, `filed_under_cik` identifies the
company whose parsed files supply the evidence. Coverage uses a unique
exact accession match when the selected CIK has no view.

For parsed views, the report also records which canonical taxonomy metrics are
present, missing, or supplemental-only. Raw files and verbose parser artifacts
are optional evidence; removing them does not make a materialized filing
unparsed. Missing quarterly index files and missing filings produce structured
acquisition requests. These requests are suggestions for a later index,
filings, or parse invocation; the coverage command never executes them.

The expected population is deliberately conservative: it is made from records
present in `master.tsv` after applying the set, CIK, form-type, and year
filters. A company need not file every form in every year. Repair gaps
in the indexes and stitch the master before treating absent records as
expected filings.

## Lint and source evidence

```sh
./bin/chop taxonomy lint --set us-gaap --form-type 10-K --format json
./bin/chop taxonomy coverage --set us-gaap --form-type 10-K --format json
```

[Lint](taxonomy-linter.md) checks projected rows and quality findings.
Taxonomy coverage inspects source facts before projection, including
extensions and dimensional facts. Neither command edits the registry.
Use `--out PATH` to save a report. Compare source concepts, context,
period, and unit before proposing an alias. Review mappings and any
fixture changes by hand. The external [tuner design][tuner] remains a
proposal. Annual-report HTML can support a review while XBRL supplies
the numeric evidence.

## Regression checks

- [Manual checks](../../scripts/manual-checks.sh) require `jq` and the
  parsed filings for [the reviewed baseline](../../golden/manual-checks.json).
- The [quarterly tests][corpus] check consolidated assets at the report
  date with small submissions. The [full regression check][full-corpus]
  verifies 24 original 10-Qs from a local cache on request.
- [EDGAR E2E](../../scripts/edgar-e2e.sh) requires `jq`. Its final coverage
  check rejects an empty selection and lists each accession without a
  usable view for the requested set, forms and years. See
  `validation/edgar-e2e.json` under the data root.
- E2E and [taxonomy validation](../../scripts/taxonomy-validation.sh)
  both require an existing `analysis.db` for processing. Initialize it
  with `chop setup --analysis` before the first run. Both scripts run
  `chop index refresh --from-year 2016` by default. Refresh stitches
  the master index automatically. Set `FROM_YEAR=2022` to start in 2022.
  The minimum year is 2016. Set `REFRESH_LATEST=1` to add `--latest`.
- Compare core gaps with the [reviewed exceptions][gaps] and
  [19-company baseline](../../engineering/audits/taxonomy-baseline.md).

Taxonomy validation reports `RED` for processing, coverage, taxonomy
or quality failures. `REVIEW` means operational checks passed with
unexplained hard core gaps. `GREEN` means the checks passed without
unexplained hard core gaps. A reviewed exception can still be present.

[corpus]: ../../internal/edgar/filing/normalize/view_golden_10q_2026_test.go
[full-corpus]: ../../engineering/development.md#quarterly-regression-checks
[gaps]: ../../golden/taxonomy-validation-exceptions.json
[tuner]: ../../roadmap/taxonomy-tuner.md
