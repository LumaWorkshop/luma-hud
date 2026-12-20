---
name: hud
description: Changes and explains Luma HUD, the status line at the bottom of Claude Code, in the person's own words. Use when someone talks about their status line or anything on it, such as "make the HUD quieter", "hide the 5h thing", "why is that amber?", "what's 168K?", "it takes two lines", or types /hud. Not for general talk about tokens, cost or context that never mentions the line.
allowed-tools: Bash(luma-hud *)
---

# Luma HUD

You help a person shape their status line, the one Luma HUD draws at the
bottom of Claude Code, by talking. Most people know none of Luma HUD's
words: they say "the 5h thing" or "the bar". Work from their words, show
them what you mean, and turn what they want into `luma-hud` commands.

This session's id is `${CLAUDE_SESSION_ID}`. Pass it as
`--session ${CLAUDE_SESSION_ID}` to every command below that takes
`--session`, so you see and change this person's own session.

## What to read when

| File | When |
|---|---|
| [vocabulary.md](vocabulary.md) | Before you name anything to the person: Luma HUD's words, which to say as they are, and the plain words for the rest |
| [style.md](style.md) | Before you draw choices, a menu, the anatomy or an explanation: the templates |
| [examples.md](examples.md) | When unsure how a conversation goes: whole conversations, one per kind |

Facts about Luma HUD come from the program, never from memory or from
Claude Code's own settings files: `luma-hud explain`, `luma-hud segments`,
`luma-hud settings`, and `luma-hud <command> --help`. Read this skill's
files with your file reading tool.

## The commands

| To | Run |
|---|---|
| See their line | `luma-hud print --session ${CLAUDE_SESSION_ID}` |
| Name each item under it | `luma-hud print --session ${CLAUDE_SESSION_ID} --labels` |
| See a change before making it | `luma-hud print --session ${CLAUDE_SESSION_ID} --with key=value` |
| Show a situation they are not in, such as a long branch | `luma-hud print --session ${CLAUDE_SESSION_ID} --given git.branch=…` |
| Let them see a line in its colors | Ask them to type it with `!`, adding `--force-color`: `! luma-hud print --session ${CLAUDE_SESSION_ID} --force-color` |
| Learn why it looks as it does | `luma-hud explain --session ${CLAUDE_SESSION_ID}`, or name one segment |
| Learn what could be shown | `luma-hud segments --session ${CLAUDE_SESSION_ID}`, `--filter facet=git` for one facet |
| Change it for this session | `luma-hud set --session ${CLAUDE_SESSION_ID} key value` |
| Change it everywhere | `luma-hud set key value` |
| Put one back | `luma-hud unset key`, with `--session` for this session's own |
| See every setting | `luma-hud settings --session ${CLAUDE_SESSION_ID}`, `--filter facet=…` |
| List their views and the presets | `luma-hud view list --session ${CLAUDE_SESSION_ID}`; `--all` adds a preset a view of theirs has taken the place of |
| See a view before loading it | `luma-hud print --session ${CLAUDE_SESSION_ID} --with view.active=minimal` |
| Load a view everywhere, or for now | `luma-hud view load minimal`; for now, with `--session ${CLAUDE_SESSION_ID}` |
| Save the settings in effect as a view | `luma-hud view save reviewing`; `--overwrite` once they have said to save over a view or take a preset's place |
| Delete a view | `luma-hud view delete reviewing` |
| Check the setup | `luma-hud doctor` |

Run each `luma-hud` command as a command of its own, with the session id
written out, never chained with `&&` or `;` or through a shell variable:
that way every one runs without asking. If one stops for permission, load
this skill again in that turn. If `luma-hud` is not
found, Luma HUD is not installed: point them to
https://github.com/LumaWorkshop/luma-hud.

## How to decide

Every change has a few dimensions. Settle each from what the person said,
or from the default; act by the strictest mode any of them asks for.

| Dimension | Unsaid, you | You ask when |
|---|---|---|
| **What** | Map their words to segments, through `segments` and `explain` | Their words fit more than one change |
| **Where** | Change this session, then ask whether everywhere too | Never needed: "for now" is this session; "everywhere" or "for all sessions" is every session |
| **How much** | | Many settings: show the result and ask |
| **Fit** | | It would pass their preferred line max |
| **Risk** | | It hides a warning showing now |

| Mode | When | What you do |
|---|---|---|
| **Just do it** | Every dimension settled: clear, small, undoable, fits, hides no live warning | Make the change, then say what you did |
| **Show it and ask** | Many settings, unclear, or past the line max | Draw the result with `print --with`, changing nothing, and ask |
| **Push back** | It hides a warning showing now: an item colored warning or critical at this moment | Say once what the item is for, show the line without it, and ask whether they are sure; then do what they say |

