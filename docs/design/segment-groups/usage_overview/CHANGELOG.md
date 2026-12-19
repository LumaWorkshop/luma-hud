# `group.usage_overview` changelog

Each version of the segment group's design, newest first: what changed and
why, and the commit holding the version before. Dates are when the version
was written; a status change gets its own line.

## v1, corrected, 2026-12-18

- `usage.seven_day_label` shows with its percent, whatever the percent is
  set to, as the text below the table already said; the table said auto,
  so `usage.seven_day.show = "always"` drew `40%` with no `7d`. Found
  by testing `setup.md`'s examples.

- Two variants corrected to the design's own conditions, found when the
  variants became tests. *A burst* showed `5h 41%`, which cannot be plain
  early in a window; now `5h 12%`, 9 points over pace with 3% gone. *The
  seven-day window, off pace* showed `7d 64%` with half the week gone, 14
  points over and so `critical`; now `7d 55%`, `warn`. No change to the
  look or the logic.

## Provisional, 2026-12-18

- Moved to `provisional` by the maintainer: agreed enough to build and
  try in v0.4.

## v1, 2026-12-18

- First version: what v0.2 shows, the five-hour window and its stateless
  pace, as two segments, label and percent; with the seven-day window
  added, shown only when warn or critical.
