# Pivot proposal: what matters, and the room to show it

**Proposal, draft, under the maintainer's review. Nothing here binds.**
Written 2026-12-18. It proposes replacing slim and full views with a model
built on what matters to a person and how much room they give it. Once
reviewed, each change goes through its own process: requirements first,
then the glossary with approval, then decision records, then the plan.
Until then the current records, requirements and plan stand.

## Why

v0.4 was to bring full views: `full.overview`, `full.git` and
`full.context`, summoned, tabbed between and dismissed. Designing them
showed weak points in the model itself:

| Finding | What it means |
|---|---|
| The status line takes no input | Every switch is a command typed somewhere, a skill, or a key binding if the harness allows one |
| It redraws only on an update | A switch shows when the agent next does something, unless a refresh interval is on |
| A typed command does not know its session | Switching needs a rule for which session it applies to |
| The split between slim and full is about time, not size | A slim view is paid for all session; a full view only while summoned. The distinction is real, but two kinds of view with their own commands, defaults and reserved names is heavy machinery for it |
| A list of views grows combinations | Each view is designed whole; a view per need does not scale, and letting people build views is the "many options" path |

What a person wants is not a set of views. It is to see more about one
facet, Git or context or cost, when it matters, and to see less the rest
of the time, without having to know what is best.

## The principle

Minimalism, not the absence of configuration: less distraction, less color,
less information in your face. Luma HUD just works for most people most of
the time, and gives complete control over **what matters to you, and how
much room you will give up to see it**. Everything else, how it looks, in
what order, with what glyphs and colors, is Luma HUD's job, done with best
practices.

| A setting about… | Whose | Examples |
|---|---|---|
| What matters | **The person's** | Show Git changes; never show cost; show the project when switching frequently between projects |
| How much room | **The person's** | Never more than one line; two lines is fine; ask me first before expanding to more lines (i.e. I'm open to the idea but I want to sign off) |
| How distracting | **The person's** | Use dim colors and limit color so it's distracts very little, I only want to notice critical problems, or I want to notice warnings too before they become critical |
| How it is displayed | **Luma HUD's** | The separator, colors, the order of segments, glyphs, labels |

A display choice is offered only when it has a meaningful effect on
usability, and then as a few best-practice choices, not everything
possible. Most people should never touch one. This is what sets Luma HUD
apart from tools such as Starship, which give absolute control over display: Luma
HUD gives control over content (minimal preferences).

We still might keep things configurable just so maintainers can figure out what
best practices work and which ones don't; for example we may allow configuration
of the separator but we won't expect most people to use it.

**Help the person get what they asked for, agreed with the maintainer on
2026-12-18:** show what the person asked for. If it does not fit, help them
make it fit: suggest what could be removed, offer to raise the limit, or help them
cancel the request. The limit tells the agent what the person is aiming
for; it guides, and is never enforced on them. Luma HUD is here to help.
Stated in the positive on purpose: "don't argue" could mislead an agent,
where "help them make it fit" says what to do.

## How it would feel

1. **It opens with a default that suits most people.** Nothing to set up.
2. **A person talks to the agent about what matters to them,** through a
   skill: "show me more Git", "I keep losing track of which project I am
   in". The agent changes the settings, and the status line changes as
   they talk, so they find what they want by seeing it.
3. **What they settle on can be saved as a view:** a snapshot of the
   settings, named, so they can switch between snapshots rather than
   rebuild one each time the situation changes. "View" may keep its name
   with this new meaning.
4. **Switching between views** is done by asking the agent, by a command,
   or, later, suggested by the agent when it notices the situation change.
   Eventually we may also present a visual menu of choices somehow.
5. **Moving things around in the composite is not in the MVP.** Ordering a
   little may come later, if it proves meaningful.

## The model

### Facets and segments

**Named *facet*, agreed with the maintainer on 2026-12-18:** one side of
the same session, such as Git, context or cost. It reads well in the docs
people will meet ("Luma HUD shows a few facets of your session") and
collides with nothing in Luma HUD or Claude Code. People rarely see the
word: settings keys name the facet itself, such as `git`, and the agent
needs no umbrella word to answer "show me more Git". Words weighed and
dropped are under *Dead ends*.

**The flat model, agreed with the maintainer on 2026-12-18.** Three words,
each with one job:

| Term | Job | Examples |
|---|---|---|
| **Segment** | What is shown: one string of styled text, or one gauge. There are no segment parts | `model.name`, `model.effort`, `context.gauge`, `context.percent`, `git.icon`, `git.branch`, `git.dirty` |
| **Group** | How segments are laid out together: their order, what goes between them, and keeping them on one line | `group.model`: model and effort; `group.context_overview`: gauge, percent and tokens |
| **Facet** | Which concern a segment belongs to, like a tag | Every `context.*` segment, across both of context's groups |

- **A segment is named `facet.segment_name`,** such as `model.effort` or
  `git.icon`.
- **A group is named `group.group_name`,** such as `group.model`, and
  may hold segments of more than one facet (P38).
- **A facet tags segments and places nothing.** Turning a facet off turns
  off all its segments. **A facet off is a saved switch,** agreed with the
  maintainer on 2026-12-18: it hides its segments at render time without
  changing their choices, so turning it back on restores each one, and a
  segment added in a later version stays hidden too. Weighed: a shortcut
  that sets each segment to never and saves nothing about the facet, which
  loses the choices and lets new segments through. Usually one group holds one facet's segments, but
  not necessarily: context could have two groups that are tied to each
  other nowhere.
- **A group owns layout:** the order of its segments, whether a space, a
  separator or nothing goes between two of them, such as no space between
  `git.branch` and `git.dirty` in `main*`, or a separator only when both
  neighbors show; and how it shrinks when too long (P29). These join rules
  are Luma HUD's to write, never the person's (principle 10).
- **What segment parts did moves:** decoration such as the parentheses in
  `(high)` stays with its segment, which hides whole; attaching, separating
  and dropping first when short move to the group.

An example: `git.icon`, off by default, shows a Git icon before the branch
for someone to whom `main` alone means nothing. Its group puts it right
before `git.branch`, joined by a space. Under R4 it needs a form that
works without a special font, such as `git:`, or an icon only where the
person says their font has it.

Each segment says when it shows.

### When a segment shows

