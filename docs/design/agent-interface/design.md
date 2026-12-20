---
type: design
design: agent
version: 1
status: provisional
implemented: no
date: 2026-12-19
---

# The agent interface

Why it exists, and what it must do, is in [purpose.md](purpose.md).

**Provisional, 2026-12-19,** marked by the maintainer after a light skim,
not a full review; the skill is built from it, and trying the skill is the
review. Every open choice is marked *Open*, with a lean, and listed again
at the end.

**Designed for the next few releases, not only this one** (maintainer,
2026-12-19): views, presets, `print`, one-session changes and the rest are
designed as if they exist, so the agent is designed once. Each scenario
names the release whose feature it needs, such as *from v0.6*; when the
skill is built, a scenario whose feature is not there yet stays in as a
stub saying where it goes, switched on when the feature lands.

The skill is `hud`, typed `/hud`; from a marketplace it ships in a plugin
named `luma-hud` (research, A1). The person usually just talks, and the
skill is picked up; `/hud` is there for anyone who wants to start it by
name.

## How a change is decided

Every change has a few dimensions. The agent settles each, from what the
person said or from the default, and acts by the strictest mode any of
them asks for.

| Dimension | The question | Unsaid, the agent | It asks when |
|---|---|---|---|
| **What** | Which segments or settings? | Maps the person's words, from each segment group's *In conversation* | The words fit more than one change: "hide the Git stuff", the whole facet or only the arrows |
| **Where** | Every session, this one, or a view? | This session, then asks whether everywhere too (AR4) | Never needs to: "for now" means this session, "everywhere" every session, and neither, this session then the question |
| **How much** | One setting, or many? | | Many: it shows the result and asks |
| **Fit** | Does it pass the preferred line max? | | It would: AR16 |
| **Risk** | Does it hide a warning on the line right now? | | It would: it pushes back once |

**The three modes** (research, C4):

| Mode | When | What the agent does |
|---|---|---|
| **Just does it** | Every dimension settled: clear, small, undoable, fits, hides no live warning | Makes the change, then says what it did |
| **Shows it and asks** | Many settings, unclear, or past the line max | Draws the result with `print --with`, changing nothing, and asks |
| **Pushes back** | It works against what the person said they want, or hides a live warning | Says why the piece or its color is there, shows the line without it (or, for a color, offers to try it in this session), and asks whether they are sure; then does what they say. Never refuses (G4) |

## How a reply looks

- **Short first:** what changed, in a sentence, with the scope.
- **The setting, under it:** `key = value (was …)`, so it can be undone
  or typed by hand.
- **The new line,** drawn by `print`, usually: where the person is going,
  not where they were. Sometimes the old line and the new together, when
  comparing helps or they ask; if the old line is still on screen above,
  that is enough (maintainer, 2026-12-19; research, C6).
- **What was asked for, and a better way, only when there is one:** the
  agent usually just does what was asked. When it is confident of a
  better way, it shows the request and its alternatives, numbered, and
  asks which (AR8).
- **How to undo,** in a few words.
- **Next steps, as a rule of thumb:** two or three that fit what the
  person seems to want, or one, "is this what you're after?", when it is
  obvious (AR27). Less is more.
- **Luma HUD's words only when they help:** the person's words first,
  the setting's name under it.

## Scenarios

Each is a test once built (research, C5). The line used throughout is
the balanced preset's, on a subscription, in a folder called `luma-hud`:

```
Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 37% | luma-hud main
```

### Getting started

**What's possible?** (AR1, AR3) — shows and asks

The person says: "I want to change the HUD but I'm not sure how" · "what
can this thing do?" · "help me set up my status line".

The agent runs `luma-hud print --labels` (open, D1) and says:

```
Here's your status line, with each piece named:

Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 37% | luma-hud main
^^^^^^^^ ^^^^^^ ^^^^^^^^ ^^^^ ^^^^   ^^ ^^^   ^^^^^^^^ ^^^^
│        │      │        │    │      │  │     │        └ branch
│        │      │        │    │      │  │     └ project folder
│        │      │        │    │      │  └ five-hour usage
│        │      │        │    │      └ five-hour label
│        │      │        │    └ where Claude Code compacts
│        │      │        └ context used, in tokens
│        │      └ context gauge
│        └ effort
└ model

Would you like to add something, change how something looks, or remove
something? Or start from a ready-made look: minimal, balanced or detailed.
```

