# `group.context_overview` changelog

Each version of the segment group's design, newest first: what changed and
why, and the commit holding the version before. Dates are when the version
was written; a status change gets its own line.

## v2, 2026-12-19

- `context.percent` off by default: the gauge, then the tokens used and
  the auto-compact window, `▓▓▓░░░░░ 168K/400K`. The maintainer's look for
  the balanced preset, the starting point, whose choices are the
  defaults (2026-12-19). The tokens used carry the color; shown, the
  percent takes it from them. Answers the roadmap's *To revisit* on
  tokens or the percent by default. Variants: *With the percent* and *The
  percent alone* new; *Tokens alone* gone, now the standard look; *The
  minimal preset* gone, since whole composites are the presets'. The
  version before is in `97ac5c0`.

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
