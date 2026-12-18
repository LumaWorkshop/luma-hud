# `slim.core` research

What was tried, measured or weighed for this view alone, including dead
ends. Research that applies to every view belongs in the `research-*.md`
documents in `docs/design/` instead.
**Draft, awaiting the maintainer's review.**

The candidates for this view, scored segment by segment, are in
[research-hud.md](../../research-hud.md). Phase 2 uses each for days and
decides by record.

## Catalog rows

The rows of the [agent-session-data-catalog.md](../../agent-session-data-catalog.md) considered
for this view. Research flows both ways: when this research sets or
corrects a rating, update the catalog row and cite this document; when the
catalog's rating is newer, update this table and cite the catalog.

Ratings set in the catalog on 2026-12-17 from this research and the view's mockup; see its *Why these ratings* lists. Project and worktree remain Undetermined.

| Catalog row | Slim | Full | In this view | Why |
|---|---|---|---|---|
| Model and version | Essential | Essential | Yes | Without it, the wrong model for the job wastes tokens or gives work to redo |
| Reasoning effort | Essential | Essential | Yes | Without it, max effort burns tokens on simple edits; low effort gives shallow work |
| Context percentage | Essential | Essential | Yes | Without it, you keep going past the point where the model works well, and miss a bloated start |
| 5-hour usage | Essential | Essential | Yes | Without it, you hit the limit mid-task and are locked out until reset |
| 7-day usage | Conditional | High | Candidate | Only worth showing when off pace |
| Git branch | High | Essential | Candidate | Wanted, last on the line; needs Git, phase 3, or `worktree.branch` in a harness worktree |
| Worktree | Undetermined | Undetermined | After the MVP | With branch, when a worktree is in play; options in *Worktree with branch* |
| Worktree branch | Undetermined | Undetermined | After the MVP | The branch inside a harness worktree, native |
| Estimated API cost | Conditional | High | Yes | In the five-hour window's place on API-key accounts only |
| Project/repository | Undetermined | Undetermined | Candidate | Before branch, capped at 16; live in research-hud.md |

## How the five-hour window is labelled

Weighed on 2026-12-17. **Leaning `5h 37%`**: the maintainer's best guess,
not a firm decision. The other top candidates were `5h: 37%` and
`5h (37%)`; R3's test can still overturn the lean.

```
Opus 4.5 (high) ▓▓░░░ 42% | 5h 37%
Opus 4.5 (high) ▓▓░░░ 42% | 5h: 37%
Opus 4.5 (high) ▓▓░░░ 42% | 5h=37%
Opus 4.5 (high) ▓▓░░░ 42% | 5h (37%)
Opus 4.5 (high) ▓▓░░░ 42% | 37% 5h
```

| Form | At a glance | Against |
|---|---|---|
| `5h 37%` | Reads as one chunk, label then value. The convention prior-art.md found across independent tools, so many people already read it without thinking. | Relies on that convention. A newcomer might pause on "5h". |
| `5h: 37%` | Most explicit: the colon says "label". | One more column. Slightly busier, and the only colon on the line. |
| `5h=37%` | | Reads as code or a setting. |
| `5h (37%)` | | Clashes with `(high)`, where parentheses already mean "detail about the thing before". |
| `37% 5h` | Value first. | Unusual. Next to `42%` with no label, it is ambiguous which label goes with which number. |

With every form, "5h" can be read as *five hours left* rather than *the
five-hour window*. No punctuation fixes that; it is a convention learned
once, and a full view can spell out "5-hour window". R3's test, someone new
reading the line in two seconds, is the way to choose among the top three.

## The branch segment, and worktree with branch

Moved on 2026-12-18 to the Git segment group's research,
[segment-groups/git_overview/research.md](../../segment-groups/git_overview/research.md).

## What context used is for

Moved on 2026-12-18, with the context colors' goal, numbers and the
revisit notes, to the context segment group's research,
[segment-groups/context_overview/research.md](../../segment-groups/context_overview/research.md).

## The five-hour window: pace