The next steps fit what the person seems to want (AR27): two or three,
as here, when it is unclear; one, with "is this what you're after?",
when it is obvious. Less is more.

For one or two lines, each line is labeled under itself; for three or
more, numbers go under every line, with one key at the end (D2).

**What can I add?** (AR12, AR13) — just does it, showing only

Fits what the person is after (maintainer, 2026-12-19): asked for more of
one area, such as "more Git stuff", it shows only that area's additions
that serve what they want; asked what all their options are, it shows
everything, grouped by area.

The person says: "show me what I can add" · "what else can it show?".

The agent runs `luma-hud print --with …` for each candidate and says, for
all the options, grouped:

```
Things you could add, by area, each as your line would look:

Context
1. The percent      Opus 4.5 (high) ▓▓▓░░░░░ 42% 168K/400K | 5h 37% | luma-hud main

Usage
2. The seven-day window, all the time
                    Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 37% 7d 20% | luma-hud main

Git
3. A label before the branch
                    … | luma-hud git:main
4. Behind and ahead counts colored too, not only the arrows
                    … | luma-hud main* ⇣1⇡2

Say a number, or tell me what you're after.
```

The person says: "can I see more Git stuff?". It shows only Git's
additions, as above, numbered 1 and 2.

*Open:* a command that lists every segment with what it shows, for the
agent to read, or the skill holding the list (D4, new).

### Changing

**Hiding something** (AR1, AR4, AR5) — just does it

The person says: "hide the 5 hour thing" · "I don't care about usage" ·
"get rid of the 37%".

Nothing said about where, so the agent runs `luma-hud set --session <this
session> usage.five_hour.show never` and says:

```
Hid the five-hour usage window, in this session.
  usage.five_hour.show = never   (was always)

Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | luma-hud main

Want it hidden in every session too? "Undo that" puts it back.
```

Said with "everywhere", it runs `luma-hud set` without `--session`, and
says "for every session". *Open:* whether a related note helps, such as
"the seven-day window still shows when you're off pace", or is noise.

**Just this session** (AR4, AR5) — just does it

The person says: "hide usage for now" · "just in this session, hide the
5h" · "while I'm doing this, hide the cost".

The agent runs `luma-hud set --session <this session> usage.five_hour.show
never` and says:

```
Hid the five-hour usage window, in this session only. Other sessions keep it.
```

**Tokens to a percent** (AR1, AR8, AR9) — shows and asks

The person says: "can we change the tokens to a %?" · "I'd rather see a
percentage".

The agent says:

```
A few ways, each as your line would look:

1. The percent instead of the tokens
   Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 37% | luma-hud main
2. The percent beside the tokens
   Opus 4.5 (high) ▓▓▓░░░░░ 42% 168K/400K | 5h 37% | luma-hud main
3. The percent alone, no gauge
   Opus 4.5 (high) 42% | 5h 37% | luma-hud main

I'd go with 1: one number, and the gauge already shows how full it is.
Which one?
```

Picked 1, it runs `set context.percent.show always` and `set
context.tokens.show never`, and says what changed, as in *Hiding
something*.

**Coloring something** (AR8, AR9) — just does it when clear, else shows
and asks

The person says: "can the gauge turn red when I'm running out?" · "make
the bar show when it's getting full".

When the request names one clear change, such as the gauge red when
running out, the agent applies it to this session, says how to undo it,
and offers what else fits: seeing it in the status line is what the person
wants most of the time. The color may not show yet, as the gauge stays
plain until compaction is close; the agent says so, and draws the line in
that situation with `print --given`, saying when the color will come.
Agreed with the maintainer on 2026-12-19, after the long test, to see in
use. When the request is unclear, it shows the ways and asks:

The chat may not show color (open, to test), so the agent draws the line
once and lists the ways to color it, never the same line twice pretending
each is colored (AR31):

