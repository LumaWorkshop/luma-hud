# `group.context_overview` purpose

How full context is. Informs when to reset and start fresh, and when to
wrap up before compaction.

Why this segment group exists and what it must do. How it looks and
works is in [design.md](design.md).

## Problems it solves

All *(proposed)*.

- "Has this session grown past the point where the model works well? Is it
  time to reset and start fresh?"
- "Is compaction about to happen?"
- "How much context is gone before I have even started?"

## Goals

- Read in a glance: someone new says whether context is a concern within
  two seconds (R3).
- Color says how well the session is working: `warn` when the model is
  past its best, `critical` when compaction is close; plain otherwise.
- An unknown context used is shown as unknown, never as 0% and never as the
  last value read, and keeps its place (R6, R15).
- The harness's own figures, never an estimate (R14). *(proposed)*

## Non-goals

All *(proposed)*.

- **What is filling context.** Context composition is its own concern, and
  takes a lot of room.
- **Context remaining.** Context used, inverted; showing both invites
  misreading.
- **Predicting when compaction comes.** Needs memory between updates.
