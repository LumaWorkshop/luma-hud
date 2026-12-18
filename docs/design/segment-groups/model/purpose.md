# `group.model` purpose

Which model is doing the work, and how hard it is thinking. Informs whether
to switch model or change effort.

Why this segment group exists and what it must do. How it looks and
works is in [mockup.md](mockup.md).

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
