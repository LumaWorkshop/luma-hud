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
Opus 4.5 (xhigh)
Haiku 4.5
Haiku 4.5 (max)
```

With `model.effort` set to relevant and its default condition ticked,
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
`model.name` is never blank, so it says the model is unknown, as the
maintainer set on 2026-12-18; effort shows after it if known. Whether it
takes a style class is open (*Open questions*, 2). This replaces v0.3,
which hid the model. The composite's `[Error] run: luma-hud doctor` line
stays for a harness snapshot that cannot be read at all.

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

| Segment | Facet | Text | Default | Hides when it doesn't apply | When unknown |
|---|---|---|---|---|---|
| `model.name` | Model | The harness's display name, `Claude ` removed from its start: "Opus 4.5". When it has no digit, the version from the model name is added: `Opus` and `claude-opus-4-5` give "Opus 4.5" | Required | Never | Shows "Unknown Model", with no display name and no model id: the model is never blank |
| `model.effort` | Model | The effort as the harness gives it, in parentheses: "(high)" | Always | Never | Hides, parentheses included: nothing is wrong, and a guess would mislead |

**Conditions**

| Segment | Condition | Tag | Ticked by default | True when |
|---|---|---|---|---|
| `model.effort` | Expensive | situational | Yes | `effort >= models[model].effort_expensive_from`, in the order `low`, `medium`, `high`, `xhigh`, `max` |

One condition, so *relevant* has no checkboxes: it means expensive. What
expensive means differs by model, so it is in the model table, not the
condition.

**Style rules**

None. Model and effort are always plain; an expensive effort takes no style
class in this version (*Open questions*, 1).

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
| `models.<name>.effort_expensive_from` | From the model table, by the longest matching model name: `claude-opus` `xhigh`; `claude-sonnet` `xhigh`; `claude-haiku` `max`; any other model `xhigh`. Agreed with the maintainer on 2026-12-18. A person can override it as `[models.<name>]`, rarely |

**Width**

| Variant | Columns |
|---|---|
| Standard look | 15 |
| Effort unknown, or set to never | 8 |
| Effort set to relevant | 8, 16, 9, 15 |
| Version not in the display name | 8 |
| Model unknown | 13 |
| Longest likely | 19 |

## Open questions

1. **Effort's conditions and style.** *Expensive*, situational, its level
   per model in the model table, agreed with the maintainer on 2026-12-18.
   Still open: whether every model offers every level, such as `xhigh` or
   `max`, to check before the model table is filled. Also weighed: *at
   low*, for shallow work on a hard task; and a `warn` class when
   expensive. Neither added, since nothing says an effort is wrong for the
   task at hand.
2. **Whether `Unknown Model` takes a style class.** It shows, and is never
   blank, agreed with the maintainer on 2026-12-18. Not yet decided:
   whether it is `warn`, `critical` or plain; and whether a skill
   guideline tells the agent how to look into why, such as running
   `luma-hud doctor`, then `luma-hud debug`. Weighed: hiding it, v0.3's
   behavior, which breaks the promise that the model always shows; `?` or
   `--`, which keep a place but say little.
3. **Long display names.** Through a gateway or on another harness, the
   display name may be long or unfamiliar. Whether it then needs a shrink,
   such as falling back to the model name, is left until such a name is
   seen.
