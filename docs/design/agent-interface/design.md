---
type: design
design: agent
version: 1
status: draft
implemented: no
date: 2026-12-19
---

# The agent interface

Why it exists, and what it must do, is in [purpose.md](purpose.md).

**First draft, 2026-12-19 (step 3b), for review area by area.** Every open
choice is marked *Open*, with a lean, and listed again at the end.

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
| **Where** | Every session, this one, or a view? | Every session (AR4) | A hint it is temporary without a clear word, such as "for this task". *Open:* also whenever other sessions are open (research, *Where*) |
| **How much** | One setting, or many? | | Many: it shows the result and asks |
| **Fit** | Does it pass the preferred line max? | | It would: AR16 |
| **Risk** | Does it hide a warning on the line right now? | | It would: it pushes back once |

**The three modes** (research, C4):

| Mode | When | What the agent does |
|---|---|---|
| **Just does it** | Every dimension settled: clear, small, undoable, fits, hides no live warning | Makes the change, then says what it did |
| **Shows it and asks** | Many settings, unclear, or past the line max | Draws the result with `print --with`, changing nothing, and asks |
| **Pushes back** | It works against what the person said they want, or hides a live warning | Says why, once; if they still want it, does it. Never refuses (G4) |

## How a reply looks

- **Short first:** what changed, in a sentence, with the scope.
- **The setting, under it:** `key = value (was …)`, so it can be undone
  or typed by hand.
- **The new line,** drawn by `print`. *Open:* every reply, or only when
  asked (research, C6). Lean: every change shows the new line; it is the
  quickest way to see the change landed.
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

The agent runs `luma-hud set usage.five_hour.show never` and says:

```
Hid the five-hour usage window, for every session.
  usage.five_hour.show = never   (was always)

Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | luma-hud main

"Undo that" puts it back. The seven-day window still shows when you're off pace.
```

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

**Coloring the branch** (AR8, AR14) — pushes back, with options

The person says: "can we color the git branch?" · "make main stand out".

The branch has no color of its own: it is never a problem, so nothing
says when to color it (git design). The agent says:

```
The branch itself can't be colored: it only ever shows which branch you're on,
so there's nothing for a color to warn about. What can be colored:

1. The arrows when you're behind or far ahead (already amber when that happens)
2. Those counts too, not just the arrows
3. Behind in red and ahead in green, like a diff

I'd leave it as it is: color here means "act on this", and the branch name
never needs acting on. Want any of these instead?
```

*Open:* whether coloring the branch belongs in the ideas for later
(git research, *Ideas for later*, already holds branch coloring).

**Already set** (AR10) — just does it, changing nothing

The person says: "only show the 7-day thing when it's a problem".

The agent says:

```
That's already how it works: the seven-day window only shows when you're
using it faster than the week allows. Nothing to change.
```

**Undo** (AR6) — just does it

The person says: "undo that" · "put it back" · "back to normal".

The agent reverses its own last change with `luma-hud unset` or `set` to
the old value, and says what it restored. "Back to normal" reverses every
change it made this conversation, the latest first. *Open:* how far back,
and whether it undoes changes made by hand (B6).

### Fitting

**A change that needs another line** (AR16) — shows and asks

The person says: "show me everything about Git" (turning on the label,
and the counts colored), which no longer fits one line at 80 columns.

The agent runs `print --with …` and says:

```
That would put Git on a second line:

Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 37%
luma-hud git:main* ⇣1⇡2

You've said you prefer one line. That's only how I know when to ask; nothing
stops it going to two. Would you like to:
1. Allow two lines from now on
2. Keep one line as your preference, and let this be the exception
3. Not make this change
```

*Open:* this way, asking before, against the others raised: make the
change then ask; show then ask (B7).

**Help me get back to one line** (AR17) — shows and asks

The person says: "the HUD takes up two lines, help me figure out what to
remove".

The agent shows the labeled line, suggests the pieces that cost the most
columns for the least use, and draws the line without them, before
changing anything.

**Git on the second line** (AR18) — just does it

The person says: "put the Git stuff on its own line".

The agent runs `luma-hud set group.git_overview.starts_from_line 2` and
says what changed, with the new two lines.

### Explaining

**Why is that amber?** (AR14) — changes nothing

The person says: "why is 168K amber?" · "what does the yellow mean?".

The agent reads the session's last update and the context design's *In
conversation* (C3), and says:

```
168K is amber because compaction is coming: Claude Code compacts this session
at about 367K, and you're within 100K of it. Red comes within 40K. A good
time to finish what you're doing, or save notes before it compacts.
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
Right now context is red: Claude Code will compact this session in about 27K
tokens. Hiding it means you won't see that coming. Still hide it?
```

If they say yes, it hides it, and says how to bring it back.

### Looking after

**Something looks wrong** (AR23)

The person says: "the status line is broken" · "it flickered".

The agent runs `luma-hud doctor`, explains what it found in plain words,
and offers `luma-hud debug on` to catch what it cannot see.

### Views and presets (v0.6)

**Saving** (AR19, AR20): after a change the person likes, the agent offers
to save it as a view, saying what a view is: "a saved look you can come
back to by name". With a view loaded, it asks whether to save as new or
overwrite, showing the view that would be lost.

**Loading** (AR21): it lists views and presets together; asked, it prints
each as it would look; it loads the one picked.

## Open questions

| # | Question | Lean |
|---|---|---|
| 1 | Show the new line in every reply (C6) | Yes, for every change |
| 2 | Where a change goes when other sessions are open | Every session, saying so, with how to make it this one only |
| 3 | Who labels the line (D1) | Luma HUD, `print --labels` |
| 4 | What the drawing is called (D5) | *Anatomy*, pending the glossary |
| 5 | How the agent learns what can be added (D4), for every area and for one | A command that lists every segment, from the segment groups' designs |
| 6 | Asking before passing the line max, or after (B7) | Before, as in *A change that needs another line* |
| 7 | Undo: how far back, and by hand (B6) | This conversation's changes, latest first; not changes made by hand |
| 8 | Each segment group's *In conversation* section (C3) | Yes: the words people use, what its settings mean, how its colors are explained |
| 9 | How often the agent may suggest, unasked (AR26) | After the MVP. Then: once a session per goal; never again for something declined |
