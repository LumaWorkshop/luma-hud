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
5. **Moving things around on the line is not in the MVP.** Ordering a
   little may come later, if it proves meaningful.

## The model

### Facets and items

**Named *facet*, agreed with the maintainer on 2026-12-18:** one side of
the same session, such as Git, context or cost. It reads well in the docs
people will meet ("Luma HUD shows a few facets of your session") and
collides with nothing in Luma HUD or Claude Code. People rarely see the
word: settings keys name the facet itself, such as `git`, and the agent
needs no umbrella word to answer "show me more Git". Words weighed and
dropped are under *Dead ends*.

Everything Luma HUD can show is an **item**, a segment or a segment part,
and belongs to a facet. A facet can be turned off as a whole; otherwise
each of its items says when it shows.

### When an item shows

**Agreed with the maintainer on 2026-12-18**, replacing a facet's on or
off with checkboxes. Every item has the same three choices, and
*relevant* opens up to conditions of that item's own:

```
( ) never
( ) always
(•) relevant, when any of these is true:
      [x] a condition Luma HUD curates for this item
      [x] another
      [ ] another, off by default
```

| Part | The same for every item? | Who designs it |
|---|---|---|
| Never, always, relevant | **Yes**: one thing to learn | |
| The conditions under *relevant* | **No**: each item has its own | Luma HUD, curated, a few each |
| Which choice, and which conditions, by default | **No** | Luma HUD: the default is the best practice |

Examples, not a decided list:

```
usage, the five-hour window
( ) never
( ) always
(•) relevant: when bursting, off track, close to a reset, or just reset
      [x] on warn: heading off track
      [x] on critical: off track, and hard to recover

git, the branch
( ) never
( ) always
(•) relevant
      [x] when not the main branch
      [x] when changes are uncommitted
      [ ] when detached
      [ ] when errors are detected

git, lines added and removed
( ) never
( ) always
(•) relevant: when changes are uncommitted

cost
(•) never
( ) always
( ) relevant
      [ ] when bursting
      [ ] when over a threshold

project
(•) never
( ) always
( ) relevant
      [ ] when three or more agents are running
```

An item with one obvious condition, such as lines added and removed, has
no checkboxes: *relevant* means that condition.

**Rules:**

1. **Conditions are joined by *or*:** an item shows when any ticked
   condition is true.
2. **Conditions are curated, never written by people:** a few per item,
   about two to four. This is what keeps Luma HUD from becoming a toolkit.
3. **A condition may take a number,** such as "over a threshold" or "three
   or more agents"; the number is a setting with a default.
4. **Warn and critical are conditions,** for the items that have them.
   The branch never becomes critical; it has conditions that mean more for
   it, such as uncommitted changes.
5. **Each condition carries a tag:** warn, critical, or situational. This
   is what lets presets work.
6. **Essential items are pinned to always,** outside the three choices, so
   the line is never blank: likely the model, perhaps context used (P5).

### Presets

A preset sets many items at once, by the tags on their conditions, such as
"problems only" ticking the critical conditions and nothing else. This is
how a person says how distracting the line may be without visiting every
item:

| Preset, names not decided | Sets |
|---|---|
| As little as possible | Essentials, and critical conditions only |
| Problems before they happen | Essentials, and warn and critical conditions |
| Everything useful | Each item's curated default |

The defaults carry what used to be called importance: an item that only
teaches might default to never; one that helps most decisions to always.

### Room

How many lines the status line may take, at most: one by default. When more
qualifies than fits, the priority order decides what stays.

### Views, as snapshots of settings

A view becomes a saved set of the settings above: which facets are off,
each item's choice and conditions, and how much room. Luma HUD ships a
default, and perhaps a few for common situations; a person can save their
own. Switching views changes the settings, not the code that draws them.

### Who changes things

| Stage | How | Standing |
|---|---|---|
| 1 | A person asks the agent, and it changes the settings | First. Nearly built: `luma-hud set` exists; the skill is mostly writing |
| 2 | The agent suggests a change when it sees the situation shift | Later |
| 3 | Luma HUD or the agent changes it unasked | Maybe never: a line that changes on its own is the distraction this project avoids |

Every change the agent makes is shown and reversible: `luma-hud set`
already prints what changed and what it was, and `luma-hud unset`
reverses it.

## Open questions

