# Lines research

One line or several: when the composite takes more than one line, and what
that costs. This document gathers the evidence and the questions still open.
**Draft, awaiting the maintainer's review.** Nothing here binds until a
decision record adopts it. *Brought up to the pivot on 2026-12-18: slim and
full views are gone, summed up in Dead ends.*

Terms are the [glossary](../glossary.md)'s. What a segment returns is
[ADR-0019](../decisions/ADR-0019-the-segment-contract-data-in-styled-text-out.md);
which segments are worth showing is [research-hud.md](research-hud.md) and the
[catalog](agent-session-data-catalog.md).

## What is decided

Decided elsewhere, and not reopened here:

| Source | Says |
|---|---|
| R1 | The composite shows what the person asked for, in as few lines as it can, and the agent helps keep it within the person's preferred line max, one line by default |
| R2, R37 to R40 | Every line fits the terminal; a segment group's segments share a line; a group that does not fit falls to the next line before anything shrinks; only segments that support shrinking shrink; nothing asked for is lost |
| [ADR-0017](../decisions/ADR-0017-show-what-matters-in-the-lines-a-person-prefers.md) | Segments show never, always or auto; the composite grows to show what was asked for, guided by the preferred line max, which `render` knows only to decide when to shrink |
| [ADR-0018](../decisions/ADR-0018-views-are-saved-settings-and-segment-groups-lay-out-the-composite.md) | Views are saved settings; segment groups lay out the composite |
| [ADR-0021](../decisions/ADR-0021-the-command-line-and-the-skill-that-drives-it.md) | `print` shows the composite, or what a change would show, once, without changing anything |

## Evidence so far

Gathered from the first slim and full design and
[prior-art.md](prior-art.md). Not yet checked again for this document.

- **The harness's documentation warns** that multi-line output with escape
  codes is more prone to glitches.
- **claude-hud renders two lines by default**, and adds lines for tools,
  agents and todos. Its second line is mostly usage windows, which API-key
  accounts do not have.
- **claude-powerline wraps when narrow**, so its line count is not
  predictable.
- **No surveyed tool has a view a person opens and closes.** Tools that show
  several lines show them always.
- **Every line the composite takes is a line the conversation does not
  have**, on every update, all session.

## Open questions

1. **Does Claude Code render several lines reliably?** Which terminals
   glitch, and is it the escape codes, the line count, or a change in line
   count between updates that causes it?
2. **What does a change in height cost?** When the composite grows from one
   line to two as a segment turns relevant, does the conversation above it
   jump, and does that distract more than it helps? To revisit if it does
   (proposal, P9).
3. **What do other harnesses allow?** One line only, several, or none.
   Matters for R32: a design that grows to several lines must say what it
   does where there is one.

Answered by the pivot, 2026-12-18:

- *How is more detail summoned and dismissed?* Not summoned: a segment
  shows when relevant, or a person turns it on, mostly by asking the agent.
- *What goes in the extra lines?* Whatever segments are shown; segment
  groups that do not fit fall to the next line (R38).
- *How is a multi-line composite shaped?* By segment groups, in priority
  order, with backfill (ADR-0018).
- *How many lines at most?* The preferred line max, a person's preference,
  one by default; the agent asks before going past it (R1).
- *Show a view in the HUD, or print it as a report?* Both survive in other
  forms: the HUD shows what is relevant, and `print` shows the composite, or
  a change, once (ADR-0021).

## Segment groups placed lower

Raised by the maintainer on 2026-12-19, for the detailed preset: Git and
the project on line 2, never line 1, however wide the terminal.

```
Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 37% 7d 20%
luma-hud main* ⇣1⇡2
```

Today nothing ever falls to line 2 when everything fits on line 1, so it
must be said outright. Segment groups are like widgets on a dashboard: a
person moves them around, but does not configure what is inside them
(P41 and principle 10, revised the same day).

