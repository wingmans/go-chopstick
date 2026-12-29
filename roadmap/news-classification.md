# Proposed News classification

See [News](../docs/news.md) for current candidate selection. A future
classifier could link a parent's 8-K announcement to a spin-off filing or
a 424B4 pricing disclosure to the original registration. Keep the evidence
for each link and leave ambiguous matches for review.

## Newsworthy filing design

Keep the current chronological discovery feed as operational evidence. Add a
separate, rebuildable news classification projection. Discovery must not be
filtered or acknowledged according to a changing product-news policy.

Classify using form type, 8-K item codes, document types, structured fields,
and explicit text evidence. Form type alone is insufficient. In particular,
the SEC has no dedicated profit-warning form.

### Initial event categories

#### Results and guidance

- `8-K` items 2.02, 7.01, and 8.01, especially with `EX-99` earnings or
  investor releases;
- `6-K` results, trading updates, and guidance for foreign private issuers;
- `10-Q`, `10-K`, `20-F`, and `40-F` as periodic result availability;
- `NT 10-Q`, `NT 10-K`, and their foreign equivalents as late-filing events.

Treat an earnings release and a profit warning as different events. Label a
profit or guidance warning only when the filing explicitly lowers, withdraws,
or negatively revises guidance. Do not infer a warning merely from weaker
reported numbers or negative words.

#### Distress and reporting integrity

Prioritize these `8-K` items:

- 1.03 bankruptcy or receivership;
- 2.04 acceleration or default;
- 3.01 delisting or listing-rule failure;
- 4.01 change in certifying accountant;
- 4.02 non-reliance on prior financial statements;
- 2.05 exit or disposal costs;
- 2.06 material impairments.

These normally outrank routine earnings and governance updates.

#### Mergers, acquisitions, and control

Track a deal as a lifecycle rather than unrelated filing headlines:

- `8-K` items 1.01, 2.01, and 5.01;
- `PREM14A` and `DEFM14A` merger proxy statements;
- `S-4` and `F-4` business-combination registrations;
- `425` business-combination communications;
- `SC TO-T`, `SC TO-I`, and amendments for tender offers;
- `SC 14D9` and amendments for the target's recommendation;
- `SCHEDULE 13D` and amendments when control intent is disclosed.

Group announcement, amendment, vote, tender, completion, termination, and
withdrawal under one deal identity when explicit evidence permits it. Never
join deals only because company names are similar.

#### Ownership and insiders

- `SCHEDULE 13D` and amendments are high-interest ownership or control events;
- `SCHEDULE 13G` and amendments are ownership-state events, usually lower
  urgency unless a threshold change is explicit;
- Forms `3`, `4`, and `5` are insider events;
- Form `144` is a proposed sale, not proof that a sale occurred;
- `13F-HR` is a periodic manager snapshot, not breaking transaction news.

Do not alert on every Form 4. Initial importance rules may use reporting-owner
role, transaction code, reported value, relation to holdings after the event,
and repeated transactions. Price data may help estimate value, but retain the
reported share and price evidence and show when market value is unavailable.

#### Capital and dilution

Consider `S-1`, `F-1`, `S-3`, `F-3`, prospectus filings, and relevant `8-K`
items 2.03, 3.02, and 3.03. Distinguish shelf registration from an actual
offering, debt creation, unregistered issuance, or changed security-holder
rights. Amendments alone should not repeatedly create new alerts.

#### Leadership and governance

Use `8-K` items 5.02, 5.03, 5.07, and 5.08. Prioritize chief executive, chief
financial officer, auditor, control, and contested-vote changes. Routine board
appointments and annual vote results remain visible but lower priority.

### Classification record

Store the classification separately from the filing record:

- stable event and issuer identity;
- category, importance, lifecycle state, and confidence;
- form, accession, filing and event dates, item codes, and exhibits;
- rule version and the exact evidence that triggered the classification;
- related or superseded filing identities;
- archive-store link for direct review.

Start with deterministic rules and an explicit `unclassified` state. Do not
make an opaque language-model score the source of truth. Later summarization
may describe retained evidence, but it must not invent category, severity, or
deal linkage.

Use the official SEC descriptions as the baseline for the classifier:

- [Form 8-K](https://www.sec.gov/forms/form8-k.pdf);
- [Form 6-K](https://www.sec.gov/about/forms/form6-k.pdf);
- [SEC guide to business-combination filings](https://www.sec.gov/search-filings/edgar-search-assistance/using-edgar-research-investments)
  .
