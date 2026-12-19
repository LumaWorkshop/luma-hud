# `group.git_overview` changelog

Each version of the segment group's design, newest first: what changed and
why, and the commit holding the version before. Dates are when the version
was written; a status change gets its own line.

## Provisional, 2026-12-18

- Moved to `provisional` by the maintainer: agreed enough to build and
  try in v0.4.

## v1, 2026-12-18

- First version: what v0.2 shows, the branch with `*`, `?` and
  `(detached)`, as three segments, `git.branch`, `git.dirty` and
  `git.detached`, with the branch's middle cut as the group's shrinking;
  and commits behind and ahead of upstream, new, each an indicator and a
  count: `git.commits_behind_indicator`, `git.commits_behind`, `git.commits_ahead_indicator`
  and `git.commits_ahead`; and `git.label`, before the branch, off by
  default.