| # | Status | Question | Lean, or what is known |
|---|---|---|---|
| P1 | Open | Is "view" the right name for a snapshot of settings, or another word: snapshot, situation, mode? | "View" may keep its name with the new meaning |
| P2 | Open | Does changing the HUD replace what was there, or start a new snapshot? | Snapshots to switch between, rather than rebuilding |
| P3 | Open | Does a change apply to every session, or to this one? | Both are wanted: "all HUDs everywhere add the project" is global; a session-only change needs per-session state, planned since ADR-0008 |
| P4 | Open | When a view and a person's own settings disagree, which wins? | A view is a starting point; explicit choices stay the person's |
| P5 | Open | Which items are essential, always shown? | Likely the model, perhaps with context used |
| P6 | Settled | Does a third importance level earn its place? | No longer needed: importance became each item's default, so an item that teaches defaults to never |
| P7 | Open | Warn or attention, for the condition tag and the style class? | Either; the style class follows the tag's name, as `critical` did |
| P8 | Open | Which facets, and which items in each, does the MVP ship? | Candidates: context, usage, Git, cost, project and task, approvals, cache |
| P9 | Open | Does the height stay fixed at the room, or grow up to it? | Fixed reduces jumping; growing saves rows when little qualifies |
| P10 | Open | Which display choices are meaningful enough to offer? | Candidates: no color; the gauge's cells. Questioned: the separator, `style.reach`, `branch.cap` |
| P11 | Open | Can a person order things a little? | Not in the MVP |
| P12 | Open | Does a skill drive `luma-hud set` reliably, and does Claude Code tell a command its session? | To check |
| P13 | Settled | Does the five-hour window's "when it matters" become a checkbox, or follow how early? | Neither: it is the item's *relevant*, with warn and critical as its conditions |
| P14 | Open | What are the presets called, and how many? | Three, by the tags: as little as possible; problems before they happen; everything useful |
| P15 | Open | Which conditions does each item offer, and which are ticked by default? | Designed per item, in its mockup |
| P16 | Open | What does "when errors are detected" mean for the branch? | Merge conflicts, a failed Git read, or something else; to define |
| P17 | Open | Can usage's "bursting" and "off track, hard to recover" be told today? | Not well: they need pace with memory, planned for v0.5; stateless pace can say only over or under |
| P18 | Open | Should cost show always for a subscriber, such as a daily figure? | Doubtful: for a subscriber cost is not their bill, which is why `slim.core` never shows it (R14) |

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
| Guiding principles | Add a tenth: control over what matters and the room it takes, never over how it is displayed; display choices only where they change usability, as a few best practices |
| Design goals, *Adaptable* | Reword: adapts to what matters to a person and the room they give, not to display preferences |
| Principle 4, *Progressive disclosure* | Detail comes from an item shown when relevant, always, or by a preset, not from summoning a full view |
| Non-goals | Add: display preferences that do not change usability |

### Requirements

All new or changed requirements below would be marked *(proposed)* until
the maintainer states them.

| Requirement | Change | Why |
|---|---|---|
| R1, one line | **Changed**: the line takes at most the room a person sets, one by default | Room becomes a person's choice |
| R18, `slim.core` works unconfigured | **Changed**: the default works unconfigured, and is right for most people | No `slim.core` as such |
| R19, the kinds of setting | **Rewritten**: a setting is a facet off, an item's never, always or relevant and its conditions, a preset, the room, or a display choice that changes usability | The principle above |
| R22, expand and collapse | **Removed**: replaced by items shown when relevant, presets, or the view | No full views |
| R23, expand from inside the harness | **Changed**: change the HUD from inside the harness, by asking the agent through a skill | The skill is the main control |
| R24, occasional detail in the full view | **Changed**: occasional detail shows when relevant, by each item's conditions | No full views |
| R34, tab between full views | **Removed**: replaced by switching views, as snapshots | |
| R35, the full view closes on its own | **Removed** | Nothing is summoned to close |
| R25, R26 | Kept; conditions are where a hint at a threshold lives | |
| New | A person controls what matters and the room it takes; how it is displayed is Luma HUD's | The principle |
| New | Every item shows never, always, or when relevant by its own curated conditions; essentials always | The model |
| New | A preset sets many items at once by their conditions' tags | Presets |
| New | The line never takes more than the room set | Room |
| New | A person can change the HUD by asking the agent; every change is shown and reversible | The skill |
| New | A person can save the settings as a view and switch between views | Snapshots |
| Open questions | "What summons the full view?" and "Should the full view close on its own?" removed | |

### The glossary

Each change needs the maintainer's approval, naming the term.

| Term | Change |
|---|---|
| **View** | Redefined: a saved set of settings, not a set of segments in a layout |
| **Slim view**, **Full view**, **Default view** | Removed, or replaced by the default view under the new meaning |
| **View layout**, **Segment group** | Kept for Luma HUD's own composition, no longer tied to views a person chooses |
| **Separator** | Kept; whether it stays a setting is open (P10) |
| **Priority order** | Kept, and central: it decides what fits the room |
| **Threshold table** | Likely replaced by conditions |
| **Style class** | `warn` may become `attention` (P7) |
| **Formative signal** | Kept |
| **Facet**, **Item**, **Relevant**, **Condition**, **Preset**, **Essential**, **Room** | New. *Facet* agreed with the maintainer on 2026-12-18 |

### Decision records

