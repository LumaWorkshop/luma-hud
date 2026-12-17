---
type: decision
title: The command is luma-hud, with hud as the name to type
decided: 2026-12-17
stage: draft
reopen_trigger: A family-wide command (`luma <tool>`) is decided and ships, or `hud` turns out to collide with a command people already have.
---

# ADR-0005: The command is `luma-hud`, with `hud` as the name to type

## Summary

The executable is `luma-hud`. The installer also puts `hud` on the path as a
symlink to it. Configuration, scripts and anything a machine reads use
`luma-hud`; a person at a keyboard types `hud`.

## Problem

A command-line tool needs a name, and two kinds of reader need different
things from it.

- **Machines and documentation** need a name that is unambiguous, greppable,
  and safe from collision: the string that goes in `settings.json`, in a
  Homebrew formula, in a release archive, in `ps` output and in error
  messages. A generic word fails here: `hud` could be anything.
- **People** need a name short enough to type many times a day. Luma HUD's
  companion commands (expand, collapse, settings) are typed; `luma-hud expand`
  is a mouthful where `hud expand` is not.

Luma HUD is also one of a family of tools. Naming each tool `luma-<tool>`
keeps a door open that a bare name closes: `git` and `kubectl` both resolve
`git foo` to an executable called `git-foo` found on the path, so a future
`luma` command could dispatch to every `luma-*` tool with nothing renamed. A
tool named `hud` would be invisible to it.

Finally, a name chosen for one tool is a precedent for the next. Whatever
Luma HUD does, the family will tend to copy.

## Decision

- **The executable is `luma-hud`.** That is its name in `settings.json`, in
  release archives, in package formulas, in logs, in `ps`, and in every
  error message it prints.
- **`hud` ships as a symlink** to `luma-hud`, created by the installer and by
  the package formula. On Windows, where symlinks are awkward, it is a
  `.cmd` shim. A person who does not want it deletes it; nothing depends on
  it.
- **Documentation uses the long name in configuration and the short name
  in interactive examples.** The settings entry says `luma-hud`; the example
  that follows says `hud expand`. The help text names both once.
- **The short name is a door, not a name.** Nothing else is called `hud`: no
  setting, no file, no directory, no identifier in the code. `luma-hud` is
  the one name the tool has for itself.
- **Subcommand renames are clean breaks.** If a subcommand is ever renamed,
  the old name stops working and the error names the new one
  (`unknown command: show (renamed to: settings)`). No alias for an old
  spelling, since an alias removes the pressure to correct the places that
  still print it.
- **`luma` is reserved** for a family-wide command and is not used by this
  tool for anything.
- **Not decided here:** whether the family presents as `luma <tool>`. That
  is a decision about several tools and cannot be made well from inside one
  of them. This record only makes sure Luma HUD is ready for either answer.

## Why

- **Each reader gets the name they need.** The long name is what survives
  contact with other tools; the short name is what a person wants to type.
  Making the long one canonical means the short one can be dropped without
  breaking anything.
- **The dispatcher stays reachable at no cost.** A `luma-hud` executable is
  found by a future `luma` command the way `git-foo` is found by `git`,
  whether or not that command is ever built (R32, in spirit: a choice that
  closes a door is made knowingly).
- **Collision is confined to the part that can be removed.** If someone
  already has a `hud` on their path, they skip or delete the symlink and lose
  nothing but keystrokes.
- **A shipped symlink beats a documented shell alias** because it works for
  skills, scripts and agents that run `hud` without a shell rc file loaded,
  and it is the same on every machine rather than whatever each person set
  up.
- **Clean breaks for renames, learned elsewhere.** A documented alias for an
  old subcommand name let stale documentation keep working, which meant it
  was never fixed. A hard error that names the replacement teaches the
  rename once.

## Alternatives

- **`hud` alone.** Shortest, and collision-prone; closes the dispatcher
  path. Rejected.
- **`luma-hud` alone, with people making their own alias.** Simple to ship
  and the family's older tools did this. Rejected because an alias in a
  shell rc file is not there for skills, scripts or agents, and because it
  leaves every new user to rediscover the same one-liner.
- **`luma hud` as a subcommand of a `luma` command now.** Right shape, wrong
  time: it needs the family-wide decision this record declines to make.
  Deferred, and this record keeps it possible.
- **`luma` as this tool's command.** Spends the family's name on one tool.
  Rejected.

## Tradeoffs

**Cons**
- Two spellings in the wild: `ps` and logs say `luma-hud`, people say `hud`.
  The help text mentioning both is the mitigation.
- The symlink is one more thing for the installer and each package format to
  get right, on each platform.

## Revisit When

A family-wide command (`luma <tool>`) is decided and ships, or `hud` turns
out to collide with a command people already have.
