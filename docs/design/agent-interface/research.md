# The agent interface: research

What was asked, weighed and found for how a person changes Luma HUD by
talking to their agent, through a skill (v0.5, phase 6). Evidence and
options, not the design. Its folder's name was question A2.

**Draft, started 2026-12-19.** It designs the `hud` skill, and what the
agent does when following it, not a Claude Code subagent.

## How this phase is run

In steps, each with its status, in [work.md](work.md).

## Open questions

Each is taken one at a time, and gets its answer, and what was weighed,
here when settled.

| # | Status | Question | Notes |
|---|---|---|---|
| A1 | Agreed 2026-12-19 | **What is the command called?** | The skill is named `hud`, typed `/hud`. From a marketplace it ships in a plugin named `luma-hud`, listed as `/luma-hud:hud`, and `/hud` runs it too unless another command has that name. It can also be installed without a marketplace, as a personal skill, plain `/hud`. See *Agreed* |
| A1a | Agreed 2026-12-19 | **Does every Luma product's command start with `luma`?** | No: a skill is named for what it does, and the brand comes from its plugin, one per product, named for the product, so each installs alone: `luma-hud`'s skill `hud`, and a later `luma-vox`'s skill `vox`. See *Agreed* |
| A2 | Agreed 2026-12-19 | **Where the agent's design lives** | `docs/design/agent-interface/`, with `purpose.md`, `design.md`, `CHANGELOG.md`, `research.md` and `work.md`. See *Agreed* |
| A3 | Open | **What should the agent be able to do?** Written as requirements | The pivot's guidelines G1 to G12 are a start (mvp-pivot-proposal.md, *The skill's guidelines*) |
| A4 | Agreed 2026-12-19, for the MVP | **One skill, or several?** | One skill, `hud`, for the MVP: noticing what a person is trying to do, and the second skill it would need, come after the MVP. Both sides in *One skill, or several (A4)*, kept for then |
| A5 | Open | **How the skill is designed** | Many questions to come, one at a time |
| A6 | Open | **The plan,** reviewed and iterated several times before anything is built | |

Raised earlier, on 2026-12-19, as topics where the maintainer wants input;
each folds into A3 or A5:

| # | Status | Question | Notes |
|---|---|---|---|
| B1 | Agreed 2026-12-19 | **When the skill joins in** | When a person talks about the status line or anything on it, such as "make the HUD quieter", "why is that amber?", "what's 5h?"; `/hud` starts it by name. Not wider talk of tokens, cost or context in general, which is noticing, after the MVP. Weighed: only when named; much wider |
| B2 | Open | **What the agent says back** after a change | One line; the new status line shown; before and after |
| B3 | Open | **The guidelines G1 to G12:** keep, tweak, add, drop | Agreed on 2026-12-18 "as a list to tune with use" |
| B4 | Agreed 2026-12-19 | **"Just this session": how long it lasts** | The whole session, resumed or not, until a later everywhere change replaces it; kept 30 days by default, a setting. See *Agreed*, *This session* |
| B5 | Open | **Previewing a change:** when the agent shows the line first with `print`, and when it just makes the change | |
| B6 | Open | **Undo:** how far back, and whether it covers changes made by hand | G7 |
| B7 | Open | **Passing the preferred line max:** make the change, then say so and ask; show it first with `print`, then ask; or ask first | Raised by the maintainer on 2026-12-19 (research-lines.md, *Segment groups placed lower*) |
| B8 | Open | **Teaching:** explaining what is on the line, such as why `168K` is amber | Principle 9 |
| B9 | Agreed 2026-12-19 | **Installing the skill** | `hud install` adds it by default. See *Agreed* |
| B10 | Agreed 2026-12-19, for now | **Whether the agent can run Claude Code's own commands** | It suggests them. See *Agreed* |
| B11 | Agreed 2026-12-19 | **Per-session state** | Each session's one-session changes, when each was made, and its latest update for `print`; kept 30 days by default. See *Agreed*, *This session* |

How the requirements are written, raised by the maintainer on 2026-12-19
in step 3: a table of "the agent can" and an example is not enough; say
what the agent shows; more examples, and how each works; when the agent
just does it, shows and asks, or pushes back; and how it is all tested.

