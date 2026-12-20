# `slim.minimal`

The smaller slim view: which model is working and how full context is,
for narrow panes. The five-hour window joins only to warn.

| | |
|---|---|
| Kind | Slim view |
| Mockup | [mockup.md](mockup.md), v1 |
| Status | `deprecated`, 2026-12-18: still built by v0.3, replaced by the segment groups and presets in v0.4; to retire after. `accepted` 2026-12-17: v1, the version v0.3 implements |
| Implemented | No |

## Problems it solves

The first two are `slim.core`'s, kept in fewer columns. All *(proposed)*.

- "Which model is doing this work, and how hard is it thinking?"
- "Has this session grown past the point where the model works well? Is
  it time to reset and start fresh?"
- "Am I about to run out of my five-hour window?", asked only when the
  answer is worrying.
- "My pane is too narrow for the whole line, and the harness cuts what I
  want to keep."

## Goals

- Model and context used, always (ADR-0003); the five-hour window only
  when over pace, yellow or red. Agreed 2026-12-17.
- Proves more than one slim view works, so `slim.default` can point at
  either (ADR-0003).
- Read in a glance, as `slim.core` is (R3).
- Means what `slim.core` means: the same segments, thresholds and colors,
  so switching views never changes what a color says. *(proposed)*
- Fits a narrow pane: at most 43 columns, 33 without the five-hour
  window, with nothing to fit or cut. *(proposed)*
- Always prints something (R9).

## Non-goals

All *(proposed)*.

- **Spending on pace.** The five-hour window on pace, and cost, are
  `slim.core`'s.
- **Where the work is going.** Branch stays in `slim.core`.
- **Its own thresholds.** No threshold, style or setting of its own;
  anything that would differ from `slim.core` is a change to both. Only
  when the five-hour window shows differs.

## Files

- [mockup.md](mockup.md): the standard look, every variant, the
  logic.
- [CHANGELOG.md](CHANGELOG.md): each version, what changed and why.
- [research.md](research.md): what was tried or weighed for this view
  alone, and the catalog rows it considered.
