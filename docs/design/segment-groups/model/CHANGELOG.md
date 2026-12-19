# `group.model` changelog

Each version of the segment group's design, newest first: what changed and
why, and the commit holding the version before. Dates are when the version
was written; a status change gets its own line.

## v1, open question answered, 2026-12-18

- The first open question, whether every model offers every effort level,
  answered from Claude Code's docs: no, and the model table holds. No
  change to the look or the logic.

## Provisional, 2026-12-18

- Moved to `provisional` by the maintainer: agreed enough to build and
  try in v0.4.

## v1, 2026-12-18

- First version: what v0.2 shows, now two segments, `model.name` and
  `model.effort`, with effort's *expensive* condition added, its level per
  model in the model table.
