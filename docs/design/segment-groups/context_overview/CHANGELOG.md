# `group.context_overview` changelog

Each version of the segment group's design, newest first: what changed and
why, and the commit holding the version before. Dates are when the version
was written; a status change gets its own line.

## v1, clarified, 2026-12-18

- How the auto-compact window is known, since Claude Code does not send it
  and rounds its share: taken as a likely size when the rounding allows, so
  `21K/420K` never shows for a 400K window. No change to the look.

## Provisional, 2026-12-18

- Moved to `provisional` by the maintainer: agreed enough to build and
  try in v0.4.

## v1, 2026-12-18

- First version: what v0.2 shows, with the same colors, now three
  segments, `context.gauge`, `context.percent` and `context.tokens` (P19),
  each with the conditions *past its best* and *compaction close*.
