---
type: design
preset: balanced
version: 2
status: provisional
implemented: v0.4.2, as the defaults; applied by name in v0.6.0
date: 2026-12-18
---

# `balanced` preset

Why it exists, and what it must do, is in [purpose.md](purpose.md).

## At rest

```
Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 37% | luma-hud main
```

A session on Opus 4.5 at high effort, 168K of a 400K auto-compact window,
a subscription on pace with the week calm, on `main` with a clean tree,
even with upstream, in a folder called `luma-hud`. 59 columns. With
changes, one commit behind and two ahead, it ends `luma-hud main* ⇣1⇡2`.

## Definition

Each segment's default, as its segment group's design gives it. This
preset is the starting point, so its choices are the defaults: a change
to one is made in its segment group's design (maintainer, 2026-12-19).

**Facets off:** none.

| Segment | Show | Conditions ticked | Color when | Segment group |
|---|---|---|---|---|
| `model.name` | Required | | `[]` | [group.model](../../segment-groups/model/design.md) |
| `model.effort` | Always | `expensive` | Never colored | |
| `context.gauge` | Always | `compaction_coming`, `compaction_close` | `[]` | [group.context_overview](../../segment-groups/context_overview/design.md) |
| `context.percent` | Never | `compaction_coming`, `compaction_close` | `["warn"]` | |
| `context.tokens` | Always | `compaction_coming`, `compaction_close` | `["warn"]`: amber, then red, since the percent is not shown | |
| `context.window` | Always, with `context.tokens` | `compaction_coming`, `compaction_close` | `[]` | |
| `usage.five_hour_label` | Always, with its percent | `off_pace`, `wont_make_it`, `around_reset` | `[]` | [group.usage_overview](../../segment-groups/usage_overview/design.md) |
| `usage.five_hour` | Always | `off_pace`, `wont_make_it`, `around_reset` | `["warn"]` | |
| `usage.seven_day_label` | Always, with its percent | `off_pace`, `wont_make_it` | `[]` | |
| `usage.seven_day` | Auto | `off_pace`, `wont_make_it` | `["warn"]` | |
| `cost.session` | Always | `over_warn`, `over_critical` | `["warn"]` | [group.cost_overview](../../segment-groups/cost_overview/design.md) |
| `project.folder_name` | Always, no slash | | Never colored | [group.project_overview](../../segment-groups/project_overview/design.md) |
| `git.label` | Never | | `[]` | [group.git_overview](../../segment-groups/git_overview/design.md) |
| `git.branch` | Always | | `[]` | |
| `git.dirty` | Always, with the branch | | `[]` | |
| `git.detached` | Always, with the branch | | `[]` | |
| `git.commits_behind_indicator` | Always, with its count | `over_threshold` | `["warn"]` | |
| `git.commits_behind` | Always | `over_threshold` | `[]` | |
| `git.commits_ahead_indicator` | Always, with its count | `over_threshold` | `["warn"]` | |
| `git.commits_ahead` | Always | `over_threshold` | `[]` | |

**Left as they are:** every other setting, such as the thresholds, the
separator and the preferred line max.

## Open questions

None.