**Agreed with the maintainer on 2026-12-18**, replacing a facet's on or
off with checkboxes. Every segment has the same three choices, and
*auto* opens up to conditions of that segment's own:

```
( ) never
( ) always
(•) auto, when any of these is true:
      [x] a condition Luma HUD curates for this segment
      [x] another
      [ ] another, off by default
```

| Part | The same for every segment? | Who designs it |
|---|---|---|
| Never, always, auto | **Yes**: one thing to learn | |
| The conditions under *auto* | **No**: each segment has its own | Luma HUD, curated, a few each |
| Which choice, and which conditions, by default | **No** | Luma HUD: the default is the best practice |

Examples, not a decided list:

```
usage, the five-hour window
( ) never
( ) always
(•) auto: when bursting, off track, close to a reset, or just reset
      [x] on warn: heading off track
      [x] on critical: off track, and hard to recover

git, the branch
( ) never
( ) always
(•) auto
      [x] when not the main branch
      [x] when changes are uncommitted
      [ ] when detached
      [ ] when errors are detected

git, lines added and removed
( ) never
( ) always
(•) auto: when changes are uncommitted

cost
(•) never
( ) always
( ) auto
      [ ] when bursting
      [ ] when over a threshold

project
(•) never
( ) always
( ) auto
      [ ] when three or more agents are running
```

A segment with one obvious condition, such as lines added and removed, has
no checkboxes: *auto* means that condition.

**Rules:**

1. **Conditions are joined by *or*:** a segment shows when any ticked
   condition is true.
2. **Conditions are curated, never written by people:** a few per segment,
   about two to four. This is what keeps Luma HUD from becoming a toolkit.
3. **A condition may take a number,** such as "over a threshold" or "three
   or more agents"; the number is a setting with a default.
4. **Warn and critical are conditions,** for the segments that have them.
   The branch never becomes critical; it has conditions that mean more for
   it, such as uncommitted changes.
5. **Each condition carries a tag:** warn, critical, or situational. This
   is what lets presets work.
6. **Required segments are pinned to always,** outside the three choices, so
   the composite is never blank. For now, only the model (P5). Named
   *required*, not *essential*, agreed with the maintainer on 2026-12-18,
   leaving *essential* free for a preset.

### Presets

A preset sets many segments at once, by the tags on their conditions, such as
"problems only" ticking the critical conditions and nothing else. This is
how a person says how distracting the composite may be without visiting every
segment:

**Three presets, agreed with the maintainer on 2026-12-18: minimal,
balanced and detailed,** for now; to rename once what each does is clearer
(P33):

| Preset | Sets | For |
|---|---|---|
| **Minimal** | The required model, and critical conditions only | "Leave me alone unless something is about to go wrong" |
| **Balanced** | Each segment's curated default: the best practice. Likely the default | Most people, most of the time |
| **Detailed** | More than the curated set: the segments and conditions that are useful but not needed by most | Learning, or switching between projects a lot |

A preset changes the settings in use, exactly as asking the agent does; the
result can then be saved as a view.

*Revised on 2026-12-19, for v0.6: a preset is now a view built into Luma
HUD, whose place a person's view with the same name can take (ADR-0018;
[views/research.md](views/research.md)). The paragraph below is how it
was first agreed.*

**A preset is not a view,** agreed with the maintainer on 2026-12-18. A
preset is something Luma HUD gives a person to apply: it changes the
settings in use, and cannot be saved over or changed. A view is something
a person saves and loads. But a preset behaves like a view when applied,
so when a person asks what they can load, presets are listed beside their
views, as alternatives (*Listing views*).

The defaults carry what used to be called importance: a segment that only
teaches might default to never; one that helps most decisions to always.

### Preferred line max

How many lines a person would like the composite to take, at most: one by
default. **A preference, not a limit, agreed with the maintainer on
2026-12-18:** it tells the agent what the person is aiming for. `render`
never enforces it: the composite shows what was asked for, and grows to do
so. Only going over matters; nobody minds a composite smaller than their
preference.

Named *preferred line max*, agreed with the maintainer on 2026-12-18:
"max" says only going over matters (P31). It is one setting for everywhere,
never part of a view: loading a view never changes it.

### Groups and lines

**Stated by the maintainer on 2026-12-18:**

1. **Segments are placed in groups, and a group is never split.** Nothing
   wraps onto the next line part way through. A group is a set of segments
   that cannot be reordered or put on separate lines (P21).
2. **A group that does not fit moves down whole** to the next line.
3. **Passing the preferred line max is asked, never assumed.** When a
   change a person asks for would need more lines than they prefer, the
   agent helps: it asks whether more lines are all right, or suggests
   what could be removed to make space, or cancels. It never refuses.

What follows from those, and what is still open:

- **`render` never hides what was asked for to keep to the preferred line
  max** (P24). The composite grows instead; the agent, which made the
  change, has already asked.
- **Only the agent can ask.** The status line takes no input, and `render`
  runs on every update, so the question belongs in the conversation.
- **Fitting depends on the terminal's width,** which differs between
  sessions and changes on a resize. The agent's check needs a width to
  check against (P23).
- **A group wider than a whole line** cannot move down to fit. Today the
  branch is cut in the middle to fit (R2); some such cut stays the last
  resort.

**Backfill, to test.** Agreed with the maintainer on 2026-12-18, to be
proven in use: when a group does not fit and moves down, later groups
fill the gap it left. Model, context, Git and cost at 80 columns, with Git
grown long:

```
Strict order: groups keep their order, cost follows Git down
Opus 4.5 (high) | ▓▓▓░░░░░ 42%
feature/LUMA-1234-gauge-width* +2331 -1231 3 worktrees | $1.84

Backfill: cost fills the gap Git left
Opus 4.5 (high) | ▓▓▓░░░░░ 42% | $1.84
feature/LUMA-1234-gauge-width* +2331 -1231 3 worktrees
```

No rule satisfies every goal; each gives one up:

| Goal | Strict order | Backfill |
|---|---|---|
| Keep the order: groups always in priority order | Keeps it | Gives it up across lines; each line keeps it |
| Use each line: fewest lines for what is shown | Gives it up: gaps, and more lines | Keeps it |
| Stay still: nothing moves when something else grows | Partly: everything after the big group moves | Gives it up: groups move between lines |

