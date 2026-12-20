# `detailed` preset changelog

Each version of the preset's design, newest first: what changed and why,
and the commit holding the version before. Dates are when the version was
written; a status change gets its own line.

## Provisional, 2026-12-19

- v3 moved to `provisional` by the maintainer.

## v3, 2026-12-19

- Its own line max, `layout.line_max = 2`: a preset could not carry one,
  so everyone preferring one line got the agent's check-in on every load,
  and the only way to quiet it was saving their own `detailed`, which
  stops its updates. Found by `scripts/skill-test` in v0.6; agreed with the
  maintainer the same day. The version before is commit `e07dcde`.

## Provisional, 2026-12-19

- Moved to `provisional` by the maintainer.

## v2, 2026-12-19

- The project, always, with a slash after it, `luma-hud/ main`, and the
  project and Git from line 2. The version
  before is in this file's history at v1.

## Provisional, 2026-12-19

- Moved to `provisional` by the maintainer.

## v1, 2026-12-19

- First version: `balanced`, with the seven-day window always.