| What | Status | Notes |
|---|---|---|
| One number per segment group: the highest line it may use | Agreed with the maintainer on 2026-12-19 | It is placed on that line, or lower when it is full, and backfills only from that line down. A second number, how far up it may backfill, is not needed: it would only matter if it could start below where it backfills to, which never happens |
| Its name | Agreed with the maintainer on 2026-12-19: `starts_from_line`, written `group.git_overview.starts_from_line = 2`, chosen as the most intuitive to someone new; the agent sets it when someone says "put Git on the second line" | Weighed over about forty names. Close: `highest_allowed_line`, which stays true when the segment group is pushed lower than its line, and `line_ceiling`. Others: `from_line`, correct but unclear until explained; `top_line` and `first_line`, which read as a fixed line; the padding family, such as `line_padding`, which counts the lines kept free above, so one less than every other name; `min_line` and `line_floor`, where a larger number means higher up or "floor" means the bottom |
| When | Open, lean v0.4.2, with the project facet: the renderer honoring it, and the detailed preset setting Git and the project to line 2 | The detailed preset is applied by name only from v0.6 |
| A line max per preset and view | Agreed with the maintainer on 2026-12-19, for v0.6 | Two levels: everywhere, the most a person ever wants in any view; and a view's own, which may be larger, such as a four-line detailed view beside a two-line preference everywhere. The agent's cue is the view's own when it has one, else the global one. Raising it, the agent always asks: this view only, saved into the view, or everywhere. Changes ADR-0018, which keeps the preferred line max out of views: to revise when views are built |
| Always starting a new line, whatever comes before | Agreed with the maintainer on 2026-12-19, for v0.6 | A second property beside `starts_from_line`: the segment group always begins a fresh line, however many lines come before it, so it never moves as their count changes. `starts_from_line` names a fixed line, which would need keeping in step. Its name `starts_new_line`, written `group.meta_overview.starts_new_line = true`, a pair with `starts_from_line`; a design default, changeable as a setting, so "Git always on its own line" holds whatever else changes. First used by the meta segment group (views/research.md, *The view on the line*). Weighed: `own_line`, suggesting nothing may follow it; `new_line`, reading as a line break; setting `starts_from_line` high, which works only because empty lines are dropped |
| What the agent does when a preset or view passes the person's line max | Open, for v0.5 | Three ways, raised by the maintainer: make the change, then say it is past the line max and ask whether that is all right; show it first with `print`, then ask; ask before making it |

## How limits work

Stated by the maintainer on 2026-12-19, for every limit on lines, not
only the agent's:

**A view's line max is what the view is.** Going past it is always one of
the choices: it means a conversation with the person about raising it,
nothing to avoid.

**The global line max is what the person usually likes.** A view may go
past it. When a change goes over it, the agent says so and asks what they
want to do: change their preference; make the composite smaller; or
keep the composite, this one being a bigger one, which is fine. Keeping
it saves the view's own max, so working in that view within it asks nothing more, and growing
past it asks again.

```
I've applied it in this session. It now takes four lines:
…
That's over your preference of two lines. What would you like to do?
  1  change my preference to four lines
  2  make my status line smaller
  3  keep my status line as it is: this one's an outlier, and that's fine
```

Not a block: a conversation, started because the agent knows what the
person prefers. The agent says *status line* to the person, not
*composite* (AR1).

## What to test

Printing composites of one line and several into Claude Code in real
terminals, with and without escape codes, and growing and shrinking between
updates.

## Dead ends

- **Slim and full views,** agreed on 2026-12-17 and replaced by the pivot on
  2026-12-18: a slim view of one line, two at most, always shown; full views
  of several lines about one concern, summoned, tabbed between and
  dismissed; names namespaced by kind, `slim.core` and `full.git`, with a
  default per kind. Planned for the MVP: `slim.core`, `slim.minimal`,
  `full.overview`, `full.git` and `full.context`. Replaced because the
  status line takes no input, so every summons is a typed command; it
  redraws only on an update; a command does not know its session; and views
  multiplied with every need
  ([mvp-pivot-proposal.md](mvp-pivot-proposal.md)).
- **`hud view use` and `hud view print`,** a noun-then-verb shape for
  switching to a view or printing one as a report. Weighed for verbs: *use*
  as `nvm use`; *switch* as `git switch`; *select* and *set*, weaker, since
  "set" reads as a lasting setting; *open*, unclear; *print*, clear;
  *report*, *render* and *show*, unclear. Superseded first by `hud full` and
  `hud slim`, then by the pivot; *print* lives on, as `luma-hud print`.
- **Collapsed and expanded,** the first names for the two kinds of view,
  renamed *slim* and *full* on 2026-12-17: shorter, and namespaced names read
  better. Also weighed: folded, closed and open, glance, brief, docked,
  tucked, short, mini. **Compact** was the closest rival and was rejected
  because it collides with Claude Code's `/compact` and the glossary's
  *Compaction*.
- **Default set,** the glossary's term for the segments on with no
  configuration, retired on 2026-12-17. Views replaced it, and presets and
  the starting point replaced views.
