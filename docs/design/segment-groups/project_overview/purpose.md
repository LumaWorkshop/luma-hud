# `group.project_overview` purpose

Which project the session works in, so a person running several sessions
can tell them apart at a glance.

Why this segment group exists and what it must do. How it looks and
works is in [design.md](design.md).

## Requirements

| ID | Requirement | Check |
|---|---|---|
| SGR21 | The project is the name of the folder the session started in, so two sessions in two worktrees of one repository read differently. Stated by the maintainer on 2026-12-19. | Two sessions started in `luma-hud` and `luma-hud-agent-a` show `luma-hud` and `luma-hud-agent-a`. |

## Problems it solves

- "I have three sessions open; which one is this?" (research-hud.md,
  *Project and branch*)
- "Which project did I start this in?": the shell prompt is hidden while
  Claude Code runs, and the terminal's title is a summary of the
  conversation, not the folder (the same).

## Goals

- The project's folder name, the one place a session shows it.
- Read with the branch as one phrase, `luma-hud main*` (P40).
- On by default, in balanced and detailed; off in minimal. Stated by the
  maintainer on 2026-12-19.

## Non-goals

- The full path: long, and the folder's name is what tells sessions apart.
- The repository's name or owner: the same for every clone and worktree
  of one repository, so it does not tell them apart.
- Color: the project is never a problem in itself.