```
Opus 4.5 (high) ▓▓▓▓▓▓░░ 340K/400K | 5h 37% | luma-hud main

Ways to color it as it fills:
  1  the tokens red, close to compaction (as now)
  2  the gauge red too
  3  the gauge amber, then red, like the tokens

I'd go with 1: the same warning, with less color. Want to try one? I'll show
it in your status line for this session, and you can keep it or put it back.
```

Picked, it applies the color to this session only, so the person sees it
in the status line itself, then asks whether to keep it, everywhere too,
or put it back. Where the chat can show color, it draws each option in
its colors instead.

Something that cannot be colored, such as the branch today, the agent
says so, and offers what can be (coloring the branch is for after the MVP,
research, *Ideas for later*).

**Already set** (AR10) — just does it, changing nothing

The person says: "only show the 7-day thing when it's a problem".

The agent says:

```
That's already how it works: the seven-day window only shows when you're
using it faster than the week allows. Nothing to change.
```

**Undo** (AR6) — just does it

The person says: "undo that" · "put it back" · "back to normal".

The agent sets back the values it changed, with `luma-hud set` or `unset`,
and says what it restored. "Back to normal" reverses every change it made
in this conversation, the latest first. No undo command for the MVP;
`hud undo`, with a history of changes, is for after it (research, *Ideas
for later*).

### Fitting

**A change that needs another line** (AR16) — tries it here, then asks

The person says: "show me everything about Git" (turning on the label,
and the counts colored), which no longer fits one line at 80 columns.

The agent applies it in this session, so the person sees it in their
own status line, and says:

```
I've applied it in this session. It now takes two lines:

Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 37%
luma-hud git:main* ⇣1⇡2

Your status line is set to use one line. You can:
  1  keep it, and make two lines the setting
  2  keep it just here, as an exception
  3  put it back
```

The preferred line max is the agent's cue to check in: within it, a
change is just made; past it, the agent names the setting plainly, since
many people will not know it exists.

With views, keeping it as the usual asks: for this view, or everywhere.

**Help me get back to one line** (AR17) — shows and asks

The person says: "the HUD takes up two lines, help me figure out what to
remove".

First, a few ways to fit, each drawn as the whole line, with what it
drops, and the agent's recommendation in text:

```
A few ways to fit it on one line:

  1  Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 37% | main* ⇣1⇡2
     without the project folder
  2  Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 37% | luma-hud main* ⇣1⇡2
     the percent instead of the tokens
  3  Opus 4.5 (high) 168K/400K | 5h 37% | luma-hud main* ⇣1⇡2
     without the gauge

I'd go with 1: the folder tells sessions apart, but your branch already
does. Any of these good?
```

If none is, the anatomy, with each piece's width, so the person can
choose piece by piece.

**Git on the second line** (AR16, AR18) — tries it here, then asks

The person says: "put the Git stuff on its own line".

The agent runs `luma-hud set --session <this session>
group.git_overview.starts_from_line 2`, and, since that passes the
preferred line max, checks in as in *A change that needs another line*:

```
I've applied it in this session. Git now has its own line:

Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 37%
luma-hud main* ⇣1⇡2

Your status line is set to use one line. You can:
  1  keep it, and make two lines the setting
  2  keep it just here, as an exception
  3  put it back
```

### Explaining

**Why is that amber?** (AR14) — changes nothing

The person says: "why is 168K amber?" · "what does the yellow mean?".

The agent runs `luma-hud explain`, which gives this session's values
and why each piece looks as it does, and says:

```
That's the context you've used, and it's warning (amber) because compaction
is getting close. The idea is to give you a heads-up while there's still room to finish
what you're doing; red comes later, when it's time to wrap up and save notes
before Claude Code compacts. Until then it stays plain, so it only catches
your eye when it matters.

Right now: 168K used, compaction at about 367K. Amber starts 100K before
that, red 40K before.
```

The story first, what the color is for; the numbers second (AR14). The
color named by its meaning, warning, and by the color the person sees,
from their settings (AR37).

**Make it more noticeable** (AR36) — shows and asks

The person says: "I didn't notice we compacted, can you make it more
noticeable?" · "I keep missing when context gets full".

