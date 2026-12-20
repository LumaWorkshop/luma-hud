---
type: design
preset: minimal
version: 2
status: provisional
implemented: v0.6.0
date: 2026-12-18
---

# `minimal` preset

Why it exists, and what it must do, is in [purpose.md](purpose.md).

## At rest

```
Opus 4.5 (high) 30% | main
```

A session on Opus 4.5 at high effort, 120K of a 400K auto-compact window,
a subscription on pace, on `main` with a clean tree. Nothing is warn or
critical, so the model, its effort, context's percent and the branch show
alone, with `*` once the tree has changes. 26 columns. Late in the same
session, off pace, with compaction coming and changes made, it reads:

```
Opus 4.5 (high) 72% | 5h 52% | main*
```

## Definition

Always: the model, its effort, context's percent, the branch and its
change mark. Usage and cost are set to auto, with their warn and critical
conditions ticked; everything else is set to never.
Git's behind and ahead never show.

**Facets off:** none.

| Segment | Show | Conditions ticked | Color when | Segment group |
|---|---|---|---|---|
| `model.name` | Required | | `[]` | [group.model](../../segment-groups/model/design.md) |
| `model.effort` | Always | `expensive` | Never colored | |
| `context.gauge` | Never | | `[]` | [group.context_overview](../../segment-groups/context_overview/design.md) |
| `context.percent` | Always | `compaction_coming`, `compaction_close` | `["warn"]`: amber, then red | |
| `context.tokens` | Never | | `["warn"]` | |
| `context.window` | Always, with `context.tokens`, so never | | `[]` | |
| `usage.five_hour_label` | Always, with its percent | `off_pace`, `wont_make_it` | `[]` | [group.usage_overview](../../segment-groups/usage_overview/design.md) |
| `usage.five_hour` | Auto | `off_pace`, `wont_make_it` | `["warn"]` | |
| `usage.seven_day_label` | Always, with its percent | `off_pace`, `wont_make_it` | `[]` | |
| `usage.seven_day` | Auto | `off_pace`, `wont_make_it` | `["warn"]` | |
| `cost.session` | Auto | `over_warn`, `over_critical`: from $3 | `["warn"]` | [group.cost_overview](../../segment-groups/cost_overview/design.md) |
| `project.folder_name` | Never | | Never colored | [group.project_overview](../../segment-groups/project_overview/design.md) |
| `git.label` | Never | | `[]` | [group.git_overview](../../segment-groups/git_overview/design.md) |
| `git.branch` | Always | | `[]` | |
| `git.dirty` | Always, with the branch | | `[]` | |
| `git.detached` | Never | | `[]` | |
| `git.commits_behind_indicator` | Never | | `["warn"]` | |
| `git.commits_behind` | Never | | `[]` | |
| `git.commits_ahead_indicator` | Never | | `["warn"]` | |
| `git.commits_ahead` | Never | | `[]` | |

**Left as they are:** every other setting, such as the thresholds, the
separator and the preferred line max.

## Open questions

None.
