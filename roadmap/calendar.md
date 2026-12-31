# Calendar follow-ups

See the [pilot evidence](../engineering/audits/calendar-pilot.md), current
[Calendar](../docs/calendar.md) and the remaining
[C2 and C3 tasks](../TODO.md#ingestion-and-calendar).

- **C1**. [Parser corrections](../docs/calendar.md#parser-corrections)
  run during replay and sync. Bump `calendar.ParserVersion` when extraction
  rules change so earlier results are reconsidered.
- **C2**. Compare the 19 pilot issuers with their published schedules.
  Start with Bank of America and JPMorgan Chase, including revisions.
  Evaluate issuer calendars, press releases and official exchange or
  regulator notices. Retain source URL, retrieval time and raw response.
  Prefer deterministic Go extraction. Preserve the venue's local date,
  time and zone when known. Flag conflicting dates for review and keep
  announcements, scheduled dates and actual outcomes distinct.
- **C3**. Test automated acquisition only after reviewing coverage and
  repeatability. Evaluate 8-A12B, EFFECT and 25-NSE as evidence of separate
  listing milestones. A filing date alone cannot prove a trading date.
