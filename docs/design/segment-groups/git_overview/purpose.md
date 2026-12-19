# `group.git_overview` purpose

Where the work is going: the branch, and the state of the work on it.
Informs whether the agent is on the right branch before it commits, and
whether there is work not yet saved.

Why this segment group exists and what it must do. How it looks and
works is in [design.md](design.md).

## Requirements

| Id | Requirement | Test |
|---|---|---|
| SGR20 | A branch name too long for its room shrinks so that what matters survives: the first ticket key, the end that tells parallel agents apart, and the change mark. Stated by the maintainer on 2026-12-18 (proposal, P29). | `feature/LUMA-1234-make-the-gauge-adapt-to-narrow-terminals*` in 36 columns keeps `LUMA-1234`, the end, and `*`. |

## Problems it solves

All *(proposed)*, carried over from the first design.

- "Is the agent on the right branch before it commits?"
- "Is there work not yet saved?"
- "Is HEAD detached, so a commit here would be orphaned?"
- "Have I pushed? Is my base behind upstream?"

## Goals

- Read in a glance (R3).
- Never blocks the line: Git is read within a deadline, and a mark that
  missed it says so rather than claiming a clean tree (R10). *(proposed)*
- Never fetches; reads only the local repository (R10).

## Non-goals

All *(proposed)*.

- **Everything `git status` can say.** The candidate marks are options,
  most for after the MVP (research).
- **Pull requests and remote state.** Separate concerns, for later facets.
- **Worktrees.** After the MVP (research, *Worktree with branch*).