### The goal

Agreed with the maintainer on 2026-12-17. This is the vision; the numbers
below serve it and may change without changing it.

**Color says whether you will make it to the reset, not how much you have
used.** A high number is fine if you are on course to last; a low number is
a problem if you are burning too fast.

- **Plain**: you will make it. Under pace, on pace, or near the end with
  nothing left to run out in.
- **Yellow**: you might still make it, but it is questionable. Yellow helps
  you stay on track: a nudge to watch your pace, while there is still room
  to correct gently. It comes first, so a steady climb never jumps straight
  to red, and it stays while you are recovering.
- **Red**: you will not make it unless you change something. Red says you
  must change your behavior now: slow down, switch to a cheaper model,
  hand work off, or stop.

How it should feel:

- **Bursts do not count.** One big request or a fan-out of subagents does
  not color the line; only a trend does.
- **Yellow means something.** It neither shows most of the time nor flashes
  just before red; there is time to act on it.
- **Sensitivity follows the value of a warning.** Loose at the start, when
  a few points swing the reading and it cannot be trusted yet; tightest
  when the reading is trustworthy and there is still plenty of time to act;
  loose again near the end, when there is little time left to run out in.
- **Recovery shows.** Slowing down is visible, red easing to yellow and
  then to plain.

### Deriving the numbers

A warning is worth most when the pace reading can be trusted and there is
time left to act. Trust grows as the window goes on and early bursts
average out, settling over a time τ; time to act falls to nothing at the
reset. Their product, trust × time left, peaks early:

| Reading settles in about | Peak at | Within 85% of peak |
|---|---|---|
| 25 minutes (τ 8%) | 19% elapsed | 9% to 37% |
| 30 minutes (τ 10%) | 22% | 11% to 40% |
| 45 minutes (τ 15%) | 27% | 14% to 46% |
| 1 hour (τ 20%) | 30% | 16% to 50% |

So the tolerance is tightest from about 15% to 45% elapsed, and can be
derived from the curve: tightest at its peak, looser in proportion where a
warning is worth less. That leaves two numbers to tune with real usage: τ,
and the tightest tolerance. The maintainer's first guess was 20% to 50%.

### v0.1: stateless pace

Decided 2026-12-17: v0.1 ships without memory between updates, so it can
only compare used against time elapsed. Memory, and the full model below,
come in v0.5.

- **Yellow** when used is over elapsed by more than the tolerance: the
  U-shaped curve, loose at the start, tight from about 20% to 50% elapsed,
  loose near the end.
- **Red** when over by 5 more points than that, the red line not loosening
  near the end. Red also at 100% used.

```
0.8x steady              plain throughout
0.8x + small bursts      plain throughout
0.8x + 1 big burst       yellow at 101, plain at 108
early burst, then 0.8x   plain throughout
0.99x, ends at 99%       plain throughout
1.0x steady              red at 300                      (out exactly at the reset)
1.1x steady              yellow at 90, red at 273        (runs out at 273)
1.2x steady              yellow at 57, red at 121        (runs out at 250)
speeds up 0.6x→1.6x      yellow at 235, red at 251       (runs out at 263)
hot start, slows         yellow at 33, red at 38, yellow at 195, plain at 223
late surge 0.7x→2x       red at 293                      (runs out at 293)
2x steady                yellow at 29, red at 31         (runs out at 150)
```

Checked by the tests in `internal/collect`, which use exact arithmetic.
The first simulation used floating point, which moved two events by a
minute: the return to yellow after a hot start (195, not 196), and 1.0x,
which reaches exactly 100% at the reset and so shows red for that last
minute.

**What it meets of the goal:** bursts, on pace and the near end stay
plain; recovery shows, since the gap between used and elapsed shrinks when
usage slows.

**Known weaknesses, for v0.5's memory to fix:** a fast burn shows yellow
for only a couple of minutes before red; a slow overrun stays yellow until
it runs out, with no red; speeding up from under pace is warned late.

### How the model was found