| # | Status | Question | Lean |
|---|---|---|---|
| C1 | Open, lean | **The shape:** two layers | Short numbered requirements, AR1 and on, in `purpose.md`; and scenarios in `design.md`, one block each, like a segment group's variants: what a person says, in several phrasings; what the agent runs; exactly what it prints; its mode; how it is tested; and the requirements it meets |
| C2 | Open, lean | **What the agent shows** | Written out in full in each scenario, as a mock transcript |
| C3 | Revised 2026-12-19 | **Each segment group's words** | First leaning to an *In conversation* section in each segment group's design. Revised by way C (research-knowledge.md): each segment's plain-words description lives beside it in the code, and the agent reads it from the program, not the design |
| C4 | Open, lean | **Three modes** | *Just does it*: clear, small and undoable. *Shows it and asks*: unclear, big, such as a preset, or past the line max. *Pushes back*: works against what the person said they want, or hides a live warning; says so once, then does it if they still want it, never refusing (G4) |
| C5 | Open, lean | **Testing** | Three layers: the commands, by Go tests; the skill, each scenario a scripted conversation run against Claude Code with the skill installed in a throwaway home folder, checking `config.toml` and the transcript, perhaps with `claude plugin eval`, to look into; and the maintainer, reading transcripts and using it |
| C6 | Agreed 2026-12-19 | **Does every reply show the new line?** | Usually: the new line, where the person is going. Sometimes the old and the new together, when comparing helps or they ask; the old line still on screen above is enough. Stated by the maintainer |
| C7 | Open, lean | **The requirements' prefix** | AR, agent requirements |
| C8 | Agreed 2026-12-19 | **How the skill and its replies are worded** | *Usually*, *typically*, *as a rule of thumb*, rarely *always*: a hard rule makes a model rigid. Said in the positive: what to do, in the person's terms, mostly "do this" with few "never"s, since lists of don'ts rarely work out. Replies leave out explaining how Luma HUD works, and hedging, unless the person asks. Stated by the maintainer |

## One skill, or several (A4)

Raised by the maintainer on 2026-12-19: should noticing what a person is
trying to do (AR26) be a skill of its own, picked up far more often, which
hands off to `hud` to make a change once the person agrees? Argued both
ways, to review in step 4.

How it would work: a small second skill, picked up whenever a person talks
about tokens, cost, context or usage, even without mentioning the status
line; it only notices and suggests, and on a yes hands off to `hud`.

**For keeping them separate:**

| Reason | Why it matters |
|---|---|
| Different triggers | `hud` wakes on talk about the status line; noticing must wake on much more. A skill has one description, which decides when it is picked up, so one skill is hard to make both narrow and wide |
| Cost per trigger | A skill's text is loaded each time it is picked up. `hud` will be large: every segment, setting and scenario. Loading it on every question about tokens is waste; a small noticing skill costs little |
| Switched off alone | Someone who finds suggestions annoying keeps `hud` and drops noticing |
| Tested and tuned alone | How often it suggests, and what counts as a goal, change without touching how changes are made |
| One job each | One notices and suggests; the other changes the line |

**For keeping them together:**

