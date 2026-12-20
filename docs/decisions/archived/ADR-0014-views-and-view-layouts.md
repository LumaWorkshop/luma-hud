---
type: decision
title: A view is data - a view layout of segment groups, remembered per session
decided: 2026-12-17
stage: archived
archived: 2026-12-18
archived_reason: Views became saved settings, and layout moved wholly to segment groups designed by Luma HUD, through the pivot proposal.
superseded_by: ADR-0018
reopen_trigger: A view needs nesting deeper than segment groups, a separator that changes line, or a person needs to define a view of their own.
---

# ADR-0014: A view is data: a view layout of segment groups, remembered per session

**Archived 2026-12-18, superseded by
[ADR-0018](../ADR-0018-views-are-saved-settings-and-segment-groups-lay-out-the-composite.md).**
Kept as the record of what was decided and why.

## Summary

A view is shipped as data, not code: its name and a view layout, which is
a list of segment groups. Segments in a group join with spaces; the
separator may fall between groups on the same line. A view or a segment
group can carry more, such as alignment for full views, but only as each
need arrives. Which view is showing is remembered per session.

Builds on ADR-0003, which records the two kinds of view, the five views the
MVP ships and the default pointers. Turned into a record from
[research-segment.md](../../design/research-segment.md),
[research-lines.md](../../design/research-lines.md) and
[research-cli.md](../../design/research-cli.md), agreed with the maintainer on
2026-12-17.

## Problem

The release plan names views as a seam v0.1 must build: if the renderer
draws one hard-coded line, `slim.minimal` and the full views mean
reshaping it. Views also need a way to say which segments sit together and
where the separator goes, which segments cannot say for themselves, since
a segment knows nothing of its neighbors (ADR-0013).

## Decision

**A view**

- **Is data shipped with Luma HUD**, never code and never written by a
  person (R19). The renderer draws whatever view it is given; `slim.core`
  is the first.
- **Is named in full, by kind**: `slim.core`, `full.git`. The names `next`,
  `prev` and `default` are reserved: `slim.default` and `full.default` are
  aliases, like symlinks, set in the settings.
- **Has a view layout.**

**A view layout**

- **Is a list of segment groups; a segment group is a list of segments.**
  Inside a segment group, segments join with a space. Between segment
  groups on the same line, the view layout may put the separator, or none.
- **The separator** is `layout.separator.default`, `|` unless set. A view
  or a segment may override it or use none. It is always a glyph between
  segments on one line, **never a line break**.
- **Only groups that are showing count.** No separator leads or trails,
  and a segment group whose segments all hide takes its separator with it.
- **Full views break lines and align by their view layout**, not by the
  separator.
- **A segment group, and an item in it, is a plain value or a table.** A
  bare name or list keeps simple views simple. A table carries more, such
  as a prefix, a suffix or alignment, but **its keys are added one at a
  time, each when a real view's design needs it**, and recorded then. None
  is defined by this record.
- **Three levels, no nesting**: view layout, segment group, item. Segment
  groups never hold segment groups.

```toml
# slim.core: an illustration, not a format
[layout]
groups = [ ["model", "context"], ["five_hour", "cost"] ]
```

**Per session**

- **The renderer remembers, per session**, the slim view in use and the
  full view last open, in the state directory (ADR-0008), removed when the
  session ends.
- **A full view opened without a name resumes** the one last open in the
  session, and `full.default` when none has been. `default` means what a
  session opens first, not every time.
- **Switching a view is for the session; a default is a setting.**

**Not decided here**

- The file format for view definitions, and where they live in the code.
- Any table key for segment groups or items.
- How a full view's lines are laid out: alignment, labels, gaps.
- How the line shortens when it does not fit.
- Which session a command typed in a shell acts on.

## Why

- **Views as data** make a second view, and the full views, additions:
  the renderer is built once for any view.
- **Segment groups** let a view say what belongs together, such as model
  and context, without any segment knowing its neighbors.
- **Keys only when needed** give full views room for alignment and labels
  later without inventing a layout language now; the maintainer asked to
  see views in action before deciding more.
- **Three levels and no nesting** keep the view layout from becoming a
  layout engine.
- **A separator that is never a line break** keeps one meaning: it
  separates segments on a line. Line breaks are the view layout's.
- **Per-session memory** makes opening a full view resume where you were,
  while a new session starts clean.

## Alternatives

- **Hard-coded views in the renderer.** Rejected: every new view reshapes
  it.
- **Segments ask for or against a separator.** Rejected: a segment's
  neighbor differs from view to view.
- **A per-item `after = "separator"` key.** Rejected: it says what ending a
  segment group already says, and the two could contradict.
- **A view's separator set to a line break, for full views.** Rejected:
  the separator is only ever between segments on one line.
- **`hud full` always opening `full.default`.** Rejected: you would
  re-navigate every time.

## Tradeoffs

**Cons**
- A view definition to keep in step with its accepted mockup; ADR-0011's
  tests per variant catch drift.
- Per-session state, small but real, for which view is showing.

## Revisit When

A view needs nesting deeper than segment groups, a separator that changes
line, or a person needs to define a view of their own.

## References

- ADR-0003, ADR-0008, ADR-0011, ADR-0013.
- [research-segment.md](../../design/research-segment.md),
  [research-lines.md](../../design/research-lines.md),
  [research-cli.md](../../design/research-cli.md),
  [views/README.md](../../design/views/archived/README.md).
- [glossary](../../glossary.md): *View*, *Slim view*, *Full view*, *Default
  view*, *View layout*, *Segment group*, *Separator*.