Weighed 2026-12-17. The maintainer's meanings: color is about pace, not
level.

- **Under, and on course to stay under**: plain.
- **Over, and on course to stay over**: red.
- **Over, but on course to make it**: yellow.
- Yellow should not appear so early, or so briefly before red, that it
  means nothing; and going straight to red would annoy.

Here *over* means more of the window used than time elapsed, and *on
course* means where the current rate leads by the reset.

**A first formula, dropped.** Yellow within 10 points of pace, red over
pace, from 10% used. Simulated across the window, an early burst that
settles was red for 40 minutes, 0.8x pace was yellow for an hour, and
exact pace was red throughout.

```
                          5    10    15    20    30    45    60    90   120   180   240   minutes
0.8x pace                 .     .     .     .     .   yel   yel   yel   yel     .     .
1.0x pace                 .     .     .     .   RED   RED   RED   RED   RED   RED   RED
burst then 0.8x           .     .     .   RED   RED   RED   RED   yel   yel   yel     .
burst then 1.2x           .     .   RED   RED   RED   RED   RED   RED   RED   RED   RED
2.5x pace                 .     .   RED   RED   RED   RED   RED   RED   RED   RED   RED
```

**A second formula, average pace.** Projected use at reset = used ÷
max(elapsed, 20%); yellow at 95% projected, red at 110%, red at 90% used
regardless. The 20% minimum treats the first hour as at least an hour, so
one early burst colors nothing.

```
                          5    10    15    20    30    45    60    90   120   180   240   280
0.8x pace                 .     .     .     .     .     .     .     .     .     .     .     .
1.0x pace                 .     .     .     .     .     .   yel   yel   yel   yel   yel   RED
1.2x pace                 .     .     .     .     .     .   RED   RED   RED   RED   RED   RED
burst then 0.8x           .     .     .     .     .     .   yel   yel     .     .     .     .
burst then 1.2x           .     .     .     .     .   RED   RED   RED   RED   RED   RED   RED
1.5x pace                 .     .     .     .     .   RED   RED   RED   RED   RED   RED   RED
2.5x pace                 .     .     .     .   RED   RED   RED   RED   RED   RED   RED   RED
```

Better, but 1.2x goes straight to red, and it cannot tell "over but
slowing" from "over and staying over": average pace knows only the
position, not the direction.

**Position and direction.** The maintainer's meanings need both: where
usage is against time, and where the *recent* rate leads.

| | On course to stay under | On course to go over |
|---|---|---|
| **Under pace now** | plain | yellow: accelerating; warns before red |
| **Over pace now** | yellow: slowing, recovering | red |

This gives yellow before red when usage accelerates, and yellow after red
when it slows, so red is never the first warning for a steady climb. The
cost: the recent rate needs earlier samples, which the harness snapshot
does not carry. Luma HUD would keep a few samples of the window's used
percentage with their times, a small cache keyed by the window's reset
time and shared by every session, since usage windows are per account.
That is new state, to weigh against R12 and ADR-0002.

**Smoothing, so small bursts do not hurt.** The maintainer's requirement:
one big request or a subagent fan-out should not color the line. Three
smoothing measures, simulated together:

- **A smoothed recent rate**: an exponential moving average of the burn
  rate with a 20-minute half-life, so a burst spreads out instead of
  spiking.
- **Blended with the window's average rate**, three quarters recent and one
  quarter average, the average taken over at least the first hour. The
  average damps bursts; the recent rate sees speeding up and slowing down.
- **A 5-point tolerance** both ways: over pace means more than 5 points
  over; on course to go over means projected past 105%. Exact pace stays
  plain. No color in the first 20 minutes; red at 100% used.