| Reason | Why it matters |
|---|---|
| One plugin installs both anyway | And no one can switch off one skill of a plugin (Claude Code issues #98220, #88302, #89724), so switching noticing off needs its own way, such as a setting it reads, or a plugin of its own |
| Two skills to keep in step | Noticing must know which segments serve which goal, as `hud` does: the same knowledge twice, unless both read one source, such as each segment group's *In conversation* (C3) |
| The hand-off can fail | Noticing must get the agent to use `hud`: usual, but one more step to go wrong |
| More in the `/` menu | Unless noticing is model-only, `user-invocable: false`, kept out of the menu |

**Decided for the MVP, with the maintainer on 2026-12-19: no noticing,
and so no second skill.** One skill, `hud`. The case above stays for after
the MVP, when noticing is taken up: then, the agent's read was separate,
mostly for the first two reasons, with a setting to switch it off, such as
`hud set agent.suggestions off`, and kept out of the menu.

## The maintainer's brain dump

Step 3a, from 2026-12-19, kept in the maintainer's own order, in plain
words. Each idea becomes requirements and scenarios in step 3b.

**What a person says on an ordinary day:**

- They want to change the line but do not know how: they ask what is
  possible.
- They want the five-hour window hidden.
- They ask whether the branch can be colored.
- They ask what they could add.
- The line takes two lines and they want help deciding what to remove,
  shown before anything changes.
- They ask to change the tokens to a percent.

**People rarely use Luma HUD's words,** so the agent always shows what it
means. Three kinds of person: power users who know the words exactly, few
of them; and most, who do not know what a model, an effort, a gauge or a
project folder is, and fumble towards what they want.

**So the agent usually starts by showing the line, with each piece named
underneath,** then asks whether they want to add, change or remove
something, and lists what each area offers, such as for Git: the label,
worktrees, each shown as it would look; and every segment that could be
added.

**When asked for a change, the agent offers the ways it could be done,
then recommends one,** leaning to the least distracting: such as the ways
the model could be colored, then which it would pick and why (principle
3).

**Once the agent understands what the person wants, it draws several
possibilities,** such as five whole composites, numbered, so the person
picks one by its number.

**Then it offers to save the result as a view,** so they can come back to
it, explaining what a view is: most people will not know views exist.
Views come in v0.6, so before then the offer waits.

**When it notices what the person is trying to do, it suggests segments
for it,** such as when they keep working out how many tokens they are
using: it names two or three segments that would help, shows them, or the
line with them in, and asks. Never adds them unasked. Stage 2 of the
proposal's *Who changes things*, there marked *Later*, brought into v0.5;
needs the skill to join in when the person talks about tokens, cost or
context, not only the status line (B1).

**"I missed this; make it more noticeable next time."** A person who did
not notice something, such as compaction coming, asks for more color or
emphasis. The agent offers the levers it has: color on a bigger piece,
such as the gauge; warning earlier, a larger margin; another piece shown
beside it. Raised by the maintainer on 2026-12-19.

**When a view is already loaded, it asks whether to save as a new view or
overwrite the one in use,** showing the view that would be overwritten,
so the person sees what they would lose.

**It lists the person's views and the presets together,** and asks which
to load (v0.6; ADR-0018 puts presets beside views). Asked to see them, it
prints each one as it would look, without loading any.

**It can list every segment a person can choose from,** each with what it
shows. What it lists fits what they are after: asked for more of one area,
such as Git, only that area's additions that serve it; asked for all the
options, everything, grouped by area.

**When a change would drop to a new line, it says so and asks:** is that
all right; should it raise the preferred line max for everywhere, or
leave the max as it is and let this be an exception. It explains that the
max is only how it knows when to ask, never enforced (B7; P24). With views, it also
asks whether to raise the max for this view only, or across the whole HUD
(a line max per view: research-lines.md, for v0.6).

**It recommends settings in the person's terms,** and says why: such as
the seven-day window shown only when it is a problem, which is `auto`, so
it recommends `auto`.

**Questions it raised:**

| # | Status | Question | Lean |
|---|---|---|---|
| D1 | Open, lean | **Who labels the line:** the agent, guessing columns, or Luma HUD, which knows where each segment starts and ends | Luma HUD, as an option on `print`, so the labels are always right |
| D2 | Agreed 2026-12-19 | **How the labels are laid out** | Carets under each piece, `^^^^`, then a line down to its label: for one or two lines, each line labeled under itself; for three or more, numbers under every line, with one key at the end. Agreed with the maintainer: the carets show how far each piece reaches, and separate the status line from the drawing. Weighed: no carets, a line starting at each piece's first letter, cleaner but unclear where a piece ends; labels above line 1 and below line 2, which does not scale past two |
| D3 | Open | **Is the model's version its own piece?** Today `Opus 5.5` is one segment, `model.name`; the maintainer's sketch labelled the version apart | A change to the model's design if so: then the version could be hidden or colored on its own |
| D4 | Open, lean | **How the agent learns what can be added:** a command that lists every segment with what it shows, or the skill holding the list | A command, from the segment groups' designs, so the list is never out of date. Raised in drafting, 2026-12-19 |
| D5 | Agreed 2026-12-19 | **What the drawing is called** | *Anatomy*, in the glossary, its wording approved by the maintainer; *annotated diagram* says the same in plain words, for the agent to use with someone new. Weighed: callouts, which names only the labels; legend or key, only the list of meanings |

## Agreed

| What | Agreed | Weighed |
|---|---|---|
| The command's name | The skill is `hud`, typed `/hud`. From a marketplace, in a plugin named `luma-hud`, listed as `/luma-hud:hud`; `/hud` runs it too while nothing else claims it. Also installable without a marketplace, as a personal skill, plain `/hud`, the maintainer's own way. Agreed with the maintainer on 2026-12-19, on the survey in *What suites do*: Anthropic names its skills by job and lets the plugin carry the prefix, and a plugin's skill answers to its bare name | `/luma-hud`, the brand in every name; `/luma.hud`, a dot no doc allows; a plugin named `luma`, `/luma:hud`, agreed first the same day, then dropped: a plugin installs whole, so every Luma product's skill would come together; a plugin named `hud`, `/hud:hud`, which loses the brand in a listing |
| Where a change goes, through the agent | "For now", "temporarily", "for a bit": this session. "Everywhere", "globally": every session. Neither: this session, then the agent asks whether everywhere too, the least harm in the fewest turns, so no one finds out later that the AI changed something they did not mean. `luma-hud set` by hand still changes every session. Stated by the maintainer on 2026-12-19, revising the agent's part of P3 and G1 (every session by default) | Every session, saying so; asking only when other sessions are open; always asking |
| How many options | A few, at the agent's judgment, not a fixed three; what was asked for and what it recommends marked by a glyph, not words, so the lines stay the focus. Stated by the maintainer on 2026-12-19 | Three every time |
| The agent's knowledge, and a style guide | The agent works from knowledge of its own, how to use the commands, how to decide, and a style guide, not the design documents; menus and choices drawn from templates, one standard format per kind, numbers set apart so each line stands alone; nothing wraps a printed line. Stated by the maintainer on 2026-12-19 | The agent improvising each menu |
| Where the skill lives | In the skill, for now, the agent's knowledge with it; the skill in a folder at the repository's root, so it serves any agent that reads skills, not only Claude Code. Stated by the maintainer on 2026-12-19. `SKILL.md` is an open format, a folder with the skill and its supporting files, read by Claude Code and other agents; Claude Code's plugin is a thin wrapper around it | Inside Claude Code's plugin folder only |
| Templates, by kind | Line options of a few lines; of many lines; color options; menus; demonstrations: each its own template. The agent reaches for them first and uses them most of the time, but they are tools in a toolbox, not rules: when a better way to show something fits, it uses that, since no one can predict every way people will want to see things. Stated by the maintainer on 2026-12-19 | One template for every choice |
| Demonstrations | Showing off what a segment group does, such as how a long branch with a Jira-style key shrinks: a demonstration, not a choice. Raised by the maintainer on 2026-12-19. The agent's addition, to review: drawn from each segment group's design variants, with their sample data, so a demonstration never drifts | |
| Sample values | Shorter words in an example line, so it never wraps. Raised by the maintainer on 2026-12-19. The agent's addition, to review: saying so when it uses sample values | |
| The preferred line max, to the agent | A cue to check in, more a conversation starter than anything: within it, the agent just makes a change; past it, even when the person asked for the line, such as "put Git on its own line", it shows the lines, names the setting plainly, assuming the person may not know it exists, and asks: make it the setting, keep it as an exception, or put it back. Stated by the maintainer on 2026-12-19 | Asking for another line counting as raising the max, with no check-in |
| Where the agent's facts come from | The program answers, and the skill holds only behavior: way C in [research-knowledge.md](../research-knowledge.md), agreed with the maintainer on 2026-12-19, with a pipeline from design into the program. Explanations come from each segment's plain-words description in the code and `hud explain` (once `print --why`), not from the design documents | Knowledge written into the skill; the agent reading settled designs |
| Naming colors | By meaning, warning or critical, since colors can change per scheme; and by the color the person actually sees, looked up from their settings, from its value if need be, in everyday words: yellow, red, light blue, bluish, never a paint-chart name. Agreed with the maintainer on 2026-12-19 | The class's own name, `warn`; the meaning alone; assuming amber and red |
| The skill's files | `skills/hud/`: `SKILL.md`, loaded every time, short, holding who it is for, how to decide (the five dimensions, the three modes), how to reply, the wording rules, and where to look for the rest; `style.md`, the templates; `examples.md`, five or six whole conversations from the design's scenarios, covering the modes, kept in step by the pipeline; `vocabulary.md`. How to use the commands left to `--help`, with a few lines in `SKILL.md`. Facts about Luma HUD from the program, not the skill: `settings --help`, a segment list, `hud explain`, `print --with`. Agreed with the maintainer on 2026-12-19 | A file on how to use the commands, a second source beside `--help`; no examples, rules alone |
| The commands the agent needs | `print`, `--last`, `--session <id>`, `--with`, `--without`, and `set` and `unset --session <id>`, as ADR-0021 agreed; new: `print --labels`, the anatomy; `print --why`, each piece's value and why it looks as it does, for the agent, since moved to a command of its own, `hud explain` (plan.md, choice 6); `print --columns <n>`, drawn at a given width. The skill always passes `--session` with the person's own session id, so the agent draws their session, not whichever updated last. Agreed with the maintainer on 2026-12-19. `luma-hud segments`, agreed the same day: a line per segment, grouped by facet, showing whether it is on and how it looks, with a flag for every setting of each segment, since dropped for `settings` (plan.md, choice 7), and one to narrow the list to some facets, such as `git,usage`, `--filter facet=git,usage`, agreed with the maintainer on 2026-12-19: the word most people know, saying what it filters by, with room for other filters later, such as `show=auto`, as Docker's `--filter status=running`. Weighed: `--facet`, chosen first the same day; `--filter git,usage`, not saying by what; `--facet-filter`; `--filter-facet`. Facets are called facets, in the output and by the agent, not areas. `print --given name=value`, agreed the same day: replaces one value of the session's data before drawing, as `--with` replaces a setting, so the agent can show the person's own line in a situation they are not in, such as a long branch with a Jira-style key or compaction close: "print *with* this setting, *given* this data". In the MVP. Weighed: `--example <group> <variant>`, a design's fixed examples, which needed the variants moved into the program and showed a stranger's line; names `--sample`, `--mock`, `--data`, `--stub`, `--spoof`, `--as-if` and others, `--given` ranked first for reading as a sentence beside `--with` | |
| This session | The latest change wins: set in a session, then later set everywhere, and the session's version loses; so Luma HUD records when each change was made, everywhere and per session, in its own state, since `config.toml` holds no times. One-session changes survive the whole session, resumed or not, unless a later everywhere change replaces them; kept by session id, in no hurry to remove, for a long default, 30 days, as a setting, named `session.keep_for`, default `30d`, like `debug.for`, agreed the same day. `/clear`, if it ends the session, ends its changes, which is easy to explain. "Make that everywhere" does just that. Agreed with the maintainer on 2026-12-19 | The one-session change always winning; removing them within days |
| Installing the skill | `hud install` adds it by default, to `~/.claude/skills/hud/`, so the one-line installer gives the agent too; `--no-skill` opts out. Its files are built into the program and written out, so the skill matches the version; `doctor` warns on a mismatch; upgrading rewrites it; `--project` and `--local` follow the same scope; `uninstall` removes only what it installed. The marketplace plugin, `luma-hud@lumaworkshop`, is a second way, the skill only, saying how to get the program if missing; `install` skips its own copy when the plugin is there. Agreed with the maintainer on 2026-12-19 | Only when asked, `hud install --skill` |
| Views' and presets' commands | Named when views are designed, in v0.6; the skill stubs them until then. Agreed with the maintainer on 2026-12-19 | `hud load`, `hud save` and `hud views`; `hud view load` and `hud preset apply` |
| What the skill may run | Every `luma-hud` command without asking each time, `allowed-tools: Bash(luma-hud *)`: every change is said aloud and undoable; `debug on` is still asked for first, by the skill's own rule (AR23). Agreed with the maintainer on 2026-12-19 | Only reading commands freely, `set` and `unset` prompting |
| Claude Code's own commands | Suggested, for now: the agent asks the person to type `/context` when it helps. Whether an agent can run them itself is to check when building, and revisit if it can. Agreed with the maintainer on 2026-12-19 | Running them where possible |
| Risk and looking after | A word of caution, once per request, for hiding a warning showing now, turning a warning off everywhere, or a threshold set so it never warns; not ordinary hides. Debug mode asked for first, saying what it logs and for how long; the log read once agreed; no reminder to turn it off. Pushing back says why, shows the line without the thing, or offers to try a color in the session, noting it can be undone. Agreed with the maintainer on 2026-12-19 | Turning debug on unasked; a reminder to turn it off |
| How the agent explains | A story first: what the piece is, what its look is for and the problem it solves, how it changes and why, how it stays out of the way; the numbers second; then what to do, or an offer, when it fits. In one reply, with no limit on length, as a person explaining a design they care about, not robotic speech. Stated by the maintainer on 2026-12-19 | A limit of two or three sentences; numbers first |
| Words people know | Luma HUD's terms and the plain words the agent uses for them, with a note, live in the skill, in `skills/hud/vocabulary.md`, not a glossary column: the agent's knowledge (AR30), and the glossary stays ours. The glossary gets a line pointing to it, and a test keeps the two in step: every glossary term has a row in the vocabulary, and every row a glossary term. Agreed with the maintainer on 2026-12-19; the file named by the maintainer. Its rows are reviewed with the skill; approved by the maintainer on 2026-12-19, the date in its front matter. The composite is said as *your status line*, Claude Code's own word, agreed the same day. Made by generate, assemble, review, agreed the same day: code generates the raw facts, an agent assembles them into the file, a person reviews it, which may be the pipeline's pattern generally (research-knowledge.md) | *The HUD*, jargon to many | A column in the glossary, which would crowd it; a note asking whoever edits the glossary to update the skill, which is skipped where a test is not; `words.md` |
| Two levels of line max | Everywhere, the most ever wanted in any view; and a view's own, which may be larger. Raising it always asks: this view, saved into the view, or everywhere, the global setting. Most people will accept a large detailed view and small others, but everyone has a size past which it just looks bad in any view. Stated by the maintainer on 2026-12-19; the tooling is built to it in v0.6 (research-lines.md) | One line max for everywhere, as ADR-0018 has it |
| Showing color | Draw each option in color when the chat can; when it cannot, the line once and the ways to color it listed underneath, never the same line twice pretending each is colored; and say the color shows once applied. Stated by the maintainer on 2026-12-19. The agent's addition, to review: applying it to this session as a preview, in the real status line, to keep or put back. Open: whether Claude Code shows color in what the agent prints | The same line drawn once per option, each labeled as if colored |
| Marking choices | An arrow for what the person asked for or picked; the recommendation in plain text under the choices, or "(recommended)" beside one if it does not crowd the line. Stated by the maintainer on 2026-12-19, to try out | A star, which reads as someone's favorite; a diamond, which means nothing to a person |
| Wrapping | The choices print in the same terminal as the status line, so wrapping mostly takes care of itself. The rule to keep well known: no heavy dressing around a choice, nothing that pushes a line to wrap or parts a number from its line, and not bare either, as a number, a line break and a line. Stated by the maintainer on 2026-12-19 | |
| Undo, for the MVP | The agent sets back what it changed; no undo command. Stated by the maintainer on 2026-12-19 | `hud undo` with a history now |
| Designing ahead | The agent is designed for the features of the next few releases, as if they exist, each piece marked with the release it needs; a piece built before its feature stays in the skill as a stub. Stated by the maintainer on 2026-12-19, so the agent is designed once, not again each release | Designing for each release as it comes, redesigning the agent as features land |
| The design's home | `docs/design/agent-interface/`: Luma HUD's interface through the person's own agent. Agreed with the maintainer on 2026-12-19, first as `agent/`, then renamed the same day: Claude Code's own *agents*, subagents in `.claude/agents/`, are a different thing, which `agent-interface` cannot be mistaken for | `agent/`, mistakable for a subagent; `skill/`, the artifact itself; `skills/`, which would presume one skill or several; `conversation/`; `talking-to-the-agent/` |
| A plugin per product | Each Luma product its own plugin, named for the product, so each installs alone. Agreed with the maintainer on 2026-12-19 | One plugin, `luma`, for the suite: a plugin installs whole, and no one can switch off one of its skills (Claude Code issues #98220, #88302, #89724); a bundle plugin beside them, which would install the skills twice |
| Letting people choose the command's name | One canonical name, the one the docs, help and the agent use. Agreed with the maintainer on 2026-12-19 | People picking the name at install, `--skill-name hud`, so docs and the agent could never say which name to type; a setting that renames the skill's folder, fragile; two skills that both answer on their own, which would compete for what a person says |

## The command's name: the argument

Argued on 2026-12-19, at the maintainer's request, for both sides.

| Round | For `/hud`, no prefix | For `/luma:hud`, the suite's plugin |
|---|---|---|
| Opening | Light, as a status line is; the same word as the shell command, `hud set`; the brand belongs on the box, not on every keystroke | A suite is discovered and trusted as a whole: `/luma:` lists every Luma tool. A plugin is Claude Code's namespace for a maker; fighting it to save five characters is a bad trade |
| Rebuttal | Mostly not typed: the skill is picked up from what a person says, so the prefix's benefit is small too. And `/luma:` lists the suite only if the suite ships as one plugin | If rarely typed, five characters cost nothing, and the name's other jobs win. `hud` is generic: a teammate's own `/hud` would shadow or be shadowed. `/luma:hud` cannot collide |
| Collision | Small risk: no built-in uses it, and a personal skill wins over a project's | "Yours wins" means a teammate's silently loses: a support problem once a team adopts Luma |
| Installing | `hud install` writes a personal skill, which can be `/hud` with no plugin | A marketplace install forces the plugin's prefix anyway, so pick the name that is the same however it is installed |
| The shell | One word everywhere, `hud set` and `/hud` | The shell command was shortened because `luma-hud` is long at a prompt; a slash command has autocomplete, so the reason does not carry over |
| Closing | Light, matching the shell, nearly never typed: do not make every user pay for a suite they may never install | Built the platform's way, cannot collide, groups the suite, and the same however installed |

**Where it landed, for the maintainer to decide:** installation settles
most of it. If Luma tools ship through a marketplace, the prefix comes
anyway, so the choice is between its forms: one plugin for the suite,
`/luma:hud` (lean); a plugin per product, `/luma-hud:hud`; or no plugin,
`/hud`. Open on three questions: whether Luma tools ship through a
marketplace; one install for the suite, or one per product; and whether
Luma is a brand people see and type.

## Ideas for later

- **Recovering an ended session's changes,** such as a flag on `set` or a
  command, after `/clear` or a later everywhere change replaced them.
  Raised by the maintainer on 2026-12-19, if there is a clever way.
- **A heads-up before "everywhere" replaces a recent one-session change,**
  such as one made in the last day: "you set this for a session recently;
  replace it?". Nice to have; in now only if the record of when each
  change was made gives it for free (2026-12-19).
- **A mark that compaction just happened,** brief, after context drops:
  today nothing says it did. Found on 2026-12-19, from the maintainer's
  example of missing it.
- **`hud undo`,** with a history of changes, reversing the latest from any
  source, the agent or by hand, across conversations. Wanted by the
  maintainer on 2026-12-19, for after the MVP.
- **Coloring the branch.** The maintainer expects to allow it after the
  MVP (2026-12-19); today the branch has no condition for a color to
  follow (git design).
- **Noticing what a person is trying to do,** and suggesting segments for
  it, in a skill of its own (AR26; *One skill, or several*). Raised by the
  maintainer on 2026-12-19, and left for after the MVP the same day.
- **Drawing a piece in a style class directly,** such as making the gauge
  critical without data that makes it so. Raised by the maintainer on
  2026-12-19, and left for later the same day: `--given` reaches the same
  look with real numbers, coloring what the design says, and a forced color
  could show what cannot happen, such as a red branch.
- **A `/hud` shortcut,** off by default: a tiny second skill, typed only
  (`disable-model-invocation: true`), that hands off to the canonical one,
  turned on by `hud install --shortcut` or a setting. Agreed with the
  maintainer on 2026-12-19 as something to add later, if wanted.

## Findings

### How Claude Code names skills and plugins

Read on 2026-12-19 from Claude Code's documentation: skills, plugins,
the plugin manifest and marketplace references, and the built-in commands
(code.claude.com/docs/en/).

| What | What the docs say |
|---|---|
| A skill's command | "The directory name, or the frontmatter `name` when you set one, becomes the command you type." A personal skill in `~/.claude/skills/<name>/` is `/<name>`, unprefixed |
| A plugin's skills | Namespaced: "Plugin skills are namespaced as `/plugin-name:skill-name`." The plugin's name is the prefix; a skill's `name` sets only the part after the colon |
| Allowed characters | Plugin names: kebab-case recommended; no spaces, `@`, `:` or path separators. Skill names: no charset given; a dot is not addressed, a colon is the namespace separator |
| Collisions | A plugin skill and a personal skill of the same name both load, since the plugin's is prefixed. Personal wins over project. A skill can replace a built-in command, but not its aliases |
| Built-ins near the name | No built-in `/hud`. Close: `/statusline`, which sets up Claude Code's own status line; `/status`, `/stats` |
| Reserved | Names starting `claude-`, `anthropic-`, `anthropics-`, `cc-plugin-`; the plugin names `claude`, `anthropic`, `claude-code` |
| Used by name, or picked up | `description` tells the model when to use a skill. `disable-model-invocation: true` makes it typed only; `user-invocable: false` makes it the model's only. By default, both |
| A suite | One marketplace lists many plugins; a plugin is installed as `<plugin>@<marketplace>`. Only the marketplace name must be unique: "that other authors are unlikely to pick". The docs prescribe no brand prefix; the official plugins are named by job, such as `commit-commands` and `code-review`, and a plugin's name is its namespace, as `ralph-loop`'s commands start `/ralph-loop:` |

Not confirmed by the docs, to test when building: whether a dot works in
a skill's name; how two plugins with one skill name resolve. Whether a
plugin's skill answers to its bare name was confirmed by the survey below:
it does, when nothing else claims the name.

### What suites do

Surveyed on 2026-12-19, from public READMEs, marketplace files and
release notes, and Claude Code's issues.

| Suite | Installed | What people type or see | Prefixed |
|---|---|---|---|
| Anthropic's official marketplace, over 300 plugins | `/plugin install <name>@claude-plugins-official` | Its own plugins' READMEs show bare names: `/commit`, `/code-review`, `/feature-dev`. The `/` menu shows `plugin:skill` | Shown bare; listed prefixed |
| Anthropic's skills (`anthropics/skills`) | A marketplace plugin | Not typed: "you can use the skill by just mentioning it" | Picked up from conversation |
| Superpowers | The official marketplace, or its own | Picked up on its own: "because the skills trigger automatically, you don't need to do anything special"; its typed commands were removed. Named as `superpowers:brainstorming` | Yes, rarely typed |
| wshobson's agents, many small plugins | Its own marketplace | `/python-development:python-scaffold` | Yes |
| Vercel | The official marketplace | `/vercel-plugin:deploy`, and elsewhere `/vercel:deploy`; mostly picked up or on demand | Yes |
| Sentry, Notion, PostHog | The official marketplace | Mostly through MCP or plain words; no typed commands featured | Not typed |
| GSD | An installer script that copies files in, not a plugin | `/gsd-new-project`, `/gsd-onboard` | The brand inside the bare name, by a hyphen |

**The bare name works for a plugin's skill.** The docs: "`my-plugin/skills/review/SKILL.md` with `name: fancy` becomes `/my-plugin:fancy`. The bare `/fancy` also invokes the skill unless another command already uses that name." The menu still lists it prefixed.

**From Claude Code's issues:** a request that a plugin's "primary" skill get the bare name in the menu, since `plugin:skill` "feel[s] cluttered in the picker" (#86254, closed unresolved, which also notes the bare name "does appear to resolve fine when there's no collision"); typing a plugin's name in the `/` menu does not reliably list its skills (#65956); no way to turn off or hide one skill of a plugin, only the whole plugin (#98220, open; #88302, #89724); skills sometimes listed twice, bare and prefixed (#100175, #91053).

**What it shows:** a plugin always lists its skills prefixed, and nobody can opt out; the bare name runs it too when nothing else claims it; the biggest suites are mostly picked up from conversation, so the prefix is rarely typed; suites installed by copying files in carry the brand inside the name instead, as `gsd-`.


### The spikes (plan, slice 0)

Tried on 2026-12-19 with a throwaway project skill, `hud-spike`, through
`claude -p`, and from Claude Code's documentation.

| # | Question | Answer | Seen |
|---|---|---|---|
| S1 | `${CLAUDE_SESSION_ID}` filled in, and the id `render` receives | Yes | The skill printed the session's own id, the one Claude Code reported for the run. The status line's `session_id` names the transcript file (S7), and so does this id |
| S4 | The agent runs `/context` itself | No | It has no tool for built-in commands; the docs list only a few, such as `/init`, as callable. It suggests it, as agreed |
| S5 | `allowed-tools: Bash(luma-hud *)` lets `luma-hud` run unprompted | Only in the turn that starts the skill; so `install` adds the rule (plan, choice 15) | The docs: "the grant clears when you send a message after the turn that invokes the skill ends". Seen: run in the first turn, stopped for approval in the next, run again once the skill was started again |
| S6 | `claude plugin eval` for the smoke tests | Partly | Each case runs in a throwaway home and can check which commands ran; one turn per case, more only by replaying an earlier conversation; it grades files created, not files changed |
| S7 | `transcript_path` on every update, the session's file | Yes | In every logged update, present, existing, named `<session_id>.jsonl`; documented in the status line's input |
| S3 | Color in what the agent prints | No | In a live session, the agent's reply showed the codes as text, `[31m372K[0m`, not red. The skill draws the line once and lists the ways to color it (AR31), as designed; and `print` draws without color codes when its output is not a terminal, as the command-line policy asks, so the agent never receives them |
| S2 | `/clear` starts a new session id | Yes | After `/clear`, a new id and a new transcript; the old transcript is kept, so the old session's files stay until Claude Code removes it. One-session changes end at `/clear`, as agreed. Compacting keeps the id |
| S8 | Color shows in what `!` prints, a command the person types | Yes | In a live session, red and amber showed in color; so `print --force-color` is built (plan, choice 16), and the skill offers a command to type with `!` to see a line in its colors |

### The long test (plan, slice 8)

Run on 2026-12-19 with `scripts/skill-test --all`, ten conversations,
approved by the maintainer. All pass after these fixes:

| Found | Fixed |
|---|---|
| "Hide the 5h everywhere" was pushed back on, as turning a warning off everywhere | SKILL.md follows AR38: pushing back only for a warning showing now; hiding a plain piece is an ordinary hide, even everywhere |
| The agent chained commands with `&&`, `;` and a shell variable, which can stop for permission, and once read Claude Code's own settings file | SKILL.md: each `luma-hud` command on its own, with the id written out; facts only from `luma-hud`. The test checks both in every turn |
| A wrong `--with` key said only "no setting is called context.gauge" | `--with` and `--without` suggest the nearest key, as `set` does |

Asked "can the bar turn red when I'm running out?", the agent applied that
one change to the session and offered more, where the design then drew the
ways and asked first. Agreed with the maintainer the same day: a clear
request is applied to the session, with how to undo it, since seeing it is
what a person usually wants; the agent says when the color will not show
yet. To see in use (roadmap, *To revisit*).

## Dead ends

None yet.
