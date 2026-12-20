# The agent interface: purpose

How a person changes Luma HUD by talking to their own agent, in their own
words: the `hud` skill that guides the agent, and the commands it runs.
Not a Claude Code subagent, which `.claude/agents/` defines.

Why it exists and what it must do. How it works is in
[design.md](design.md); the steps of this work in [work.md](work.md); the
questions and evidence in [research.md](research.md).

**First draft, 2026-12-19 (step 3b), for review area by area.**
Unmarked requirements the maintainer stated, in the brain dump or the
pivot's agreed guidelines (G1 to G12); *(proposed)* ones the agent
inferred.

## Requirements

Numbered AR, agent requirements, never reused (research, C7).

**Understanding the person**

| ID | Requirement | Check |
|---|---|---|
| AR1 | The agent works from a person's own words: most people do not know Luma HUD's words, such as model, effort, gauge or project folder, and fumble towards what they want. | Each scenario's phrasings include ones with none of Luma HUD's words. |
| AR2 | When a person's words fit more than one change, the agent asks, rather than guess (G6). | A scenario where the words fit two settings ends with a question, not a change. |
| AR3 | When a person asks what is possible, the agent shows their line with each piece named under it, then offers next steps that fit what they seem to want. Its words for each piece are plain; when someone does not follow, they ask, and the agent fills the gap. | The labeled line is drawn by Luma HUD, so every label sits under its piece. |
| AR27 | As a rule of thumb, not a hard rule, the agent offers two or three next steps that fit what the person seems to want: "are you trying to do this, or that?". When what they want is obvious, it proposes that one and asks whether it is right, offering more options if not. Less is more. | A scenario where the want is clear proposes one thing; an unclear one offers two or three. |

**Changing**

| ID | Requirement | Check |
|---|---|---|
| AR4 | The agent changes this session when the person says it is for now, temporary or for a bit; every session when they say everywhere, globally or for all sessions; and when they say neither, it changes this session, then asks whether they want it everywhere too: the least harm in the fewest turns, so no one finds out later that the AI changed something they did not mean. `luma-hud set` typed by hand still changes every session. Revises the agent's part of P3 and G1, with the maintainer on 2026-12-19. | "Hide it for now" changes only the session; "hide it everywhere" changes `config.toml`; "hide it" changes the session and asks. |
| AR5 | The agent says what it changed, the setting and what it was, and where: every session, this one, or a view (G1, G2). It usually shows the new line; sometimes the old and the new together, when comparing helps or the person asks; the old line still on screen above is enough. | Every change's reply names the key, the old and new value, and the scope, and usually the new line. |
| AR6 | The agent reverses its own changes, the latest first, when asked to undo or go back to normal (G7), by setting back the values it changed; no undo command for the MVP. | "undo that" after a change restores the old value. |
| AR7 | The agent never changes the line unasked; it may suggest (G8; proposal, *Who changes things*). | No scenario changes a setting the person did not ask for. |
| AR8 | The agent usually does what was asked. Only when it is confident there is a better way does it show what was asked for and its alternatives beside it, numbered, and ask which the person prefers, leaning to the least distracting (principle 3). Never alternatives for their own sake: many people do not know what is possible until they see it. | A plain request gets the change, no options; a request the agent can do better gets the request and an alternative, drawn side by side. |
| AR9 | Once it knows what the person wants, the agent can draw a few possibilities, whole lines, numbered, so the person picks one by its number; how many is the agent's judgment. What the person asked for is marked by an arrow; what the agent recommends is said in plain text under the choices, or as "(recommended)" beside one, if that does not crowd the line. | Each is drawn with `print --with`, changing nothing until picked. |
| AR10 | The agent recommends settings in the person's terms, and says why, such as "only when it's a problem" being `auto`. When something is already set as asked, it says so. | |

**Showing**

