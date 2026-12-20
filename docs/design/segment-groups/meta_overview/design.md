---
type: design
group: group.meta_overview
version: 1
status: provisional
implemented: v0.6.0
date: 2026-12-19
---

# `group.meta_overview`

Why it exists, and what it must do, is in [purpose.md](purpose.md).

## Standard look

```
view: reviewing
```

On the person's own view `reviewing`, saved. Turned on, on a line of its
own after everything else:

```
Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 37% | luma-hud main
view: reviewing
```

## Variants

**Unsaved changes**

```
view: reviewing*
```

Something changed since `reviewing` was loaded or saved, such as the cost
hidden: `meta.view_unsaved` shows `*`, attached, as Git's change mark is.
Saving or loading a view again takes it away.

**On a preset**

```
view: balanced
```

The balanced preset, followed: the name alone, the same as a person's
own view.

**A preset with unsaved changes**

```
view: balanced*
```

**A view loaded for this session only**

```
session: minimal
```

`minimal` loaded "for now", in this session's own file, while every other
session stays on its view: the label says `session:` in place of `view:`,
so it says so without a mark after the name, and takes three more columns,
not ten. With unsaved changes, `session: minimal*`.

**The view in effect no longer exists**

```
view: balanced
```

`view.active` names a view deleted since, such as from another session:
the balanced preset is drawn, so the line says `balanced`, what is in
effect, and `hud doctor` warns, naming the view.

**Nothing loaded yet**

```
view: balanced
```

`view.active` unset, its default `balanced`: the same as loading the
balanced preset.

**On two lines, as in the detailed preset**

```
Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 37% 7d 20%
luma-hud/ main
view: detailed*
```

With the item turned on there. It starts a new line after both, line 3,
however wide the terminal.

**Only when changed**

```

```

`meta.view.show = auto`, its condition `unsaved_changes` ticked: on a
saved view nothing shows, holding no line; once a change is made,
`view: reviewing*` appears on its own line.

**A long name**

```
view: reviewing-the-renderer-…
```

`reviewing-the-renderer-and-fitting`, 34 columns, cut to
`meta.view.max_length`, 24, keeping the start, where a person's name for
a view says most.

**Longest likely**

```
view: reviewing-the-renderer-…*
```

At the cap, with the mark: 31 columns.

## Explainer

- **Three segments:** the label `view:`, the name, and `*`. The label
  says what the name is, since a bare name such as `detailed` could be
  read as anything; the mark is its own segment, so it can be hidden or
  shown apart, as Git's change mark is.
- **`view:`** over `hud:`, which names the whole status line, and over
  `hud view:`, nine columns of label for a few of name.
- **A line of its own, after everything else** (`starts_new_line`): it
  never moves as the other lines grow and shrink, and what is about Luma
  HUD stays apart from what is about the work.
- **Off in every preset:** most people use one view; whoever switches
  turns it on.
- **Never colored:** an unsaved change is not a problem.
- **A view loaded for this session only says `session:`** in place of
  `view:`: the word that is right, for three more columns, not a mark after
  the name.
- **No mark for a preset:** the name is enough; `hud view list` marks
  presets.

## Logic

**Segments**

| Segment | Facet | Text | Default | Hides when it doesn't apply | When unknown |
|---|---|---|---|---|---|
| `meta.view_label` | Meta | "view:"; "session:" when the view in effect was loaded for this session only, `view.active` from the session's own file | Always, with `meta.view` | With `meta.view` | Never unknown |
| `meta.view` | Meta | "reviewing": the name of the view in effect, `view.active` from the session's settings | Never | Never: a view is always in effect, `balanced` at least | Never unknown: a name with no view falls back to balanced, which it shows |
| `meta.view_unsaved` | Meta | "*" | Always, with `meta.view` | No unsaved changes | Never unknown |

**Conditions**

| Segment | Condition | Name | Tag | Ticked by default | True when |
|---|---|---|---|---|---|
| `meta.view` | Unsaved changes | `unsaved_changes` | situational | Yes | A key a view holds differs from the view in effect, in `config.toml` or the session's own file |

**Style rules**

None: always plain.

**Join rules**

| Between | Joined by | When |
|---|---|---|
| `meta.view_label`, `meta.view` | A space | Always |
| `meta.view`, `meta.view_unsaved` | Nothing: `reviewing*` | Always |

**Placement**

| | |
|---|---|
| Priority | Last, after Git's |
| `starts_new_line` | On: it always begins a line of its own (research-lines.md, *Segment groups placed lower*) |
| `no_separator_after` | None: alone on its line |
| Backfill | Disabled: it keeps its own line |

A segment group takes no settings about what shows or how it looks; a
person controls those through its segments. Where it sits on the lines is
layout, which can be moved (P41): `group.meta_overview.starts_new_line =
false` puts it back in the line's order.

**Shrinking**

Only at the preferred line max, or when wider than the whole terminal
(R38, P29): `meta.view` is cut keeping its start, never more than
`meta.view.max_length`. Below 8 columns it is not cut further (R40).

**Settings read**

| Setting | Default |
|---|---|
| `meta.view.max_length` | 24 columns, as the project folder's |
| `view.active` | `balanced`: which view is in effect |

**Width**

| Variant | Columns |
|---|---|
| Standard look | 15 |
| Unsaved changes | 16 |
| On a preset | 14 |
| A preset with unsaved changes | 15 |
| A view loaded for this session only | 16 |
| The view in effect no longer exists | 14 |
| Nothing loaded yet | 14 |
| On two lines | 15 |
| Only when changed, saved | 0 |
| A long name | 30 |
| Longest likely | 31 |

## Open questions

None.
