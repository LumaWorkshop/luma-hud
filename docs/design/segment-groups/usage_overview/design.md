---
type: design
group: group.usage_overview
version: 1
status: provisional
implemented: v0.4
date: 2026-12-18
---

# `group.usage_overview`

Why it exists, and what it must do, is in [purpose.md](purpose.md).

## Standard look

```
5h 37%
```

## Variants

**On pace**

```
5h 37%
```

37% used with 40% of the window gone: under pace, so plain, whatever the
number.

**Off pace**

```
5h 52%
```

52% used with 46% of the window gone: over pace by more than the
tolerance, so *off pace* is true and the percent is `warn`, amber: you
might still make it, if you watch your pace. `5h` stays plain.

**Won't make it**

```
5h 61%
```

61% used with 40% gone: over pace by more than the tolerance plus the
critical step, so *won't make it* is true and the percent is `critical`,
red: change something now. Red also at 100% used.

**A burst**

```
5h 12%
```

One large request lifted usage to 12% with 3% of the window gone, 9 points
over pace, early in the window, where the tolerance is loose: plain
(SGR16). Past 10 points it would be *won't make it*, red, since the
critical step caps the tolerance at 5. The tolerance is a U-shaped
curve over the window: loose at the start, tight from about 20% to 50%,
loose near the end (research, *v0.1: stateless pace*).

**The seven-day window, off pace**

```
5h 37% 7d 55%
```

The seven-day window is set to auto: here off pace, 55% used
with 50% of the week gone, so it is `warn`. Calm, it hides, and the group
is the five-hour window alone. A space joins the two windows for the MVP;
a comma is an idea for later (research). The week's pace uses the same
U-shaped tolerance as the five-hour window, scaled to the week.

**The five-hour window resetting**

```

```

For a moment at a reset, Claude Code sends no five-hour window. The
segment hides, as v0.3 does: holding its place would be right on a
subscription and wrong on an API-key account, which Luma HUD cannot tell
apart without memory between updates. To revisit after the MVP.

**An API-key account**

```

```

No usage windows: they do not apply, so the segment group hides whole and
holds no space (R6, R46). Cost takes its place, in its own segment group.

**Before the first response**

```

```

Claude Code sends no usage windows until the first response. On an
API-key account they never come, and nothing yet tells the two accounts
apart, so no space is held (R46).

**Longest likely**

```
5h 100% 7d 100%
```

Both windows used up: 15 columns. Both percents `critical`.

## Explainer

- **Two segments for the five-hour window, label and percent,** so color
  reaches only the percent, the smallest thing that says it (principle 3).
- **The five-hour window always shows** on a subscription: it is the limit
  most often hit mid-task. **The seven-day window is set to auto,**
  since it matters only off pace
  (catalog). The seven-day window shows only when it is warn or
  critical. The reset time is for after the MVP (research, *Ideas for
  later*).
- **Color is about pace, not level:** whether you will make it to the
  reset (SGR15). A high number on pace is fine; a low one burning fast is
  not.
- **Order:** the five-hour window, then the seven-day window.

## Logic

**Segments**

| Segment | Facet | Text | Default | Hides when it doesn't apply | When unknown |
|---|---|---|---|---|---|
| `usage.five_hour_label` | Usage | "5h" | Always | No five-hour window: an API-key account | Hides, with the percent |
| `usage.five_hour` | Usage | "37%", a whole number | Always | The same | Hides: on an API-key account it never comes (R46) |
| `usage.seven_day_label` | Usage | "7d" | Always, with its percent | No seven-day window | Hides, with the percent |
| `usage.seven_day` | Usage | "64%" | Auto | The same | Hides |

The labels show and hide with their percents.

**Conditions**

| Segment | Condition | Name | Tag | Ticked by default | True when |
|---|---|---|---|---|---|
| `usage.five_hour` | Off pace | `off_pace` | warn | Yes | `used - elapsed > tolerance(elapsed)` |
| `usage.five_hour` | Won't make it | `wont_make_it` | critical | Yes | `used - elapsed > min(tolerance(elapsed), 5) + 5`, or `used >= 100` |
| `usage.five_hour` | Close to a reset | `before_reset` | situational | No | Fewer than `usage.five_hour.shown_before_reset` minutes before the reset |
| `usage.five_hour` | Just reset | `after_reset` | situational | No | Fewer than `usage.five_hour.shown_after_reset` minutes since the reset |
| `usage.five_hour` | Around a reset | `around_reset` | warn | Yes | Fewer than `usage.five_hour.warn_before_reset` minutes before the reset, or `warn_after_reset` after it; never, at their default of 0 |
| `usage.seven_day` | Off pace | `off_pace` | warn | Yes | As the five-hour window's, over the week |
| `usage.seven_day` | Won't make it | `wont_make_it` | critical | Yes | As the five-hour window's, over the week |

The *shown* settings only make the window show, when it is set to
auto; they never color it. The *warn* settings color it amber around
a reset, and are 0 by default, so nothing is colored for a reset unless a
person asks. The pace curve's numbers are fixed in code for the MVP, not settings: the
tolerance, a U-shaped curve over elapsed, 15 points at the start, 3 from
20% to 50%, 10 at the reset; and the critical step, 5 points beyond it.
v0.3's `five_hour.pace.critical_margin` goes. A knob to tune them comes
after the MVP (research, *Ideas for later*); so the code takes a nudge to
the curve, warn and critical apart, always 0 for now, and the knob is
then only a settings row. `used` and `elapsed` are
percents of the window: used as the harness
reports it, elapsed from the reset time and the clock. The labels take
their percents' conditions.

**Style rules**

| Segment | Class | Emphasis | When |
|---|---|---|---|
| `usage.five_hour`, `usage.seven_day`, whose `color_when` lists `warn` | `warn` | | Off pace, or around a reset |
| `usage.five_hour`, `usage.seven_day`, whose `color_when` lists `warn` or `critical` | `critical` | | Won't make it |

The labels take no color by default.

**Join rules**

| Between | Joined by | When |
|---|---|---|
| Any two of its segments | A space | When both show |

**Placement**

| | |
|---|---|
| Priority | After `group.context_overview`; in cost's place, since an account has usage windows or cost, never both |
| `no_separator_after` | `[]`: the separator before it |
| Backfill | Enabled: it reads alone, so moving up loses nothing |

A segment group takes no settings about what shows or how it looks; a
person controls those through its segments. Where it sits on the lines is
layout, which can be moved (P41).

**Shrinking**

Does not shrink: 15 columns at most.

**Settings read**

| Setting | Default |
|---|---|
| `usage.five_hour.color_when` | `["warn"]`: amber, then red |
| `usage.seven_day.color_when` | `["warn"]` |
| `usage.five_hour_label.color_when`, `usage.seven_day_label.color_when` | `[]` |
| `usage.five_hour.shown_before_reset` | 10, minutes |
| `usage.five_hour.shown_after_reset` | 10, minutes |
| `usage.five_hour.warn_before_reset` | 0, minutes: never |
| `usage.five_hour.warn_after_reset` | 0, minutes: never |

**Width**

| Variant | Columns |
|---|---|
| Standard look, on pace | 6 |
| Off pace, won't make it, a burst | 6 |
| The seven-day window, off pace | 13 |
| The five-hour window resetting, an API-key account, before the first response | 0 |
| Longest likely | 15 |

## Open questions

None.
