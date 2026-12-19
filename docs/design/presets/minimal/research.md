# `minimal` preset research

What was weighed for this preset alone: options and evidence, not the
design, which is in its [design](design.md) (ADR-0020).

## Agreed

| What | Agreed | Weighed |
|---|---|---|
| What shows | The model, and the rest on warn and critical. Stated by the maintainer on 2026-12-18 for the five-hour window and context, changing the proposal's "critical conditions only" | Critical only, for every segment, which left context and usage silent until the last moment |
| Cost | From the warn amount, $3, with context and usage on warn too: one rule. Agreed with the maintainer on 2026-12-19 | Critical only, from $8, as the proposal first had it |
| `(detached)` | Left out: the branch and its mark only. Agreed with the maintainer on 2026-12-19 | Kept, so a tag is never taken for a branch of the same name |
| Effort | Shown, `Opus 4.5 (high)`, though it is never warn or critical. Stated by the maintainer on 2026-12-18 | The model alone, by the preset's rule |
| Git | The branch and its change mark, `main*`, and nothing else, though nothing in Git is warn or critical by itself. Stated by the maintainer on 2026-12-18 | Git off, by the preset's rule; the branch alone, without `*`; behind and ahead past their thresholds |
| Context's form | The percent alone, always, `30%`, without the gauge or tokens. Stated by the maintainer on 2026-12-18, with the mockup: first as tokens of the window, `340K/400K`, on warn and critical, then the percent on warn and critical, then the percent always, the same day | Tokens of the window, `340K/400K`; tokens alone, `340K`, which does not say how close it is; the gauge with tokens |

## Ideas for later

None yet.

## Open questions

See the design's.

## Dead ends

None yet.
