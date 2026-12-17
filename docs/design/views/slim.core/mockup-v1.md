---
type: mockup
view: slim.core
version: 1
status: draft
date: 2026-12-17
supersedes: none
---

# `slim.core` v1

The default slim view: which model is working, how full context is, and how
much of the five-hour window is used, or, on an API-key account, what the
session has cost. Its goals and non-goals are in
[README.md](README.md).

This is phase 0's first candidate, candidate B of
[research-hud.md](../../research-hud.md) before branch is added; branch and
the other candidates are listed under *Explainer*. Phase 2 decides what
`slim.core` finally holds.

## Standard look

```
Opus 4.5 (high) ▓▓░░░ 42% | 5h 37%
```

## Variants

**Context filling up, five-hour nearly used**

```
Opus 4.5 (high) ▓▓▓▓░ 84% | 5h 91%
```

Context used is past its warn threshold, 70 by default, so the gauge is
`warn`. The five-hour window is past its error threshold, 90 by default, so
its percent is `error`. Everything else is plain.

**Context nearly full, five-hour filling up**

```
Opus 4.5 (high) ▓▓▓▓▓ 93% | 5h 78%
```

Context used is past its error threshold, 85 by default, so the gauge is
`error`. The five-hour window is past its warn threshold, 75 by default, so
its percent is `warn`.

**API-key account**

```
Opus 4.5 (high) ▓▓░░░ 42% | $1.84
```

The account has no usage windows, so the five-hour segment hides and the
session cost takes its place: the harness's own figure, never an estimate.
Plain; cost has no thresholds in this version.

**API-key account, cost unknown**

```
Opus 4.5 (high) ▓▓░░░ 42%
```

No usage windows and no cost in the harness snapshot, so the whole segment
group hides, and its separator with it.

**Effort unknown**

```
Opus 4.5 ▓▓░░░ 42% | 5h 37%
```

The harness snapshot gives no effort, so the effort segment part hides,
parentheses included.

**Longest likely**

```
Sonnet 4.5 (medium) ▓▓▓▓▓ 100% | 5h 100%
```

The longest model name and effort, with both values at their widest. Both
are past their error thresholds, so the gauge and the five-hour percent are
`error`. 40 columns, well inside 76.

## Explainer

Three things, each tied to a decision a person makes during a session:

- **Model and effort**: which model is doing the work, and how hard it is
  thinking. Informs whether to switch model or lower effort.
- **Context used**, as a gauge and a percentage. Informs when to reset and
  start fresh: models work less well past a point well before compaction.
  Also shows how much context is gone before the first task, a sign of a
  bloated setup. Compaction is the late, costly fallback. The gauge is read
  at a glance; the percent is there when the exact figure matters. See
  [research.md](research.md), *What context used is for*.
- **The five-hour window**: how much of the subscription's short window is
  used. Informs whether to slow down or hand work off.
- **Session cost**, on API-key accounts only, in the five-hour window's
  place: what this session has cost. Informs whether to continue. Never
  shown to subscribers, whose figure is not their bill.

Model and context share a segment group, so they read as one phrase about
the session; the separator sets the five-hour window, or cost, apart, since
it is about spending, not the session's engine.

**Candidates, not yet added:**

| Candidate | Where it would go | Notes |
|---|---|---|
| Branch | Last, so a long name is cut first instead of pushing the rest off the line | Wanted, and its shape is chosen: the name with `*` when dirty, cut at 30 columns by the middle, never through the first Jira-style key, the cap a setting. 30 is a starting default and may change. Arrives with Git in phase 3; inside a worktree the harness made, `worktree.branch` is native. See [research.md](research.md). |
| Worktree with branch | In the branch segment | After the MVP. Until then branch shows the branch as it is, `worktree-<name>` included. Five options and the mark are weighed in [research.md](research.md). |
| Seven-day window | After the five-hour window | Only worth showing when off pace. |
| Project | Before branch, capped at 16 columns | A live candidate in research-hud.md. |

## Logic

**View layout**

```toml
[layout]
groups = [ ["model", "context"], ["five_hour", "cost"] ]
```

At most one of `five_hour` and `cost` shows, so their segment group is
never both.

**Segments**

| Segment | Segment parts | Hides when |
|---|---|---|
| `model` | `name` "Opus 4.5"; `effort` "(high)" | Never; `model.effort` hides when `model.effort is unknown` |
| `context` | `gauge`, a gauge part with `Percent = context.used` and default cells; `percent` "42%" | `context.used is unknown` |
| `five_hour` | `label` "5h"; `percent` "37%" | `five_hour is absent` |
| `cost` | `amount` "$1.84", two decimals | `five_hour is present`, or `cost is unknown` |

**Style rules**

| Segment part | Class | Emphasis | When |
|---|---|---|---|
| `context.gauge` | `warn` | | `context.used >= context.thresholds.warn` |
| `context.gauge` | `error` | | `context.used >= context.thresholds.error` |
| `five_hour.percent` | `warn` | | `five_hour.used >= five_hour.thresholds.warn` |
| `five_hour.percent` | `error` | | `five_hour.used >= five_hour.thresholds.error` |

**Settings read**

| Setting | Default |
|---|---|
| `context.thresholds.warn` | 70 |
| `context.thresholds.error` | 85 |
| `five_hour.thresholds.warn` | 75 |
| `five_hour.thresholds.error` | 90 |
| `layout.separator.default` | `\|` |

The threshold defaults are placeholders from claude-hud until phase 2's
logs set them.

**Other rules**

- The gauge is drawn by the renderer: five cells by default, with the
  glyphs and increment breaks of [research-gauge.md](../../research-gauge.md).
- Percentages are whole numbers, as the harness reports them.

**Width**

| Line | Columns |
|---|---|
| Standard look | 34 |
| Context filling up, five-hour nearly used | 34 |
| Context nearly full, five-hour filling up | 34 |
| API-key account | 33 |
| API-key account, cost unknown | 25 |
| Effort unknown | 27 |
| Longest likely | 40 |

## Open questions

1. Whether the warn and error classes color only the gauge, or the gauge
   and its percent together.
2. Whether effort takes a style class at `max`.
3. Whether the seven-day window joins when off pace.
4. How the line shortens in a narrow terminal; open in
   [research-segment.md](../../research-segment.md).
5. The fallback line when the harness snapshot is unreadable; a phase 0
   agree-first item.
6. How the five-hour window is labelled. Leaning `5h 37%`, a best guess;
   `5h: 37%` and `5h (37%)` remain. Weighed in [research.md](research.md).
7. Where context used's warn and error thresholds belong, if quality drops
   well before compaction; the placeholders are compaction-oriented. See
   [research.md](research.md), *What context used is for*.
