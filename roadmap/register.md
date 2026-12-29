# Register evidence to review

Follow [Register](../docs/register.md) for today's identity and snapshot
rules. Track [R1 and R2](../TODO.md#register-and-ownership) separately.

## Identity and dates

- Require maintainer approval before any CIK reassignment, including
  during replay. For succession, verify both entities and the effective
  date in a filing or official notice. Keep SYY open until reviewed.
- Evaluate entity identifiers (CIK and LEI), instrument identifiers (ISIN
  and the relevant FIGI level) and dated listings (MIC and ticker)
  separately. Keep crosswalk sources, validity intervals and unresolved
  matches. Assess GLEIF and OpenFIGI coverage before adopting a source.
- Test a rename with the same ISIN, ticker reuse with a different ISIN,
  and enrichment of an unchanged listing. For a separation such as
  Unilever and Magnum, distinguish distribution, admission and first
  trading dates. See [Calendar evidence](../docs/calendar.md).
- Record an official index effective date only with source evidence.
  Preserve retrieval and observation dates separately. A first snapshot
  establishes a baseline and cannot reconstruct earlier changes.

## Provider evaluation

For [RU1–RU4](../TODO.md#russell-constituents), compare dated IWB and SMMD
snapshots with official constituents. Preserve fund, region, as-of date
and revision. Check localized headers, encodings, numbers and non-equity
rows. Distinguish weight changes from additions and removals. Verify
share classes and overlap before publishing any reviewed set.

Before using another provider, check historical depth, identifier quality,
access terms, request limits, retention rights and reproducible offline
replay. Leave missing or ambiguous matches unresolved. No provider has
been selected for this expansion.
