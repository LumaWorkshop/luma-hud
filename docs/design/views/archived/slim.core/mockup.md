---
type: mockup
view: slim.core
version: 5
status: deprecated
date: 2026-12-17
---

# `slim.core` v5

The default slim view: which model is working, how full context is, and how
much of the five-hour window is used, or, on an API-key account, what the
session has cost. Its goals and non-goals are in
[README.md](README.md).

This is phase 0's first candidate, candidate B of
[research-hud.md](../../../research-hud.md) before branch is added; branch and
the other candidates are listed under *Explainer*. Phase 2 decides what
`slim.core` finally holds.

## Standard look

```
Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 37% | main
```

## Variants

The variants for the first two segment groups are shown outside a Git
repository, where branch hides; inside one, each ends with the branch, as
in the standard look. The branch variants come after them.

**Session past its best, five-hour over pace**

```
Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 61%
```

Context is past 128K tokens, here 168K of a 400K auto-compact window,
past the point where an Opus model's measured quality has fallen by a
tenth, so the percent is `warn`: think about resetting. The five-hour window is over pace and on course to stay over,
61% used with 40% of the window gone, so its percent is `critical`.

**Sonnet, past its best sooner**

```
Sonnet 5.5 (high) ░░░░░░░░ 12% | 5h 37%
```

48K tokens of a 400K window. A Sonnet model's measured quality falls by a
tenth far sooner than an Opus model's, from 32K tokens, so the percent is
`warn` at only 12%, before the gauge fills its first cell. The threshold
is per model family; the gauge is not.

**On a 1M auto-compact window**

```
Opus 5.5 (high) ▓░░░░░░░ 15% | 5h 37%
```

150K tokens of a 1M window, set with `/autocompact`. Past 128K, so
`warn`, though the gauge is barely filled: most of a 1M window lies past
the point where quality holds. Red still comes near compaction, at 87%.

**Compaction close, five-hour a little over pace**

```
Opus 4.5 (high) ▓▓▓▓▓▓▓░ 93% | 5h 52%
```

Fewer than 40K tokens remain before compaction, so it is time to wrap up
and the percent is `critical`. The five-hour window is a little over pace, 52% used
with 46% of the window gone, past the tolerance but not the red margin, so
its percent is `warn`: you might still make it.

**API-key account**

```
Opus 4.5 (high) ▓▓▓░░░░░ 42% | $1.84
```

The account has no usage windows, so the five-hour segment hides and the
session cost takes its place: the harness's own figure, never an estimate.
Plain; cost has no thresholds in this version.

**API-key account, cost unknown**

```
Opus 4.5 (high) ▓▓▓░░░░░ 42%
```

No usage windows and no cost in the harness snapshot, so the whole segment
group hides, and its separator with it.

**Effort unknown**

```
Opus 4.5 ▓▓▓░░░░░ 42% | 5h 37%
```

The harness snapshot gives no effort, so the effort segment part hides,
parentheses included.

**Before the first response**

```
Opus 4.5 (high) ░░░░░░░░ --%
```

The harness has not yet reported context used: Claude Code sends none
until the session's first response, and none again after `/clear` or
`/compact`. Context is not empty then, since the system prompt and tools
already take some, so the segment shows it is unknown instead of hiding or
guessing: an empty gauge and `--%`, both dim. It keeps its place, so the
line does not jump when the value arrives. No style class, since there are
no tokens to compare. `--%` is the width of a two-digit percent. Claude
Code sends no usage windows before the first response either, and a $0.00
cost shows nothing, so the segment group after the separator is absent
until then; see *Open questions*.

**Nothing readable**

```
[Error] run: luma-hud doctor
```

The harness snapshot cannot be read at all, or every segment failed. The
line is never blank (R9): it names the command that explains what went
wrong. `[Error]` takes the `error` style class. The reason is written to the
log in the state directory, which `luma-hud doctor` reads. When only some
fields are unreadable, this does not appear: the segments that cannot be
built hide, and the rest renders as usual.

**Uncommitted changes**