Backfill was chosen because lines are the scarcest thing, and one line the
preferred default. **Each group can have backfill enabled or disabled**
(agreed 2026-12-18): a group with it disabled keeps its place in order. The test: does a group moving between lines distract more than a
gap would? If so, strict order instead.

**When a group does not fit,** agreed with the maintainer on 2026-12-18:

1. The segments of a segment group always share a line.
2. The group falls to the next line, while that stays within the preferred
   line max; later groups backfill.
3. At the max, segments that support shrinking shrink, by their own design.
   The agent never shrinks anything; it changes what is shown, never how.
4. If that is not enough, the composite goes past the max: nothing asked for
   is lost, and the agent works with the person to fix it, suggesting and
   asking, never deciding on its own.

Few lines is a preference, not a goal to chase: nothing is squeezed oddly to
save a line.

A group wider than the whole terminal cannot fall to fit either; it shrinks,
if its segments support it, so that what matters survives (P29).


### Views, as saved settings

A view is a saved set of the settings above: which facets are off, and each
segment's choice, conditions and other settings, including when it takes a
color, so views can differ in what is colored and when. Which colors are
used is the color scheme's, set rarely, and never in a view. The preferred line max is not part of a
view: it is one setting for everywhere, agreed with the maintainer on
2026-12-18. Nor are display choices for the whole composite, the color
scheme, the separator and the gauge's cells, agreed the same day. Luma HUD ships a default,
and perhaps a few for common situations; a person can save their own,
and make any view the default.

**How views work, agreed with the maintainer on 2026-12-18:**

1. **Saving a view keeps it.** What is saved stays exactly as it was.
2. **Changes never alter a saved view.** After loading one, changes apply
   to the settings in use, not to the saved view.
3. **Loading a view goes back to its saved version,** whatever was changed
   since.
4. **To change a view:** load it, make changes, then ask the agent to save.
   **Saving is always asked for, never automatic** (agreed 2026-12-18): a
   view is a known setup to return to, so it changes only when saved.
5. **When saving, the agent shows every view** and names the one in use,
   then asks: save under a new name, or over the current view?
6. **Unsaved changes are lost by default,** agreed with the maintainer on
   2026-12-18, such as on loading another view. The agent says so when it
   happens, and mentions the setting that makes it ask first instead: save,
   discard or cancel. Asking every time would mostly annoy; losing them is
   a problem only the first time, when the agent explains. First agreed the
   other way the same day, asking every time.

Like a document: open it, edit freely, and only "save" changes the saved
copy. Switching views changes the settings, not the code that draws them.

**Listing views.** Asked "list my views", the agent shows this, agreed
with the maintainer on 2026-12-18:

```
Presets:
   minimal
   balanced
   detailed

Your views:
-> review (modified, unsaved)
   git analysis
   core (starting point)
```

Presets are listed beside the views, as alternatives, when a person asks
what they can load: a preset is not a view, but behaves like one when
applied (agreed with the maintainer on 2026-12-18).

The arrow marks the view in use, so the word "current" is not needed.
"Modified, unsaved" shows when its settings have drifted from what was
saved, so it is clear that changes are kept only by asking to save. The
starting point is marked. A command lists the
same, so the agent shows what Luma HUD reports rather than recalling it.

**The starting point is a choice, agreed with the maintainer on
2026-12-18:** any view or any preset can be made the *starting point*,
what a new session starts with. Out of the box it is a preset, likely
balanced, until a person chooses another. Named *starting point*, not
*default*, which already means every setting's default value.

**An idea, not yet designed:** the composite itself could show which view
is loaded, and whether it has unsaved changes, as an optional segment in its
own facet, off by default, such as `review*`. Useful while trying views
out; most people would leave it off.

### Who changes things

| Stage | How | Standing |
|---|---|---|
| 1 | A person asks the agent, and it changes the settings | First. Nearly built: `luma-hud set` exists; the skill is mostly writing |
| 2 | The agent suggests a change when it sees the situation shift | Later |
| 3 | Luma HUD or the agent changes it unasked | Maybe never: a composite that changes on its own is the distraction this project avoids |

Every change the agent makes is shown and reversible: `luma-hud set`
already prints what changed and what it was, and `luma-hud unset`
reverses it.

### The skill's guidelines

The skill gives the agent guidelines, so it can adapt to the situation
rather than follow one fixed rule. **Agreed with the maintainer on
2026-12-18, as a list to tune with use:**

| # | When the person… | The agent… |
|---|---|---|
| G1 | Asks for a change, saying nothing about how long | Changes every session and keeps it, writing `config.toml`, and says so |
| G2 | Says "for now", "while I…", "just this session", or that it is temporary | Changes this session only, and says so |
| G3 | Makes the same temporary change again and again | Offers to keep it; never does it unasked |
| G4 | Asks for something that would need more lines than they prefer | Helps: asks whether more lines are all right, or suggests what could be removed, or cancels. Never refuses |
| G5 | Asks in their own words, "show me more Git" | Translates it to the few segments and conditions that serve it, and names what it changed |
| G6 | Is unclear, about what they want or how long | Asks |
| G7 | Says "back to normal" or "undo that" | Reverses its own changes, the latest first |
| G8 | Asks questions a segment they have turned off would answer, such as about token use or what is filling context | Suggests showing that segment, usually for this session only, and names it; never turns it on unasked. Agreed with the maintainer on 2026-12-18 |
| G9 | Asks about something the HUD could show | Decides first whether it is a one-time look or something to watch as they go. A one-time look is answered now, without changing the HUD: with `luma-hud print --with …`, or another command that shows it, such as asking the person to type `/context`. Something to watch is enabled in the HUD, this session or everywhere (G1, G2). When unclear, asks (G6). Agreed with the maintainer on 2026-12-18. To check: whether the agent can run Claude Code's built-in commands, such as `/context`, itself, or only suggest them |
| G10 | Asks about context, compaction, or why a 1M model compacts early | Explains the two windows: the model's window, the most it can hold, and the auto-compact window, where Claude Code compacts and what the percent measures. Says how to change the second, with `/autocompact`, and what that costs. Raised by the maintainer on 2026-12-18 |
| G11 | Asks to change a color, or any segment's setting, while they have saved views | Asks whether it is for this view or for others, listing the views. Then makes the change with the command line, once per view, however many commands that takes, and names each view it changed. Saving into a view is still only done when asked; asking is the ask. Raised by the maintainer on 2026-12-18. Saves into a view with `luma-hud set --view <view> <key> <value>`, agreed the same day (research-cli.md) |
| G12 | Asks to turn on the Git label | Asks whether their font is a Nerd Font, or shows the glyph and asks whether it drew, and sets `git.label.style`: the Nerd Font glyph, else `⎇`, else `git:`. Luma HUD cannot tell the font. Raised by the maintainer on 2026-12-18 |

