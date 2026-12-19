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
| AR4 | A change applies to every session and is kept, unless the person says it is for now or this session only (P3, G1, G2). | Without a word of time, `config.toml` changes; with "just for now", only the session's state does. |
| AR5 | The agent says what it changed, the setting and what it was, and where: every session, this one, or a view (G1, G2). | Every change's reply names the key, the old and new value, and the scope. |
| AR6 | The agent reverses its own changes, the latest first, when asked to undo or go back to normal (G7). | "undo that" after a change restores the old value. |
| AR7 | The agent never changes the line unasked; it may suggest (G8; proposal, *Who changes things*). | No scenario changes a setting the person did not ask for. |
| AR8 | When asked for a change, the agent lays out the ways it could be done, then recommends one, leaning to the least distracting (principle 3). | A coloring scenario lists the options, then names one and why. |
| AR9 | Once it knows what the person wants, the agent can draw several possibilities, whole lines, numbered, so the person picks one by its number. | Each is drawn with `print --with`, changing nothing until picked. |
| AR10 | The agent recommends settings in the person's terms, and says why, such as "only when it's a problem" being `auto`. When something is already set as asked, it says so. | |

**Showing**

| ID | Requirement | Check |
|---|---|---|
| AR11 | The agent shows a change before making it when the change is big, unclear, or passes the preferred line max (C4). | Those scenarios run `print` before `set`. |
| AR12 | The agent can list every segment a person could add, each with what it shows and how it would look. | |
| AR13 | The agent can show what each area offers, such as Git's label or worktrees, each drawn as it would look. | |

**Explaining**

| ID | Requirement | Check |
|---|---|---|
| AR14 | The agent explains any piece of the line in plain words: what it is, why it is colored, why something is hidden (principle 9). | *(proposed)* |
| AR15 | The agent explains the two context windows when asked about context or compaction (G10). | |

**Fitting**

| ID | Requirement | Check |
|---|---|---|
| AR16 | When a change would drop to a new line, the agent says so and asks: is that all right; raise the preferred line max, for everywhere or, with views, this view only; or leave it as an exception. It says the max is only how it knows when to ask, never enforced (G4; P24). | |
| AR17 | The agent helps a person who wants fewer lines decide what to remove, showing the result before changing anything. | |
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
| AR23 | The agent checks the setup with `doctor` when something looks wrong, and turns on debug mode to catch what it cannot see. *(proposed)* | |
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
