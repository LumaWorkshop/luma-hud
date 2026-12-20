---
type: design
preset: detailed
version: 3
status: provisional
implemented: v0.6.0
date: 2026-12-19
---

# `detailed` preset

Why it exists, and what it must do, is in [purpose.md](purpose.md).

## At rest

```
Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 37% 7d 20%
luma-hud/ main
```

`balanced`'s session, with the week calm at 20% used, in a folder called
`luma-hud`. The project and Git start from line 2, however wide the
terminal: two lines, 50 and 14 columns.

## Definition

`balanced`, with the seven-day window and the project always, and the
project and Git on line 2 or lower. As segments that are useful but not
needed by most are designed, each joins here.

**Facets off:** none.

| Segment | Show | Conditions ticked | Color when | Segment group |
|---|---|---|---|---|
| `usage.seven_day` | Always | `off_pace`, `wont_make_it` | `["warn"]` | [group.usage_overview](../../segment-groups/usage_overview/design.md) |
| `project.folder_name` | Always, with `trailing_slash = true`: `luma-hud/` | | Never colored | [group.project_overview](../../segment-groups/project_overview/design.md) |
| Every other segment | As in [balanced](../balanced/design.md) | | | |

**Layout:** `group.project_overview` and `group.git_overview` each
`starts_from_line = 2` (research-lines.md, *Segment groups placed
lower*).

**Its own line max:** `layout.line_max = 2`. It is built for two lines,
so it says so: loading it never sets off the agent's check-in about a
preferred line max of 1, which still applies to every other view
(views/research.md, *Each view's line max*).

**Also sets** `project.folder_name.trailing_slash = true`, so the project
reads as a folder, `luma-hud/ main`. The maintainer's choice on
2026-12-19: on in detailed, off in balanced, where the project does not
show.

**Left as they are:** every other setting, such as the thresholds, the
separator and the preferred line max, which is global.

## Open questions

None.
