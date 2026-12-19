# `minimal` preset purpose

For someone who wants to be left alone unless something needs acting on:
the model, context's percent and the branch, and the rest only when it is
warn or critical.

Why this preset exists and what it must do. What it sets is in
[design.md](design.md).

## Problems it solves

- "Leave me alone unless something is about to go wrong." (proposal,
  *Presets*)
- "I'm in a narrow pane; give me one short line." *(proposed)*

## Goals

- At rest, the model with its effort, and the branch with its change
  mark: stated by the maintainer on 2026-12-18.
- Usage and cost appear when they are warn or critical, and leave when
  they are calm again (R24).
- Context always, as its percent, `30%`, without the gauge or tokens,
  colored on warn and critical: stated by the maintainer on 2026-12-18.
- The fewest columns of the three presets (R1).

## Non-goals

- The gauge and tokens: each useful, none needed to know that
  something is wrong.
- Git's behind and ahead, and anything else that is never warn or
  critical, but the branch and its mark.
