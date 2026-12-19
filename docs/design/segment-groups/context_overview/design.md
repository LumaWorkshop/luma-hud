---
type: design
group: group.context_overview
version: 1
status: draft
implemented: in part, v0.2
date: 2026-12-18
---

# `group.context_overview`

Why it exists, and what it must do, is in [purpose.md](purpose.md).

## Standard look

```
▓▓▓░░░░░ 42% 168K/400K
```

After `group.model`, with a space, not the separator, since it is in
`no_separator_after` (P40):

```
Opus 4.5 (high) ▓▓▓░░░░░ 42% 168K/400K
```

The tokens and the auto-compact window show by default, so how big the
window is, where compaction happens, is always on the line.

## Variants

**Past its best**

```
▓▓▓░░░░░ 42% 168K/400K
```

168K tokens of a 400K auto-compact window, past 128K, where an Opus
model's measured quality has fallen by a tenth. The condition *past its
best* is true. Plain by default, since only critical is colored; with
`context.percent.color_when` set to `["warn"]`, the percent is `warn`: think about
resetting. The condition still shows the segment when it is set to
relevant.

**Sonnet, past its best sooner**

```
░░░░░░░░ 12% 48K/400K
```

48K tokens of a 400K window. A Sonnet model's quality falls by a tenth
from 32K tokens, so *past its best* is true at only 12%, before the gauge
fills its first cell: `warn` where warn is colored, plain by default. The
number is per model, in the model table; the gauge is not.

**On a 1M auto-compact window**

```
▓░░░░░░░ 15% 150K/1.0M
```

150K tokens of a 1M auto-compact window, set with `/autocompact`. Past 128K, so *past its best* is true, though
the gauge is barely filled: most of a 1M window lies past the point where
quality holds. `warn` where warn is colored, plain by default.

**Past a million**

```
▓▓▓▓░░░░ 49% 999K/2.0M
▓▓▓▓▓░░░ 65% 1.3M/2.0M
```

A 2M window, which no Claude model has yet but one will. Each number is
in thousands below a million and in millions from one, so tokens change
unit at a million: `999K`, then `1.0M` on the next update.

**Compaction close**

```
▓▓▓▓▓▓▓░ 93% 372K/400K
```

Fewer than 40K tokens remain before compaction, so *compaction close* is
true and the percent is `critical`: time to wrap up. `critical` wins over
`warn`, which is also true. Tokens stay plain while the percent is shown
(*Tokens alone*).

**Fewer numbers**

```
▓▓▓░░░░░ 42% 168K
▓▓▓░░░░░ 42%
```

`context.window` set to never, then `context.tokens` too: the window,
then the tokens, leave the line.

**Tokens alone**

```
▓▓▓▓▓▓▓░ 372K/400K
372K/400K
```

Compaction close, with the percent set to never, then the gauge too.
Tokens are `critical`, so the warning is never lost; only the tokens used,
`372K`, take the color, never the window, which does not move. While the
percent is shown, tokens stay plain: `context.tokens.color_unless_shown`
is `[context.percent]` by default, so two numbers never both shout. Each
of these can change in the settings.

**Gauge alone**

```
▓▓▓░░░░░
```

The percent set to never. The gauge stays plain, so `critical` no longer
shows, unless the person turns on color for the gauge.

**Color on the gauge**

```
▓▓▓▓▓▓▓░ 93% 372K/400K
▓▓▓▓▓▓▓░
```

`context.gauge.color_when` set to `["critical"]`. The gauge takes `critical` too,
with the percent or without it. Off by default: a colored gauge is more
color on the line all session.

**Before the first response**

```
░░░░░░░░ --%
```

Claude Code sends no context used until the session's first response,
and none again after `/clear` or `/compact`. Context is not empty then,
since the system prompt and tools already take some, so the segments show
it is unknown, dim: an empty gauge and `--%`. Tokens hide until they
arrive, with the window, which is derived from them: `--K` and `--K/--K`
say nothing. The line grows by ten columns at the first response. No
style class, unless `color_when` lists `unknown`.

**Set to relevant**

```
▓▓▓░░░░░ 42% 168K/400K
```

The three segments set to relevant, with their default conditions
ticked. Calm, the segment group hides whole, and whatever follows
`group.model` takes the separator, by its own join rule. Past its best,
as here, it shows. Nothing else changes.

**The minimal preset**

```
Opus 4.5
Opus 4.5 ▓▓▓▓▓▓▓░ 93% 372K/400K
```

The minimal preset ticks critical conditions only. Context shows only
when compaction is close; past its best is not enough.

**Gauge cells**

```
▓▓░░░ 42% 168K/400K
▓▓▓▓░░░░░░ 42% 168K/400K
```

The gauge at 5 cells and at 10, the range a person may choose
(`context.gauge.cells`, P10). Cells fill by rounding down, so 42% fills
2 of 5 and 4 of 10.

**Longest likely**

```
▓▓▓▓▓▓▓▓▓▓ 100% 1.0M/1.0M
```

Ten cells, a full 1M window: 25 columns. `critical`.

## Explainer

- **`context.gauge`** shows how full context is at a glance. Read without
  reading a number.
- **`context.percent`** gives the exact figure, and carries the color:
  `critical` when compaction is close, the one moment that needs acting on
  now. Past its best is left plain by default, so color stays rare and
  means something; it can be asked for. It also shows how much is gone
  before the first task, a sign of a bloated setup.
- **`context.tokens`** says the same in tokens: a percent means different
  things in different windows.
- **`context.window`**, the auto-compact window after the tokens, on by
  default: it is where compaction happens, which a 1M model makes easy to
  misjudge (research, *Two windows*). Its own segment, so it can be hidden,
  and so color can reach the tokens used without it.

