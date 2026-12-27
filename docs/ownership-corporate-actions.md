# Corporate actions in 13F investor reports

The [investor page](ownership-scope.md#investor-reports) compares the
latest disclosed quarter with the immediately preceding quarter. A change
in shares measures the difference between two snapshots. It cannot tell
us which trades occurred or why the manager made them.

## Reading a split adjustment

Suppose a manager reports 100,000 shares in June and 800,000 in September.
The company splits its stock 10 for 1 in July.

| Quantity | Shares |
|---|---:|
| Prior, as filed | 100,000 |
| Prior, split-adjusted | 1,000,000 |
| Current, as filed | 800,000 |
| Change | −200,000 |

The position is **Reduced** by 20% on a comparable basis. Raw subtraction
would suggest an increase of 700,000 shares. The page shows the signed
share change, both filed quantities, the adjusted baseline, the symbol,
the ratio and the action date. The percentage here illustrates the math.

For a 1-for-5 reverse split, 100 prior shares become 20 comparable shares.
If the manager reports 20 shares, the movement is **Unchanged**. The split
annotation explains why the filed quantities differ.

## How the comparison works

1. Resolve the manager, notices and amendments using the existing 13F
   rules. Both quarters must have complete quantities. Otherwise changes
   are **Unavailable**.
2. Match positions by CUSIP, class, amount type and option type. A unique
   match can survive a change in class wording. Keep the prior label.
   Only share rows (`SH`) without a put or call qualify for adjustments.
3. Use processed Schedule 13D/G reports filed by the current quarter end
   to link CUSIPs to issuer CIKs. For an automatic adjustment the link
   must already exist at the prior quarter end. Require a single issuer,
   one known CUSIP for that issuer and one symbol in the market catalog.
   These checks are limited to locally available evidence.
4. Read the existing Yahoo split records from `market.db` by issuer CIK.
   Include action dates **after** the prior quarter end and **through**
   the current quarter end. Ignore dividends. No market price is needed.
5. Multiply the prior shares by each eligible split's numerator divided
   by its denominator. Use exact fractions and require a whole-share
   result that fits a signed 64-bit integer. Subtract this baseline from
   current shares to classify the movement as **Increased**, **Reduced**
   or **Unchanged**.

The web report applies adjustments in memory. Filed quantities, values,
weights and source documents stay intact. The company holder table and
terminal report retain their separate [split warning rules][holders].

## When to review a position

**Unresolved** means the page withholds the numeric change. Check the
source filings before interpreting any of these cases.

- The CUSIP is missing, malformed or linked to competing issuers. Share
  class labels conflict, or multiple class rows share a CUSIP.
- One identifier disappears while another appears with the same issuer
  CIK or six-character CUSIP prefix. Flag both rows and keep them
  separate. A matching name or ticker cannot prove continuity.
- A known split lacks a comparable prior holding or an unambiguous
  mapping. Duplicate split dates, invalid ratios, fractional results
  and overflow also require review.
- Register reports a merger closing or effective date, or a spin-off
  distribution, effective date or first trading date. Flag identifiable
  participants. No conversion or distribution ratio is inferred.
- A split effective date or first trading date in Register lacks a
  matching market split. A same-day calendar entry with no ratio or
  matching numeric terms adds no second multiplier. Conflicting dates,
  review status or unrecognized terms require review.

Cancelled and postponed events are ignored. Scheduled milestones can
trigger review, but never supply an adjustment on their own.

## Coverage limits

**As filed** indicates raw subtraction. An unmapped security, an
incomplete calendar or missing market history can leave a split
undetected. The page warns when a local source is unavailable. A missing
event does not confirm the absence of corporate actions.

**New** and **No longer reported** describe the presence of an identifier
in the disclosures. An unlinked change of identifier can still look like
two separate positions. No trades are inferred from either label.

[holders]: ownership-scope.md#institutional-holders