```
I can make compaction harder to miss. A few ways:

  1  Opus 4.5 (high) ▓▓▓▓▓▓░░ 340K/400K | 5h 37% | luma-hud main
     the gauge turns red too, not only the tokens
  2  warn earlier: amber from 150K left before compaction, not 100K
  3  Opus 4.5 (high) ▓▓▓▓▓▓░░ 85% 340K/400K | 5h 37% | luma-hud main
     show the percent as well, so there's more to catch your eye

I'd go with 1: the same warning, on a bigger piece of the line. Want to try it
in this session?
```

**Where did it go?** (AR14)

The person says: "where did the 7d thing go?".

```
The seven-day window only shows when you're using it faster than the week
allows. Right now you're on pace, so it's hidden. Want it shown all the time?
```

### Noticing what you're after (AR26) — after the MVP

The person, mid-task, keeps asking how much context they have used, or
works it out from `/context`, never mentioning the status line.

```
I noticed you're keeping an eye on how many tokens you're using. Your status
line could show that all the time. With the percent added:

Opus 4.5 (high) ▓▓▓░░░░░ 42% 168K/400K | 5h 37% | luma-hud main
                         ^^^ share of the window used

Want me to add it? Just for this session, or for every session?
```

*Open:* how often it may suggest, so it never nags: once a session per
goal, and never again for something declined (lean).

### Risk

**Hiding a live warning** (AR8) — pushes back

The person says: "hide the context stuff" while compaction is close.

```
Right now context is critical (red): Claude Code will compact this session
in about 27K tokens. That's the color that gives you time to wrap up and
save notes before it compacts. Hiding it means you won't see that coming.

Without it, your status line would be:

Opus 4.5 (high) | 5h 37% | luma-hud main

Are you sure you want to hide it?
```

Pushing back says why the color is used, asks whether they are sure, and
shows the line without the thing, drawn by `print`; for a change of
color, which the chat cannot show, it offers to try it in the status
line, in this session, noting it can be undone, so it is safe to try. Direct and short, the color written as meaning
(color). From the maintainer's wording, 2026-12-19.

If they say yes, it hides it, and says how to bring it back.

### Looking after

**Something looks wrong** (AR23)

The person says: "the status line is broken" · "it flickered".

The agent runs `luma-hud doctor` and explains what it found in plain
words. To catch what it cannot see, it asks before `luma-hud debug on`,
saying it logs every update, folder paths and project names included, for
an hour; once agreed, it reads the log (AR23).

### Views and presets (v0.6)

**Saving** (AR19, AR20): after a change the person likes, the agent offers
to save it as a view, saying what a view is: "your settings, saved under a
name you can come back to". With a view loaded, it asks whether to save as new or
overwrite, showing the view that would be lost.

**Loading** (AR21): it lists views and presets together; asked, it prints
each as it would look; it loads the one picked.

## Open questions

| # | Question | Lean |
|---|---|---|
| 3 | Who labels the line (D1) | Luma HUD, `print --labels` |
| 4 | What the drawing is called (D5) | Agreed: *anatomy*, in the glossary |
| 5 | How the agent learns what can be added (D4), for every area and for one | A command that lists every segment, from the segment groups' designs |
| 13 | What the agent calls the composite (AR35) | Agreed: *your status line* |
| 10 | Where the skill lives at the repository's root (AR30) | `skills/hud/`, with `SKILL.md` and its supporting files, such as the style guide and how to use the commands; Claude Code's plugin wraps it from `.claude-plugin/` |
| 11 | The templates, one per kind: line options of a few lines, of many lines, color options, menus, demonstrations (AR28) | To draw and try out: an arrow for what was asked for; the recommendation in text |
| 12 | Where a demonstration's data comes from (AR32) | Agreed: `print --given name=value`, the person's own line with values replaced |
| 8 | Where explanations come from (C3) | Agreed: the program, each segment's plain-words description in the code and `hud explain` (research-knowledge.md, way C) |
| 9 | How often the agent may suggest, unasked (AR26) | After the MVP. Then: once a session per goal; never again for something declined |
