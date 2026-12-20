# `slim.core`

The default slim view: which model is working, how full context is, and how
much of the five-hour window is used, at a glance, all session.

| | |
|---|---|
| Kind | Slim view, the default (`slim.default`) |
| Mockup | [mockup.md](mockup.md), v5 |
| Status | `deprecated`, 2026-12-18: still built by v0.3, replaced by the segment groups in v0.4; to retire after. `accepted` 2026-12-17: v5, branch, the version v0.2 implements |
| Implemented | Yes: v5 in v0.2.0 |

## Problems it solves

All *(proposed)*: inferred from research-hud.md and the requirements,
awaiting the maintainer.

- "Which model is doing this work, and how hard is it thinking?"
- "Has this session grown past the point where the model works well? Is
  it time to reset and start fresh?"
- "How much context is gone before I have even started?"
- "Am I about to run out of my five-hour window?"
- On an API-key account: "What has this session cost so far?"

## Goals

All *(proposed)* unless they restate a requirement.

- Read in a glance: someone new names the model and whether context is a
  concern within two seconds (R3).
- One line, never wrapping. The slim view rule allows two; `slim.core`
  aims never to need it (R1). *(proposed)*
- Fits the terminal it's in: branch takes the room left (R2).
- Shows the harness's own figures, never its own estimates (R14, R33).
- Color only where a threshold is crossed; plain otherwise. *(proposed)*
- The five-hour window's color says whether you will make it to the reset,
  not how much you have used. Yellow: you might still make it, but it is
  questionable; it helps you stay on track. Red: you will not make it
  unless you change your behavior now. Bursts do not count. See
  [usage's research](../../../segment-groups/usage_overview/research.md), *The goal* under the five-hour window.
- Context used's color says how well the session is working: yellow when
  the model is past its best, red when compaction is close.
- Hides any value it cannot read, rather than guessing from an earlier
  update or showing a placeholder such as `5h --`. *(proposed)*
- Always prints something: the status line is never blank (R9).

## Non-goals

All *(proposed)*.

- **Everything about the session.** Detail belongs in full views; this
  view holds what earns a place all session.
- **Repeating what the harness shows**: vim mode, PR, permission mode
  (research-hud.md).
- **Color as decoration or identity.** Color means a threshold crossed;
  no segment has a color of its own.

Candidates not yet added are listed in the mockup's
explainer and in [research.md](research.md).

## Planned

Branch and `*`, planned for v0.2, shipped as v5 in v0.2.0.

- **Stateful five-hour pace**, in v0.5: v1 is stateless on purpose; the
  full goal needs memory between updates. See the mockup's *Other rules*
  and [usage's research](../../../segment-groups/usage_overview/research.md), *v0.1: stateless pace*.

## Files

- [mockup.md](mockup.md): the standard look, every variant, the
  logic.
- [CHANGELOG.md](CHANGELOG.md): each version, what changed and why.
- [research.md](research.md): what was tried or weighed for this view
  alone, and the catalog rows it considered.
