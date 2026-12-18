# `slim.minimal` changelog

Each version of the view's mockup, newest first: what changed and why.
Dates are when the version was written; a status change gets its own line.

## v1, 2026-12-17, for v0.3

- 2026-12-18, a wording change, no new version: thresholds that say
  act now take the style class `critical`, not `error`, and
  `five_hour.pace.red_margin` is `five_hour.pace.critical_margin`. What is
  shown is unchanged.
- Accepted by the maintainer: the version v0.3 implements.
- Proposed: the five-hour window joins when yellow or red, and hides on
  pace. Gauge, effort and the full model name kept. All four open
  questions agreed with the maintainer.
- First version, draft: `slim.core`'s first segment group alone, model
  and effort with the context gauge, as ADR-0003 describes. Four choices
  left open for the maintainer: the gauge, effort, the five-hour window
  when red, and a shorter model name.
