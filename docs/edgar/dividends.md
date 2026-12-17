# Dividend Register

The dividend register is a company-level derived artifact. It combines local
Form 8-K, 10-Q, and 10-K results instead of creating a separate dividend file
for each accession.

```text
data/parsed/<10-digit CIK>/dividend-view.json
```

The workflow loads the issuer's prior view from `analysis.db` and replaces
the contribution for the processed accession. It writes the compatibility
JSON above and commits the dividend and filing views together.

## What is recorded

Form 8-K announcement text is the primary source for dividend events. The
extractor records the amount per share, declaration date, ex-dividend date,
record date, payable date, event status, confidence, accession, document, and
evidence text when the announcement uses supported wording.

Form 10-Q and 10-K XBRL facts are reconciliation observations. They record
common-stock dividends declared per share and common-stock cash dividends
paid. Aggregate cash-flow totals are not converted into individual payment
events because that would invent dates or amounts that the filing does not
identify.

The current scope is cash dividends for common stock. Missing dates remain
empty, and a missing 8-K does not mean that a dividend was not declared.

## Processing one company

After [setup](../index.md) and [index refresh](index.md), use `filings`
to acquire missing submissions and process them. Select `parse` instead
for a local replay.

```sh
./bin/chop filings --cik 789019 --from-year 2022 \
  --form-type 8-K --form-type 10-Q --form-type 10-K
./bin/chop parse --cik 789019 --from-year 2022 --reprocess \
  --form-type 8-K --form-type 10-Q --form-type 10-K
```

Use `chop parse --file golden/formtypes/sample_10-Q.txt` to process
a specific local submission. Open the filing in `chop-web` to inspect
available dividend evidence. [Calendar](../calendar.md) extracts dated
milestones independently. [Market](../market-inspection.md) stores Yahoo
observations for price history.
