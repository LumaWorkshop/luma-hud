# `balanced` preset research

What was weighed for this preset alone: options and evidence, not the
design, which is in its [design](design.md) (ADR-0020).

## Agreed

| What | Agreed | Weighed |
|---|---|---|
| Its look | `Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K \| 5h 37% \| main* ⇣1⇡2`: the gauge and tokens of the auto-compact window, without the percent; the five-hour window; the branch, its change mark and behind and ahead. Stated by the maintainer on 2026-12-18 | The segments' defaults as they were, with the percent, `▓▓▓░░░░░ 42% 168K/400K` |
| The defaults | This preset is the starting point, so its choices are the defaults, and each lives in its segment group's design; the context percent's default became never to match this preset's look. Stated by the maintainer on 2026-12-19: "balanced is the default starting point, so we can just figure out what balanced is and that is the default default" | This preset alone overriding a segment's default, which would put a default in two places |
| Three presets, and this one's place | Minimal, balanced and detailed, agreed with the maintainer on 2026-12-18 (proposal, P14, P33); balanced is each segment's curated default, the best practice, and the starting point out of the box (ADR-0018) | No presets, leaving the agent to improvise, which would give everyone a different "quiet"; names such as recommended, normal, heads-up |

## Ideas for later

None yet.

## Open questions

None.

## Dead ends

None yet.