| Record | Change |
|---|---|
| ADR-0003, one line by default, full views on request | Superseded |
| ADR-0011, mock up every view | Changed: mock up each facet's default and its checkboxes, and the default line |
| ADR-0013, the segment contract | Extended: a segment, or its parts, belongs to a facet and offers its conditions, each with a tag |
| ADR-0014, views and view layouts | Reworked: views become snapshots of settings; layouts stay Luma HUD's |
| ADR-0016, the command line | Changed: `hud full`, `slim` and `toggle` replaced by commands to save and switch views, and the skill |
| ADR-0008, where configuration lives | Holds; saved views are configuration, since deleting one loses a decision |
| ADR-0002, ADR-0004, ADR-0015 | Hold |

### Design documents and the plan

| Where | Change |
|---|---|
| [release-plan.md](release-plan.md) | v0.4's full views replaced; releases from v0.4 replanned |
| [mvp-roadmap.md](mvp-roadmap.md) | Phases 5 and 8 replaced; phase 7, formative signals, works through conditions |
| [research-lines.md](research-lines.md), [research-cli.md](research-cli.md) | Views and switching sections superseded; research keeps its dead ends |
| [views/](views/README.md) | `slim.core` and `slim.minimal` become the default and one shipped view under the new meaning; mockups per facet |
| [research-settings.md](research-settings.md) | Display settings questioned (P10); `slim.default` replaced by choosing a view |

### The code

| Where | Change |
|---|---|
| `internal/render` | Shows each item whose choice or conditions say so, fitted to the room by priority; a view becomes settings, not a layout |
| `internal/segment` | Segments belong to a facet and report which of their conditions are true |
| `internal/config` | The settings table gains facets off, each item's choice and conditions, presets and room; saved views |
| `cmd/luma-hud` | Commands to save and switch views; the skill |

### What stays

Everything about rendering in a short-lived process, collection under a
deadline, the harness snapshot and normalizing it, the settings file and
`set`, `unset` and `settings`, the model table, install, doctor and debug.
The resting line's content, model, context, the five-hour window and
branch, stays: it becomes the default.

## After review

1. Agree the principle, and add it to the design principles.
2. Settle the open questions, one at a time.
3. Change the requirements, then the glossary, with approval.
4. Supersede or rework the decision records.
5. Replan the releases from v0.4.

## Dead ends

Weighed on 2026-12-18 while reaching this proposal.

| Dropped | Why |
|---|---|
| Slim and full as two kinds of view | Two defaults, separate commands and reserved names for a distinction that is about time, not size |
| One flat list of views of any height, tabbed through | A tall view left up costs rows all session; it would grow an auto-return rule that rebuilds the split |
| Detail only printed on demand | Loses watching something change live, such as context filling |
| Checkboxes for every segment part | The "many options" path: the person decides what is best, and combinations multiply |
| A per-item "hide when" alongside a global "how early" | Two ways to say one thing, which can disagree |
| One list of levels, essential to critical | Mixes importance, which is fixed, with urgency, which changes: anything can become urgent whatever its importance |
| "Debug" for the third level | Debugging is about the tool, and `luma-hud debug` covers it |
| *Topic* for a facet | Safe, but plain; read a little like a forum |
| *Concern* | Invites intensity, "how concerned am I", which collides with depth and urgency; also means worry |
| *Feature* | Collides with the product's features and with Git's feature branches |
| *Category* | Claude Code's `/context` breaks context down "by category", which would sit inside the context facet |
| *Scope* | Claude Code groups its settings files by scope, and Luma HUD's install has scopes |
| *Module* | Starship's word for its segments, inviting the comparison this proposal moves away from; also Go modules |
| *Component* | The glossary explains segments as React components |
| *Focus* | Invites intensity, "how focused" |
| *Theme* | Collides with color themes |
| *Layer* | Collides with ADR-0008's configuration layers |
| *Overlay*, *panel*, *section*, *tab* | Display words; control is over content, not display |
| *Dial* | Good in conversation, but extra items do not fit a dial |
| Importance and urgency as two axes, filtered by a global "how early" | Replaced on 2026-12-18 by each item's never, always or relevant: importance became the default, urgency became conditions, and "how early" became presets |
| A scale per item: never, when critical, when warn, when relevant, always | Not every item has warn and critical; the branch never becomes critical. Replaced by *relevant* with each item's own conditions |
| A facet on or off, with checkboxes to add or remove items | Replaced on 2026-12-18 by each item's own choice and conditions |
| Steps or depths: a facet's few curated levels, one at a time, plus add-ons | Replaced on 2026-12-18 by on or off, a curated default, and checkboxes: more direct, and one shape instead of a mix of single choices and add-ons |
| *Aspect*, *subject*, *area*, *slice*, *lens*, *domain* | Each plainer, vaguer or colliding with something; *facet* is the most precise |