| ID | Requirement | Check |
|---|---|---|
| AR28 | The agent usually draws menus and choices from templates, one standard format per kind, and reaches for them first; they are tools in a toolbox, not rules: when a better way to show something fits what the person wants, it uses that, since no one can predict every way people will want to see things. The kinds: line options of a few lines; line options of many lines; color options, the line once with the ways to color it under it; menus, such as views and presets; and demonstrations. Numbers set apart so each line stands alone. Stated by the maintainer on 2026-12-19. | Two runs of the same ordinary menu look the same. |
| AR32 | The agent can demonstrate what a segment group does, not as a choice but to show it, such as how a long branch with a Jira-style key shrinks, drawn by `print --given`, the person's own line with the values that make the situation, such as a long branch, so a demonstration is always Luma HUD's real drawing. | A demonstration of a long branch prints the branch shortened as the Git design says. |
| AR33 | To keep a line from wrapping, the agent may draw it with sample values, such as a shorter branch or folder name, and says so when it does, so a sample is never mistaken for the person's own line. *(proposed: saying so)* | |
| AR29 | A line the agent prints looks as it would in the status line. The choices print in the same terminal as the status line, so wrapping mostly takes care of itself; the rule is no heavy dressing around a choice, nothing that pushes a line to wrap or parts a number from its line, without making it look bare either. Stated by the maintainer on 2026-12-19, to keep well known. | A menu of five one-line choices, at the terminal's width, wraps none of them. |
| AR31 | When the chat can show color, the agent draws each option in its colors. When it cannot, it draws the line once and lists the ways to color it underneath, never the same line twice pretending each is colored differently; and says the color shows in the status line once applied, or offers to apply it to this session as a preview, to keep or put back, noting it can be undone, so it is safe to try. Stated by the maintainer on 2026-12-19. | *Open:* whether Claude Code shows color in what the agent prints, to test. |
| AR30 | The agent works from knowledge of its own, how to use the commands, how to decide, and the style guide for menus and choices, not from the project's design documents. It lives in the skill, at the repository's root, so any agent that reads skills can use it. | The skill's folder holds everything the agent needs. |
| AR35 | The agent talks to people in plain words: each of Luma HUD's terms has the words the agent uses for it, in the skill's `vocabulary.md`, such as *your status line* for the composite and *an item* for a segment; a term people already know keeps its own word, such as *auto*, said with what it does, *only when it matters*; a test keeps it in step with the glossary. Agreed with the maintainer on 2026-12-19. | Every glossary term has a row in `vocabulary.md`, and every row a glossary term. |
| AR11 | The agent shows a change before making it when the change is big, unclear, or passes the preferred line max (C4). | Those scenarios run `print` before `set`. |
| AR12 | The agent can list every segment a person could add, each with what it shows and how it would look. | |
| AR13 | The agent can show what each area offers, such as Git's label or worktrees, each drawn as it would look. | |

**Explaining**

| ID | Requirement | Check |
|---|---|---|
| AR14 | The agent explains any piece of the line as a story, in one reply, covering what applies: what the piece is; what it is for, the goal of how it looks and the problem it solves; how it changes, and why; how it stays out of the way; then the numbers, second; and what to do, or an offer, when it fits. No limit on length: what needs saying, said like a person explaining a design they care about, not a list of settings. Stated by the maintainer on 2026-12-19. | An explanation of a color says what the color is for before any number. |
| AR37 | The agent names a color by what it means, warning or critical, and by the color the person actually sees, looked up from their settings, never assumed, always written as meaning then color in brackets: "warning (amber)", "critical (red)". It names colors in everyday words, such as yellow, red, light blue or bluish, never a paint-chart name. Stated by the maintainer on 2026-12-19. | A warning shown in a changed color is named by that color. |
| AR15 | The agent explains the two context windows when asked about context or compaction (G10). | |
| AR36 | When a person missed something, such as compaction coming, and asks for it to be more noticeable, the agent offers the levers it has: color on a bigger piece, warning earlier, another piece shown beside it; and recommends one. Raised by the maintainer on 2026-12-19. | |

**Fitting**

