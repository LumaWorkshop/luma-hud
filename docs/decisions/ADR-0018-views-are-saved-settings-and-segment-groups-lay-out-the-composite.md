---
type: decision
title: Views are saved settings, and segment groups lay out the composite
decided: 2026-12-18
stage: draft
supersedes: ADR-0014
reopen_trigger: A segment group needs nesting, a separator that changes line, or a person needs to write a layout of their own; or saving views by hand proves a chore people would rather skip.
---

# ADR-0018: Views are saved settings, and segment groups lay out the composite

## Summary

A view is a saved set of settings, named by a person: which facets are off,
and each segment's choice and conditions. It changes only when saved;
loading it gives exactly what was saved. A new session starts from the
starting point, a view or a preset. Layout is not part of a view: segment
groups, designed by Luma HUD, lay out the composite, each owning the order of
its segments, what goes between them, and how it shrinks.

Supersedes ADR-0014, whose views were layouts in two kinds, slim and full.
Agreed with the maintainer on 2026-12-18, through
[mvp-pivot-proposal.md](../design/mvp-pivot-proposal.md).

## Problem

ADR-0014 made a view a layout of segment groups, shipped by Luma HUD in two
kinds, with a default per kind. With slim and full views replaced
(ADR-0017), a person needs a different thing from a view: a way to keep a
setup that suits a situation, such as reviewing or switching between
projects, and to return to it, without rebuilding it each time. And the
layout a view used to carry still has to live somewhere.

## Decision

**A view**

- **Is a saved set of settings:** which facets are off, and each segment's
  choice, never, always or auto, its ticked conditions, and its other
  settings, such as when it takes a color (`color_when`,
  `color_unless_shown`), so views can differ in what is colored and when.
  Which colors are used is the color scheme's, set rarely, and never in a
  view. The preferred line max, how many lines a person usually likes, is
  not part of a view: it is one setting for everywhere. A view may hold its
  own line max, `layout.line_max`, what that view is meant to take. It is
  optional: when a view sets it, it is used in place of the everywhere one
  while that view is active; when it doesn't, the everywhere one applies.
  Amended with the maintainer on 2026-12-19 (AR34). Nor are display choices for the
  whole composite, the color scheme, the separator and the gauge's cells,
  which are about a person's terminal and eyes, not the task; agreed with
  the maintainer on 2026-12-18.
- **Is named and saved by a person, and changes only when saved.** After
  loading a view, changes apply to the settings in use, not to the view;
  loading it again gives exactly what was saved. Saving is always asked for,
  never automatic.
- **Saving shows every view and names the one in use,** then asks: a new
  name, or over the current view.
- **Unsaved changes are lost by default,** such as on loading another view,
  and the agent says so when it happens, mentioning the setting that makes
  it ask first: save, discard or cancel. Asking every time would mostly
  annoy, and losing them is a problem only the first time, when the agent
  explains.
- **Loading a view applies everywhere,** unless the person asks for this
  session only, as any change does.
- **The view in use is recorded per session,** so saving knows which view it
  copies from, and listing views can mark it, and mark it modified and
  unsaved.

**The starting point**

- **What a new session starts with: any view or any preset.** Out of the
  box, the balanced preset. A person can make any view or preset the
  starting point.

**Presets beside views**

- **A preset is a view built into Luma HUD:** it can't be changed or
  deleted. A person's view with the same name takes its place: that name
  then loads their view, and `preset:<name>` always loads the preset. `hud view list` marks presets *(preset)*.
  When a person's view has the same name as a preset, the list shows only
  theirs; `hud view list --all` also lists that preset, as
  `preset:<name> (preset)`. The commands are `hud view list`, `load`,
  `save` and `delete`. Amended with the maintainer on 2026-12-19, for v0.6:
  a preset was first not a view, applied beside them.

**Segment groups lay out the composite**

- **Segment groups are data, designed by Luma HUD;** a person never writes
  one. The renderer draws whatever segment groups it is given.
- **A segment group holds segments in order,** and its segments always
  share a line. Segment groups never hold segment groups.
- **A segment group owns what goes between two of its segments:** a space,
  the separator, or nothing, and may make it depend on which neighbors
  show, such as a separator only when both do. Only segments that show
  count: nothing leads or trails, and a group whose segments all hide takes
  its separator with it.
- **A segment group says whether it may backfill,** moving up to fill a gap
  an earlier group left, and, for segments that support it, how it shrinks.
- **The separator is a glyph only,** `layout.separator.default`, `|` unless
  set; the spacing around it is the segment group's, almost always a space
  either side. It is never a line break.
- **Keys are added one at a time,** each when a real segment group's design
  needs it, and recorded then. None beyond those above is defined here.

## Why

- **A view as saved settings** is what a person wants from one: a known setup
  to return to. Saving by hand keeps it known; a view that saved itself
  would become whatever was last tried.
- **Two line maxes:** the everywhere one stays a single preference; a
  view's own lets a view meant for three lines be three lines, without
  asking each time, while the everywhere one still says what a person
  usually likes.
- **Layout in segment groups** keeps display Luma HUD's (principle 10) and
  lets every combination of settings draw without a layout designed per
  view.
- **Join rules in the segment group** say what belongs together, such as no
  space in `main*`, without any segment knowing its neighbors.
- **A glyph-only separator** lets a person choose the glyph, while spacing
  stays consistent everywhere.
- **Recording the view per session** lets sessions differ when asked, and
  makes saving and listing exact.

## Alternatives

- **Views as layouts, in two kinds,** ADR-0014. Superseded: see *Problem*.
- **Changes saving themselves into the view.** Rejected: a view would no
  longer be a setup to return to.
- **Views holding the preferred line max itself.** Rejected: a view sits
  under `config.toml`, so the everywhere value would always win; a key of
  its own, `layout.line_max`, was agreed instead on 2026-12-19.
- **Overwriting a view Luma HUD ships.** Decided on 2026-12-19: Luma HUD
  ships only presets; a person's view with a preset's name takes its place,
  and `preset:<name>` always loads the preset.
- **A separator that includes its spaces.** Rejected: spacing is layout, and
  a separator without spaces would jam segments together.
- **Wrapping or nesting segment groups.** Rejected: a group's segments share
  a line, and nesting begins a layout engine.

## Tradeoffs

**Cons**
- One more step for a person: asking to save.
- Unsaved changes can be lost before a person knows the default; the
  agent's notice, the first time, is what covers it.
- Per-session state, small but real, for the view in use.
- Segment groups to design and keep in step with their mockups.

## Revisit When

A segment group needs nesting, a separator that changes line, or a person
needs to write a layout of their own; or saving views by hand proves a chore
people would rather skip.

## References

- ADR-0008, where saved views and per-session state live; ADR-0011, ADR-0013,
  ADR-0017.
- [mvp-pivot-proposal.md](../design/mvp-pivot-proposal.md),
  [research-segment.md](../design/research-segment.md).
- Requirements R37 to R43.
