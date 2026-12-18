---
type: decision
title: The command line - its commands, by release, built on Cobra
decided: 2026-12-17
stage: archived
archived: 2026-12-18
archived_reason: The commands for slim and full views were dropped; settings change everywhere unless for one session, print shows what render shows, and a skill drives the commands, through the pivot proposal.
superseded_by: ADR-0021
reopen_trigger: render cannot meet R7 because of the command-line library, or the command set grows past what the style guide's groups can hold.
---

# ADR-0016: The command line: its commands, by release, built on Cobra

**Archived 2026-12-18, superseded by
[ADR-0021](../ADR-0021-the-command-line-and-the-skill-that-drives-it.md).**
Kept as the record of what was decided and why.

## Summary

`luma-hud` is built on Cobra, with commands made in functions and help in
the style guide's own format. v0.1 has five commands: `render` for the
harness, and `install`, `uninstall`, `doctor` and `help` for people. Later
releases add settings and views. Turned into a record from
[research-cli.md](../../design/research-cli.md), agreed with the maintainer
on 2026-12-17, where every alternative weighed is kept.

## Problem

The release plan names the command line as a seam v0.1 must build: if v0.1
only renders and exits, companion commands mean reshaping the main
package. ADR-0007 also leaves two lint rules off until the command-line
library is chosen.

## Decision

**The library: Cobra, on three conditions**

1. **Commands are built in functions**, with no package-level command
   variables and no `init()`. So `gochecknoglobals` and `gochecknoinits`
   turn on, settling what ADR-0007 left open.
2. **Help is Luma HUD's own**, in the
   [style guide's](../../policy/command-line-style-guide.md) format, not
   Cobra's default.
3. **`render` is measured against R7** once it exists, and does nothing
   it does not need.

**The commands, by release**

| Release | Command | Does |
|---|---|---|
| v0.1 | `luma-hud render` | Reads the harness snapshot on standard input, prints the composite, always exits 0 (R9). What the harness runs. |
| v0.1 | `hud install` | Points Claude Code's status line at Luma HUD; prints what it changed |
| v0.1 | `hud uninstall` | Removes that entry, restoring what was there before |
| v0.1 | `hud doctor` | Checks the setup, explains the last failure, gives the command that fixes each problem |
| v0.1 | `hud help`, `--help`, `--version` | |
| v0.1.x | `hud debug on [--for <duration> \| --until-off]`, `hud debug off`, `hud debug status` | Debug mode: logs every update for an hour by default, kept as state, never a flag on `render` ([research-cli.md](../../design/research-cli.md), *Debugging*) |
| v0.3 | `hud set <key> <value>`, `hud unset <key>`, `hud settings` | Any setting, by the key in the file, in your own `config.toml`. `--project`, for the committed project file (ADR-0008), comes in a later release with the per-project override: agreed 2026-12-17, [research-settings.md](../../design/research-settings.md), S3 |
| v0.4 | `hud toggle` | Flips between slim and full |
| v0.4 | `hud full [name \| next \| prev]`, `hud slim [name \| next \| prev]` | Shows a view; the kind is the command |
| v0.4 | `hud views`, `hud print [view]` | Lists views; prints one here, once |

**Rules the commands follow**

- **The bare command prints help**, so rendering is `luma-hud render`.
- **The kind is the command**: `hud full git`, noun then verb. Switching is
  for the session; a default is a setting (ADR-0014).
- **`hud install`** writes `~/.claude/settings.json` by default;
  `--project` writes `.claude/settings.json`, and `--local`
  `.claude/settings.local.json`.
- **The command it writes names luma-hud by its path**, relative to `$HOME`
  where it can be (`$HOME/go/bin/luma-hud render`; `$HOME` rather than `~`,
  since it expands anywhere in a word, quoted or not), so the status line works
  whatever Claude Code's PATH is, and no username is written into a file
  that may be kept in a dotfiles repository. The shared project file names
  `luma-hud render` alone, found on each person's PATH. Running `install`
  again updates a path that has gone stale, and `doctor` checks the path
  still resolves.
- **The command ends with a fallback**: `2>/dev/null || echo 'luma-hud not
  installed: github.com/LumaWorkshop/luma-hud'`. Where `luma-hud` is
  missing, such as a machine sharing the same dotfiles, the status line
  says so and where to get it instead of going blank. `render` always
  exits 0, so the fallback runs only when `luma-hud` cannot start.
  `doctor`, `install` and `uninstall` read only the command before `||`,
  so any fallback, such as an old status line, is left alone. The Luma family's tools write their own path the same
  way for programs that run them. If another status line is set, it refuses
  and prints `hud install --replace`, which keeps the old entry for
  `uninstall` to restore. It never creates `.luma/` in a project.
- **Exit codes, one set** (the exit-codes policy): 0 fine; 1 refused, or
  problems found; 2 could not run. `render` always exits 0.
- **Messages name `luma-hud`**, the executable (ADR-0005). Examples a
  person types use `hud`.

**Not decided here**

- Which session a command typed in a shell acts on (v0.4).
- Shell completion: available from Cobra, to add when wanted.

## Why

- **Cobra handles what the command set grows into**: about twelve commands
  with operands and flags, and completion for view names, which suits
  commands typed many times a day.
- **The Luma family's tools are built on it**, so the same patterns and the
  same help shape carry across them.
- **The three conditions remove its usual costs**: commands in functions
  avoid globals, our own help keeps the style guide's format, and
  measuring `render` keeps the render path honest.
- **A small v0.1 set** is what the release plan asks: enough to install,
  render and diagnose.

## Alternatives

- **The standard library's `flag` package and a hand-written dispatcher.**
  The first recommendation: no dependencies and full control. Rejected:
  it would slowly reinvent what Cobra gives, completion included, and
  Cobra's usual costs are avoidable.
- **Kong or urfave/cli.** Small and free of globals, but a dependency with
  no advantage over the family's choice.
- **The other command shapes**, such as `view use`, `nav`, `switch`,
  `expand` and `collapse`, `--force`: weighed and dropped in
  research-cli.md, with the reasons.

## Revisit When

`render` cannot meet R7 because of the command-line library, or the
command set grows past what the style guide's groups can hold.

## References

- ADR-0005, ADR-0006, ADR-0007, ADR-0008, ADR-0014.
- [research-cli.md](../../design/research-cli.md),
  [release-plan.md](../../design/release-plan.md).
- [docs/policy](../../policy/): the command-line style guide, output
  patterns, exit codes, the mechanical floor.
