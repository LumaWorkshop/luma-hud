---
type: decision
title: The command line, and the skill that drives it
decided: 2026-12-18
stage: draft
supersedes: ADR-0016
reopen_trigger: render cannot meet R7 because of the command-line library; the skill cannot pass its session as documented; or the command set grows past what the style guide's groups can hold.
---

# ADR-0021: The command line, and the skill that drives it

## Summary

`luma-hud` stays on Cobra, under ADR-0016's three conditions. A person
changes the HUD mostly by asking the agent, through a skill that runs
`luma-hud` commands; the same commands work by hand. Changes apply everywhere
unless `--session` names one session. `print` shows what `render` shows,
or what a change would show, without changing anything. The commands for
full and slim views are dropped.

Supersedes ADR-0016, whose later commands served slim and full views. What
ADR-0016 decided about Cobra, `install`, the fallback, exit codes and
messages carries over unchanged. Agreed with the maintainer on 2026-12-18,
through [mvp-pivot-proposal.md](../design/mvp-pivot-proposal.md).
Amended 2026-12-19 with the agent interface's plan
([plan.md](../design/agent-interface/plan.md)): how one-session changes
are kept, `explain`, `segments`, and more of `print`.

## Problem

ADR-0016 planned `hud toggle`, `hud full`, `hud slim` and `hud print [view]`
for slim and full views, now replaced (ADR-0017, ADR-0018), and left open
which session a command typed in a shell acts on. The new model needs
commands for changing settings for everywhere or for one session, for seeing
a change before making it, and for views and presets; and a way for the
agent to run them.

## Decision

**Carried over from ADR-0016, unchanged**

- Cobra, with commands built in functions, no package-level command
  variables and no `init()`; help in the style guide's own format; `render`
  measured against R7.
- `render`, `install`, `uninstall`, `doctor`, `help`, `--help`,
  `--version`, and `debug on`, `off` and `status`, as they are.
- `install`'s scopes, its `$HOME`-relative path, the not-installed fallback,
  and refusing another status line unless `--replace`.
- One set of exit codes: 0 fine; 1 refused, or problems found; 2 could not
  run. `render` always exits 0. Messages name `luma-hud`; examples a person
  types use `hud`.
- The bare command prints help.

**Changing settings**

- **`set`, `unset` and `settings`,** as built in v0.3, change your
  `config.toml`: every session.
- **`--session <id>` makes a change for one session only.** Without it, a
  change applies everywhere and is kept (proposal, P3).
- **A one-session change is kept in a file of its own,** named by the
  session's id, in the state folder: `sessions/claude-code/<id>.toml`, in
  `config.toml`'s own keys, with the project and transcript in comment
  lines at its top.
- **The newer of `config.toml` and a session's file wins, whole.** A
  session with its own changes uses them until something is changed
  everywhere, then goes back to everywhere; a session change made after
  that starts its file fresh.
- **A session's files are removed once its harness's transcript is
  gone,** since it can never be resumed, or after `session.keep_for`, 30
  days, where the harness gives no transcript. Commands a person runs
  remove them, never `render`.

**Seeing without changing: `print`**

- `luma-hud print` prints the composite here, once, as `render` would: with
  no flag, the latest update from any session, `--last`; with
  `--session <id>`, that session's.
- `--with key=value`, repeated, and `--without key` layer changes on top of
  the settings in use, to show what they would do. They never share a name
  with `set` and `unset`, which save (configuration-precedence policy).
- It names the session it drew, and gives its line count.
- `render` keeps each session's last update and its width, which `print`
  replays.
- `render` keeps each session's last update in the cache folder, with
  what it looked up, such as Git. `print` uses the harness's part of it,
  and looks up Git and the rest again, so the line is current.
- `--frozen` draws exactly what `render` drew, looking nothing up;
  `--from <file>` draws from a saved last update, for tests, the release
  check and bug reports.
- `--given <segment>=<value>` replaces one value of the session's data,
  to show a situation the person is not in: "print *with* this setting,
  *given* this data".
- `--labels` draws the anatomy: each piece marked under the line and
  named.
- `--columns <n>` draws at a given width.

**Explaining and listing**

- **`explain`** says why the line looks as it does right now, in
  sentences grouped by segment group: what each notable piece is and
  means, why it is colored, what is hidden and when it will show, and what
  will change next. `explain <segment>` narrows to one piece; `--all`
  explains every piece. It takes `print`'s session flags.
- **`segments`** lists every segment by facet: whether it is on, how it
  looks, and what it shows. `--filter facet=git,usage` narrows it.
- **`settings --filter facet=`** narrows the settings the same way.

**Views and presets**

- Commands list views and presets together, save the settings in use as a
  view, load a view, apply a preset, and choose the starting point
  (ADR-0018). Their names are not decided here.

**The skill**

- **The skill drives the commands.** It turns what a person says into
  `luma-hud` commands, following the agent's guidelines (proposal, *The
  skill's guidelines*): it says what it changed and where, asks when
  unclear, and works with the person when something does not fit
  (principle 11).
- **Its `allowed-tools` field pre-approves `luma-hud`,** such as
  `Bash(luma-hud *)`, so each change needs no separate prompt.
- **For one session, it passes `--session ${CLAUDE_SESSION_ID}`,** which
  Claude Code fills in within a skill's text. `render` receives the same id
  in its input, so a one-session change reaches the right session.
- **A command typed by hand, or with `!`, has no session id,** so it changes
  everywhere, the default.

**Dropped**

- `hud toggle`, `hud full`, `hud slim`, and `hud views` and `hud print` as
  ADR-0016 shaped them for slim and full views.

**Not decided here**

- The names of the view and preset commands.
- Which release each new command comes in.
- The name of the setting that makes the agent ask before unsaved changes
  are lost (ADR-0018).
- Shell completion: available from Cobra, to add when wanted.

## Why

- **The agent is the main control** (principle 10): people say what matters
  in their own words, and the skill turns it into the few settings that serve
  it, with no menus or key bindings, which the status line cannot have.
- **Everywhere by default** matches what most changes are meant to be; one
  session is something a person asks for.
- **`print` reuses `render`,** so what it shows can never differ from the
  status line, and seeing a change before making it lets the agent ask with
  the real result (principle 11).
- **`${CLAUDE_SESSION_ID}`** is the documented way for a skill to know its
  session: no command or `!` command is told it.

## Alternatives

- **The slim and full commands,** ADR-0016. Superseded: see *Problem*.
- **`preview` as its own command.** Rejected: `print` with `--with` does the
  same, and is accurate for its other uses.
- **`--set` and `--unset` on `print`.** Rejected: they would share a name
  with the commands that save.
- **Bare `print` printing its help.** Rejected: one agent at a time is the
  common case, and naming the session shows a mismatch.
- **A hook to learn the session id.** Not needed: the skill substitution
  does it.

## Tradeoffs

**Cons**
- A one-session change depends on Claude Code filling in
  `${CLAUDE_SESSION_ID}`; in synced skills it can arrive as literal text.
- `render` keeps each session's last update, which holds paths and project
  names: local, small, removed when stale (R12), and measured against R7.

## Revisit When

`render` cannot meet R7 because of the command-line library; the skill
cannot pass its session as documented; or the command set grows past what
the style guide's groups can hold.

## References

- ADR-0005, ADR-0006, ADR-0007, ADR-0008, ADR-0017, ADR-0018.
- [mvp-pivot-proposal.md](../design/mvp-pivot-proposal.md),
  [research-cli.md](../design/research-cli.md).
- Requirements R22, R23, R44, R45.