```
                           10   20   30   45   60   90  120  150  180  210  240  270  299   minutes
0.8x steady                 .    .    .    .    .    .    .    .    .    .    .    .    .
0.8x + small bursts         .    .    .    .    .    .    .    .    .    .    .    .    .
0.8x + 1 big burst          .    .    .    .    .    .  yel    .    .    .    .    .    .
early burst, then 0.8x      .  yel    .    .    .    .    .    .    .    .    .    .    .
1.0x steady                 .    .    .    .    .    .    .    .    .    .    .    .    .
speeds up 0.6x→1.6x         .    .    .    .    .    .    .    .  yel  yel  RED  RED  RED
1.2x steady                 .    .    .  yel  yel  RED  RED  RED  RED  RED  RED  RED  RED
hot start, slows            .  RED  RED  RED  RED  RED  RED  RED  yel  yel    .    .    .
2x steady                   .  RED  RED  RED  RED  RED  RED  RED  RED  RED  RED  RED  RED
```

- **Bursts:** small ones never color; a 12-point burst gives a brief
  yellow; an early burst, one flash.
- **Speeding up** gets about an hour of yellow before red.
- **Slowing after a hot start** goes red, then yellow about an hour after
  slowing, then plain.
- **On pace or under** stays plain.

Two blends were tried first. Recent rate alone (30-minute half-life)
flickered on exact pace and gave yellow for 25 minutes after an early
burst. Half recent and half average smoothed bursts fully but held red for
about 90 minutes after slowing. Three quarters recent is the balance.

This blend was superseded by the model below.

**The maintainer's refinements:**

- **Near the end, nothing to warn about.** At 99% used with one minute to
  go, the line is plain: there is no time left to run out in.
- **Yellow means over pace**, such as more than 20% used at 20% of the
  window.
- **Red means staying wrong too long**: over pace, and not slowing, for a
  sustained time, not on the first sign.
- **Sensitivity follows the window.** Loose at the start, where a few
  points swing the ratio; tightest from 20% to 50% elapsed; loose again
  toward the end.

**The current model:**

- **Tolerance, U-shaped:** 15 points over pace at the start, falling to 3
  by 20% elapsed, 3 until 50%, rising to 10 by the reset.
- **Yellow** after 10 minutes either over pace past the tolerance, or
  heading over: at the smoothed recent rate (20-minute half-life), running
  out more than 20 minutes before the reset, from 20% elapsed.
- **Red** after 30 minutes over pace past the tolerance while not slowing
  down, or at 100% used.
- **Back to yellow** when the smoothed rate falls below pace; **plain** when
  usage is back within the tolerance.

```
0.8x steady              plain throughout
0.8x + small bursts      plain throughout
0.8x + 1 big burst       yellow at 110, plain at 136
early burst, then 0.8x   plain throughout
0.99x, ends at 99%       plain throughout
1.0x steady              plain throughout
1.1x steady              yellow at 69, red at 119      (runs out at 273)
1.2x steady              yellow at 66, red at 86       (runs out at 250)
speeds up 0.6x→1.6x      yellow at 171, red at 263     (runs out at 263)
hot start, slows         yellow at 42, red at 62, yellow at 125, plain at 223
late surge 0.7x→2x       red at 293                    (runs out at 293)
2x steady                yellow at 38, red at 58       (runs out at 150)
```

Minutes into a 300-minute window. What it does:

- **Under pace, on pace, bursts and the near end stay plain.** A 12-point
  burst gives 26 minutes of yellow.
- **Every run-out but one is warned well ahead**: 1.1x gets 3 hours of
  yellow and red, 2x gets yellow at 38 minutes.
- **Recovery shows**: a hot start that slows goes red, then yellow, then
  plain.
- **A late surge is not warned**: it runs out 7 minutes before the reset,
  which by the near-end rule matters little.
- **Speeding up from under pace** gets 90 minutes of yellow but red only
  when it runs out, since it never sits far over pace. A rule for red when
  heading over for too long would catch it; not yet tried.

**Proposed, to tune with phase 2's logs:** the tolerance curve 15, 3, 3,
10; yellow after 10 minutes; red after 30; a 20-minute half-life; heading
over means 20 minutes early. The usage is synthetic; real usage will
decide.

## Open questions

See the open questions in [mockup.md](mockup.md).

## Dead ends

None yet.
