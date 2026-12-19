---
type: design
group: group.project_overview
version: 1
status: provisional
implemented: v0.4.2
date: 2026-12-19
---

# `group.project_overview`

Why it exists, and what it must do, is in [purpose.md](purpose.md).

## Standard look

```
luma-hud
```

Followed by `group.git_overview` with a space, not the separator, since
Git's segment group names this one in `no_separator_after` (P40):

```
luma-hud main* ⇣1⇡2
```

## Variants

**With a slash**

```
luma-hud/ main* ⇣1⇡2
```

`project.folder_name.trailing_slash` set to `true`: a slash after the
name says it is a folder, and the space before the branch keeps
`luma-hud/ main` from reading as one branch name. Off by default.

**In a worktree**

```
luma-hud-agent-a agent-a*
```

A session started in a worktree's folder shows that folder's name, so two
agents working in one repository read differently (SGR21).

**A long folder name**

```
…tor-the-renderer-a1b2c3
```

`luma-hud-worktree-refactor-the-renderer-a1b2c3`, 46 columns, cut to the
cap of 24 by keeping the end, which tells worktrees apart: the same rule
as a branch with no ticket key.

**Falling to the next line**

```
Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 37% 7d 20%
luma-hud main* ⇣1⇡2
```

In the detailed preset, which starts this segment group and Git's from
line 2 (`starts_from_line = 2`). They stay together, joined by a space,
while both fit on the line.

**No project folder**

```

```

The harness sent no folder: the segment group hides, holding no space
(R6).

**Longest likely**

```
…tor-the-renderer-a1b2c3
```

At the cap, 24 columns.

## Explainer

- **One segment, `project.folder_name`:** the folder's name, the last part
  of the path Claude Code started in.
- **Its own segment group, joined to Git's by a space,** so it reads as
  "luma-hud on main", yet is its own widget: off, or moved to another line,
  without Git (P41).
- **Before Git,** from the general to the specific.
- **Never colored:** it is never a problem.
- **On by default,** in balanced and detailed, off in minimal: the
  directory is visible nowhere else during a session, and several
  sessions at once are common with agents.

## Logic

**Segments**

| Segment | Facet | Text | Default | Hides when it doesn't apply | When unknown |
|---|---|---|---|---|---|
| `project.folder_name` | Project | "luma-hud": the last part of the folder the session started in, `workspace.project_dir` | Always; never in the minimal preset | No folder sent | Hides |

**Conditions**

None.

**Style rules**

None: always plain.

**Join rules**

None: one segment.

**Placement**

| | |
|---|---|
| Priority | After usage's or cost's segment group, before Git's |
| `no_separator_after` | `[]`: the separator before it. Git's segment group lists this one, so Git follows it with a space |
| Backfill | Enabled |

A segment group takes no settings about what shows or how it looks; a
person controls those through its segments. Where it sits on the lines is
layout, which can be moved (P41).

**Shrinking**

Only at the preferred line max, or when wider than the whole terminal
(R38, P29): `project.folder_name` is cut keeping the end, never more than
`project.folder_name.max_length`. Below 8 columns it is not cut further:
the segment group is printed whole for the terminal to deal with (R40).

**Settings read**

| Setting | Default |
|---|---|
| `project.folder_name.max_length` | 24 columns: shorter than the branch's 50, since the folder comes first on the line |
| `project.folder_name.trailing_slash` | `false`: no slash after the name; `true` gives `luma-hud/` |
| `project.folder_name.color_when` | None: never colored |

**Width**

| Variant | Columns |
|---|---|
| Standard look | 8 |
| With a slash | 9 |
| In a worktree | 16 |
| A long folder name | 24 |
| No project folder | 0 |
| Longest likely | 24 |

## Open questions

None.
