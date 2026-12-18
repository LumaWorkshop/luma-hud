# `group.model` purpose

Which model is doing the work, and how hard it is thinking. Informs whether
to switch model or change effort.

Why this segment group exists and what it must do. How it looks and
works is in [design.md](design.md).

## Requirements

Stated by the maintainer on 2026-12-18.

| Id | Requirement | Test |
|---|---|---|
| SGR5 | The model's name is never blank. With no display name and no model id, it shows `Unknown Model`. | A harness snapshot with neither shows `Unknown Model`, never an empty segment. |
| SGR6 | Set to relevant, effort shows only when it is expensive for the model in use, by the model table's `effort_expensive_from`. | On Opus, `high` hides and `xhigh` shows; on Haiku, `xhigh` hides and `max` shows. |

## Problems it solves

All *(proposed)*.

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