Every change is said aloud: what changed, and whether it was this session
or every session.

## Open questions

| # | Status | Question | Lean, or what is known |
|---|---|---|---|
| P1 | Settled | Is "view" the right name for a saved set of settings? | **Agreed with the maintainer on 2026-12-18: view.** Kept as alternatives to come back to if "view" does not work out: *snapshot*, accurate though it suggests something frozen; *mode*, which matches a situation but collides with Claude Code's own modes; *preset*, though it already names "as little as possible" and the like; *profile*, which suggests an identity |
| P2 | Settled | What happens to saved views when the HUD is changed? | **Agreed with the maintainer on 2026-12-18:** a saved view never changes until it is saved again. See *Views, as saved settings* |
| P3 | Settled | Does a change apply to every session, or to this one? | **Agreed with the maintainer on 2026-12-18:** every session, and kept, by default, writing `config.toml`; this session only when the person says the change is temporary or for this session; and when it is unclear, the agent asks. The skill's guidelines say how to tell (*The skill's guidelines*). A temporary change needs per-session state, planned since ADR-0008, and P12. First agreed the other way round the same day, this session by default, then changed: most changes are meant to last. Weighed: always every session, which cannot say "just for now"; always this session, which makes everything you like need setting again |
| P4 | Settled | When a view and a person's own settings disagree, which wins? | **Agreed with the maintainer on 2026-12-18, for the MVP:** the last thing done wins. Loading a view gives exactly the view; a change gives the view plus the change, "modified, unsaved". There is no layer of settings above every view. Maybe later: settings that apply to every view, such as "never show cost", or the agent offering to apply a change to every saved view |
| P5 | Settled | Which segments are required, always shown? | **Agreed with the maintainer on 2026-12-18:** for now, the model only. Context's gauge is in the default, not pinned: it can be turned off. Weighed: the model and context used together, which is `slim.minimal`'s line and R3's two-second test; nothing pinned, which R9 forbids |
| P6 | Settled | Does a third importance level earn its place? | No longer needed: importance became each segment's default, so a segment that teaches defaults to never |
| P7 | Settled | Warn or attention, for the condition tag and the style class? And error or critical? | **Agreed with the maintainer on 2026-12-18: warn and critical.** "Warning, then critical" is the ladder developers know, and the reason `critical` was chosen; the amber color already says heads up, not alarm. `error` stays only for Luma HUD's own failure, the `[Error]` line. Weighed: attention, softer in tone but unclear in rank, and also a core term of language models. To revisit if condition names prove prominent in the agent's conversation |
| P8 | Settled | Which facets does the MVP ship? | **Agreed with the maintainer on 2026-12-18: seven:** model, with `model.effort`; context; usage; Git; cost; project; and *meta*, about Luma HUD itself, its segment *view* off by default (P28). Six at first; *meta* added the same day. Five exist today as segments; project and *meta* are new. Later: cache, if Claude Code's prompt cache fields show when it resets; task, which needs the backlog tool; approvals and agents, whose data is unknown |
| P9 | Settled | Does the height stay fixed, or grow? | **Agreed with the maintainer on 2026-12-18:** it grows to show what was asked for. The preferred line max guides the agent, which asks before passing it (G4); `render` never enforces it (P24). Weighed: always a fixed height, which pays for an empty row all session. To revisit if the growing and shrinking proves distracting |
| P10 | Settled, in part | Which display choices are meaningful enough to offer? | **Agreed with the maintainer on 2026-12-18:** the separator; the gauge's cells, from 5 to 10; and for color: no color, muted or full color, and dark or light background, with a person who cares able to change the color of each style class, `warn`, `critical` and the few others, per scheme, to match their terminal. Luma HUD uses little color, so there is little to change. Each has a best-practice default. Open: a text-only gauge (P19); whether `style.reach` and `branch.cap` stay, which the new model may not need. Dark or light is a setting: `render` cannot ask the terminal its background |
| P11 | Settled, for the MVP | Can a person order things a little? | **Agreed with the maintainer on 2026-12-18:** not in the MVP; the order is Luma HUD's (P22). The code leaves room to add moving a facet earlier or later, such as "move Git first" said to the agent, which the maintainer may want. To revisit once backfill and urgent first are tested, or when people ask. Weighed: full ordering, the display preference principle 10 then avoided. Principle 10, amended on 2026-12-19, now gives where the pieces go to the person, like widgets on a dashboard, so ordering is allowed when it comes (P41) |
| P12 | Settled | Does a skill drive `luma-hud set` reliably, and does Claude Code tell a command its session? | **Agreed with the maintainer on 2026-12-18, if it works as documented:** the skill always passes `--session ${CLAUDE_SESSION_ID}` when a change is for one session; `render` always knows its session, from the id Claude Code sends it on every update; and Luma HUD records which view each session loaded, so saving knows which view it copies from. **Checked against Claude Code's documentation the same day:** A skill can run it: its `allowed-tools` field, such as `Bash(luma-hud *)`, pre-approves the commands for that turn. No environment variable gives a command, or a `!` command, the session id; but a skill's text can use `${CLAUDE_SESSION_ID}`, which Claude Code fills in, so the skill can pass it on, as `luma-hud set --session ${CLAUDE_SESSION_ID} …`, and `render` receives the same id in its input. So temporary, this-session changes go through the skill; a `!` command makes only everywhere changes, the default (P3). Caveats: in synced skills the placeholder can arrive as literal text; hooks also receive the id, a fallback not needed. `refreshInterval` exists, in seconds, minimum 1 |
| P13 | Settled | Does the five-hour window's "when it matters" become a checkbox, or follow how early? | Neither: it is the segment's *auto*, with warn and critical as its conditions |
| P14 | Settled | What are the presets, and how many? | **Agreed with the maintainer on 2026-12-18: three:** quiet, critical only; curated, each segment's best-practice default; full, more than the curated set. Names pending (P33). Weighed: no presets, leaving the agent to improvise, which would give everyone a different "quiet" |
| P15 | Open | Which conditions does each segment offer, and which are ticked by default? | Designed per segment, in its mockup |
| P16 | Open | What does "when errors are detected" mean for the branch? | Merge conflicts, a failed Git read, or something else; to define |
| P17 | Settled | Can usage's "bursting" and "off track, hard to recover" be told today? | **Agreed with the maintainer on 2026-12-18: ship what works today, keep the MVP simple, add more later.** Today's stateless pace gives four conditions: close to a reset and just reset, from the reset time; warn and critical, from used against elapsed. Bursting needs pace with memory, and comes with it, planned for v0.5. Weighed: waiting for all five, and a rough bursting that would only be "off track" renamed |
| P18 | Settled | Should cost ever show for a subscriber? | **Agreed with the maintainer on 2026-12-18, for the MVP: never.** Cost is an API-key facet; for a subscriber it is not their bill (R14), and usage answers what they ask. To revisit if people want the API-price figure as a learning aid: off by default, clearly labelled as not their bill |
| P19 | Settled | Which forms does context offer? | **Agreed with the maintainer on 2026-12-18, though maybe not final:** three segments, each optional. The gauge, `▓▓▓░░░░░`, on by default, with 5 to 10 cells; the percent, `42%`, on by default; tokens, the text form, off by default, written `168K` or `168K/400K` as a person chooses. While context is shown, at least one of the three is on. Every combination comes from the segment model, with no forms to design |
| P20 | Settled | Is effort part of the required model, or a segment of its own that can be set to never? | **Agreed with the maintainer on 2026-12-18:** its own segment, `model.effort`, defaulting to always, so the floor stays the model alone. First named `model_effort`, so it is never confused with any other effort; renamed the same day with the flat model, where the facet prefix already says whose effort it is. A later *auto* condition, such as "when max", is a good candidate. Weighed: effort as part of the required model, which grows the floor |
| P21 | Settled, in part | What is a group? | **Defined by the maintainer on 2026-12-18: a set of segments that cannot be reordered or put on separate lines.** Backfill moves whole groups, never what is inside one. This adds "never reordered" to the glossary's *Segment group*. Still decided per facet, in its mockup: which segments form each group; one group per facet is the simplest start, though some facets may need two |
| P22 | Settled, for the MVP | In what order do groups fill lines? | **Agreed with the maintainer on 2026-12-18, for the MVP, though not sure:** priority order, set by Luma HUD: model, context, usage or cost, Git, project; confirmed in the mockups. An idea to test with backfill: urgent first, a segment shown by a critical condition moving ahead so it lands on the first line. Weighed: the person's own order, a display preference (P11); a fixed order per facet, which could leave an urgent segment on a second line |
| P23 | Settled, revised by P36 | How does the agent know whether a change fits? | **Agreed with the maintainer on 2026-12-18:** two parts. `render` notes for its session, on each update, the lines it drew and the width it had, so the agent can see when a change took too many. And `luma-hud preview` is `render` with settings passed in: it takes a whole list of changes, the same keys `set` takes, replays the session's last update, and prints the composite that would result, with its lines and width, so the agent can show a change before making it (G4). For this `render` keeps the session's last update, which holds paths and project names like debug mode's log: local, one small file per session, removed when stale (R12), and measured against R7. The agent cannot run `render` itself, which needs the update Claude Code pipes in. Weighed: a check that reports only the lines needed; no check in the MVP |
| P24 | Settled | When the composite needs more lines than preferred, does `render` hide things to keep to it? | **Agreed with the maintainer on 2026-12-18: no.** `render` shows what was asked for and grows; the preferred line max guides only the agent, which helps and asks (G4). Weighed: hiding the lowest-priority groups, which refuses what the person asked for; a setting for hide or allow, not needed once the max is a preference |
| P25 | Open, rarely needed | What does the hidden mark look like, and where does it go? | Needed only if a group still does not fit once shrunk as its design allows, which a good design should prevent. If it is ever needed: small, such as `+1` at the end of the last line, needing no special font (R4) |
| P26 | Settled | How does a person see that the settings have drifted from the view they loaded? | **Agreed with the maintainer on 2026-12-18:** where views are listed, as in *Listing views*: an arrow marks the view in use, and "modified, unsaved" shows when it has drifted. Showing it in the composite too is an idea for an optional segment, off by default (P28) |
| P27 | Answered 2026-12-19, in [views/research.md](views/research.md) | Does Luma HUD ship views at all, and if it does, can a person overwrite them? | Too soon to say (maintainer, 2026-12-18). Allowing overwrites: why should a person have to keep what Luma HUD gives them. Against: upgrades get messy. One option: Luma HUD ships only presets, and every view is the person's own; then overwriting is always allowed, upgrades never touch a view, and "back to the default" applies the balanced preset. Its cost: an upgrade can change what a preset shows, so release notes must say so |
| P28 | Settled | Should the composite show the loaded view and its unsaved state? | **Agreed with the maintainer on 2026-12-18:** yes, in a new facet about Luma HUD itself, whose segment *view* shows the view in use and `*` when it has unsaved changes, such as `review*`, off by default. Other segments that could live there later: debug mode on, so it is not forgotten; a mistake in `config.toml`, pointing to `doctor`. Named *meta* (P37), and in the MVP, agreed the same day: most useful while trying views out, and cheap, using only Luma HUD's own data |
| P29 | Settled | A group wider than the whole terminal: what happens? | **Agreed with the maintainer on 2026-12-18: a group that can grow too long designs its own way of shrinking,** in its mockup, so that what matters survives: the branch's middle cut, keeping its ticket key, its suffix and its `*`, is one such design. How a group shrinks is display, so Luma HUD's (principle 10). Weighed: leaving it, which lets Claude Code cut the end blindly, losing a branch's suffix and `*`; wrapping between segments, which breaks the rule that a group is never split; dropping or hiding parts, which loses what was asked for |
| P30 | Agreed, to test | When a group moves down, do later groups fill the gap, or keep strict order? | **Agreed with the maintainer on 2026-12-18: backfill, to test in use;** strict order if groups moving between lines proves distracting. See *Groups and lines*. **Per group, agreed with the maintainer on 2026-12-18:** each group can have backfill enabled or disabled: enabled, it may move up to fill a gap on an earlier line; disabled, it keeps its place in order, such as a group that only makes sense right after another. **Set by Luma HUD in each group's design, not a person's setting, agreed with the maintainer the same day, at least for the MVP,** since layout is Luma HUD's (principle 10) |
| P31 | Settled | *Preferred line max* or *preferred line limit*? | **Agreed with the maintainer on 2026-12-18: preferred line max.** "Max" says only going over matters; "limit" leans towards enforcement |
| P32 | Settled, revised | Does `render` know the preferred line max? | **Revised with the maintainer on 2026-12-18: yes, only to decide when a group shrinks rather than falls.** A segment group that does not fit falls to the next line while that stays within the max; at the max, segments that support shrinking shrink; if that is not enough, the composite goes past the max anyway, never losing what was asked for, and the agent helps. The max still never hides anything (P24). First settled the other way the same day, `render` knowing nothing of the max; changed because the max is what decides when shrinking starts |
| P33 | Settled, for now | What are the three presets called? | **Agreed with the maintainer on 2026-12-18: minimal, balanced, detailed,** for now, to rename once it is clearer what each does. Weighed for the first: essential, briefly chosen the same day, then changed; quiet; undistracting; for balanced: recommended, normal, heads-up, relevant; for detailed: full, informative, "full" carrying the old full views' meaning |
| P34 | Settled, in part | How are the color settings named and shaped? | **Agreed with the maintainer on 2026-12-18:** one table of color schemes, keyed by scheme then style class: `[schemes]`, as in the maintainer's examples `dark.warn`, `dark-dim.warn`, `light.warn` and `light.critical`. **The schemes, agreed the same day:** no-color, dark, dark-dim, light and light-dim. Each sets `warn`, `critical`, and perhaps a few other classes. A scheme may set more than color, such as emphasis; that is Luma HUD's design, and a person can change only the colors. The word is the glossary's *color scheme*; "palette" is not used at all, a scheme simply has colors. Weighed: palette, a second word for one thing; theme, which invites the expectation of following Claude Code's own theme; schema, which reads as a data structure. Open: which other classes each scheme sets; how the setting that chooses the scheme, `style.scheme` today with `default` and `none`, maps to the five; and how a color is written, such as a name, a 256-color number or hex |
| P35 | Settled | Is loading a view a change for this session, or for every session? | **Agreed with the maintainer on 2026-12-18:** every session, unless the person asks for this session only, the same rule as any other change (P3). So Luma HUD records the view loaded everywhere, and, for a session that loaded its own, that session's view; saving knows which view it copies from either way. Weighed: always per session, which a person running several agents may want, and can still ask for; always everywhere, which could not say "just this agent" |
| P36 | Settled | Is `preview` simply `print`, taking settings? | **Agreed with the maintainer on 2026-12-18: one command, `print`,** named for what it does most: print what `render` shows. `luma-hud print --last` replays the latest update, from whichever session updated last; `luma-hud print --session <id>` replays that session's; `--with key=value`, repeated, layers changes on top of the settings in use, and `--without key` shows a setting as if back to its default, with either source, to show what they would look like. It always names the session it drew, and gives the line count, so `render` keeps only the last update and its width. They layer rather than start from nothing, which is what is wanted almost always; a base such as `--preset minimal` could come later. Named `--with` and `--without`, agreed the same day, not `--set` and `--unset`: the configuration-precedence policy says a command that writes configuration and a flag that overrides it for one run must not share a name. One drawing path shared with `render`; command-line settings are ADR-0008's this-invocation layer; `render` keeps no flags. Weighed: *preview*, accurate for only one of the three uses; `--last-render`, longer; `--set {a,b}`, which the shell expands before Luma HUD sees it; `--set` and `--unset`, which share a name with the commands that save; `--preview`, `--try`, `--override`. **With no flag, `print` acts as `--last`,** agreed with the maintainer the same day: the common case is one agent; the session it names makes a mismatch visible; and the agent always passes `--session`. Weighed: printing help, which never guesses but costs a word every time |
| P37 | Settled | What is the facet about Luma HUD itself called? | **Agreed with the maintainer on 2026-12-18: meta,** with keys such as `meta.view` and, later, `meta.debug`: information about the display itself. One facet for everything about Luma HUD, not one per feature; each segment keeps its own setting. Weighed: *HUD*, which would make "turn off the HUD" ambiguous between the whole display and this facet, and stutter in `hud set hud.view`; *HUD status*, *HUD state*, *HUD info*, the same ambiguity; *self*, cryptic; *status* and *state*, which collide with the status line and the state directory; *manager*, *controls*, *GUI*, which promise something to operate |
| P38 | Settled | Can a group hold segments of more than one facet? | **Agreed with the maintainer on 2026-12-18: yes, and segment groups are named `group.group_name`,** such as `group.model`. Left open earlier the same day; settled once the model's segment group was named, first `group.identity`, then `group.model` the same day, and context given a segment group of its own. Weighed: one facet per segment group, named `group.facet.group_name`, which would put the facet in every name though a facet places nothing |
| P39 | Settled, for the MVP | Can a segment group hold other segment groups, such as `[group.model, group.context_overview]`? | **Agreed with the maintainer on 2026-12-18: no nesting in the MVP;** the composite is a flat list of segment groups in priority order. Nesting would keep two segment groups on one line always and make them fall together, add joins, shrinking and backfill at a second level, and put the fact in a third folder. To revisit when two segment groups must never be apart yet cannot be one. Weighed: nesting, for model and context, which needed only spacing, not to stay together |
| P40 | Settled | What joins two segment groups that share a line? | **Agreed with the maintainer on 2026-12-18:** the separator goes between segment groups on the same line, except where a segment group lists the one before it in `no_separator_after`, named by the maintainer the same day; a space goes there instead, where the two read as one phrase. The first on a line has nothing before it. A list, so it stays right if the order changes. Context has `no_separator_after = [group.model]`, so `Opus 4.5 (high) ▓▓▓░░░░░ 42%` keeps no separator, as the maintainer asked. Weighed: each saying how it joins the one after, the same in effect but read backwards; the names `ignore_separator_if_after`, `space_after` and `joins_by_space_after`; a table of pairs owned by the composite, a fact in a third place |
| P41 | Settled, revised | Does a person set anything on a segment group, such as turning it off? | **Revised with the maintainer on 2026-12-19: segment groups are like widgets on a dashboard; a person can move them around, but not configure what's inside them.** A segment group takes no settings about what shows or how it looks; where it sits on the lines is layout, and can be set, so a preset or a view can arrange the line: the highest line it may use, and later, perhaps, its order. Principle 10 amended the same day to match. First agreed on 2026-12-18 as no settings at all: a person controls what shows through its segments, and the agent translates "hide the Git stuff" into a facet off, or "hide just the marks" into those segments set to never. Facet off and a segment's never only ever turn things off, so neither overrides the other. Weighed: a segment group turned off, as a shortcut for all its segments, useful once a facet has two segment groups; props such as `shrink = false`, display preferences principle 10 avoids |

