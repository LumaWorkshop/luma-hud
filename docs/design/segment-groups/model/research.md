# `group.model` research

What was tried, measured or weighed for this segment group alone: evidence
and options, not the design, which is in its [design](design.md)
(ADR-0020). Research that applies to every segment group belongs in the
`research-*.md` documents in `docs/design/` instead.
**Draft, awaiting the maintainer's review.**

## Catalog rows

The rows of the [catalog](../../agent-session-data-catalog.md) considered
for this segment group. Research flows both ways: when this research sets
or corrects a value, update the catalog row and cite this document; when
the catalog's value is newer, update this table and cite the catalog.

| Catalog row | Value | Segment | Why |
|---|---|---|---|
| Model and version | Core | `model.name` | The wrong model for the job wastes tokens and money, or gives work to redo |
| Reasoning effort | Core | `model.effort` | Max on a simple edit burns tokens and time; low on hard reasoning gives shallow work |
| Extended thinking enabled | Undetermined | None | Not rated yet; a candidate segment of this group |
| Fast mode enabled | Undetermined | None | Not rated yet; a candidate segment of this group |
| Model switches | Undetermined | None | Needs hooks; not rated yet |

## Agreed

With the maintainer, all on 2026-12-18.

| What | Agreed | Weighed |
|---|---|---|
| Effort under *auto* | Shows when *expensive*, a situational condition | *At max* alone; *at low*, for shallow work on a hard task; a `warn` class when expensive. None added, since nothing says an effort is wrong for the task at hand |
| What expensive means | Per model, in the model table: `effort_expensive_from`, a floor. `claude-opus` `xhigh`, `claude-sonnet` `xhigh`, `claude-haiku` `max`, any other model `xhigh`; a person may override it, rarely | A list of levels, which allows gaps that mean nothing. Names: `effort_expensive`, `model_effort_expensive`, which says model twice, `expensive_effort` |
| The model when unknown | Shows `Unknown Model`, never blank, with a capital M, since it takes a name's place. No color by default; `model.name.color_when = ["unknown"]` colors it, with the `unknown` class | Hiding it, v0.3's behavior, which breaks the promise that the model always shows; `?` or `--`, which keep a place but say little; `Unknown model`, in sentence case; `warn` or `critical` by default |
| Context's place | A segment group of its own, joined to this one by a space (P40) | One segment group for model and context; segment groups inside segment groups (P39) |

## Effort levels by model

Checked on 2026-12-18 against Claude Code's docs, for the design's first
open question, whether every model offers every effort level: it does
not.

| Model | Levels | Default in Claude Code |
|---|---|---|
| Fable 5.2, 5.1, 5 | low, medium, high, xhigh, max | Fable 5.2 `medium`; the others `high` |
| Opus 5.5, Sonnet 5.5, Haiku 5.5 | low, medium, high, xhigh, max | `medium` |
| Opus 5, Sonnet 5, Opus 4.8 | low, medium, high, xhigh, max | `high` |
| Opus 4.7 | low, medium, high, xhigh, max | `xhigh` |
| Opus 4.6, Sonnet 4.6 | low, medium, high, max: no `xhigh` | `high` |
| Any other, such as Haiku 4.5 | None: "Models not listed here do not support effort" | |

- **The order** is `low`, `medium`, `high`, `xhigh`, `max`, as the design
  has it.
- **In the status line's JSON,** `effort.level` holds one of the five, the
  level the session runs at, or the level Claude Code ran instead when the
  one set is not supported ("`xhigh` runs as `high` on Opus 4.6"). `effort`
  is absent when the model does not support effort.
- **What it means for the model table:** it holds. Opus and Sonnet are
  expensive from `xhigh`, so from `max` on a model without `xhigh`; Haiku
  from `max`. A model with no effort sends none, so `model.effort` hides,
  as the design says. With `medium` the default on the newest models,
  `(medium)` will be common on the line.
- **The API's defaults differ** from Claude Code's for some models, such as
  Sonnet 5.5, `high` on the API; Claude Code's apply, since it sets the
  session's level.

Sources: [model configuration](https://code.claude.com/docs/en/model-config),
*Adjust effort level*; [status line](https://code.claude.com/docs/en/statusline),
*Available data*; [effort](https://platform.claude.com/docs/en/build-with-claude/effort).

## Ideas for later

### The model's window

Raised by the maintainer on 2026-12-18: the model's window, such as 1M,
as a segment of this group, `model.window`, off by default; the
auto-compact window is context's (context's research, *Two windows*).
Not yet in the design. **A, chosen by the maintainer on 2026-12-18,**
after seeing both in a whole composite: less confusing, since it keeps the
two windows apart. First held even, to test; B breaks up the numbers, but
beside context it reads as part of it:

| Form | Look | Notes |
|---|---|---|
| A | `Opus 4.5 1M (high)` | Next to the name, like a model variant |
| B | `Opus 4.5 (high) 1M` | After effort, beside context: breaks up the numbers, and puts the two windows side by side; `1M ▓▓▓░░░░░ 42%` may read as 42% of 1M |
| C | `Opus 4.5 [1M] (high)` | Bracketed; a new mark |

## Names weighed

Named `group.identity` by the maintainer on 2026-12-18, then `group.model`
the same day. Also weighed: `group.session`, which could suggest the
session id; `group.engine`, `group.vitals`, `group.core`, which collides
with the catalog's *Core*; `group.essentials`, close to the presets;
`group.model_overview`, matching `git_overview`, but the model facet is
unlikely to get a second segment group.

## Open questions

None beyond the design's.

## Dead ends

- **Effort as part of the required model,** and the name `model_effort`:
  see the proposal, P20.