| ID | Requirement | Check |
|---|---|---|
| AR16 | The preferred line max is the agent's cue to check in: within it, the agent just makes a change; past it, including when the person asks for another line, such as "put Git on its own line", it applies the change in this session, shows the lines, names the setting plainly, assuming the person may not know it exists, and offers to keep it and make that many lines the setting, keep it just here as an exception, or put it back (G4; P24). With views, raising the max always asks: for this view only, saved into the view, or everywhere, the global setting. Stated by the maintainer on 2026-12-19. | The reply names the current setting and offers those three. |
| AR34 | The line max has two levels, from v0.6, as research-lines.md's *How limits work* says: a view's own, what the view is, which going past means a conversation about raising it; and everywhere, what the person usually likes, which a view may go past. Over the global one, the agent says so and offers: change the preference; make the composite smaller; or keep the composite, an outlier, which saves the view's own max, so working within it asks nothing more. Stated by the maintainer on 2026-12-19. | Over the preference, the reply offers those three; a kept outlier is not raised again until it grows. |
| AR39 | The two line maxes, everywhere's and a view's own, are hard for a person to see: nothing on the line shows them, and few know they exist. So when one is relevant, such as a view past the everywhere max, a check-in about lines, or the agent asking again about the same view, the agent explains the idea plainly: what each is, which one applies now and why, and that setting a view's own line max is how they stop the check-ins for that view. Not on every change. From v0.6. Stated by the maintainer on 2026-12-19. | A view past the everywhere max, with no line max of its own: the reply says what the everywhere max is, that the view may keep its own, and that keeping it stops the question. |
| AR17 | The agent helps a person who wants fewer lines: first a few ways to fit, each drawn as the whole line with what it drops, and asks whether any is good; if none is, the anatomy, with each piece's width, so they can choose piece by piece. Stated by the maintainer on 2026-12-19. | The first reply offers ways to fit, not the anatomy. |
| AR18 | The agent can move a segment group to a lower line (`starts_from_line`), as a widget on a dashboard (P41). *(proposed)* | |

**Views and presets** (v0.6)

| ID | Requirement | Check |
|---|---|---|
| AR19 | After a change, the agent offers to save it as a view, explaining what a view is, since most people do not know views exist. | |
| AR20 | When a view is loaded, the agent asks whether to save as a new view or overwrite it, showing the view that would be overwritten. | |
| AR21 | The agent lists the person's views and the presets together, and prints any of them on request without loading it. | |
| AR22 | When a person changes a setting while they have views, the agent asks whether it is for this view or others (G11). | |

**Looking after**

| ID | Requirement | Check |
|---|---|---|
| AR23 | The agent checks the setup with `doctor` when something looks wrong. To catch what it cannot see, it asks before turning on debug mode, saying it logs every update, folder paths and project names included, for an hour by default; once agreed, it may read the log. No reminder to turn it off: it ends on its own. Agreed with the maintainer on 2026-12-19. | |
| AR38 | The agent gives a word of caution, once per request, then does what the person says, when a change hides a warning showing now, turns a warning off everywhere, or sets a threshold so it never warns; not for ordinary hides. Agreed with the maintainer on 2026-12-19. | Hiding the cost gets no caution; hiding context while it is critical (red) does. |
| AR24 | The agent asks the person what only they can know, such as whether their font is a Nerd Font, before setting it (G12). | |
| AR25 | The agent can suggest a segment the person turned off when they ask about what it would show, naming it, never turning it on unasked (G8). | |
| AR26 | *After the MVP.* When the agent notices what the person is trying to do, such as working out how many tokens they are using, it suggests the two or three segments that would help, shows the line with them in, and asks; it never adds them unasked. | A conversation about tokens, with no mention of the status line, ends in a suggestion, not a change. |

## Problems it solves

- "I want to change the HUD, but I'm not sure how. What's possible?"
- "I don't know what any of these numbers are."
- "It takes two lines; help me get it back to one."
- "Make it quieter." *(proposed)*

## Goals

- The main way a person changes Luma HUD (principle 10; ADR-0021).
- Every change said aloud and reversible (proposal, *Who changes things*).
- A person who knows none of Luma HUD's words gets what they want.

## Non-goals

- Changing the line on its own, unasked (stages 2 and 3 of *Who changes
  things*: later, and maybe never).
- Being a settings menu: the person says what they want, and the agent
  finds the settings.