## The data each facet needs

ADR-0004 limits Luma HUD to what the harness gives before reading anything
else. Some facets need facts that may not be available.

| Facet | Needs | Available? |
|---|---|---|
| Context | Context used | Yes |
| Context, what is loaded | What is using context: skills, tools, files | Unknown |
| Usage | The usage windows | Yes |
| Git, more | Changes, worktrees | Yes: Git is read under a deadline today |
| Cost | Session cost | Yes |
| Cost, where it goes | A breakdown | Unknown |
| Cache | Cache use and timing | Unknown |
| Project | The project | Yes |
| Task | The backlog | Needs the backlog tool, not built |
| Approvals | Pending permission prompts | Unknown, and doubtful |

The [catalog](agent-session-data-catalog.md) is where each answer belongs
once found.

## What it would change

### The vision and principles

The vision holds: "maximum insight, minimum distraction, any agent" is this
proposal's aim. Proposed changes to
[design-principles.md](design-principles.md):

| Where | Change |
|---|---|
| Guiding principles | **Done, agreed 2026-12-18:** principle 10, *Control over what matters, not over how it looks*; appearance preferences only where they matter to usability or adoption |
| Design goals, *Adaptable* | **Done, agreed 2026-12-18:** adapts to what matters, the room given and how much to be interrupted, with only a few small appearance preferences |
| Principle 4, *Progressive disclosure* | Unchanged: its wording never named full views, and detail shown when relevant fits it |
| Non-goals | **Done, agreed 2026-12-18:** "Offering display preferences for their own sake" |
| Guiding principles | **Done, agreed 2026-12-18:** principle 11, *Help the person get what they asked for* |

