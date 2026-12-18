---
type: decision
title: A slim view of one line, with full views on request
decided: 2026-12-17
stage: archived
archived: 2026-12-18
archived_reason: Slim and full views were replaced by segments shown never, always or when relevant, guided by a preferred line max, through the pivot proposal.
superseded_by: ADR-0017
reopen_trigger: A slim view cannot be made to fit in two lines, or a full view proves to be what people leave on.
---

# ADR-0003: A slim view of one line, with full views on request

**Archived 2026-12-18, superseded by
[ADR-0017](../ADR-0017-show-what-matters-in-the-lines-a-person-prefers.md).**
Kept as the record of what was decided and why.

## Summary

The HUD shows a slim view: one line, always preferred, two acceptable
but not ideal, never more. A person summons a full view to see more
about one concern, tabs between full views, and dismisses them to
return. Which view of each kind comes first is a setting that points at it.

*Reworded while a draft, with the maintainer's approval. It
first said the HUD is one line by default and rejected two lines outright.*

## Problem

The two most-starred status lines render two or more lines by default, and
add lines for tools, agents and todos. Every row the HUD takes is a row the
conversation does not have, on every update, all session. Yet one line
cannot hold everything a person sometimes wants to know about a session,
and some of it, such as what is using context or how far a branch is
behind, needs several lines to be useful at all.

## Decision

- **Views come in two kinds.** A view is a named set of segments and the
  lines they take. Each is a slim view or a full view. Luma HUD
  ships its views; a person chooses between them, never defines one.
- **A slim view is one line.** One line is always preferred; two is
  acceptable but not ideal, and never more (R1). It never wraps. When the
  terminal is narrow, it shortens; how is open
  ([research-segment.md](../../design/research-segment.md), *Shortening*).
- **Full views are summoned and dismissed** (R22). Each is several
  lines about one concern. A person tabs between them (R34).
- **View names are namespaced by kind**, `slim.core`,
  `full.git`, and are always written in full, so adding a view never
  makes a name ambiguous.
- **The default of each kind is a pointer**, like a symlink: `default` is
  a reserved name in each namespace, set in the settings:

  ```toml
  slim.default = "core"
  full.default  = "overview"
  ```

- **The MVP ships five views:**

  | Kind | Views | Default |
  |---|---|---|
  | Slim | `slim.core`, `slim.minimal` | `slim.core` |
  | Full | `full.overview`, `full.git`, `full.context`, tabbed in that order | `full.overview` |

How a full view is summoned, and whether it closes on its own (R35),
are not decided here.

## Why

- The vision's "maximum insight, minimum distraction" and its principle of
  progressive disclosure point at a small slim view with detail on
  demand.
- Every line of a slim view is paid for all session, which is why one
  is preferred. Allowing two keeps a rule from forcing a cramped line when
  a second would read better.
- The harness's documentation warns that multi-line output with escape
  codes is more prone to glitches, which counts against a slim view of
  two lines and is a reason to test full views early.
- No tool in the field offers a view a person opens and closes; the ones
  that support several lines make them permanent.
- A pointer for the default lets the shipped views change, and a person
  choose, without any view being special in code. A second slim view,
  `minimal`, proves that more than one works.

## Alternatives

- **One line, always**, as this record first said. Rejected: a hard rule
  made before the views are designed may force a worse line than two.
- **Two lines by default**, as claude-hud does. Rejected: the second line
  is paid for on every update and is mostly usage windows, which many
  accounts do not have.
- **Wrap when narrow**, as claude-powerline does. Rejected: line count
  becomes unpredictable.
- **One full view with everything.** Rejected: it grows without limit.
  Views by concern stay short and can be tabbed through.

## Follow-up

- Decide how a full view is summoned and dismissed, and whether it
  closes on its own, when full views are built.
- Decide what earns a slim view its second line
  ([research-lines.md](../../design/research-lines.md)).

## Revisit When

A slim view cannot be made to fit in two lines, or a full view
proves to be what people leave on.
