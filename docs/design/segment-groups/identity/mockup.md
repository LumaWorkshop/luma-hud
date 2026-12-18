---
type: mockup
group: group.identity
version: 1
status: draft
date: 2026-12-18
---

# `group.identity` v1

Which model is doing the work, and how hard it is thinking. Informs whether
to switch model or change effort. Its goals and non-goals are in
[README.md](README.md).

Named by the maintainer on 2026-12-18. Context has a segment group of its
own.

## Standard look

```
Opus 4.5 (high)
```

In a composite, with the balanced preset's other segment groups as
`slim.core` v5 shows them. Context is a segment group of its own, joined
to this one by a space, with no separator, as the maintainer set on
2026-12-18: model and context read as one phrase about the session.

```
Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 37% | main
```

## Variants

**Effort unknown, or set to never**

```
Opus 4.5
```

The harness snapshot gives no effort, or the person has set `model.effort`
to never, or the minimal preset is applied, which ticks only critical
conditions and effort has none. `model.effort` hides whole, parentheses
included. The model name is required and stays.

**Effort set to relevant**

```
Opus 4.5
Opus 4.5 (max)
```

With `model.effort` set to relevant and its default condition ticked,
effort shows only at `max`: the first line at `high`, the second at `max`.
Max is worth a glance because it is the costliest setting, easy to leave
on after the hard part of a task is done.

**Version not in the display name**

```
Opus 4.5
```

Claude Code's display name can be the family alone, such as `Opus`. The
version is then taken from the model id, `claude-opus-4-5`, so two Opus
models are never shown alike. A display name that already has a digit is
shown as given. Plain, like the standard look; listed because it is a test.

**Model unknown**

```
▓▓▓░░░░░ 42% | 5h 37% | main
```

The harness snapshot has neither a display name nor a model id. The
required segment returns empty text and hides, and the rest of the
composite renders as usual. If nothing else can be shown either, the
composite's `[Error] run: luma-hud doctor` line takes its place (R9).
This is v0.3's behavior; see *Open questions*, 2.

**Longest likely**

```
Sonnet 4.5 (medium)
```

The longest family and version Claude Code names today with the longest
effort, 19 columns. Plain.

## Explainer

- **`model.name`** says which model is doing the work. Informs whether a
  smaller model would do for a simple task, or a larger one is needed for a
  hard one. Required, so the composite is never blank (P5).
- **`model.effort`** says how hard the model is thinking. Informs whether to
  lower effort for simple edits, which burns tokens and time at max, or
  raise it for hard reasoning, which is shallow at low. Its own segment, on
  by default, so a person can turn it off and keep the floor at the model
  alone (P20).

Model and effort share a segment group because effort means nothing without the model
it belongs to: `(high)` alone on a line, or on another line, would be
unreadable. The group comes first, so the composite always starts with the
one thing it always shows.

Left out: extended thinking and fast mode, both native fields with no value
rated yet in the catalog; the models subagents run on, which are not the
session's. See [research.md](research.md).

## Logic

**Segments**

| Segment | Facet | Text | Default | Hides when |
|---|---|---|---|---|
| `model.name` | Model | The harness's display name, `Claude ` removed from its start: "Opus 4.5". When it has no digit, the version from the model name is added: `Opus` and `claude-opus-4-5` give "Opus 4.5" | Required | `model is unknown`: no display name and no model id |
| `model.effort` | Model | The effort as the harness gives it, in parentheses: "(high)" | Always | `effort is unknown` |

**Conditions**

| Segment | Condition | Tag | Ticked by default | True when |
|---|---|---|---|---|
| `model.effort` | At max | situational | Yes | `effort == "max"` |

One condition, so *relevant* has no checkboxes: it means at max.

**Style rules**

None. Model and effort are always plain; effort at max takes no style
class in this version (*Open questions*, 1).

**Join rules**

| Between | Joined by | When |
|---|---|---|
| `model.name`, `model.effort` | A space | When both show |

**Placement**

| | |
|---|---|
| Priority | First, before context's segment group |
| Joins the segment group before it by | Nothing: it is always first on the first line |
| Backfill | Disabled: it is always first on the first line, so it never has a gap to fill |

**Shrinking**

Does not shrink: 19 columns at most for any model Claude Code names today,
which fits any terminal the harness draws a status line in.

**Settings read**

None. The model table is read by context's segment group, not this one.

**Width**

| Variant | Columns |
|---|---|
| Standard look | 15 |
| Effort unknown, or set to never | 8 |
| Effort set to relevant | 8, 14 |
| Version not in the display name | 8 |
| Model unknown | 0 |
| Longest likely | 19 |

## Open questions

1. **Effort's conditions and style.** Lean: *at max*, situational, as P20
   suggested. Also weighed: *at low*, for shallow work on a hard task; and
   a `warn` class at max. Neither added, since nothing says max or low is
   wrong for the task at hand.
2. **The required segment when the model is unknown.** Hiding it breaks
   the promise that the model always shows; showing `?` or `--` keeps its
   place but says little. R9's test expects at least the model name when a
   field is missing, which is met whenever the model itself is readable.
   Lean: keep v0.3's behavior.
3. **Long display names.** Through a gateway or on another harness, the
   display name may be long or unfamiliar. Whether it then needs a shrink,
   such as falling back to the model name, is left until such a name is
   seen.
