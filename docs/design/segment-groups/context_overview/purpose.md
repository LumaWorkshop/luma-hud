# `group.context_overview` purpose

How full context is. Informs when to reset and start fresh, and when to
wrap up before compaction.

Why this segment group exists and what it must do. How it looks and
works is in [design.md](design.md).

## Requirements

Stated by the maintainer on 2026-12-18. Each default here can change in the settings.

| Id | Requirement | Test |
|---|---|---|
| SGR9 | Context can show when the model degrades: when the session has grown past where the model works well. A segment of its own, after the MVP. | Once designed, the segment shows at the model's threshold. |
| SGR10 | Context shows when compaction is coming, early enough not to be caught off guard: time to wrap up before what is worth keeping is compacted away. The estimate takes into account whatever makes it most accurate: the model, the window, the rate tokens are being used, caching. | By default, the percent is `warn` with room left to finish the task at hand, and `critical` with room left to save the context to disk. |
| SGR11 | Context's color ladder is about compaction, and each step names what there is still room to do. Amber: room to finish the task at hand. Red: room to save the context to disk, so the next compaction or reset picks up where this left off. How much room each needs is a setting, tuned by measurement; the meaning of each step stays. | With the default margins, amber starts 100K before compaction and red 40K before, as the design's *Settings read* says; the numbers' basis is in research, *Compaction close: tokens or a share* and *Late in a session*. |
| SGR12 | The auto-compact window's size is on the line by default, since it is where compaction happens. | The default composite shows `168K/400K`, not `168K` alone. |
| SGR13 | Tokens and the window count toward the auto-compact window, the one the percent measures, never the model's whole window. | On a 1M model with the default 400K auto-compact window, tokens read `168K/400K`, not `168K/1.0M`. |
| SGR14 | Compaction's margins are counted in tokens before compaction, the same on every model and window. To revisit after the MVP, when measured. | With the default margins, amber starts 100K before compaction on a 200K, a 400K and a 1M window alike. |
| SGR1 | Each segment's color is a choice of its own. Changing one, or setting a segment to never, changes nothing for the others, except where a segment's `color_unless_shown` lists it. | With the percent set to never, the gauge's color is unchanged. |
| SGR2 | By default, only the percent and tokens are colored, and only as compaction approaches: amber when it is coming, red when it is close. | At 168K of 400K, the default composite has no color; at 290K the percent is `warn`; at 340K, `critical`. |
| SGR3 | The gauge is never colored unless the person asks for it. A colored gauge is distracting; few may want that. | By default, the gauge has no style class at any context used. |
| SGR4 | A person can choose, for each segment, when it is colored: a list of `unknown`, `warn` and `critical`, where `warn` brings `critical` with it; an empty list never colors it. | Each of the three choices, on each segment, renders as the design shows. |
| SGR7 | When the percent is shown, it carries context's color; tokens are colored only when the percent is not shown. The percent is shorter, so less of the line is colored. | At 340K of 400K with the percent and tokens shown, only the percent is `critical`; with the percent set to never, tokens are. |
| SGR8 | When tokens are colored, only the tokens used take the color, never the auto-compact window after them. | With the percent set to never, at 340K of 400K, `340K` is `critical` and `/400K` is plain. |

## Problems it solves

All *(proposed)*.

- "Has this session grown past the point where the model works well? Is it
  time to reset and start fresh?"
- "Is compaction about to happen?"
- "How much context is gone before I have even started?"

## Goals

- Read in a glance: someone new says whether context is a concern within
  two seconds (R3).
- Color says when to act, and stays rare enough to mean something.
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
