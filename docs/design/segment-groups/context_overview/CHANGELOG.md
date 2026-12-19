# `group.context_overview` changelog

Each version of the segment group's design, newest first: what changed and
why, and the commit holding the version before. Dates are when the version
was written; a status change gets its own line.

## v1, clarified, 2026-12-18

- How the auto-compact window is known, since Claude Code does not send it
  and rounds its share: taken as a likely size when the rounding allows, so
  `21K/420K` never shows for a 400K window. No change to the look.
- Two gauges corrected to the design's own rule, cells filled by rounding
  down, found when the variants became tests: 49% fills 3 of 8 cells, not
  4; 5% fills none, not 1. *Gauge alone* sets tokens to never as well as
  the percent, since tokens show by default.

## Provisional, 2026-12-18

- Moved to `provisional` by the maintainer: agreed enough to build and
  try in v0.4.

## v1, 2026-12-18

- First version: what v0.2 shows, with the same colors, now three
  segments, `context.gauge`, `context.percent` and `context.tokens` (P19),
  each with the conditions *past its best* and *compaction close*.
