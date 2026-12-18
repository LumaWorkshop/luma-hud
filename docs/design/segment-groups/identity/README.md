# `group.identity` segment group

Which model is doing the work, and how hard it is thinking. Informs whether
to switch model or change effort.

| | |
|---|---|
| Kind | Segment group (ADR-0018, ADR-0020) |
| Facets | Model |
| Mockup | [mockup.md](mockup.md), v1 |
| Status | `draft` |
| Implemented | In part: as the `model` segment of `slim.core` v5, in v0.2 |

Named by the maintainer on 2026-12-18. The folder is named for the
segment group without its `group.` prefix.

## Problems it solves

All *(proposed)*, carried over from `slim.core`.

- "Which model is doing this work?"
- "How hard is it thinking, and is that right for this task?"

## Goals

- The composite is never blank: the model's name is required (P5, R9).
- Someone new names the model in a glance (R3).
- The harness's own name for the model, never one Luma HUD invents (R14).
  *(proposed)*
- Effort can be turned off, leaving the model alone (P20).
- An unknown effort hides, parentheses included, rather than being guessed.
  *(proposed)*

## Non-goals

All *(proposed)*.

- **What the model costs.** Cost is its own facet.
- **The models subagents run on.** Not the session's model; a later facet,
  if any.
- **The context window's size.** Context's segment group says how full it
  is; the size is in the model table.

## Files

- [mockup.md](mockup.md): the standard look, every variant, the logic.
- [CHANGELOG.md](CHANGELOG.md): each version, what changed and why.
- [research.md](research.md): what was weighed for this segment group
  alone, and the catalog rows it considered.