### Requirements

All new or changed requirements below would be marked *(proposed)* until
the maintainer states them.

| Requirement | Change | Why |
|---|---|---|
| R1, one line | **Changed**: the composite shows what was asked for; the agent keeps it within the person's preferred line max, one by default, asking before passing it | The max becomes a person's preference |
| R18, `slim.core` works unconfigured | **Changed**: the default works unconfigured, and is right for most people | No `slim.core` as such |
| R19, the kinds of setting | **Replaced entirely, not amended.** Its old wording was marked *(proposed)*, inferred by an agent and never stated by the maintainer, who never agreed with it (2026-12-18). The new R19: a setting is a facet off, a segment's never, always or auto and its conditions, a preset, the preferred line max, or a display choice that changes usability | The principle above. Also drops "no user-defined color schemes or per-element colors": a person may set the color of each style class, per scheme, to match their terminal (P10); still never per element |
| R22, expand and collapse | **Removed**: replaced by segments shown when relevant, presets, or the view | No full views |
| R23, expand from inside the harness | **Changed**: change the HUD from inside the harness, by asking the agent through a skill | The skill is the main control |
| R24, occasional detail in the full view | **Changed**: occasional detail shows when relevant, by each segment's conditions | No full views |
| R34, tab between full views | **Removed**: replaced by loading saved views | |
| R35, the full view closes on its own | **Removed** | Nothing is summoned to close |
| R25, R26 | Kept; conditions are where a hint at a threshold lives | |
| New | A person controls what matters and the room it takes; how it is displayed is Luma HUD's | The principle |
| New | Every segment shows never, always, or auto by its own curated conditions; required segments always | The model |
| New | A preset sets many segments at once by their conditions' tags | Presets |
| New | The agent never passes the preferred line max without asking; `render` never hides what was asked for | Help the person get what they asked for |
| New | A person can change the HUD by asking the agent; every change is shown and reversible | The skill |
| New | A person can save the settings as a view and switch between views | Snapshots |
| Open questions | "What summons the full view?" and "Should the full view close on its own?" removed | |