```
Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 37% | main*
```

`*` when the working tree has uncommitted changes, as VS Code's status bar
and Git's own prompt script show it. One mark for any change, staged,
modified or untracked; a full Git view can break it down.

**A long branch, cut in the middle**, in an 80-column terminal

```
Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 37% | claude/fix-render…eadline-a1b2c3d4e5
```

`claude/fix-render-deadline-a1b2c3d4e5`, 37 columns, in 36 columns of room:
cut by keeping the start and the end, so the suffix that tells parallel
agents apart survives. Branch takes the room the terminal leaves, never
more than 50 columns.

**A long branch with a ticket key**, in an 80-column terminal

```
Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 37% | feature/LUMA-1234…o-narrow-terminals
```

`feature/LUMA-1234-make-the-gauge-adapt-to-narrow-terminals`, 58 columns.
The middle cut would split `LUMA-1234`, so the cut moves to just after the
key.

**The same branch, wider and narrower**

```
120 columns   Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 37% | feature/LUMA-1234-make-t…adapt-to-narrow-terminals
 60 columns   Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 37% | …LUMA-1234…inals
```

At 120 columns the room is 76, so the cap of 50 applies. At 60 it is 16,
and the key still survives, behind a leading `…`. Claude Code gives the
width in `COLUMNS` on every update; Luma HUD fits the line to `COLUMNS`
minus the four columns Claude Code asks for. If the line were left too
long, Claude Code would cut its end with `…`, which is the part of a
branch the middle cut keeps.

**Detached HEAD**

```
Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 37% | v0.1.5 (detached)
Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 37% | a1b2c3d (detached)
```

No branch is checked out: the tag that points here, or the short commit
when none does, then `(detached)`, so a tag is never taken for a branch of
the same name. `(detached)` is its own segment part and drops first when
the room is short; the name stays.

**Git too slow for the `*`**

```
Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 37% | main?
```

The branch name comes from a file and is never late. Whether the tree has
changes needs `git status`, which can take seconds in a huge repository;
when it misses the deadline, the mark is unknown. Showing nothing would
claim the tree is clean, so `?` says it was not checked.

**Longest likely**, in an 80-column terminal

```
Sonnet 4.5 (medium) ▓▓▓▓▓▓▓▓ 100% | 5h 100% | feature/LUMA-1234…w-terminals*
```

The longest model name and effort, both values at their widest, and a
long branch with `*`. Compaction is close and the five-hour window is used
up, so both percents are `critical`. Branch fits the 29 columns left: 76 in
all, the most an 80-column terminal allows.

## Explainer

Three things, each tied to a decision a person makes during a session:

- **Model and effort**: which model is doing the work, and how hard it is
  thinking. Informs whether to switch model or lower effort.
