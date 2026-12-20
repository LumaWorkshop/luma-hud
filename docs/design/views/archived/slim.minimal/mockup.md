---
type: mockup
view: slim.minimal
version: 1
status: deprecated
date: 2026-12-17
---

# `slim.minimal` v1

The smaller slim view: which model is working and how full context is,
for narrow panes, such as several agents side by side. The five-hour
window joins only to warn. Its goals and non-goals are in
[README.md](README.md).

It is `slim.core`'s first segment group, drawn by the same rules, so the
two views never disagree about what a value means. Chosen with
`hud slim minimal` for a session, or `hud set slim.default slim.minimal`
([research-cli.md](../../../research-cli.md)).

## Standard look

```
Opus 4.5 (high) ▓▓▓░░░░░ 42%
```

## Variants

**Session past its best**

```
Opus 4.5 (high) ▓▓▓░░░░░ 42%
```

Context is past 128K tokens, here 168K of a 400K auto-compact window, past
the point where an Opus model's measured quality has fallen by a tenth, so
the percent is `warn`. The same rule as `slim.core`, by model family.

**Compaction close**

```
Opus 4.5 (high) ▓▓▓▓▓▓▓░ 93%
```

Fewer than 40K tokens remain before compaction, so the percent is
`critical`.

**Five-hour a little over pace**

```
Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 52%
```

52% used with 46% of the window gone: past the tolerance but not the red
margin, so the five-hour window joins the line, its percent `warn`. You
might still make it to the reset. Back within pace, it hides again.

**Five-hour over pace**

```
Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 61%
```

61% used with 40% of the window gone, so the percent is `critical`: you will
not make it to the reset unless you change something now.

**Effort unknown**

```
Opus 4.5 ▓▓▓░░░░░ 42%
```

The harness snapshot gives no effort, so the effort segment part hides,
parentheses included.

**Before the first response**

```
Opus 4.5 (high) ░░░░░░░░ --%
```

Context used is not yet reported, so the gauge is empty and the percent
`--%`, both dim. It keeps its place, as in `slim.core`.

**Nothing readable**

```
[Error] run: luma-hud doctor
```

The harness snapshot cannot be read at all. The line is never blank (R9).
`[Error]` takes the `error` style class.

**Longest likely**

```
Sonnet 4.5 (medium) ▓▓▓▓▓▓▓▓ 100% | 5h 100%
```

The longest model name and effort, both values at their widest.
Compaction is close and the five-hour window is used up, so both percents
are `critical`. 43 columns, the most this view takes; 33 without the
five-hour window.

## Explainer

Two things all the time, the two that `slim.core`'s README says someone
new must read in two seconds (R3):

- **Model and effort**: which model is doing the work, and how hard it is
  thinking. Informs whether to switch model or lower effort.
- **Context used**, as a gauge and a percentage. Informs when to reset and
  start fresh. See [context's research](../../../segment-groups/context_overview/research.md),
  *What context used is for*.

And one only when it needs acting on:

- **The five-hour window**, when it is over pace, yellow or red. Informs
  whether to slow down or hand work off, in time to do it gently. On pace,
  it is noise in a narrow pane, so it hides.

**Left out, and why:**

| Left out | Why |
|---|---|
| The five-hour window on pace | Nothing to act on. It joins when yellow or red. |
| Cost, on API-key accounts | It has no thresholds, so it never has a warning to give. |
| Branch | Needs room this view does not have, and Git. It is `slim.core`'s last segment for the same reason: cut first. |

**Why a second slim view at all:** `slim.core` with branch runs to 76
columns in an 80-column terminal. In a pane of 40 columns the harness cuts
its end, losing branch, then the five-hour window. `slim.minimal` is what
is left when those are cut, chosen on purpose rather than by the cut. It
also proves more than one slim view works (ADR-0003), which v0.3's
`slim.default` setting needs.

## Logic

**View layout**

```toml
[layout]
groups = [ ["model", "context"], ["five_hour"] ]
```

**Segments**

The same segments as `slim.core`; only when `five_hour` hides differs.
See [slim.core's logic](../slim.core/mockup.md#logic).

| Segment | Segment parts | Hides when |
|---|---|---|
| `model` | `name` "Opus 4.5"; `effort` "(high)" | Never; `model.effort` hides when `model.effort is unknown` |
| `context` | `gauge`, eight cells; `percent` "42%". When `context.used is unknown`: the gauge with `Percent = 0`, and `percent` "--%" | Never |
| `five_hour` | `label` "5h"; `percent` "52%" | `five_hour is absent`, or `five_hour.percent` takes no style class: on pace |

**Style rules**

`slim.core`'s rules, unchanged:

| Segment part | Class | Emphasis | When |
|---|---|---|---|
| `context` | | dim | `context.used is unknown` |
| `context.percent` | `warn` | | `context.tokens >= context.thresholds.warn_tokens[model.family]` |
| `context.percent` | `critical` | | `context.compact_at - context.tokens < max(context.thresholds.wrap_up_tokens, context.thresholds.wrap_up_share × context.compact_window)` |
| `five_hour.percent` | `warn` | | `five_hour.used - five_hour.elapsed > five_hour.pace.tolerance(five_hour.elapsed)` |
| `five_hour.percent` | `critical` | | `five_hour.used - five_hour.elapsed > min(five_hour.pace.tolerance(five_hour.elapsed), 5) + five_hour.pace.critical_margin`, or `five_hour.used >= 100` |

`style.reach` applies as in `slim.core`.

**Settings read**

| Setting | Default |
|---|---|
| `context.thresholds.warn_tokens` | As `slim.core` |
| `context.thresholds.wrap_up_tokens` | 40,000 |
| `context.thresholds.wrap_up_share` | 10% of the auto-compact window |
| `five_hour.pace.tolerance` | As `slim.core` |
| `five_hour.pace.critical_margin` | 5 points |
| `layout.separator.default` | `\|` |
| `style.reach` | `value` |

Settings are shared between views: a threshold set once applies to both
slim views, and moves when `five_hour` appears here.

**Other rules**

- Too long for the pane, the line is left to the harness, which cuts the
  end with `…` (R2). Nothing in this view is fitted.
- A segment that shows only when styled is new with this view. The
  renderer needs it as a rule a view can set on a segment, not code for
  `five_hour` alone.

**Width**

| Line | Columns |
|---|---|
| Standard look | 28 |
| Session past its best | 28 |
| Compaction close | 28 |
| Five-hour a little over pace | 37 |
| Five-hour over pace | 37 |
| Effort unknown | 21 |
| Before the first response | 28 |
| Nothing readable | 28 |
| Longest likely | 43 |

## Open questions

All agreed with the maintainer on 2026-12-17.

1. **The gauge.** Kept, over the percent alone (`Opus 4.5 (high) 42%`,
   19 columns). It is what is read at a glance, and 28 columns already
   fits a narrow pane.
2. **Effort.** Kept, over dropping it to save up to 9 columns; the
   catalog rates it Essential for a slim view.
3. **The five-hour window.** Shown when yellow or red, over always hidden
   and over red only. Yellow is the warning still acted on calmly; on
   pace, the line stays short. Stateless pace may flick across the yellow
   edge and move the line; on the roadmap's *To revisit*.
4. **The model name** stays as the harness gives it, `Opus 4.5`, over a
   shorter `Opus`: the version is what tells two models apart.