They share a segment group because they are forms of one value, and read
wrongly apart. The colors are about the decision to reset, which
comes well before compaction; compaction is the late, costly fallback.
See [research.md](research.md).

## Logic

**Segments**

| Segment | Facet | Text | Default | Hides when it doesn't apply | When unknown |
|---|---|---|---|---|---|
| `context.gauge` | Context | A gauge, `Percent = context.used`, `Cells = context.gauge.cells` | Always | Never | Shows an empty gauge, dim: the line does not jump when the value arrives |
| `context.percent` | Context | "42%", a whole number | Always | Never | Shows "--%", dim, the width of a two-digit percent |
| `context.tokens` | Context | "168K": tokens used, as below | Always | Never | Hides: `--K` says nothing |
| `context.window` | Context | "400K": the auto-compact window, as below | Always | While `context.tokens` is not shown: a window alone reads as tokens | Hides: it is derived from tokens and percent |

Each number is in thousands below a million, `168K`, and in millions with
one decimal from a million, `1.0M`, both rounded down. So a 1M window
reads `168K/1.0M` for most of a session and `1.0M/1.0M` at its end.

While the context facet is on, at least one of the gauge, the percent and
tokens is not set to never; setting the last one to never is turning
context off (P19).

**Conditions**

The same two for each of its segments:

| Condition | Tag | Ticked by default | True when |
|---|---|---|---|
| Past its best | warn | Yes | `context.tokens >= context.thresholds.warn_tokens`, for the model in use |
| Compaction close | critical | Yes | `context.compact_at - context.tokens < max(context.thresholds.wrap_up_tokens, context.thresholds.wrap_up_share × context.compact_window)` |

**Style rules**

| Segment | Class | Emphasis | When |
|---|---|---|---|
| `context.gauge`, `context.percent`, `context.tokens`, `context.window` | | dim | `context.used is unknown` |
| Each of `context.gauge`, `context.percent`, `context.tokens`, `context.window` whose `color_when` lists `unknown` | `unknown` | | `context.used is unknown` |
| Each of `context.gauge`, `context.percent`, `context.tokens`, `context.window` whose `color_when` lists `warn` | `warn` | | Past its best |
| Each of `context.gauge`, `context.percent`, `context.tokens`, `context.window` whose `color_when` lists `warn` or `critical` | `critical` | | Compaction close |

A segment whose `color_unless_shown` lists a segment that is shown takes
no style class, whatever its `color_when`. Each segment's `color_when` is
its own list: `[]`, no color; `critical`, when compaction is close; `warn`,
when past its best, which brings `critical` with it, as a log level
includes the levels above it; `unknown`, while context used is unknown,
apart from the ladder, so listed only when wanted. Changing one, or
setting a segment to never, changes nothing for the others, except
through `color_unless_shown`.

**Join rules**

| Between | Joined by | When |
|---|---|---|
| `context.tokens`, `context.window` | `/`, no spaces: `168K/400K` | When both show |
| Any other two of its segments | A space | When both show |

**Placement**

| | |
|---|---|
| Priority | After `group.model`, before the usage and cost segment groups |
| `no_separator_after` | `[group.model]`: model and context read as one phrase about the session |
| Backfill | Disabled: it belongs right after the model, and never moves ahead of it |

**Shrinking**

Does not shrink: 25 columns at most.

**Settings read**

| Setting | Default |
|---|---|
| `context.thresholds.warn_tokens` | From the model table: `claude-opus` 128,000; `claude-sonnet` 32,000; any other model 128,000. Overridable as `[models.<name>]` |
| `context.thresholds.wrap_up_tokens` | 40,000 |
| `context.thresholds.wrap_up_share` | 10% of the auto-compact window |
| `context.gauge.cells` | 8, from 5 to 10 (P10) |
| `context.gauge.color_when` | `[]`; any of `unknown`, `warn`, `critical` |
| `context.percent.color_when` | `["critical"]` |
| `context.tokens.color_when` | `["critical"]` |
| `context.gauge.color_unless_shown` | `[]` |
| `context.percent.color_unless_shown` | `[]` |
| `context.tokens.color_unless_shown` | `[context.percent]`: plain while the percent is shown |
| `context.window.color_when` | `[]`: the window does not move, so it is never colored by default |
| `context.window.color_unless_shown` | `[]` |

The keys are v0.3's where they exist; how they translate to the new model
is phase 5's (v0.4).

**Width**

| Variant | Columns |
|---|---|
| Standard look | 22 |
| Past its best | 22 |
| Sonnet, past its best sooner | 21 |
| On a 1M auto-compact window | 22 |
| Past a million | 22, 22 |
| Compaction close | 22 |
| Fewer numbers | 17, 12 |
| Tokens alone | 18, 9 |
| Gauge alone | 8 |
| Color on the gauge | 22, 8 |
| Before the first response | 12 |
| Set to relevant | 0 calm, 22 |
| The minimal preset | 0, 22 |
| Gauge cells | 19, 24 |
| Longest likely | 25 |

## Open questions

1. **`color_unless_shown`'s scope, and the contract.** The name is agreed.
   Lean: it may list only segments of the same segment group; Luma HUD
   sets each default in this design, empty except tokens'; and ADR-0019
   is amended so the renderer tells a segment which segments of its
   segment group are shown, never their values.
2. **Whether past its best and compaction close are the right two
   conditions.** Lean: yes; others weighed are in
   [research.md](research.md).
3. **Whether `--%` stays before the first response.** Tokens hide then;
   the percent shows `--%`, which the maintainer finds acceptable but is
   not certain of. Options: keep it, as drawn; hide it too, leaving the
   empty gauge, `░░░░░░░░`; or hide the whole segment group until the
   first response, which moves the line most.