### The glossary

Each change needs the maintainer's approval, naming the term.

| Term | Change |
|---|---|
| **View** | Redefined: a saved set of settings, not a set of segments in a layout |
| **Slim view**, **Full view** | Removed |
| **Default view** | Renamed **Starting point**: any view or preset a new session starts with. Done, approved 2026-12-18 |
| **View layout** | Kept for Luma HUD's own composition, no longer tied to views a person chooses |
| **Segment group** | Renamed **Group**, and redefined: segments that keep their order and move together, almost always on one line, with join rules; named `group.group_name`, and may mix facets (P21, P38) |
| **Segment**, **Segment part**, **Part path** | *Segment* redefined: one string of styled text, or one gauge, named `facet.segment_name`; *Segment part* and *Part path* removed, since there are no parts |
| **Separator** | Kept; whether it stays a setting is open (P10) |
| **Priority order** | Kept, and central: it decides the order groups fill lines |
| **Threshold table** | Likely replaced by conditions |
| **Style class** | Unchanged: `warn` and `critical` for thresholds, `error` only for Luma HUD's own failure (P7) |
| **Color scheme** | Kept. Luma HUD ships no-color, dark, dark-dim, light and light-dim; a scheme may set emphasis as well as color, and a person can change only each class's color, per scheme, as `[schemes]` (P34). "Palette" is not used |
| **Formative signal** | Kept |
| **Facet**, **Auto**, **Condition**, **Preset**, **Required**, **Preferred line max** | New. *Facet* agreed with the maintainer on 2026-12-18. *Auto* first named *relevant*; renamed with the maintainer the same day (research-settings.md, *Decided since*) |

### Decision records

