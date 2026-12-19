---
type: design
group: group.model
version: 1
status: provisional
implemented: v0.4, unreleased
date: 2026-12-18
---

# `group.model`

Why it exists, and what it must do, is in [purpose.md](purpose.md).

## Standard look

```
Opus 4.5 (high)
```

`group.context_overview` follows it with a space, not the separator; its
design shows the join.

## Variants

**Effort unknown, or set to never**

```
Opus 4.5
```

The harness snapshot gives no effort, or the person has set `model.effort`
to never, or the minimal preset is applied, which ticks only critical
conditions and effort has none. `model.effort` hides whole, parentheses
included. The model name is required and stays.

**Effort set to auto**

```
Opus 4.5
Opus 4.5 (xhigh)
Haiku 4.5
Haiku 4.5 (max)
```

With `model.effort` set to auto and its default condition ticked,
effort shows only when it is expensive for the model in use: for Opus,
from `xhigh`, so hidden at `high` and shown at `xhigh`; for Haiku, from
`max`, so hidden at `xhigh` and shown at `max`. An expensive effort is
worth a glance because it is easy to leave on after the hard part of a
task is done.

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
Unknown Model
```

The harness snapshot has neither a display name nor a model id.
`model.name` is never blank, so it says the model is unknown; effort shows
after it if known. Plain by default, like any model name. This replaces
v0.3, which hid the model. With `model.name.color_when` set to `["unknown"]`, `Unknown Model` takes
the `unknown` class, amber in every scheme for now. The composite's `[Error] run: luma-hud doctor` line
stays for a harness snapshot that cannot be read at all.

**Longest likely**

```
Sonnet 4.5 (medium)
```

The longest family and version Claude Code names today with the longest
effort, 19 columns. Plain.

## Explainer

- **Two segments, not one,** so effort can be turned off and the required
  floor stays the model alone (P5, P20).
- **One segment group,** because effort means nothing without the model it
  belongs to: `(high)` alone, or on another line, would be unreadable.
- **First in the priority order,** so the composite always starts with the
  one thing it always shows.
- **Plain,** because neither value is a problem in itself; an expensive
  effort shows, when set to auto, but is not a warning.

## Logic

**Segments**

| Segment | Facet | Text | Default | Hides when it doesn't apply | When unknown |
|---|---|---|---|---|---|
| `model.name` | Model | The harness's display name, `Claude ` removed from its start: "Opus 4.5". When it has no digit, the version from the model name is added: `Opus` and `claude-opus-4-5` give "Opus 4.5" | Required | Never | Shows "Unknown Model", with no display name and no model id: the model is never blank |
| `model.effort` | Model | The effort as the harness gives it, in parentheses: "(high)" | Always | Never | Hides, parentheses included: nothing is wrong, and a guess would mislead |

**Conditions**

| Segment | Condition | Name | Tag | Ticked by default | True when |
|---|---|---|---|---|---|
| `model.effort` | Expensive | `expensive` | situational | Yes | `effort >= models[model].effort_expensive_from`, in the order `low`, `medium`, `high`, `xhigh`, `max` |

One condition, so *auto* has no checkboxes: it means expensive. What
expensive means differs by model, so it is in the model table, not the
condition.

**Style rules**

| Segment | Class | Emphasis | When |
|---|---|---|---|
| `model.name`, if its `color_when` lists `unknown` | `unknown` | | `model is unknown` |

Otherwise plain. An expensive effort takes no style class.

**Join rules**

| Between | Joined by | When |
|---|---|---|
| `model.name`, `model.effort` | A space | When both show |

**Placement**

| | |
|---|---|
| Priority | First, before context's segment group |
| `no_separator_after` | None: it is always first on the first line, with nothing before it |
| Backfill | Disabled: it is always first on the first line, so it never has a gap to fill |

**Shrinking**

Does not shrink: 19 columns at most for any model Claude Code names today,
which fits any terminal the harness draws a status line in.

**Settings read**

| Setting | Default |
|---|---|
| `models.<name>.effort_expensive_from` | From the model table, by the longest matching model name: `claude-opus` `xhigh`; `claude-sonnet` `xhigh`; `claude-haiku` `max`; any other model `xhigh`. A person can override it as `[models.<name>]`, rarely |
| `model.name.color_when` | `[]`; `["unknown"]` colors `Unknown Model` |

**Width**

| Variant | Columns |
|---|---|
| Standard look | 15 |
| Effort unknown, or set to never | 8 |
| Effort set to auto | 8, 16, 9, 15 |
| Version not in the display name | 8 |
| Model unknown | 13 |
| Longest likely | 19 |

## Open questions

1. **Answered 2026-12-18: not every model offers every effort level.**
   Opus 4.6 and Sonnet 4.6 have no `xhigh`, and older models, such as
   Haiku 4.5, have no effort at all; the model table holds as it is
   (research, *Effort levels by model*).
2. **Whether a skill guideline tells the agent how to look into `Unknown
   Model`,** such as running `luma-hud doctor`, then `luma-hud debug`.
   Lean: yes.
3. **Long display names.** Through a gateway or on another harness, the
   display name may be long or unfamiliar. Whether it then needs a shrink,
   such as falling back to the model name, is left until such a name is
   seen.
