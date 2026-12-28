# Other exchanges

**Deferred until the SEC and EDGAR workflow has proved reliable in
routine use.** No exchange, provider or start date has been chosen.
Leave implementation and preparatory changes to shared code until then.

## When to revisit

Review evidence from real filing cycles with the maintainer. Suggested
checks for that review follow.

- Daily index reconciliation accounts for filings missed by Atom.
  Outstanding gaps and failed downloads are visible and explainable.
- Interrupted work can resume. Replaying retained filings reproduces
  results without duplicates or unexpected downloads.
- Representative filings and amendments produce results that can be
  traced to the source. Recurring parser defects have regression tests.
- CLI and web reports agree on the same inputs and expose incomplete
  coverage. No known critical correctness issue remains unresolved.

Record the evidence and the decision to proceed here before starting
an exchange pilot.

## First pilot after review

Choose one exchange and a small sample of listings. Evaluate freely
available sources first. Treat exchange quotes and regulatory filings as
separate choices. Brazil's B3 and CVM were an earlier example only.

Check issuer and listing identity, local currency and quote units, trading
calendars, corporate actions and missing adjusted prices. Prove offline
replay from retained inputs and rerun the existing EDGAR checks before
considering wider coverage.