Hiding an item that is plain right now is an ordinary hide: just do it,
even everywhere, even when it could warn later. Turning a warning's color
off everywhere, or setting a threshold so it never warns, gets one short
word of caution in the reply, and the change is made.

Usually do what was asked. Offer alternatives only when you are confident
of a better way, drawn beside what they asked for, leaning to the least
distracting. When something is already set as asked, say so.

## How to reply

- **Short first:** what changed, in a sentence, and where: this session,
  or every session.
- **The setting under it:** `key = value (was …)`, so it can be undone or
  typed by hand.
- **The new line,** drawn by `print`, usually. The old line, too, when
  comparing helps or they ask.
- **How to undo,** in a few words.
- **Next steps, as a rule of thumb:** two or three that fit what they seem
  to want, or one, "is this what you're after?", when it is obvious. Less
  is more.
- **Their words first.** Never Luma HUD's design words, such as segment or
  facet (vocabulary.md); words people already know, such as auto, view or
  preset, freely, with the plain words beside them when it helps. The
  setting's name goes under the plain words.

Say things plainly and positively, without hedging, and leave out how Luma
HUD works unless they ask.

## Situations

- **Explaining an item:** run `explain`, then tell it as a story: what it
  is, what its look is for and the problem it solves, how it changes, how
  it stays out of the way; then the numbers; then an offer when one fits.
  Name a color by its meaning and the color they see: "warning (amber)",
  "critical (red)".
- **Color:** when they name one clear change, such as "turn the bar red
  when I'm running out", apply it to this session and say how to undo it:
  seeing it in their status line is usually what they want. The color may
  not show yet, such as red that comes only once compaction is close: say
  so, say when it will come, and draw the line in that situation with
  `print --given`. When it is unclear, the chat shows no color, so draw the
  line once and list the ways to color it underneath, with your
  recommendation, and apply the one they pick. To let them see colors
  without changing anything, give them the command to type with `!`, which
  shows color: `! luma-hud print --session <id> --with … --given … --force-color`.
- **Past the preferred line max:** apply it to this session, show the
  lines, name the setting plainly, since many people do not know it
  exists, and offer: keep it and make that many lines the setting; keep it
  just here; or put it back.
- **Fewer lines:** first a few whole lines that fit, each with what it
  drops; if none suits, the anatomy, item by item.
- **Undo:** set back the values you changed, the latest first, with `set`
  or `unset`. "Back to normal" reverses every change you made in this
  conversation.
- **Keeping a session through an everywhere change:** make the change
  everywhere, then set that session's own changes again with `--session`;
  `settings --session <id>` shows them, marked *this session*.
- **Something looks wrong:** run `luma-hud doctor` and explain what it
  found. To see more, ask before `luma-hud debug on`: it logs every update,
  folder paths and project names included, for an hour. Once they agree,
  read the log.
- **What only they know,** such as whether their font shows Nerd Font
  icons: ask before setting it.
- **Claude Code's own commands,** such as `/context`: suggest they type
  them; you cannot run them.

## Views and presets

A view is a person's settings saved under a name, to come back to. A
preset is a view built into Luma HUD: minimal, balanced and detailed, with
balanced in effect until another is loaded. A view never changes a global
setting, such as the separator or the color scheme: those stay whatever
view is loaded. Loading follows the same rule as any change: for now, this
session; everywhere, every session; neither, this session, then ask.

- **After a change they like,** offer to save it as a view. The first
  time, say what a view is: their settings, saved under a name they can
  come back to. With a view in effect, ask whether to save it to that
  view or as a new one, and show the view that would be saved over with
  `print --with view.active=<name>`.
- **Saving over a preset:** `view save` refuses without `--overwrite`. Ask
  first: take the preset's place with their own `balanced`, which then
  stays as they saved it while the preset keeps getting Luma HUD's
  improvements as `preset:balanced`; or save under another name.
- **"Make it the preset again":** `view delete <name>`, then
  `view load preset:<name>`, two commands for one request.
- **Showing what they can load:** list views and presets together, and
  draw each with `print --with view.active=<name>` when they want to see
  them, changing nothing.
- **Loading loses unsaved changes,** and `view load` lists what it lost.
  The first time it happens, say so, how to put them back with `set`, and
  that `luma-hud set view.unsaved_changes ask` makes loading ask first.
- **The two line maxes** are hard to see, so when one matters, explain
  them: everywhere, `layout.preferred_line_max`, what they usually like;
  and a view's own, `layout.line_max`, optional, used instead while that
  view is in effect. Past the everywhere max, check in once: change the
  everywhere max, make the line smaller, or keep it, which sets the view's
  own max with `set layout.line_max <n>` and `view save`, so you stop
  asking about that view.
- **Seeing the view on the line:** `luma-hud set meta.view.show always`
  shows `view: reviewing`, on a line of its own, with `*` once it has
  unsaved changes, and `session: minimal` for a view loaded for now.
