# `group.usage_overview` purpose

How much of the subscription's usage windows is used, and whether it will
last to the reset. Informs whether to slow down, switch to a cheaper model,
or hand work off.

Why this segment group exists and what it must do. How it looks and
works is in [design.md](design.md).

## Requirements

Stated by the maintainer on 2026-12-17, as the goal of the five-hour
window's color (research, *The goal*). Each default can change in the
settings.

| Id | Requirement | Test |
|---|---|---|
| SGR15 | The five-hour window's color says whether you will make it to the reset, not how much you have used. Plain: you will make it. Amber: you might, but it is questionable. Red: you will not, unless you change something now. | A high percent on pace is plain; a low percent burning fast is amber or red. |
| SGR16 | Bursts do not color the line; only a trend does. | One large request, then usage under pace, stays plain. |
| SGR17 | Recovery shows: slowing down eases red to amber, then to plain. | A hot start that slows returns to amber, then plain, as in research, *v0.1: stateless pace*. |
| SGR18 | On an account without usage windows, this segment group hides and holds no space, and cost takes its place, in a segment group of its own. Stated by the maintainer on 2026-12-18. | On an API-key account, the composite shows `$1.84` where `5h 37%` would be, with no gap. |

## Problems it solves

All *(proposed)*, carried over from the first design.

- "Am I about to run out of my five-hour window?"
- "Is this week going to run out before it resets?"
- "When does it reset, and should I wait or switch to other work?"

## Goals

- Read in a glance (R3).
- The harness's own figures, never an estimate (R14). *(proposed)*
- Color is sparing (R5): amber and red only when pace says so.

## Non-goals

All *(proposed)*.

- **Cost.** On API-key accounts, which have no usage windows, cost is its
  own segment group.
- **Predicting the exact time usage runs out.** Needs memory between
  updates, planned for v0.8.
- **Usage across machines or accounts.** Only what the harness reports.