- **Context used**, as a gauge and a percentage. Informs when to reset and
  start fresh: models work less well past a point well before compaction.
  Also shows how much context is gone before the first task, a sign of a
  bloated setup. Compaction is the late, costly fallback. The gauge is read
  at a glance; the percent is there when the exact figure matters. See
  [context's research](../../../segment-groups/context_overview/research.md), *What context used is for*.
- **The five-hour window**: how much of the subscription's short window is
  used. Informs whether to slow down or hand work off.
- **Session cost**, on API-key accounts only, in the five-hour window's
  place: what this session has cost. Informs whether to continue. Never
  shown to subscribers, whose figure is not their bill.
- **Branch**, with `*` when there are uncommitted changes: where the work
  is going. Informs whether the agent is on the right branch before it
  commits, and whether there is work not yet saved. Last, so a long name
  is cut before anything else is pushed off the line. Inside a worktree
  the harness made, `worktree.branch` is native and needs no Git.

Model and context share a segment group, so they read as one phrase about
the session; the separator sets the five-hour window, or cost, apart, since
it is about spending, not the session's engine.

**Candidates, not yet added:**

| Candidate | Where it would go | Notes |
|---|---|---|
| Worktree with branch | In the branch segment | After the MVP. Until then branch shows the branch as it is, `worktree-<name>` included. Five options and the mark are weighed in [the Git segment group's research](../../../segment-groups/git_overview/research.md). |
| Seven-day window | After the five-hour window | Only worth showing when off pace. |
| Project | Before branch, capped at 16 columns | A live candidate in research-hud.md. |

## Logic

**View layout**

```toml
[layout]
groups = [ ["model", "context"], ["five_hour", "cost"], ["branch"] ]
```

At most one of `five_hour` and `cost` shows, so their segment group is
never both.

**Segments**

| Segment | Segment parts | Hides when |
|---|---|---|
| `model` | `name` "Opus 4.5"; `effort` "(high)" | Never; `model.effort` hides when `model.effort is unknown` |
| `context` | `gauge`, a gauge part with `Percent = context.used` and eight cells; `percent` "42%". When `context.used is unknown`: the gauge with `Percent = 0`, and `percent` "--%" | Never |
| `five_hour` | `label` "5h"; `percent` "37%" | `five_hour is absent` |
| `branch` | `name` "main", cut to the room left by the middle, never through the first Jira-style key; on a detached HEAD the tag pointing here, or the short commit; `detached` "(detached)" on a detached HEAD, dropped first when the room is short; `dirty` "*" when the tree has changes, "?" when `git status` missed the deadline | Outside a Git repository, or with fewer than 8 columns of room |
| `cost` | `amount` "$1.84", two decimals | `usage_windows are reported` (a subscription, even while its five-hour window resets), or `cost is unknown`, or `cost is 0` |

**Style rules**

| Segment part | Class | Emphasis | When |
|---|---|---|---|
| `context` | | dim | `context.used is unknown` |
| `context.percent` | `warn` | | `context.tokens >= context.thresholds.warn_tokens[model.family]` |
| `context.percent` | `critical` | | `context.compact_at - context.tokens < max(context.thresholds.wrap_up_tokens, context.thresholds.wrap_up_share × context.compact_window)` |
| `five_hour.percent` | `warn` | | `five_hour.used - five_hour.elapsed > five_hour.pace.tolerance(five_hour.elapsed)`: see research.md, *v0.1: stateless pace* |
| `five_hour.percent` | `critical` | | `five_hour.used - five_hour.elapsed > min(five_hour.pace.tolerance(five_hour.elapsed), 5) + five_hour.pace.critical_margin`, or `five_hour.used >= 100` |

Color reaches the value only by default: the percent, never the gauge or
the `5h` label. With `style.reach = "segment"` the whole segment takes the
color: the gauge with its percent, the label with its percent. Set it with
`luma-hud set style.reach segment`; `LUMA_HUD_STYLE_REACH`, which set it
before v0.3, is retired.

`warn` is amber, `rgb(245, 195, 68)`, the color Claude Code uses for its
own "auto mode on"; `critical` is the terminal's red, as is `error`,
which is kept for something gone wrong, such as `[Error]`.

**Settings read**

| Setting | Default |
|---|---|
| `context.thresholds.warn_tokens` | By model family, from the model id: `opus` 128,000; `sonnet` 32,000; any other family, `haiku` and `fable` included, the Opus number |
| `context.thresholds.wrap_up_tokens` | 40,000 |
| `context.thresholds.wrap_up_share` | 10% of the auto-compact window |
| `five_hour.pace.tolerance` | A U-shaped curve over elapsed: 15 points at the start, 3 from 20% to 50%, 10 at the reset |
| `five_hour.pace.critical_margin` | 5 points |
| `layout.separator.default` | `\|` |
| `style.reach` | `value`; `segment` colors the whole segment |
| `branch.cap` | 50 columns: the most branch takes, however wide the terminal |

Yellow for context means measured quality has fallen by a tenth for this
model family, in absolute tokens;
red means compaction is close. Five-hour colors are about pace, not level.
All numbers are proposals from [usage's research](../../../segment-groups/usage_overview/research.md) and [context's research](../../../segment-groups/context_overview/research.md), to tune with
phase 2's logs.

**Other rules**

- The gauge is drawn by the renderer: eight cells, shade on shade, with the
  glyphs and increment breaks of [research-gauge.md](../../../research-gauge.md).
- Percentages are whole numbers, as the harness reports them.
- **Context never hides.** An unknown context used is shown as unknown,
  dim with `--%`, never as 0% and never as the last value read: after
  `/clear` the last value is wrong exactly when it would be read. The
  glossary's *Unknown* allows either showing or hiding; context shows,
  because it is read all session and a segment that appears late moves the
  line.
- **Five-hour pace is stateless in this version, on purpose.** v0.1
  compares used against time elapsed, with no memory between updates.
  **Stateful pace is wanted later**, planned for v0.5: a small cache of
  recent samples, so yellow comes before red on a steady climb, a fast burn
  gives time to act, and a slow overrun turns red before it runs out. It
  needs a record on the new state (R12, ADR-0002) and a new version of this
  mockup. See [usage's research](../../../segment-groups/usage_overview/research.md), *v0.1: stateless pace*.

**Width**

| Line | Columns |
|---|---|
| Standard look, outside a repository | 37 |
| Session past its best, five-hour over pace | 37 |
| Compaction close, five-hour a little over pace | 37 |
| API-key account | 36 |
| API-key account, cost unknown | 28 |
| Effort unknown | 30 |
| Before the first response | 28 |
| Sonnet, past its best sooner | 39 |
| On a 1M auto-compact window | 37 |
| Standard look, in a repository | 44 |
| Uncommitted changes | 45 |
| A long branch, cut in the middle, at 80 | 76 |
| A long branch with a ticket key, at 80 | 76 |
| The same branch at 120 / 60 | 90 / 56 |
| Detached HEAD | 57, 58 |
| Git too slow for the `*` | 45 |
| Longest likely | 76 |
| Nothing readable | 28 |

## Open questions

1. Whether the warn and error classes color only the gauge, or the gauge
   and its percent together.
2. Whether effort takes a style class at `max`.
3. Whether the seven-day window joins when off pace.
4. How the line shortens in a narrow terminal; open in
   [research-segment.md](../../../research-segment.md).
5. How the five-hour window is labelled. Leaning `5h 37%`, a best guess;
   `5h: 37%` and `5h (37%)` remain. Weighed in [usage's research](../../../segment-groups/usage_overview/research.md).
6. Context thresholds: yellow where a model family's measured quality
   has fallen by a tenth, 128K tokens for Opus and 32K for Sonnet, from
   the only per-length data for the Claude 5 generation (Opus 5 and
   Sonnet 5, retrieval only); red when fewer than 40K tokens or 10% of the
   window remain before compaction. Haiku and Fable have no usable data
   and take the Opus number. Retest when Context Arena adds the 5.5
   models; see [context's research](../../../segment-groups/context_overview/research.md), *What context used is for*.
7. The five-hour pace formula: average pace, or position and direction
   with a small shared cache. See [usage's research](../../../segment-groups/usage_overview/research.md), *The
   five-hour window: pace*.
8. The five-hour window still jumps into place on the first response,
   since Claude Code sends no usage windows before it. Holding its place
   as `5h --%` would be honest only for subscribers; on an API-key
   account it would never fill. Knowing which account it is needs memory
   between updates (v0.5).
9. Branch's width: agreed 2026-12-17, the room left in the terminal, from
   `COLUMNS` minus four, up to 50. Without `COLUMNS`, 80 columns is
   assumed. Below 8 columns of room the branch hides rather than show a
   fragment. Agreed 2026-12-17.
10. Detached HEAD: the tag pointing here, else the short commit, then
    `(detached)`, which drops first when the room is short. Agreed
    2026-12-17, over the name alone, `(detached)` alone, and parentheses
    around the name, which would read as a second effort.
11. When `git status` misses the deadline: `main?`. Agreed 2026-12-17;
    showing the name with no mark would claim a clean tree, and hiding the
    segment would lose the name, which was read in time.