| Record | Change |
|---|---|
| ADR-0003, one line by default, full views on request | Superseded |
| ADR-0011, mock up every view | Changed: mock up each facet's default and its checkboxes, and the default composite |
| ADR-0013, the segment contract | Reworked: segments have no parts, each returning styled text, one string or one gauge, and no layout; each belongs to a facet and offers its conditions, each with a tag; attaching, separators and shrinking move to groups |
| ADR-0014, views and view layouts | Reworked: views become saved settings, changed only by saving; layouts stay Luma HUD's |
| ADR-0016, the command line | Changed: `hud full`, `slim` and `toggle` replaced by commands to save and switch views, and the skill |
| ADR-0008, where configuration lives | Holds; saved views are configuration, since deleting one loses a decision |
| ADR-0002, ADR-0004, ADR-0015 | Hold |

### Design documents and the plan

| Where | Change |
|---|---|
| [release-plan.md](release-plan.md) | v0.4's full views replaced; releases from v0.4 replanned |
| [mvp-roadmap.md](mvp-roadmap.md) | Phases 5 and 8 replaced; phase 7, formative signals, works through conditions |
| [research-lines.md](research-lines.md), [research-cli.md](research-cli.md) | Views and switching sections superseded; research keeps its dead ends |
| [research-cli.md](research-cli.md) | Gains the views list from *Listing views*, as command output, beside `doctor` and `debug status` |
| [views/](views/archived/README.md) | `slim.core` becomes the default view under the new meaning; `slim.minimal` goes away, its idea living on as the minimal or quiet preset (maintainer, 2026-12-18); mockups per facet |
| [research-settings.md](research-settings.md) | Display settings questioned (P10); `slim.default` replaced by choosing the starting point, a view or a preset |

### The code

| Where | Change |
|---|---|
| `internal/render` | Shows each segment whose choice or conditions say so, placed on lines by priority, with backfill; a view becomes settings, not a layout |
| `internal/segment` | Segments belong to a facet and report which of their conditions are true |
| `internal/config` | The settings table gains facets off, each segment's choice and conditions, presets and the preferred line max; saved views |
| `cmd/luma-hud` | Commands to save and switch views; the skill |

### What stays

Everything about rendering in a short-lived process, collection under a
deadline, the harness snapshot and normalizing it, the settings file and
`set`, `unset` and `settings`, the model table, install, doctor and debug.
What today's composite shows, model, context, the five-hour window and
branch, stays: it becomes the default.

## After review

Order agreed with the maintainer on 2026-12-18.

1. Agree the principle, and add it to the design principles. **Done
   2026-12-18:** principle 10, *Adaptable* and a non-goal.
2. Settle the open questions, one at a time, to finish the proposal.
3. **First, once the proposal is finished:** update the glossary, each term
   with the maintainer's approval, and the design principles for anything
   the settled questions add. **Done 2026-12-18:** glossary batches 1
   and 2, *Starting point* and *Separator*; principle 11.
4. Change the requirements. **Done 2026-12-18:** batches 1 and 2, and wording
   fixes, each approved by the maintainer.
5. Supersede or rework the decision records. **Done 2026-12-18:** ADR-0017 to
   ADR-0021 supersede ADR-0003, ADR-0014, ADR-0013, ADR-0011 and ADR-0016, each
   archived by the maintainer.
6. Replan the releases from v0.4. **Done 2026-12-18,** order approved by the
   maintainer: an audit for old terms first; v0.4 the new model, translating
   old keys; v0.5 talking to the agent; v0.6 views; v0.7 display choices;
   v0.8 pace with memory; then the MVP's formative hints.

## Dead ends

Weighed on 2026-12-18 while reaching this proposal.

| Dropped | Why |
|---|---|
| Slim and full as two kinds of view | Two defaults, separate commands and reserved names for a distinction that is about time, not size |
| One flat list of views of any height, tabbed through | A tall view left up costs rows all session; it would grow an auto-return rule that rebuilds the split |
| Detail only printed on demand | Loses watching something change live, such as context filling |
| Segment parts, and *item* as a word for a segment or a part | Replaced on 2026-12-18 by the flat model: everything shown is a segment, and groups do what parts did |
| Checkboxes for every segment part | The "many options" path: the person decides what is best, and combinations multiply |
| A per-segment "hide when" alongside a global "how early" | Two ways to say one thing, which can disagree |
| *Essential* for segments pinned to always | Collides with a preset of that name; renamed *required* on 2026-12-18 |
| One list of levels, essential to critical | Mixes importance, which is fixed, with urgency, which changes: anything can become urgent whatever its importance |
| "Debug" for the third level | Debugging is about the tool, and `luma-hud debug` covers it |
| *Topic* for a facet | Safe, but plain; read a little like a forum |
| *Concern* | Invites intensity, "how concerned am I", which collides with depth and urgency; also means worry. Weighed again on 2026-12-18, once depth and urgency had gone, as plainer for users; kept *facet*, since "the context concern" would sit beside "context is a concern", the worry the color ladder exists to show, and the docs already use *concern* in its plain sense |
| *Feature* | Collides with the product's features and with Git's feature branches |
| *Category* | Claude Code's `/context` breaks context down "by category", which would sit inside the context facet |
| *Scope* | Claude Code groups its settings files by scope, and Luma HUD's install has scopes |
| *Module* | Starship's word for its segments, inviting the comparison this proposal moves away from; also Go modules |
| *Component* | The glossary explains segments as React components |
| *Focus* | Invites intensity, "how focused" |
| *Theme* | Collides with color themes |
| *Layer* | Collides with ADR-0008's configuration layers |
| *Overlay*, *panel*, *section*, *tab* | Display words; control is over content, not display |
| *Dial* | Good in conversation, but extra segments do not fit a dial |
| Importance and urgency as two axes, filtered by a global "how early" | Replaced on 2026-12-18 by each segment's never, always or auto: importance became the default, urgency became conditions, and "how early" became presets |
| A scale per segment: never, when critical, when warn, when relevant, always | Not every segment has warn and critical; the branch never becomes critical. Replaced by *auto* with each segment's own conditions |
| Changes to a view saving themselves | A view is a known setup to return to; saving every change would make it whatever was last tried, and loading it would mean nothing |
| A facet on or off, with checkboxes to add or remove segments | Replaced on 2026-12-18 by each segment's own choice and conditions |
| Steps or depths: a facet's few curated levels, one at a time, plus add-ons | Replaced on 2026-12-18 by on or off, a curated default, and checkboxes: more direct, and one shape instead of a mix of single choices and add-ons |
| *Aspect*, *subject*, *area*, *slice*, *lens*, *domain* | Each plainer, vaguer or colliding with something; *facet* is the most precise |
