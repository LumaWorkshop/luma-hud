# `group.cost_overview` purpose

What the session has cost, on an account billed by use. Informs whether to
continue, switch to a cheaper model, or stop.

Why this segment group exists and what it must do. How it looks and
works is in [design.md](design.md).

## Requirements

| Id | Requirement | Test |
|---|---|---|
| SGR19 | Cost is never shown on a subscription: it is not the subscriber's bill, and usage answers what they ask. Stated by the maintainer on 2026-12-18 (proposal, P18), for the MVP. | A harness snapshot with usage windows shows no cost, whatever the cost field says. |

SGR18, in usage's segment group, places cost where usage would be.

## Problems it solves

All *(proposed)*, carried over from the first design.

- "What has this session cost so far?"
- "Is this session running away with my money?"

## Goals

- The harness's own figure, never an estimate of Luma HUD's (R14).
  *(proposed)*
- Read in a glance (R3).
- Color is sparing (R5): plain unless a person asks.

## Non-goals

All *(proposed)*.

- **Cost for subscribers.** Not their bill (SGR19).
- **Cost by model, or per task.** Needs telemetry or memory between
  updates.
- **A gateway's spend limit.** A different figure, for accounts behind a
  gateway with a budget; an idea for later (research).
