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
| Effort under *relevant* | Shows when *expensive*, a situational condition | *At max* alone; *at low*, for shallow work on a hard task; a `warn` class when expensive. None added, since nothing says an effort is wrong for the task at hand |
| What expensive means | Per model, in the model table: `effort_expensive_from`, a floor. `claude-opus` `xhigh`, `claude-sonnet` `xhigh`, `claude-haiku` `max`, any other model `xhigh`; a person may override it, rarely | A list of levels, which allows gaps that mean nothing. Names: `effort_expensive`, `model_effort_expensive`, which says model twice, `expensive_effort` |
| The model when unknown | Shows `Unknown Model`, never blank, with a capital M, since it takes a name's place. No color by default; `model.name.color_when = ["unknown"]` colors it, with the `unknown` class | Hiding it, v0.3's behavior, which breaks the promise that the model always shows; `?` or `--`, which keep a place but say little; `Unknown model`, in sentence case; `warn` or `critical` by default |
| Context's place | A segment group of its own, joined to this one by a space (P40) | One segment group for model and context; segment groups inside segment groups (P39) |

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
